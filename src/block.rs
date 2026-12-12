//! Independent block representations. The framing layer checks sizes and CRC.
use crate::{Error, Mode};

pub(crate) const RAW: u8 = 0;
pub(crate) const LZ: u8 = 1;
pub(crate) const RUN: u8 = 2;
pub(crate) const WORDS: u8 = 3;
pub(crate) const TILE: u8 = 4;
pub(crate) const PREDICT: u8 = 5;
pub(crate) const MAX_KIND: u8 = PREDICT;

pub(crate) struct Block {
    pub kind: u8,
    pub payload: Vec<u8>,
}

const TABLE: usize = 1 << 16;
const WINDOW: usize = crate::MAX_BLOCK_SIZE - 1;
const LANE_CODED: u32 = 1 << 31;
const LANE_RUN: u32 = 1 << 30;
const MATCH_MIN: usize = 4;

#[derive(Default)]
pub(crate) struct Encoder {
    shallow: Vec<[u32; 2]>,
    heads: Vec<[u32; 4]>,
    long: Vec<u32>,
    lanes: [Vec<u8>; 3],
    plane: Vec<u8>,
}

fn read_word(input: &[u8]) -> u32 {
    u32::from_le_bytes(input[..4].try_into().unwrap())
}

fn common_prefix(a: &[u8], b: &[u8]) -> usize {
    let mut n = 0;
    if a.len() >= 8 && a[..8] == b[..8] {
        n = 8;
        while a.len() - n >= 32 && a[n..n + 32] == b[n..n + 32] {
            n += 32;
        }
    }
    while a.len() - n >= 8 {
        let x = u64::from_le_bytes(a[n..n + 8].try_into().unwrap());
        let y = u64::from_le_bytes(b[n..n + 8].try_into().unwrap());
        if x != y {
            return n + ((x ^ y).trailing_zeros() / 8) as usize;
        }
        n += 8;
    }
    n + a[n..]
        .iter()
        .zip(&b[n..])
        .take_while(|(x, y)| x == y)
        .count()
}

fn extension(out: &mut Vec<u8>, mut n: usize) {
    if n < 15 {
        return;
    }
    n -= 15;
    while n >= 255 {
        out.push(255);
        n -= 255;
    }
    out.push(n as u8);
}

fn sequence(
    lanes: &mut [Vec<u8>; 3],
    literals: &[u8],
    matched: Option<(usize, usize)>,
    recent: &mut usize,
) {
    let [cmd, literal, offset] = lanes;
    let length = matched.map_or(0, |(_, n)| n - MATCH_MIN);
    cmd.push(((literals.len().min(15) << 4) | length.min(15)) as u8);
    extension(cmd, literals.len());
    literal.extend_from_slice(literals);
    if let Some((distance, _)) = matched {
        let mut value = if distance == *recent { 0 } else { distance };
        *recent = distance;
        while value >= 128 {
            offset.push(value as u8 & 127 | 128);
            value >>= 7;
        }
        offset.push(value as u8);
        extension(cmd, length);
    }
}

fn pack_lanes(lanes: &[Vec<u8>; 3], n: usize, mode: Mode) -> Vec<u8> {
    let mut payload = Vec::with_capacity(lanes.iter().map(Vec::len).sum::<usize>() + 12);
    for lane in lanes {
        pack_lane(&mut payload, lane, n, mode);
    }
    payload
}

pub(crate) fn pack_lane(out: &mut Vec<u8>, lane: &[u8], n: usize, mode: Mode) {
    if lane.len() > 5
        && lane.iter().take(8).all(|v| *v == lane[0])
        && lane.iter().all(|v| *v == lane[0])
    {
        out.extend_from_slice(&(5 | LANE_RUN).to_le_bytes());
        out.extend_from_slice(&(lane.len() as u32).to_le_bytes());
        out.push(lane[0]);
    } else if mode != Mode::Fast
        && let Some(bytes) = crate::entropy::encode(lane, n)
    {
        out.extend_from_slice(&(bytes.len() as u32 | LANE_CODED).to_le_bytes());
        out.extend_from_slice(&bytes);
    } else {
        out.extend_from_slice(&(lane.len() as u32).to_le_bytes());
        out.extend_from_slice(lane);
    }
}

fn slot(word: u32) -> usize {
    (word.wrapping_mul(0x9e37_79b1) >> 16) as usize
}

fn insert(entry: &mut [u32], pos: usize, depth: usize) {
    for i in (1..depth).rev() {
        entry[i] = entry[i - 1];
    }
    entry[0] = pos as u32 + 1;
}

fn long_slot(input: &[u8]) -> usize {
    let x = u64::from_le_bytes(input[..8].try_into().unwrap());
    (x.wrapping_mul(0x9e37_79b1_85eb_ca87) >> 48) as usize
}

fn noise(input: &[u8]) -> bool {
    if input.len() < 16 << 10 {
        return false;
    }
    for at in [0, input.len() / 2, input.len() - 1024] {
        let mut frequency = [0u32; 256];
        for &byte in &input[at..at + 1024] {
            frequency[usize::from(byte)] += 1;
        }
        if frequency.iter().map(|v| v * v).sum::<u32>() > 5560 {
            return false;
        }
    }
    true
}

impl Encoder {
    pub fn encode(&mut self, input: &[u8], mode: Mode) -> Block {
        debug_assert!(!input.is_empty());
        if let Some(block) = structured(input) {
            return block;
        }
        if input.len() <= 12 || (mode == Mode::Fast && noise(input)) {
            return Block {
                kind: RAW,
                payload: input.to_vec(),
            };
        }
        match mode {
            Mode::Fast => self.encode_lz::<1, false>(input),
            Mode::Balanced => self.encode_lz::<2, false>(input),
            Mode::High => self.encode_lz::<4, false>(input),
            Mode::Extreme => self.encode_lz::<4, true>(input),
        }
    }

    fn encode_lz<const DEPTH: usize, const EXTREME: bool>(&mut self, input: &[u8]) -> Block {
        let deep = DEPTH == 4;
        let mode = if EXTREME {
            Mode::Extreme
        } else if deep {
            Mode::High
        } else if DEPTH == 2 {
            Mode::Balanced
        } else {
            Mode::Fast
        };
        if deep {
            self.heads.resize(TABLE, [0; 4]);
            self.heads.fill([0; 4]);
            self.long.resize(TABLE, 0);
            self.long.fill(0);
        } else {
            self.shallow.resize(TABLE, [0; 2]);
            self.shallow.fill([0; 2]);
        }
        for lane in &mut self.lanes {
            lane.clear();
        }
        let mut recent = 0;
        let mut at = 0;
        let mut literal = 0;
        while input.len() - at >= MATCH_MIN {
            let word = read_word(&input[at..]);
            let key = slot(word);
            let mut prior = [0; 4];
            let entry: &mut [u32] = if deep {
                &mut self.heads[key]
            } else {
                &mut self.shallow[key]
            };
            prior[..entry.len()].copy_from_slice(entry);
            insert(entry, at, DEPTH);

            let alt = if deep && input.len() - at >= 8 {
                std::mem::replace(&mut self.long[long_slot(&input[at..])], at as u32 + 1)
            } else {
                0
            };
            let repeat = if deep && recent != 0 {
                (at - recent) as u32 + 1
            } else {
                0
            };
            let deep_candidates = [repeat, prior[0], alt, prior[1], prior[2], prior[3]];
            let candidates = if deep {
                &deep_candidates[..DEPTH + 2]
            } else {
                &prior[..DEPTH]
            };
            let mut best = 0;
            let mut distance = 0;
            let mut score = 0;
            let limit = input.len() - at;
            let tail = &input[at + MATCH_MIN..];
            for (i, &encoded) in candidates.iter().enumerate() {
                if encoded == 0 || (deep && candidates[..i].contains(&encoded)) {
                    continue;
                }
                let from = encoded as usize - 1;
                let dist = at - from;
                if dist > WINDOW {
                    continue;
                }
                let price = if !deep || dist == recent || dist < 128 {
                    4
                } else if dist < 16384 {
                    8
                } else {
                    12
                };
                let minimum = (score + price) / 4;
                if minimum >= limit
                    || read_word(&input[from..]) != word
                    || input[at + minimum] != input[from + minimum]
                {
                    continue;
                }
                let start = from + MATCH_MIN;
                let n = MATCH_MIN + common_prefix(tail, &input[start..start + tail.len()]);
                let value = n * 4 - price;
                if value > score {
                    best = n;
                    distance = dist;
                    score = value;
                    if n == limit || (mode == Mode::Fast && n >= 32) {
                        break;
                    }
                }
            }
            if best == 0 {
                at += 1;
                continue;
            }
            sequence(
                &mut self.lanes,
                &input[literal..at],
                Some((distance, best)),
                &mut recent,
            );
            let end = at + best;
            let limit = end.min(input.len() - MATCH_MIN + 1);
            let step = if mode == Mode::Extreme {
                1
            } else {
                best.div_ceil(24).max(1)
            };
            for p in (at + 1..limit).step_by(step) {
                let key = slot(read_word(&input[p..]));
                let entry: &mut [u32] = if deep {
                    &mut self.heads[key]
                } else {
                    &mut self.shallow[key]
                };
                insert(entry, p, DEPTH);
                if deep && input.len() - p >= 8 {
                    self.long[long_slot(&input[p..])] = p as u32 + 1;
                }
            }
            at = end;
            literal = at;
        }
        if literal < input.len() {
            sequence(&mut self.lanes, &input[literal..], None, &mut recent);
        }
        let payload = pack_lanes(&self.lanes, input.len(), mode);
        if deep
            && let Some(predicted) =
                crate::predict::encode(input, payload.len().min(input.len()), &mut self.plane)
        {
            return Block {
                kind: PREDICT,
                payload: predicted,
            };
        }
        if payload.len() < input.len() {
            Block { kind: LZ, payload }
        } else {
            Block {
                kind: RAW,
                payload: input.to_vec(),
            }
        }
    }
}

fn structured(input: &[u8]) -> Option<Block> {
    if input.len() > 2
        && input.iter().take(16).all(|&b| b == input[0])
        && input.iter().all(|&b| b == input[0])
    {
        return Some(Block {
            kind: RUN,
            payload: vec![input[0]],
        });
    }
    if input.len() >= 128 {
        for width in [4, 8] {
            if !input.len().is_multiple_of(width) {
                continue;
            }
            let read: fn(&[u8]) -> u64 = if width == 4 {
                |s| u64::from(u32::from_le_bytes(s[..4].try_into().unwrap()))
            } else {
                |s| u64::from_le_bytes(s[..8].try_into().unwrap())
            };
            let mask = if width == 4 {
                u64::from(u32::MAX)
            } else {
                u64::MAX
            };
            let first = read(input);
            let step = read(&input[width..]).wrapping_sub(first) & mask;
            let value = |i: usize| first.wrapping_add(step.wrapping_mul(i as u64)) & mask;
            if read(&input[2 * width..]) == value(2)
                && read(&input[input.len() - width..]) == value(input.len() / width - 1)
                && input
                    .chunks_exact(width)
                    .enumerate()
                    .all(|(i, s)| read(s) == value(i))
            {
                let mut payload = vec![width as u8];
                payload.extend_from_slice(&input[..width]);
                payload.extend_from_slice(&step.to_le_bytes()[..width]);
                return Some(Block {
                    kind: WORDS,
                    payload,
                });
            }
        }
        // Small repeating records can be much cheaper than storing a match command.
        for width in 2..=32 {
            if input[..8] == input[width..width + 8]
                && input[width..] == input[..input.len() - width]
            {
                return Some(Block {
                    kind: TILE,
                    payload: input[..width].to_vec(),
                });
            }
        }
    }
    None
}

pub(crate) fn take<'a>(input: &mut &'a [u8], n: usize) -> Result<&'a [u8], Error> {
    let (head, tail) = input
        .split_at_checked(n)
        .ok_or(Error::Format("truncated block"))?;
    *input = tail;
    Ok(head)
}

fn length(input: &mut &[u8], mut n: usize, limit: usize) -> Result<usize, Error> {
    if n == 15 {
        loop {
            let ext = usize::from(take(input, 1)?[0]);
            n = n
                .checked_add(ext)
                .filter(|&v| v <= limit)
                .ok_or(Error::Format("length exceeds block"))?;
            if ext != 255 {
                break;
            }
        }
    }
    if n > limit {
        return Err(Error::Format("length exceeds block"));
    }
    Ok(n)
}

fn distance(input: &mut &[u8], recent: usize) -> Result<usize, Error> {
    let mut value = 0;
    for shift in [0, 7, 14] {
        let b = take(input, 1)?[0];
        value |= usize::from(b & 127) << shift;
        if b < 128 {
            if shift != 0 && b == 0 {
                return Err(Error::Format("noncanonical distance"));
            }
            return Ok(if value == 0 { recent } else { value });
        }
    }
    Err(Error::Format("oversized distance"))
}

pub(crate) fn read_lane<'a>(
    input: &mut &'a [u8],
    limit: usize,
    workspace: &'a mut Vec<u8>,
) -> Result<&'a [u8], Error> {
    let header = u32::from_le_bytes(take(input, 4)?.try_into().unwrap());
    let len = (header & !(LANE_CODED | LANE_RUN)) as usize;
    if len > limit {
        return Err(Error::Format("oversized lane"));
    }
    let bytes = take(input, len)?;
    match header & (LANE_CODED | LANE_RUN) {
        0 => Ok(bytes),
        LANE_CODED => {
            crate::entropy::decode(bytes, limit, workspace)?;
            Ok(workspace)
        }
        LANE_RUN if len == 5 => {
            let n = read_word(bytes) as usize;
            if n <= 5 || n > limit {
                return Err(Error::Format("invalid run length"));
            }
            workspace.resize(n, bytes[4]);
            workspace.fill(bytes[4]);
            Ok(workspace)
        }
        _ => Err(Error::Format("invalid lane encoding")),
    }
}

fn decode_lz<'a>(
    mut input: &'a [u8],
    out: &mut [u8],
    scratch: &'a mut [Vec<u8>],
) -> Result<(), Error> {
    let mut lanes = [&[][..]; 3];
    for (lane, workspace) in lanes.iter_mut().zip(scratch) {
        *lane = read_lane(&mut input, out.len(), workspace)?;
    }
    if !input.is_empty() {
        return Err(Error::Format("trailing dictionary payload"));
    }
    let [mut commands, mut literal, mut offsets] = lanes;
    let mut at = 0;
    let mut recent = 0;
    while at < out.len() {
        let tag = take(&mut commands, 1)?[0];
        let literals = length(&mut commands, usize::from(tag >> 4), out.len() - at)?;
        out[at..at + literals].copy_from_slice(take(&mut literal, literals)?);
        at += literals;
        if at == out.len() {
            if literals == 0 || tag & 15 != 0 {
                return Err(Error::Format("invalid final literals"));
            }
            break;
        }

        let distance = distance(&mut offsets, recent)?;
        if distance == 0 || distance > at || out.len() - at < MATCH_MIN {
            return Err(Error::Format("invalid match distance or length"));
        }
        recent = distance;
        let count = MATCH_MIN
            + length(
                &mut commands,
                usize::from(tag & 15),
                out.len() - at - MATCH_MIN,
            )?;
        copy_match(out, at, distance, count);
        at += count;
    }
    if !(commands.is_empty() && literal.is_empty() && offsets.is_empty()) {
        return Err(Error::Format("trailing LZ lanes"));
    }
    Ok(())
}

fn copy_match(out: &mut [u8], at: usize, distance: usize, count: usize) {
    let (left, right) = out.split_at_mut(at);
    if distance == 1 {
        right[..count].fill(left[at - 1]);
        return;
    }
    let first = count.min(distance);
    right[..first].copy_from_slice(&left[at - distance..at - distance + first]);
    let mut written = first;
    while written < count {
        let n = written.min(count - written);
        right.copy_within(..n, written);
        written += n;
    }
}

pub(crate) fn decode(
    kind: u8,
    payload: &[u8],
    out: &mut [u8],
    scratch: &mut [Vec<u8>; 8],
) -> Result<(), Error> {
    match kind {
        RAW if payload.len() == out.len() => out.copy_from_slice(payload),
        RUN if payload.len() == 1 => out.fill(payload[0]),
        TILE if payload.len() >= 2 && payload.len() <= 32 && payload.len() < out.len() => {
            out[..payload.len()].copy_from_slice(payload);
            let mut filled = payload.len();
            while filled < out.len() {
                let n = filled.min(out.len() - filled);
                out.copy_within(..n, filled);
                filled += n;
            }
        }
        WORDS => match payload.first() {
            Some(4) if payload.len() == 9 && out.len().is_multiple_of(4) => {
                let mut value = read_word(&payload[1..]);
                let step = read_word(&payload[5..]);
                for word in out.as_chunks_mut::<4>().0 {
                    word.copy_from_slice(&value.to_le_bytes());
                    value = value.wrapping_add(step);
                }
            }
            Some(8) if payload.len() == 17 && out.len().is_multiple_of(8) => {
                let mut value = u64::from_le_bytes(payload[1..9].try_into().unwrap());
                let step = u64::from_le_bytes(payload[9..].try_into().unwrap());
                for word in out.as_chunks_mut::<8>().0 {
                    word.copy_from_slice(&value.to_le_bytes());
                    value = value.wrapping_add(step);
                }
            }
            _ => return Err(Error::Format("invalid word sequence")),
        },
        LZ => decode_lz(payload, out, scratch)?,
        PREDICT => crate::predict::decode(payload, out, scratch)?,
        _ => return Err(Error::Format("invalid block type or length")),
    }
    Ok(())
}

#[cfg(test)]
mod properties {
    use super::*;
    use proptest::prelude::*;

    proptest! {
        #[test]
        fn overlap_agrees_with_bytewise_history(
            initial in proptest::collection::vec(any::<u8>(), 1..128),
            distance in 1usize..256, count in 4usize..600,
        ) {
            let at = initial.len();
            let distance = 1 + (distance - 1) % at;
            let mut reference = initial.clone();
            for i in 0..count {
                reference.push(reference[at + i - distance]);
            }
            let mut actual = initial;
            actual.resize(at + count, 0);
            copy_match(&mut actual, at, distance, count);
            prop_assert_eq!(actual, reference);
        }
    }
}
