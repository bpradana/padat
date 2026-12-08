package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestCLIFileRoundTrip(t *testing.T) {
	dir := t.TempDir()
	source, archive, target, stats := filepath.Join(dir, "input"), filepath.Join(dir, "archive"), filepath.Join(dir, "output"), filepath.Join(dir, "stats")
	data := bytes.Repeat([]byte{13, 0, 93, 4}, 6000)
	if err := os.WriteFile(source, data, 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"compress", source, "-o", archive, "--mode", "extreme", "--seed", "42", "--workers", "2", "--stats", stats},
		{"inspect", archive}, {"verify", archive}, {"analyze", source},
		{"decompress", archive, "-o", target, "--max-output", "25000"},
	} {
		if err := run(t.Context(), args); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
	}
	restored, err := os.ReadFile(target)
	if err != nil || !bytes.Equal(data, restored) {
		t.Fatalf("round trip: %v", err)
	}
	frame, err := os.ReadFile(archive)
	if err != nil {
		t.Fatal(err)
	}
	frame[len(frame)-1] ^= 1
	if err := os.WriteFile(archive, frame, 0600); err != nil {
		t.Fatal(err)
	}
	if err := run(t.Context(), []string{"decompress", archive, "-o", target}); err == nil {
		t.Fatal("accepted corrupt trailer")
	}
	restored, err = os.ReadFile(target)
	if err != nil || !bytes.Equal(data, restored) {
		t.Fatalf("failed decode changed existing output: %v", err)
	}
}

func TestTelemetryUsesSeparateStream(t *testing.T) {
	for _, cmd := range []string{"compress", "decompress"} {
		if err := run(t.Context(), []string{cmd, "-", "--stats", "-"}); err == nil {
			t.Fatalf("%s accepted two stdout writers", cmd)
		}
	}
}
