//! PADATv1 lossless, bounded-memory compression over Rust I/O streams.
#![doc = include_str!("../docs/API.md")]

mod block;
mod entropy;
mod predict;

use rayon::prelude::*;
use serde::Serialize;
use sha2::{Digest, Sha256};
use std::{
    io::{self, Read, Write},
    sync::{
        Arc,
        atomic::{AtomicBool, Ordering},
    },
};

const HEADER: &[u8; 8] = b"PADAT\x01\0\0";
const FRAME_OVERHEAD: u64 = 13;
const REPEATED_FRAME: u8 = 6;
const FEATURE_REPEAT: u8 = 1;
const FIXED_OVERHEAD: u64 = 8 + 4 + 8 + 32;

/// Largest decoded frame accepted by this version.
pub const MAX_BLOCK_SIZE: usize = 1 << 20;
/// Largest number of blocks allowed in an encode batch.
pub const MAX_WORKERS: usize = 32;

/// Codec or transport failure.
#[derive(Debug, thiserror::Error)]
pub enum Error {
    #[error("I/O: {0}")]
    Io(#[from] io::Error),
    #[error("invalid PADATv1 member: {0}")]
    Format(&'static str),
    #[error("integrity check failed: {0}")]
    Integrity(&'static str),
    #[error("resource limit exceeded: {0}")]
    Limit(&'static str),
    #[error("invalid encoder configuration: {0}")]
    Config(&'static str),
    #[error("cannot start compression workers: {0}")]
    Workers(#[from] rayon::ThreadPoolBuildError),
    #[error("operation cancelled")]
    Cancelled,
}

/// A shareable cancellation flag checked between blocks and I/O reads.
#[derive(Clone, Debug, Default)]
pub struct Cancellation(Arc<AtomicBool>);

impl Cancellation {
    pub fn cancel(&self) {
        self.0.store(true, Ordering::Relaxed);
    }

    fn check(&self) -> Result<(), Error> {
        if self.0.load(Ordering::Relaxed) {
            Err(Error::Cancelled)
        } else {
            Ok(())
        }
    }
}

/// Effort levels share one decoder and a deterministic independent-block layout.
#[derive(Clone, Copy, Debug, Default, PartialEq, Eq)]
pub enum Mode {
    Fast,
    #[default]
    Balanced,
    High,
    Extreme,
}

#[derive(Clone, Debug)]
pub struct Config {
    pub mode: Mode,
    pub block_size: usize,
    /// Permit references to the immediately preceding equal frame.
    pub deduplicate: bool,
    pub workers: usize,
    pub cancellation: Cancellation,
}

impl Default for Config {
    fn default() -> Self {
        Self {
            mode: Mode::Balanced,
            block_size: 512 << 10,
            deduplicate: false,
            workers: 1,
            cancellation: Cancellation::default(),
        }
    }
}

#[derive(Clone, Debug)]
pub struct DecodeOptions {
    pub max_output: u64,
    pub max_block_size: usize,
    pub workers: usize,
    pub cancellation: Cancellation,
}

impl Default for DecodeOptions {
    fn default() -> Self {
        Self {
            max_output: 64 << 30,
            max_block_size: MAX_BLOCK_SIZE,
            workers: 1,
            cancellation: Cancellation::default(),
        }
    }
}

#[derive(Debug, Default, PartialEq, Eq, Serialize)]
pub struct BlockCounts {
    pub raw: u64,
    pub dictionary: u64,
    pub run: u64,
    pub words: u64,
    pub tile: u64,
    pub prediction: u64,
    #[serde(skip_serializing_if = "is_zero")]
    pub repeated_frames: u64,
}

fn is_zero(value: &u64) -> bool {
    *value == 0
}

#[derive(Debug, Default, PartialEq, Eq, Serialize)]
pub struct Stats {
    pub original_bytes: u64,
    pub archive_bytes: u64,
    pub framing_bytes: u64,
    pub blocks: BlockCounts,
}

impl Stats {
    fn start() -> Self {
        Self {
            archive_bytes: FIXED_OVERHEAD,
            framing_bytes: FIXED_OVERHEAD,
            ..Self::default()
        }
    }

    fn record(&mut self, kind: u8, decoded: usize, stored: usize) -> Result<(), Error> {
        self.original_bytes = self
            .original_bytes
            .checked_add(decoded as u64)
            .ok_or(Error::Limit("original length"))?;
        self.archive_bytes = self
            .archive_bytes
            .checked_add(FRAME_OVERHEAD + stored as u64)
            .ok_or(Error::Limit("archive length"))?;
        self.framing_bytes += FRAME_OVERHEAD;
        match kind {
            block::RAW => self.blocks.raw += 1,
            block::LZ => self.blocks.dictionary += 1,
            block::RUN => self.blocks.run += 1,
            block::WORDS => self.blocks.words += 1,
            block::TILE => self.blocks.tile += 1,
            block::PREDICT => self.blocks.prediction += 1,
            REPEATED_FRAME => self.blocks.repeated_frames += 1,
            _ => return Err(Error::Format("unknown block type")),
        }
        Ok(())
    }
}

fn read_block(
    input: &mut impl Read,
    bytes: &mut [u8],
    cancel: &Cancellation,
) -> Result<usize, Error> {
    let mut at = 0;
    while at < bytes.len() {
        cancel.check()?;
        match input.read(&mut bytes[at..]) {
            Ok(0) => break,
            Ok(n) if n <= bytes.len() - at => at += n,
            Ok(_) => {
                return Err(io::Error::new(
                    io::ErrorKind::InvalidData,
                    "reader returned an invalid count",
                )
                .into());
            }
            Err(e) if e.kind() == io::ErrorKind::Interrupted => continue,
            Err(e) => return Err(e.into()),
        }
    }
    Ok(at)
}

fn read_exact(input: &mut impl Read, bytes: &mut [u8], cancel: &Cancellation) -> Result<(), Error> {
    if read_block(input, bytes, cancel)? != bytes.len() {
        return Err(Error::Format("truncated member"));
    }
    Ok(())
}

fn write_frame(
    output: &mut impl Write,
    stats: &mut Stats,
    block: block::Block,
    n: usize,
    crc: u32,
) -> Result<(), Error> {
    stats.record(block.kind, n, block.payload.len())?;
    let mut header = [0; FRAME_OVERHEAD as usize];
    header[..4].copy_from_slice(&(n as u32).to_le_bytes());
    header[4..8].copy_from_slice(&(block.payload.len() as u32).to_le_bytes());
    header[8] = block.kind;
    header[9..].copy_from_slice(&crc.to_le_bytes());
    output.write_all(&header)?;
    output.write_all(&block.payload)?;
    Ok(())
}

fn write_encoded(
    output: &mut impl Write,
    stats: &mut Stats,
    encoded: Option<(block::Block, u32)>,
    n: usize,
    previous_crc: &mut u32,
) -> Result<(), Error> {
    let block = if let Some((block, crc)) = encoded {
        *previous_crc = crc;
        block
    } else {
        block::Block {
            kind: REPEATED_FRAME,
            payload: Vec::new(),
        }
    };
    write_frame(output, stats, block, n, *previous_crc)
}

/// Encode one member. The encoded bytes are independent of worker count.
/// The caller owns flushing and any transactional publication of the writer.
pub fn compress(
    mut input: impl Read,
    mut output: impl Write,
    config: &Config,
) -> Result<Stats, Error> {
    if !(1..=MAX_BLOCK_SIZE).contains(&config.block_size)
        || !(1..=MAX_WORKERS).contains(&config.workers)
    {
        return Err(Error::Config(
            "block size or worker count outside the supported range",
        ));
    }
    config.cancellation.check()?;
    let pool = if config.workers > 1 {
        Some(
            rayon::ThreadPoolBuilder::new()
                .num_threads(config.workers)
                .build()?,
        )
    } else {
        None
    };
    let mut header = *HEADER;
    header[6] = if config.deduplicate {
        FEATURE_REPEAT
    } else {
        0
    };
    output.write_all(&header)?;
    let mut stats = Stats::start();
    let mut digest = Sha256::new();
    let mut buffers = vec![Vec::<u8>::new(); config.workers];
    let mut encoders: Vec<_> = (0..config.workers)
        .map(|_| block::Encoder::default())
        .collect();
    let mut last = Vec::new();
    let mut repeated = vec![false; config.workers];
    let mut previous_crc = 0;
    let mut eof = false;
    while !eof {
        let mut count = 0;
        for (data, repeat) in buffers.iter_mut().zip(&mut repeated) {
            data.resize(config.block_size, 0);
            let n = read_block(&mut input, data, &config.cancellation)?;
            data.truncate(n);
            if n != 0 {
                digest.update(&*data);
                if config.deduplicate {
                    *repeat = n >= 64 && *data == last;
                    if !*repeat {
                        last.clone_from(data);
                    }
                }
                count += 1;
            }
            if n < config.block_size {
                eof = true;
                break;
            }
        }
        let batch = &buffers[..count];
        if let Some(pool) = &pool {
            let encoded: Vec<_> = pool.install(|| {
                batch
                    .par_iter()
                    .zip(&mut encoders[..count])
                    .zip(&repeated[..count])
                    .map(|((data, encoder), &repeat)| {
                        (!repeat).then(|| (encoder.encode(data, config.mode), crc32c::crc32c(data)))
                    })
                    .collect()
            });
            for (encoded, raw) in encoded.into_iter().zip(batch) {
                config.cancellation.check()?;
                write_encoded(
                    &mut output,
                    &mut stats,
                    encoded,
                    raw.len(),
                    &mut previous_crc,
                )?;
            }
        } else if let Some(raw) = batch.first() {
            config.cancellation.check()?;
            let encoded =
                (!repeated[0]).then(|| (encoders[0].encode(raw, config.mode), crc32c::crc32c(raw)));
            write_encoded(
                &mut output,
                &mut stats,
                encoded,
                raw.len(),
                &mut previous_crc,
            )?;
        }
    }
    config.cancellation.check()?;
    output.write_all(&0u32.to_le_bytes())?;
    output.write_all(&stats.original_bytes.to_le_bytes())?;
    output.write_all(&digest.finalize())?;
    Ok(stats)
}

#[derive(Default)]
struct Frame {
    decoded: usize,
    kind: u8,
    crc: u32,
    payload: Vec<u8>,
}

impl Frame {
    fn read(
        &mut self,
        input: &mut impl Read,
        declared: &mut u64,
        options: &DecodeOptions,
        repeats: bool,
    ) -> Result<bool, Error> {
        let mut size = [0; 4];
        read_exact(input, &mut size, &options.cancellation)?;
        let n = u32::from_le_bytes(size) as usize;
        if n == 0 {
            return Ok(false);
        }
        if n > options.max_block_size.min(MAX_BLOCK_SIZE)
            || n as u64 > options.max_output - *declared
        {
            return Err(Error::Limit("decoded block or total size"));
        }
        *declared += n as u64;
        let mut frame = [0; 9];
        read_exact(input, &mut frame, &options.cancellation)?;
        let stored = u32::from_le_bytes(frame[..4].try_into().unwrap()) as usize;
        let kind = frame[4];
        let valid = match kind {
            REPEATED_FRAME => repeats && stored == 0,
            block::RAW => stored == n,
            1..=block::MAX_KIND => stored > 0 && stored < n,
            _ => false,
        };
        if !valid {
            return Err(Error::Format("invalid frame length or type"));
        }
        self.decoded = n;
        self.kind = kind;
        self.crc = u32::from_le_bytes(frame[5..].try_into().unwrap());
        self.payload.resize(stored, 0);
        read_exact(input, &mut self.payload, &options.cancellation)?;
        Ok(true)
    }

    fn decode<'a>(&'a self, workspace: &'a mut DecodeWorkspace) -> Result<Option<&'a [u8]>, Error> {
        if self.kind == REPEATED_FRAME {
            return Ok(None);
        }
        let raw = if self.kind == block::RAW {
            &self.payload
        } else {
            workspace.output.resize(self.decoded, 0);
            block::decode(
                self.kind,
                &self.payload,
                &mut workspace.output,
                &mut workspace.lanes,
            )?;
            &workspace.output
        };
        if crc32c::crc32c(raw) != self.crc {
            return Err(Error::Integrity("block CRC-32C"));
        }
        Ok(Some(raw))
    }

    fn publish(
        &self,
        raw: Option<&[u8]>,
        previous: &mut Option<(Vec<u8>, u32)>,
        stats: &mut Stats,
        digest: &mut Sha256,
        output: &mut impl Write,
        cancel: &Cancellation,
    ) -> Result<(), Error> {
        cancel.check()?;
        let raw = match raw {
            Some(raw) => {
                if let Some((bytes, crc)) = previous {
                    bytes.clear();
                    bytes.extend_from_slice(raw);
                    *crc = self.crc;
                }
                raw
            }
            None => {
                let (bytes, crc) = previous
                    .as_ref()
                    .filter(|(bytes, _)| bytes.len() == self.decoded)
                    .ok_or(Error::Format(
                        "repeat has no previous frame of its decoded size",
                    ))?;
                if self.crc != *crc {
                    return Err(Error::Integrity("block CRC-32C"));
                }
                bytes
            }
        };
        stats.record(self.kind, self.decoded, self.payload.len())?;
        digest.update(raw);
        output.write_all(raw)?;
        Ok(())
    }
}

#[derive(Default)]
struct DecodeWorkspace {
    output: Vec<u8>,
    lanes: [Vec<u8>; 8],
}

/// Decode one member. Verified frames can be written before trailer or EOF validation.
/// Use a transactional destination when output must be published atomically.
pub fn decompress(
    mut input: impl Read,
    mut output: impl Write,
    options: &DecodeOptions,
) -> Result<Stats, Error> {
    if !(1..=MAX_WORKERS).contains(&options.workers) {
        return Err(Error::Config("worker count outside the supported range"));
    }
    let mut header = [0; HEADER.len()];
    read_exact(&mut input, &mut header, &options.cancellation)?;
    if header[..6] != HEADER[..6] || header[6] & !FEATURE_REPEAT != 0 || header[7] != 0 {
        return Err(Error::Format("unsupported magic, version or flags"));
    }
    let repeats = header[6] & FEATURE_REPEAT != 0;
    let mut previous = repeats.then(|| (Vec::new(), 0));
    let mut stats = Stats::start();
    let mut digest = Sha256::new();
    let mut declared = 0;
    if options.workers == 1 {
        let mut frame = Frame::default();
        let mut scratch = DecodeWorkspace::default();
        while frame.read(&mut input, &mut declared, options, repeats)? {
            let raw = frame.decode(&mut scratch)?;
            frame.publish(
                raw,
                &mut previous,
                &mut stats,
                &mut digest,
                &mut output,
                &options.cancellation,
            )?;
        }
    } else {
        let pool = rayon::ThreadPoolBuilder::new()
            .num_threads(options.workers)
            .build()?;
        let mut frames: Vec<Frame> = (0..options.workers).map(|_| Frame::default()).collect();
        let mut scratch: Vec<DecodeWorkspace> = (0..options.workers)
            .map(|_| DecodeWorkspace::default())
            .collect();
        loop {
            let mut count = 0;
            for frame in &mut frames {
                if !frame.read(&mut input, &mut declared, options, repeats)? {
                    break;
                }
                count += 1;
            }
            let batch = &frames[..count];
            let decoded: Vec<_> = pool.install(|| {
                batch
                    .par_iter()
                    .zip(&mut scratch[..count])
                    .map(|(frame, workspace)| frame.decode(workspace))
                    .collect()
            });
            for (raw, frame) in decoded.into_iter().zip(batch) {
                frame.publish(
                    raw?,
                    &mut previous,
                    &mut stats,
                    &mut digest,
                    &mut output,
                    &options.cancellation,
                )?;
            }
            if count < options.workers {
                break;
            }
        }
    }
    let mut trailer = [0; 40];
    read_exact(&mut input, &mut trailer, &options.cancellation)?;
    if u64::from_le_bytes(trailer[..8].try_into().unwrap()) != stats.original_bytes {
        return Err(Error::Integrity("member length"));
    }
    if digest.finalize()[..] != trailer[8..] {
        return Err(Error::Integrity("member SHA-256"));
    }
    if read_block(&mut input, &mut [0], &options.cancellation)? != 0 {
        return Err(Error::Format("trailing bytes"));
    }
    Ok(stats)
}

/// Validate the complete member and return its accounting without retaining output.
pub fn inspect(input: impl Read, options: &DecodeOptions) -> Result<Stats, Error> {
    decompress(input, io::sink(), options)
}
