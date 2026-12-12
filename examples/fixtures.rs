//! Generate deterministic modular counters for the comparison harness.
use std::{
    env,
    fs::{self, File},
    io::{self, BufWriter, Write},
    path::PathBuf,
};

fn main() -> io::Result<()> {
    let folder =
        PathBuf::from(env::args_os().nth(1).ok_or_else(|| {
            io::Error::new(io::ErrorKind::InvalidInput, "usage: fixtures DIRECTORY")
        })?);
    fs::create_dir_all(&folder)?;
    for (width, step) in [(4, 0x7eb4_a759u64), (8, 0x6d7f_227c_e684_f12b)] {
        let mut out = BufWriter::new(File::create_new(
            folder.join(format!("counter-u{}.bin", 8 * width)),
        )?);
        for i in 0..(8 << 20) / width {
            let value = 0x4006_1101u64.wrapping_add(step.wrapping_mul(i as u64));
            out.write_all(&value.to_le_bytes()[..width])?;
        }
        out.flush()?;
    }
    Ok(())
}
