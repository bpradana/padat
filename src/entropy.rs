//! Bounded canonical Huffman coding for command, literal, and prediction lanes.
use crate::Error;
use std::{cmp::Reverse, collections::BinaryHeap};

const WIDTH: usize = 12;
const MODEL: usize = 128;
const HEADER: usize = 4 + MODEL;

fn code_lengths(input: &[u8]) -> [u8; 256] {
    let mut counts = [0u32; 256];
    for &b in input {
        counts[usize::from(b)] += 1;
    }
    let mut parent = [0u16; 511];
    let mut heap: BinaryHeap<Reverse<(u32, usize)>> = counts
        .iter()
        .enumerate()
        .filter(|(_, count)| **count != 0)
        .map(|(i, &count)| Reverse((count, i)))
        .collect();
    let mut next = 256;
    while heap.len() > 1 {
        let Reverse((a, x)) = heap.pop().unwrap();
        let Reverse((b, y)) = heap.pop().unwrap();
        parent[x] = next as u16;
        parent[y] = next as u16;
        heap.push(Reverse((a + b, next)));
        next += 1;
    }
    let mut widths = [0; 256];
    for (i, n) in counts.into_iter().enumerate() {
        if n != 0 {
            let mut p = i;
            let mut depth = 0;
            while parent[p] != 0 {
                depth += 1;
                p = usize::from(parent[p]);
            }
            widths[i] = depth.max(1);
        }
    }
    widths
}

fn canonical(widths: &[u8; 256]) -> Result<[u16; 256], Error> {
    let mut counts = [0u16; WIDTH + 1];
    for &n in widths {
        let entry = counts
            .get_mut(usize::from(n))
            .ok_or(Error::Format("invalid Huffman width"))?;
        *entry += u16::from(n != 0);
    }
    let used = counts.iter().map(|&v| usize::from(v)).sum::<usize>();
    if used == 0 {
        return Err(Error::Format("empty Huffman model"));
    }
    let mut next = [0u16; WIDTH + 1];
    let mut first = 0;
    for n in 1..=WIDTH {
        first = (first + counts[n - 1]) << 1;
        if first + counts[n] > 1 << n {
            return Err(Error::Format("oversubscribed Huffman model"));
        }
        next[n] = first;
    }
    if (used != 1 || counts[1] != 1) && first + counts[WIDTH] != 1 << WIDTH {
        return Err(Error::Format("incomplete Huffman model"));
    }
    let mut codes = [0; 256];
    for (i, &n) in widths.iter().enumerate() {
        if n != 0 {
            codes[i] = next[usize::from(n)];
            next[usize::from(n)] += 1;
        }
    }
    Ok(codes)
}

pub(crate) fn encode(input: &[u8], block_len: usize) -> Option<Vec<u8>> {
    if input.len() < 512 || input.len() > block_len {
        return None;
    }
    let widths = code_lengths(input);
    let codes = canonical(&widths).ok()?;
    let bits = input
        .iter()
        .map(|&b| usize::from(widths[usize::from(b)]))
        .sum::<usize>();
    let total = HEADER + bits.div_ceil(8);
    if total >= input.len() {
        return None;
    }
    let mut out = Vec::with_capacity(total);
    out.extend_from_slice(&(input.len() as u32).to_le_bytes());
    for pair in widths.as_chunks::<2>().0 {
        out.push(pair[0] | pair[1] << 4);
    }
    let mut pending = 0u32;
    let mut count = 0;
    for &b in input {
        let i = usize::from(b);
        let n = u32::from(widths[i]);
        pending = (pending << n) | u32::from(codes[i]);
        count += n;
        while count >= 8 {
            count -= 8;
            out.push((pending >> count) as u8);
        }
    }
    if count != 0 {
        out.push((pending << (8 - count)) as u8);
    }
    Some(out)
}

pub(crate) fn decode(input: &[u8], limit: usize, out: &mut Vec<u8>) -> Result<(), Error> {
    if input.len() <= HEADER {
        return Err(Error::Format("truncated Huffman envelope"));
    }
    let n = u32::from_le_bytes(input[..4].try_into().unwrap()) as usize;
    if n > limit || n <= input.len() {
        return Err(Error::Format("invalid Huffman output size"));
    }
    let mut widths = [0; 256];
    for (i, &b) in input[4..HEADER].iter().enumerate() {
        widths[2 * i] = b & 15;
        widths[2 * i + 1] = b >> 4;
    }
    let codes = canonical(&widths)?;
    let mut table = [0u16; 1 << WIDTH];
    for (symbol, &width) in widths.iter().enumerate().filter(|&(_, n)| *n != 0) {
        let remaining = WIDTH - usize::from(width);
        let start = usize::from(codes[symbol]) << remaining;
        table[start..start + (1 << remaining)].fill((u16::from(width) << 8) | symbol as u16);
    }
    let mask = (1 << WIDTH) - 1;
    let mut pairs = [0u32; 1 << WIDTH];
    let paired = n >= 16 << 10;
    if paired {
        for (prefix, &first) in table.iter().enumerate() {
            let width = usize::from(first >> 8);
            if width == 0 || width >= WIDTH {
                continue;
            }
            let next = table[(prefix << width) & mask];
            let used = width + usize::from(next >> 8);
            if next != 0 && used <= WIDTH {
                pairs[prefix] =
                    (used as u32) << 16 | (u32::from(next as u8) << 8) | u32::from(first as u8);
            }
        }
    }
    let bytes = &input[HEADER..];
    let mut read = 0;
    let mut pending = 0u32;
    let mut available = 0;
    out.clear();
    out.resize(n, 0);
    let mut at = 0;
    while at < n {
        while available < WIDTH && read < bytes.len() {
            pending = (pending << 8) | u32::from(bytes[read]);
            read += 1;
            available += 8;
        }
        let index = if available >= WIDTH {
            pending >> (available - WIDTH)
        } else {
            pending << (WIDTH - available)
        } as usize
            & mask;
        let pair = pairs[index];
        if pair != 0 && available >= WIDTH && n - at >= 2 {
            out[at..at + 2].copy_from_slice(&(pair as u16).to_le_bytes());
            available -= (pair >> 16) as usize;
            at += 2;
            continue;
        }
        let entry = table[index];
        let used = usize::from(entry >> 8);
        if used == 0 || used > available {
            return Err(Error::Format("invalid or truncated Huffman code"));
        }
        out[at] = entry as u8;
        available -= used;
        at += 1;
    }
    if read != bytes.len() || available >= 8 || pending & ((1 << available) - 1) != 0 {
        return Err(Error::Format("noncanonical Huffman padding"));
    }
    Ok(())
}

#[cfg(test)]
mod properties {
    use super::*;
    use proptest::prelude::*;

    #[test]
    fn paired_lookup_matches_every_symbol_and_requires_exact_tail() {
        let source: Vec<u8> = (0..23).cycle().take(17003).collect();
        let mut bytes = encode(&source, source.len()).unwrap();
        let mut out = Vec::new();
        decode(&bytes, source.len(), &mut out).unwrap();
        assert_eq!(source, out);
        bytes.pop();
        assert!(decode(&bytes, source.len(), &mut out).is_err());
    }

    proptest! {
        #[test]
        fn model_round_trips_without_extra_padding(symbols in proptest::collection::vec(0u8..24, 1024..8192)) {
            let mut out = Vec::new();
            if let Some(mut encoded) = encode(&symbols, symbols.len()) {
                decode(&encoded, symbols.len(), &mut out).unwrap();
                prop_assert_eq!(&out, &symbols);
                encoded.push(0);
                prop_assert!(decode(&encoded, symbols.len(), &mut out).is_err());
            }
        }
    }
}
