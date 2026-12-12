use super::{Result, input, json, publish};
use padat::{Config, DecodeOptions, Stats};
use serde::Serialize;
use std::{
    fs,
    io::{self, BufReader, Read, Seek},
    path::{Path, PathBuf},
    time::Instant,
};

fn files(path: &Path, excluded: Option<&Path>, out: &mut Vec<PathBuf>) -> io::Result<()> {
    let kind = fs::symlink_metadata(path)?.file_type();
    if kind.is_file() {
        if excluded.is_none_or(|p| fs::canonicalize(path).is_ok_and(|q| q != p)) {
            out.push(path.to_path_buf());
        }
    } else if kind.is_dir() {
        for entry in fs::read_dir(path)? {
            let entry = entry?;
            if !entry.file_name().to_string_lossy().starts_with('.') {
                files(&entry.path(), excluded, out)?;
            }
        }
    }
    Ok(())
}

#[derive(Serialize)]
struct Trial {
    encode_seconds: f64,
    decode_seconds: f64,
}

#[derive(Serialize)]
struct Measurement {
    input: PathBuf,
    stats: Stats,
    trials: Vec<Trial>,
}

fn same_bytes(mut first: impl Read, mut second: impl Read) -> io::Result<bool> {
    fn fill(reader: &mut impl Read, output: &mut [u8]) -> io::Result<usize> {
        let mut n = 0;
        while n < output.len() {
            match reader.read(&mut output[n..]) {
                Ok(0) => break,
                Ok(k) => n += k,
                Err(e) if e.kind() == io::ErrorKind::Interrupted => continue,
                Err(e) => return Err(e),
            }
        }
        Ok(n)
    }
    let (mut a, mut b) = ([0; 32 << 10], [0; 32 << 10]);
    loop {
        let n = fill(&mut first, &mut a)?;
        let m = fill(&mut second, &mut b)?;
        if a[..n] != b[..m] {
            return Ok(false);
        }
        if n == 0 {
            return Ok(true);
        }
    }
}

pub(super) fn run(root: &Path, output: &Path, config: &Config, repeat: u8) -> Result<()> {
    let mut paths = Vec::new();
    let excluded = fs::canonicalize(output).ok();
    files(root, excluded.as_deref(), &mut paths)?;
    paths.sort();
    if paths.is_empty() {
        return Err("no benchmark files".into());
    }
    let mut rows = Vec::new();
    for path in paths {
        let mut stats = Stats::default();
        let mut trials = Vec::new();
        let mut encoded = tempfile::tempfile()?;
        let mut restored = tempfile::tempfile()?;
        let limits = DecodeOptions {
            max_output: fs::metadata(&path)?.len(),
            workers: config.workers,
            ..DecodeOptions::default()
        };
        for _ in 0..repeat {
            encoded.set_len(0)?;
            restored.set_len(0)?;
            encoded.rewind()?;
            restored.rewind()?;
            let begin = Instant::now();
            stats = padat::compress(input(&path)?, &mut encoded, config)?;
            let encode_seconds = begin.elapsed().as_secs_f64();
            encoded.rewind()?;
            let begin = Instant::now();
            let after = padat::decompress(&mut encoded, &mut restored, &limits)?;
            let decode_seconds = begin.elapsed().as_secs_f64();
            restored.rewind()?;
            if !same_bytes(BufReader::new(&mut restored), input(&path)?)?
                || stats != after
                || stats.archive_bytes != encoded.metadata()?.len()
            {
                return Err(format!("round trip failed for {}", path.display()).into());
            }
            trials.push(Trial {
                encode_seconds,
                decode_seconds,
            });
        }
        rows.push(Measurement {
            input: path,
            stats,
            trials,
        });
    }
    publish(output, |out| json(out, &rows))
}
