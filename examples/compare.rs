//! Process-level corpus comparison for a frozen executable and this revision.
use clap::Parser;
use serde::{Deserialize, Serialize};
use sha2::{Digest, Sha256};
use std::{
    error::Error,
    fs::{self, File},
    io::{BufReader, BufWriter, Read, Write},
    path::{Path, PathBuf},
    process::{Command, Stdio},
    time::Instant,
};

type Result<T> = std::result::Result<T, Box<dyn Error>>;

#[derive(Parser)]
struct Args {
    #[arg(long)]
    baseline: PathBuf,
    #[arg(long)]
    candidate: PathBuf,
    #[arg(long, required = true, value_name = "LABEL=DIRECTORY")]
    corpus: Vec<String>,
    #[arg(long, default_value_t = 5, value_parser = clap::value_parser!(u8).range(1..=20))]
    repeat: u8,
    #[arg(long)]
    cpu: Option<String>,
    #[arg(long)]
    parallel_cpus: Option<String>,
    #[arg(long)]
    timer: Option<PathBuf>,
    #[arg(long)]
    out: PathBuf,
}

#[derive(Deserialize, Serialize)]
struct Time {
    wall_s: f64,
    user_s: Option<f64>,
    system_s: Option<f64>,
    peak_rss_kib: Option<u64>,
}

#[derive(Serialize)]
struct Sample {
    corpus: String,
    file: PathBuf,
    build: &'static str,
    workers: usize,
    mode: &'static str,
    original: u64,
    stored: u64,
    original_sha256: String,
    archive_sha256: String,
    trial: u8,
    encode: Time,
    decode: Time,
}

fn collect(root: &Path, out: &mut Vec<PathBuf>) -> std::io::Result<()> {
    let kind = fs::symlink_metadata(root)?.file_type();
    if kind.is_file() {
        out.push(root.to_owned());
    } else if kind.is_dir() {
        for entry in fs::read_dir(root)? {
            let entry = entry?;
            if !entry.file_name().to_string_lossy().starts_with('.') {
                collect(&entry.path(), out)?;
            }
        }
    }
    Ok(())
}

fn sha(path: &Path) -> Result<String> {
    let mut digest = Sha256::new();
    std::io::copy(&mut BufReader::new(File::open(path)?), &mut digest)?;
    Ok(format!("{:x}", digest.finalize()))
}

fn same(first: &Path, second: &Path, size: u64) -> Result<bool> {
    if fs::metadata(second)?.len() != size {
        return Ok(false);
    }
    let mut left = File::open(first)?;
    let mut right = File::open(second)?;
    let (mut a, mut b) = ([0; 32 << 10], [0; 32 << 10]);
    let mut left_size = size;
    while left_size != 0 {
        let n = left_size.min(a.len() as u64) as usize;
        left.read_exact(&mut a[..n])?;
        right.read_exact(&mut b[..n])?;
        if a[..n] != b[..n] {
            return Ok(false);
        }
        left_size -= n as u64;
    }
    Ok(left.read(&mut [0])? == 0 && right.read(&mut [0])? == 0)
}

fn timed(
    args: &Args,
    cpu: Option<&str>,
    exe: &Path,
    op: &str,
    src: &Path,
    dst: &Path,
    flags: &[&str],
) -> Result<Time> {
    let mut command = if let Some(cpu) = cpu {
        let mut pin = Command::new("taskset");
        pin.args(["-c", cpu]);
        pin.arg(args.timer.as_deref().unwrap_or(exe));
        pin
    } else {
        Command::new(args.timer.as_deref().unwrap_or(exe))
    };
    if args.timer.is_some() {
        command.arg(exe);
    }
    command
        .arg(op)
        .arg(src)
        .arg("-o")
        .arg(dst)
        .args(flags)
        .env("GOMAXPROCS", "1")
        .env_remove("GODEBUG")
        .stderr(Stdio::inherit());
    let start = Instant::now();
    let result = command.output()?;
    if !result.status.success() {
        return Err(format!("{} {op} failed for {}", exe.display(), src.display()).into());
    }
    if args.timer.is_some() {
        Ok(serde_json::from_slice(&result.stdout)?)
    } else {
        Ok(Time {
            wall_s: start.elapsed().as_secs_f64(),
            user_s: None,
            system_s: None,
            peak_rss_kib: None,
        })
    }
}

fn main() -> Result<()> {
    let args = Args::parse();
    let scratch = tempfile::tempdir()?;
    let archive = scratch.path().join("sample.pdt");
    let restore = scratch.path().join("restored");
    let mut out = BufWriter::new(File::create_new(&args.out)?);
    let mut variants = vec![
        ("go", &args.baseline, "balanced", 1, args.cpu.as_deref()),
        ("rust", &args.candidate, "balanced", 1, args.cpu.as_deref()),
        ("rust", &args.candidate, "high", 1, args.cpu.as_deref()),
    ];
    if let Some(cpus) = args.parallel_cpus.as_deref() {
        variants.push(("rust", &args.candidate, "balanced", 4, Some(cpus)));
    }
    for spec in &args.corpus {
        let (group, path) = spec.split_once('=').ok_or("corpus needs LABEL=DIRECTORY")?;
        let root = Path::new(path);
        let mut files = Vec::new();
        collect(root, &mut files)?;
        let excluded = args.out.canonicalize()?;
        files.retain(|p| p.canonicalize().is_ok_and(|q| q != excluded));
        files.sort();
        if files.is_empty() {
            return Err(format!("empty corpus {group}").into());
        }
        for (i, file) in files.into_iter().enumerate() {
            let size = fs::metadata(&file)?.len();
            let original_sha256 = sha(&file)?;
            for trial in 0..args.repeat {
                let shift = (i + usize::from(trial)) % variants.len();
                for &(build, exe, mode, workers, cpu) in
                    variants[shift..].iter().chain(&variants[..shift])
                {
                    let encode = timed(
                        &args,
                        cpu,
                        exe,
                        "compress",
                        &file,
                        &archive,
                        &["--mode", mode, "--workers", &workers.to_string()],
                    )?;
                    let bound = size.max(1).to_string();
                    let workers_arg = workers.to_string();
                    let mut decode_flags = vec!["--max-output", bound.as_str()];
                    if build == "rust" {
                        decode_flags.extend(["--workers", &workers_arg]);
                    }
                    let decode = timed(
                        &args,
                        cpu,
                        exe,
                        "decompress",
                        &archive,
                        &restore,
                        &decode_flags,
                    )?;
                    if !same(&file, &restore, size)? || sha(&restore)? != original_sha256 {
                        return Err(format!("restored bytes differ for {}", file.display()).into());
                    }
                    let row = Sample {
                        corpus: group.to_owned(),
                        file: file
                            .strip_prefix(root)
                            .ok()
                            .filter(|p| !p.as_os_str().is_empty())
                            .unwrap_or(&file)
                            .to_owned(),
                        build,
                        workers,
                        mode,
                        original: size,
                        stored: fs::metadata(&archive)?.len(),
                        original_sha256: original_sha256.clone(),
                        archive_sha256: sha(&archive)?,
                        trial: trial + 1,
                        encode,
                        decode,
                    };
                    serde_json::to_writer(&mut out, &row)?;
                    writeln!(out)?;
                    out.flush()?;
                }
            }
        }
    }
    Ok(())
}
