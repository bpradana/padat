mod benchmark;

use clap::{Args, Parser, Subcommand, ValueEnum};
use padat::{Config, DecodeOptions, Mode};
use serde::Serialize;
use std::{
    error::Error,
    fs::File,
    io::{self, BufReader, BufWriter, Read, Write},
    path::{Path, PathBuf},
    process::ExitCode,
};

type Result<T> = std::result::Result<T, Box<dyn Error>>;

#[derive(Parser)]
#[command(version, about)]
struct Cli {
    #[command(subcommand)]
    command: Command,
}

#[derive(Subcommand)]
enum Command {
    /// Encode one PADATv1 member.
    Compress {
        input: PathBuf,
        #[arg(short, long, default_value = "-")]
        output: PathBuf,
        #[command(flatten)]
        config: EncodeArgs,
    },
    /// Decode and verify one member.
    Decompress {
        input: PathBuf,
        #[arg(short, long, default_value = "-")]
        output: PathBuf,
        #[command(flatten)]
        limits: Limits,
    },
    /// Verify a complete member without writing restored data.
    Verify {
        input: PathBuf,
        #[command(flatten)]
        limits: Limits,
    },
    /// Verify and report member accounting as JSON.
    Inspect {
        input: PathBuf,
        #[command(flatten)]
        limits: Limits,
    },
    /// Measure byte frequencies and consecutive equal bytes.
    Analyze { input: PathBuf },
    /// Benchmark verified round trips on a file or directory.
    Benchmark {
        input: PathBuf,
        #[arg(short, long, default_value = "-")]
        output: PathBuf,
        #[arg(long, default_value_t = 3, value_parser = clap::value_parser!(u8).range(1..=20))]
        repeat: u8,
        #[command(flatten)]
        config: EncodeArgs,
    },
}

#[derive(Clone, Copy, ValueEnum)]
enum Effort {
    Fast,
    Balanced,
    High,
    Extreme,
}

#[derive(Args)]
struct EncodeArgs {
    /// Store exact repeated frames as references to the previous frame.
    #[arg(long)]
    deduplicate: bool,
    #[arg(long, value_enum, default_value = "balanced")]
    mode: Effort,
    #[arg(long, default_value_t = 1)]
    workers: usize,
    #[arg(long, default_value_t = 512 << 10)]
    block_size: usize,
}

impl From<EncodeArgs> for Config {
    fn from(args: EncodeArgs) -> Self {
        let mode = match args.mode {
            Effort::Fast => Mode::Fast,
            Effort::Balanced => Mode::Balanced,
            Effort::High => Mode::High,
            Effort::Extreme => Mode::Extreme,
        };
        Self {
            mode,
            block_size: args.block_size,
            deduplicate: args.deduplicate,
            workers: args.workers,
            ..Self::default()
        }
    }
}

#[derive(Args)]
struct Limits {
    #[arg(long, default_value_t = 1)]
    workers: usize,
    #[arg(long, default_value_t = 64 << 30)]
    max_output: u64,
    #[arg(long, default_value_t = padat::MAX_BLOCK_SIZE)]
    max_block_size: usize,
}

impl From<Limits> for DecodeOptions {
    fn from(args: Limits) -> Self {
        Self {
            max_output: args.max_output,
            workers: args.workers,
            max_block_size: args.max_block_size,
            ..Self::default()
        }
    }
}

fn input(path: &Path) -> Result<Box<dyn Read>> {
    if path == Path::new("-") {
        Ok(Box::new(io::stdin().lock()))
    } else {
        Ok(Box::new(BufReader::with_capacity(
            128 << 10,
            File::open(path)?,
        )))
    }
}

fn publish(path: &Path, write: impl FnOnce(&mut dyn Write) -> Result<()>) -> Result<()> {
    if path == Path::new("-") {
        let mut out = BufWriter::new(io::stdout().lock());
        write(&mut out)?;
        return Ok(out.flush()?);
    }
    let parent = path
        .parent()
        .filter(|p| !p.as_os_str().is_empty())
        .unwrap_or(Path::new("."));
    let mut temp = tempfile::NamedTempFile::new_in(parent)?;
    {
        let mut out = BufWriter::with_capacity(128 << 10, temp.as_file_mut());
        write(&mut out)?;
        out.flush()?;
    }
    temp.as_file().sync_all()?;
    temp.persist(path)?;
    Ok(())
}

fn json(out: &mut dyn Write, value: &impl Serialize) -> Result<()> {
    serde_json::to_writer_pretty(&mut *out, value)?;
    Ok(out.write_all(b"\n")?)
}

fn analyze(mut input: impl Read, out: &mut dyn Write) -> Result<()> {
    let mut frequencies = vec![0u64; 256];
    let mut total = 0u64;
    let mut equal = 0u64;
    let mut previous = None;
    let mut buf = [0; 16 << 10];
    loop {
        let n = match input.read(&mut buf) {
            Err(e) if e.kind() == io::ErrorKind::Interrupted => continue,
            result => result?,
        };
        if n == 0 {
            break;
        }
        total = total.checked_add(n as u64).ok_or("input size overflow")?;
        for &b in &buf[..n] {
            frequencies[usize::from(b)] += 1;
            equal += u64::from(previous == Some(b));
            previous = Some(b);
        }
    }
    json(
        out,
        &serde_json::json!({
            "bytes": total, "adjacent_equal": equal, "byte_frequencies": frequencies,
        }),
    )
}

fn run(cli: Cli) -> Result<()> {
    match cli.command {
        Command::Compress {
            input: path,
            output,
            config,
        } => {
            let reader = input(&path)?;
            publish(&output, |out| {
                padat::compress(reader, out, &config.into())?;
                Ok(())
            })
        }
        Command::Decompress {
            input: path,
            output,
            limits,
        } => {
            let reader = input(&path)?;
            publish(&output, |out| {
                padat::decompress(reader, out, &limits.into())?;
                Ok(())
            })
        }
        Command::Verify {
            input: path,
            limits,
        } => {
            padat::inspect(input(&path)?, &limits.into())?;
            Ok(writeln!(io::stdout().lock(), "verified")?)
        }
        Command::Inspect {
            input: path,
            limits,
        } => {
            let stats = padat::inspect(input(&path)?, &limits.into())?;
            json(&mut io::stdout().lock(), &stats)
        }
        Command::Analyze { input: path } => analyze(input(&path)?, &mut io::stdout().lock()),
        Command::Benchmark {
            input,
            output,
            repeat,
            config,
        } => benchmark::run(&input, &output, &config.into(), repeat),
    }
}

fn main() -> ExitCode {
    match run(Cli::parse()) {
        Ok(()) => ExitCode::SUCCESS,
        Err(error) => {
            eprintln!("padat: {error}");
            ExitCode::FAILURE
        }
    }
}
