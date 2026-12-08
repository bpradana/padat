package bench

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

func timedZpaq(ctx context.Context, c codec, scratch, source, archive, restored string) (measure, measure, error) {
	var enc, dec measure
	// Stage a short, stable archive path outside the timing interval.
	input, err := os.Open(source)
	if err != nil {
		return enc, dec, err
	}
	defer input.Close()
	f, err := os.Create(filepath.Join(scratch, "input"))
	if err != nil {
		return enc, dec, err
	}
	_, copyErr := io.Copy(f, input)
	if err := errors.Join(copyErr, f.Close()); err != nil {
		return enc, dec, err
	}
	for _, p := range []string{archive, restored} {
		if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
			return enc, dec, err
		}
	}
	unpacked := filepath.Join(scratch, "unpacked")
	if err := os.MkdirAll(unpacked, 0700); err != nil {
		return enc, dec, err
	}
	extracted := filepath.Join(unpacked, "input")
	if err := os.Remove(extracted); err != nil && !errors.Is(err, os.ErrNotExist) {
		return enc, dec, err
	}
	run := func(args ...string) (measure, error) {
		cmd := exec.CommandContext(ctx, c.exe, args...)
		cmd.Dir = scratch
		var log bytes.Buffer
		cmd.Stderr = &log
		start := time.Now()
		if err := cmd.Run(); err != nil {
			return measure{}, fmt.Errorf("%w: %s", err, log.String())
		}
		state := cmd.ProcessState
		return measure{time.Since(start).Seconds(), (state.UserTime() + state.SystemTime()).Seconds(), peakRSS(state)}, nil
	}
	name := filepath.Base(archive)
	enc, err = run("a", name, "input", "-method", c.level, "-threads", "1", "-noattributes")
	if err != nil {
		return enc, dec, fmt.Errorf("encode zpaq: %w", err)
	}
	dec, err = run("x", name, "-to", filepath.Base(unpacked), "-threads", "1")
	if err != nil {
		return enc, dec, fmt.Errorf("decode zpaq: %w", err)
	}
	return enc, dec, os.Rename(extracted, restored)
}
