use padat::{Cancellation, Config, DecodeOptions, Error, Mode, compress, decompress, inspect};
use proptest::prelude::*;
use std::io::{self, Cursor, Read, Write};

fn pack(raw: &[u8], config: &Config) -> Vec<u8> {
    let mut bytes = Vec::new();
    let stats = compress(raw, &mut bytes, config).unwrap();
    assert_eq!(stats.archive_bytes, bytes.len() as u64);
    assert_eq!(stats.original_bytes, raw.len() as u64);
    assert_eq!(
        stats,
        inspect(&bytes[..], &DecodeOptions::default()).unwrap()
    );
    bytes
}

fn restore(encoded: &[u8]) -> Vec<u8> {
    let mut raw = Vec::new();
    decompress(encoded, &mut raw, &DecodeOptions::default()).unwrap();
    raw
}

struct Fragmented<R> {
    inner: R,
    size: usize,
    interrupted: bool,
}

impl<R: Read> Read for Fragmented<R> {
    fn read(&mut self, buf: &mut [u8]) -> io::Result<usize> {
        if !self.interrupted {
            self.interrupted = true;
            return Err(io::ErrorKind::Interrupted.into());
        }
        self.interrupted = false;
        let n = buf.len().min(self.size);
        self.inner.read(&mut buf[..n])
    }
}

#[derive(Default)]
struct ShortWriter(Vec<u8>);

impl Write for ShortWriter {
    fn write(&mut self, buf: &[u8]) -> io::Result<usize> {
        let n = buf.len().min(13);
        self.0.extend_from_slice(&buf[..n]);
        Ok(n)
    }

    fn flush(&mut self) -> io::Result<()> {
        Ok(())
    }
}

fn config(mode: Mode, block_size: usize, workers: usize) -> Config {
    Config {
        mode,
        block_size,
        workers,
        ..Config::default()
    }
}

fn frame(n: u32, kind: u8, body: &[u8], crc: u32) -> Vec<u8> {
    let mut archive = b"PADAT\x01\0\0".to_vec();
    archive.extend_from_slice(&n.to_le_bytes());
    archive.extend_from_slice(&(body.len() as u32).to_le_bytes());
    archive.push(kind);
    archive.extend_from_slice(&crc.to_le_bytes());
    archive.extend_from_slice(body);
    archive
}

proptest! {
    #![proptest_config(ProptestConfig::with_cases(96))]
    #[test]
    fn streaming_round_trip_and_accounting(
        bytes in prop::collection::vec(any::<u8>(), 0..4096),
        payload in 0usize..4, mode in 0usize..4,
        split in 1usize..128, block_size in 100usize..1500,
    ) {
        let mut raw = bytes;
        match payload {
            1 => raw.fill(254),
            2 => raw.iter_mut().enumerate().for_each(|(i,b)| *b = (i % 29) as u8),
            3 => raw.iter_mut().for_each(|b| *b %= 17),
            _ => {}
        }
        let settings = config([Mode::Fast, Mode::Balanced, Mode::High, Mode::Extreme][mode], block_size, 1);
        let slow = Fragmented { inner: &raw[..], size: split, interrupted: false };
        let mut encoded = ShortWriter::default();
        let before = compress(slow, &mut encoded, &settings).unwrap();
        let slow = Fragmented { inner: &encoded.0[..], size: split, interrupted: false };
        let mut restored = ShortWriter::default();
        let after = decompress(slow, &mut restored, &DecodeOptions::default()).unwrap();
        prop_assert_eq!(before, after);
        prop_assert_eq!(restored.0, raw);
    }

    #[test]
    fn worker_count_cannot_change_wire_bytes(
        template in prop::collection::vec(any::<u8>(), 1..300),
        blocks in 2usize..8, workers in 2usize..5,
    ) {
        let raw = template.repeat(blocks);
        let one = config(Mode::High, template.len() + 9, 1);
        let many = config(one.mode, one.block_size, workers);
        let serial = pack(&raw, &one);
        let parallel = pack(&raw, &many);
        prop_assert_eq!(&serial, &parallel);
        let limits = DecodeOptions { workers, ..DecodeOptions::default() };
        let mut restored = Vec::new();
        decompress(&parallel[..], &mut restored, &limits).unwrap();
        prop_assert_eq!(restored, raw);
    }

    #[test]
    fn every_proper_prefix_is_invalid(bytes in prop::collection::vec(any::<u8>(), 0..90)) {
        let good = pack(&bytes, &Config::default());
        for end in 0..good.len() {
            prop_assert!(inspect(&good[..end], &DecodeOptions::default()).is_err(), "accepted {}", end);
        }
    }

    #[test]
    fn corruption_is_detected_at_frame_and_member(
        raw in prop::collection::vec(any::<u8>(), 2..256),
        position in any::<usize>(), bit in 0u8..8,
    ) {
        let mut encoded = frame(raw.len() as u32, 0, &raw, crc32c::crc32c(&raw));
        encoded[21 + position % raw.len()] ^= 1 << bit;
        let mut restored = Vec::new();
        let failed = decompress(&encoded[..], &mut restored, &DecodeOptions::default());
        prop_assert!(matches!(failed, Err(Error::Integrity("block CRC-32C"))));
        prop_assert!(restored.is_empty());

        let mut archived = pack(&raw, &Config::default());
        let last = archived.len() - 1;
        archived[last - position % 32] ^= 1 << bit;
        let failed = inspect(&archived[..], &DecodeOptions::default());
        prop_assert!(matches!(failed, Err(Error::Integrity("member SHA-256"))));
    }

    #[test]
    fn residue_and_version_are_strict(
        bytes in prop::collection::vec(any::<u8>(), 0..200),
        suffix in prop::collection::vec(any::<u8>(), 1..20),
        version in any::<u8>().prop_filter("foreign version", |v| *v != 1),
    ) {
        let mut good = pack(&bytes, &Config::default());
        let changed = good.len();
        good.extend(suffix);
        prop_assert!(matches!(inspect(&good[..], &DecodeOptions::default()), Err(Error::Format("trailing bytes"))));
        good.truncate(changed);
        good[5] = version;
        prop_assert!(matches!(inspect(&good[..], &DecodeOptions::default()), Err(Error::Format(_))));
    }

    #[test]
    fn output_limit_applies_even_before_the_payload(
        bound in 0u64..4096,
        n in 4097u32..=u32::MAX,
    ) {
        let mut header = b"PADAT\x01\0\0".to_vec();
        header.extend_from_slice(&n.to_le_bytes());
        let mut out = Vec::new();
        let options = DecodeOptions { max_output: bound, ..DecodeOptions::default() };
        prop_assert!(matches!(decompress(&header[..], &mut out, &options), Err(Error::Limit(_))));
        prop_assert!(out.is_empty());
    }

    #[test]
    fn untrusted_frames_never_panic(
        body in prop::collection::vec(any::<u8>(), 1..1024),
        kind in 0u8..=7, extra in 1u32..32,
    ) {
        let n = body.len() as u32 + if kind == 0 { 0 } else { extra };
        let archive = frame(n, kind, &body, 0);
        let options = DecodeOptions { max_output: 2048, max_block_size: 2048, ..DecodeOptions::default() };
        prop_assert!(inspect(&archive[..], &options).is_err());
    }

    #[test]
    fn integer_sequences_wrap_and_reset_at_frame_boundaries(first in any::<u64>(), step in any::<u64>()) {
        let raw: Vec<u8> = (0u64..320)
            .flat_map(|n| first.wrapping_add(n.wrapping_mul(step)).to_le_bytes())
            .collect();
        let encoded = pack(&raw, &config(Mode::Balanced, 1024, 3));
        prop_assert_eq!(restore(&encoded), raw);
        prop_assert!(encoded.len() < 256);
    }

    #[test]
    fn independent_frames_do_not_need_prior_output(
        left in prop::collection::vec(any::<u8>(), 256..=256),
        right in prop::collection::vec(any::<u8>(), 256..=256),
    ) {
        let block = config(Mode::Balanced, 256, 1);
        let combined = pack(&[&left[..], &right[..]].concat(), &block);
        let only = pack(&right, &block);
        let first_size = u32::from_le_bytes(combined[12..16].try_into().unwrap()) as usize;
        prop_assert_eq!(&combined[21 + first_size..combined.len()-44], &only[8..only.len()-44]);
    }

    #[test]
    fn invalid_history_is_rejected(distance in any::<u16>(), output in 32u32..256) {
        let mut off = Vec::new();
        let mut value = usize::from(distance);
        while value >= 128 {
            off.push((value as u8 & 127) | 128);
            value >>= 7;
        }
        off.push(value as u8);
        let mut body = vec![1, 0, 0, 0, 0, 0, 0, 0, 0];
        body.extend_from_slice(&(off.len() as u32).to_le_bytes());
        body.extend_from_slice(&off);
        let encoded = frame(output, 1, &body, 0);
        prop_assert!(matches!(inspect(&encoded[..], &DecodeOptions::default()), Err(Error::Format("invalid match distance or length"))));
    }
}

#[test]
fn cancellation_and_transport_errors_propagate() {
    let cancellation = Cancellation::default();
    cancellation.cancel();
    let opts = DecodeOptions {
        cancellation: cancellation.clone(),
        ..DecodeOptions::default()
    };
    let settings = Config {
        cancellation,
        ..Config::default()
    };
    let mut output = Vec::new();
    assert!(matches!(
        compress(&b"hello"[..], &mut output, &settings),
        Err(Error::Cancelled)
    ));
    assert!(output.is_empty());
    assert!(matches!(inspect(&b""[..], &opts), Err(Error::Cancelled)));
    struct Denied;
    impl Read for Denied {
        fn read(&mut self, _: &mut [u8]) -> io::Result<usize> {
            Err(io::ErrorKind::PermissionDenied.into())
        }
    }
    assert!(
        matches!(compress(Denied, &mut output, &Config::default()), Err(Error::Io(e)) if e.kind() == io::ErrorKind::PermissionDenied)
    );
    let archive = pack(b"hello", &Config::default());
    struct Full;
    impl Write for Full {
        fn write(&mut self, _: &[u8]) -> io::Result<usize> {
            Err(io::ErrorKind::StorageFull.into())
        }
        fn flush(&mut self) -> io::Result<()> {
            Ok(())
        }
    }
    assert!(
        matches!(decompress(Cursor::new(archive), Full, &DecodeOptions::default()), Err(Error::Io(e)) if e.kind() == io::ErrorKind::StorageFull)
    );
}

#[test]
fn empty_wire_is_frozen_and_sampled_noise_cannot_bypass_balanced_parsing() {
    let encoded = pack(b"", &Config::default());
    let mut expected = b"PADAT\x01\0\0".to_vec();
    expected.extend_from_slice(&[0; 12]);
    expected.extend_from_slice(&[
        0xe3, 0xb0, 0xc4, 0x42, 0x98, 0xfc, 0x1c, 0x14, 0x9a, 0xfb, 0xf4, 0xc8, 0x99, 0x6f, 0xb9,
        0x24, 0x27, 0xae, 0x41, 0xe4, 0x64, 0x9b, 0x93, 0x4c, 0xa4, 0x95, 0x99, 0x1b, 0x78, 0x52,
        0xb8, 0x55,
    ]);
    assert_eq!(encoded, expected);

    // Each sampled window has exactly uniform frequencies, while the rest is repeated.
    let mut raw = vec![0; 64 << 10];
    let size = raw.len();
    let sample: Vec<u8> = (0..=255).cycle().take(1024).collect();
    for at in [0, size / 2, size - 1024] {
        raw[at..at + sample.len()].copy_from_slice(&sample);
    }
    let balanced = pack(&raw, &Config::default());
    assert!(balanced.len() < raw.len() / 2);
    assert_eq!(restore(&balanced), raw);
}

#[test]
fn parallel_limit_reserves_every_frame_in_the_batch() {
    let raw = b"xy".repeat(1024);
    let archive = pack(&raw, &config(Mode::Balanced, 512, 4));
    let mut restored = Vec::new();
    let limits = DecodeOptions {
        max_output: 1024,
        workers: 4,
        ..DecodeOptions::default()
    };
    assert!(matches!(
        decompress(&archive[..], &mut restored, &limits),
        Err(Error::Limit(_))
    ));
    assert!(restored.is_empty());

    let exact = DecodeOptions {
        max_output: raw.len() as u64,
        workers: 4,
        ..DecodeOptions::default()
    };
    decompress(&archive[..], &mut restored, &exact).unwrap();
    assert_eq!(restored, raw);
}

proptest! {
    #![proptest_config(ProptestConfig::with_cases(48))]
    #[test]
    fn repeated_frames_are_verified_across_worker_batches(
        template in prop::collection::vec(any::<u8>(), 64..512),
        repeats in 2usize..8, workers in 2usize..5,
    ) {
        let mut raw = template.repeat(repeats);
        raw.extend(template.iter().map(|b| b ^ 0x80));
        raw.extend(&template[..template.len() - 1]);
        let mut settings = config(Mode::Balanced, template.len(), 1);
        settings.deduplicate = true;
        let encoded = pack(&raw, &settings);
        settings.workers = workers;
        prop_assert_eq!(&encoded, &pack(&raw, &settings));
        let options = DecodeOptions { workers, ..DecodeOptions::default() };
        let mut decoded = Vec::new();
        let stats = decompress(&encoded[..], &mut decoded, &options).unwrap();
        prop_assert_eq!(stats.blocks.repeated_frames, (repeats - 1) as u64);
        prop_assert_eq!(decoded, raw);
    }
}

#[test]
fn repeat_frame_validates_negotiation_length_crc_and_output_limit() {
    let raw: Vec<u8> = (0..64).collect();
    let settings = Config {
        block_size: 64,
        deduplicate: true,
        ..Config::default()
    };
    let encoded = pack(&raw.repeat(2), &settings);
    let repeat_at = 21 + 64;
    assert_eq!(encoded[repeat_at + 8], 6);

    let mut first = frame(64, 6, &[], crc32c::crc32c(&raw));
    first[6] = 1;
    assert!(matches!(
        inspect(&first[..], &DecodeOptions::default()),
        Err(Error::Format(_))
    ));

    for (at, replacement) in [(6, 0), (repeat_at + 4, 1), (repeat_at, 63)] {
        let mut bad = encoded.clone();
        bad[at] = replacement;
        assert!(matches!(
            inspect(&bad[..], &DecodeOptions::default()),
            Err(Error::Format(_))
        ));
    }
    let mut bad = encoded.clone();
    bad[repeat_at + 9] ^= 1;
    assert!(matches!(
        inspect(&bad[..], &DecodeOptions::default()),
        Err(Error::Integrity("block CRC-32C"))
    ));
    let limit = DecodeOptions {
        max_output: 127,
        ..DecodeOptions::default()
    };
    assert!(inspect(&encoded[..], &limit).is_err());
}

#[test]
fn three_byte_distance_cannot_hide_an_invalid_history_reference() {
    // Empty literals, one match and a canonical 16,384-byte distance.
    let body = [1, 0, 0, 0, 0, 0, 0, 0, 0, 3, 0, 0, 0, 0x80, 0x80, 1];
    let options = DecodeOptions::default();

    // A dictionary payload must first be smaller than its decoded frame.
    assert!(matches!(
        inspect(&frame(16, 1, &body, 0)[..], &options),
        Err(Error::Format("invalid frame length or type"))
    ));
    // A valid size declaration must not let the match read before output.
    assert!(matches!(
        inspect(&frame(17, 1, &body, 0)[..], &options),
        Err(Error::Format("invalid match distance or length"))
    ));
}
