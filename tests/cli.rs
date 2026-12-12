use std::{
    fs,
    io::Write,
    process::{Command, Stdio},
};

fn padat() -> Command {
    Command::new(env!("CARGO_BIN_EXE_padat"))
}

#[test]
fn named_output_is_transactional_and_supports_a_file_round_trip() {
    let dir = tempfile::tempdir().unwrap();
    let input = dir.path().join("in");
    let encoded = dir.path().join("out.pdt");
    let output = dir.path().join("restored");
    fs::write(&input, b"some data".repeat(1000)).unwrap();
    assert!(
        padat()
            .arg("compress")
            .arg(&input)
            .arg("-o")
            .arg(&encoded)
            .status()
            .unwrap()
            .success()
    );
    assert!(
        padat()
            .arg("decompress")
            .arg(&encoded)
            .arg("-o")
            .arg(&output)
            .status()
            .unwrap()
            .success()
    );
    assert_eq!(fs::read(&input).unwrap(), fs::read(&output).unwrap());

    let mut broken = fs::read(&encoded).unwrap();
    let last = broken.len() - 1;
    broken[last] ^= 1;
    fs::write(&encoded, broken).unwrap();
    fs::write(&output, b"retain this file").unwrap();
    assert!(
        !padat()
            .arg("decompress")
            .arg(&encoded)
            .arg("-o")
            .arg(&output)
            .output()
            .unwrap()
            .status
            .success()
    );
    assert_eq!(fs::read(&output).unwrap(), b"retain this file");
    assert_eq!(fs::read_dir(dir.path()).unwrap().count(), 3);
}

#[test]
fn stdio_and_inspection_are_machine_readable() {
    let raw = b"numbered record 15\n".repeat(60);
    let mut encode = padat()
        .args(["compress", "-"])
        .stdin(Stdio::piped())
        .stdout(Stdio::piped())
        .spawn()
        .unwrap();
    encode.stdin.take().unwrap().write_all(&raw).unwrap();
    let encoded = encode.wait_with_output().unwrap();
    assert!(encoded.status.success());
    let mut decode = padat()
        .args(["decompress", "-"])
        .stdin(Stdio::piped())
        .stdout(Stdio::piped())
        .spawn()
        .unwrap();
    decode
        .stdin
        .take()
        .unwrap()
        .write_all(&encoded.stdout)
        .unwrap();
    let restored = decode.wait_with_output().unwrap();
    assert!(restored.status.success());
    assert_eq!(restored.stdout, raw);

    let mut inspect = padat()
        .args(["inspect", "-"])
        .stdin(Stdio::piped())
        .stdout(Stdio::piped())
        .spawn()
        .unwrap();
    inspect
        .stdin
        .take()
        .unwrap()
        .write_all(&encoded.stdout)
        .unwrap();
    let report = inspect.wait_with_output().unwrap();
    assert!(report.status.success());
    let stats: serde_json::Value = serde_json::from_slice(&report.stdout).unwrap();
    assert_eq!(stats["original_bytes"], raw.len());
    assert_eq!(stats["archive_bytes"], encoded.stdout.len());
}

#[test]
fn benchmark_skips_its_own_report() {
    let dir = tempfile::tempdir().unwrap();
    let report = dir.path().join("report.json");
    fs::write(dir.path().join("input.bin"), b"separate data").unwrap();
    fs::write(&report, b"old report").unwrap();
    assert!(
        padat()
            .arg("benchmark")
            .arg(dir.path())
            .args(["--repeat", "1", "-o"])
            .arg(&report)
            .status()
            .unwrap()
            .success()
    );
    let rows: serde_json::Value = serde_json::from_slice(&fs::read(report).unwrap()).unwrap();
    assert_eq!(rows.as_array().unwrap().len(), 1);
    assert_eq!(rows[0]["stats"]["original_bytes"], 13);
}

#[test]
fn deduplication_is_opt_in_and_visible_to_inspect() {
    let dir = tempfile::tempdir().unwrap();
    let input = dir.path().join("snapshots");
    let archive = dir.path().join("snapshots.pdt");
    fs::write(&input, (0..128u8).collect::<Vec<_>>().repeat(4)).unwrap();
    assert!(
        padat()
            .arg("compress")
            .arg(&input)
            .args(["--block-size", "128", "--deduplicate", "-o"])
            .arg(&archive)
            .status()
            .unwrap()
            .success()
    );
    let report = padat().arg("inspect").arg(&archive).output().unwrap();
    assert!(report.status.success());
    let stats: serde_json::Value = serde_json::from_slice(&report.stdout).unwrap();
    assert_eq!(stats["blocks"]["repeated_frames"], 3);
}
