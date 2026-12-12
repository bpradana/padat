//! Byte-plane prediction for numerical and other strided data.
use crate::{Error, Mode, block};

fn estimated(hist: &[u16; 256], n: usize) -> f64 {
    if n == 0 {
        return 0.0;
    }
    let n = n as f64;
    hist.iter()
        .filter(|&&x| x != 0)
        .map(|&x| {
            let x = f64::from(x);
            x * (n / x).log2()
        })
        .sum::<f64>()
        / n
}

fn probe(input: &[u8], width: usize) -> (f64, u8) {
    let mut plain = [[0u16; 256]; 8];
    let mut delta = [[0u16; 256]; 8];
    let mut sizes = [0; 8];
    let step = (input.len() / 6) & !7;
    for window in 0..=6 {
        let from = (window * step).min((input.len() - 128) & !7);
        for i in from..from + 128 {
            let lane = i % width;
            let prior = i.checked_sub(width).map_or(0, |j| input[j]);
            plain[lane][usize::from(input[i])] += 1;
            delta[lane][usize::from(input[i].wrapping_sub(prior))] += 1;
            sizes[lane] += 1;
        }
    }
    let mut flags = 0u8;
    let mut bits = 0.0;
    for lane in 0..width {
        let p = estimated(&plain[lane], sizes[lane]);
        let d = estimated(&delta[lane], sizes[lane]);
        if d < p {
            flags |= 1 << lane;
        }
        bits += p.min(d) * (input.len() + width - 1 - lane) as f64 / width as f64;
    }
    (bits / 8.0 + (4 + 128) as f64 * width as f64, flags)
}

pub(crate) fn encode(input: &[u8], incumbent: usize, scratch: &mut Vec<u8>) -> Option<Vec<u8>> {
    if input.len() < 4096 || incumbent < input.len() / 10 {
        return None;
    }
    let mut best = incumbent as f64 * 0.95;
    let mut choice = None;
    for width in [2, 4, 8] {
        let (size, flags) = probe(input, width);
        if size < best {
            best = size;
            choice = Some((width, flags));
        }
    }
    let (width, flags) = choice?;
    let mut payload = vec![width as u8, flags];
    for plane in 0..width {
        scratch.clear();
        let mut prior = 0;
        for &sample in input[plane..].iter().step_by(width) {
            scratch.push(if flags & (1 << plane) != 0 {
                sample.wrapping_sub(prior)
            } else {
                sample
            });
            prior = sample;
        }
        block::pack_lane(&mut payload, scratch, scratch.len(), Mode::Balanced);
    }
    (payload.len() < incumbent).then_some(payload)
}

pub(crate) fn decode<'a>(
    mut input: &'a [u8],
    out: &mut [u8],
    scratch: &'a mut [Vec<u8>; 8],
) -> Result<(), Error> {
    let config = block::take(&mut input, 2)?;
    let width = usize::from(config[0]);
    let flags = usize::from(config[1]);
    if !matches!(width, 2 | 4 | 8) || width > out.len() || flags >= 1 << width {
        return Err(Error::Format("invalid prediction layout"));
    }
    for (plane, workspace) in scratch[..width].iter_mut().enumerate() {
        let length = (out.len() + width - 1 - plane) / width;
        let lane = block::read_lane(&mut input, length, workspace)?;
        if lane.len() != length {
            return Err(Error::Format("wrong prediction lane length"));
        }
        let dst = out[plane..].iter_mut().step_by(width);
        if flags & (1 << plane) == 0 {
            for (out, &b) in dst.zip(lane) {
                *out = b;
            }
        } else {
            let mut prior = 0u8;
            for (out, &b) in dst.zip(lane) {
                prior = prior.wrapping_add(b);
                *out = prior;
            }
        }
    }
    if !input.is_empty() {
        return Err(Error::Format("trailing prediction payload"));
    }
    Ok(())
}

#[cfg(test)]
mod properties {
    use super::*;
    use proptest::prelude::*;

    proptest! {
        #[test]
        fn lane_inverse_covers_tails_and_byte_wrap(
            raw in proptest::collection::vec(any::<u8>(), 8..1024),
            layout in 0usize..3,
            mask in any::<u8>(),
        ) {
            let width = [2, 4, 8][layout];
            let mask = mask & ((1usize << width) - 1) as u8;
            let mut packed = vec![width as u8, mask];
            for plane in 0..width {
                let mut prior = 0;
                let mut lane = Vec::new();
                for &b in raw[plane..].iter().step_by(width) {
                    lane.push(if mask & (1 << plane) == 0 { b } else { b.wrapping_sub(prior) });
                    prior = b;
                }
                block::pack_lane(&mut packed, &lane, lane.len(), Mode::Balanced);
            }
            let mut out = vec![0; raw.len()];
            decode(&packed, &mut out, &mut Default::default()).unwrap();
            prop_assert_eq!(&out, &raw);
            packed[1] = packed[1].wrapping_add(1 << (width - 1));
            packed.push(0);
            prop_assert!(decode(&packed, &mut out, &mut Default::default()).is_err());
        }
    }
}
