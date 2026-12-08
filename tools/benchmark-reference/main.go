// Command padat-klauspost is a streaming Zstandard reference for Padat benchmarks.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/klauspost/compress/zstd"
)

func main() {
	decode := flag.Bool("d", false, "decode instead of encoding")
	level := flag.String("level", "default", "compressor level: fastest, default, better, best")
	window := flag.Int("window", 1<<20, "maximum window in bytes")
	flag.Parse()
	if err := run(os.Stdout, os.Stdin, *decode, *level, *window); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(dst io.Writer, src io.Reader, decode bool, level string, window int) error {
	if decode {
		decoder, err := zstd.NewReader(src, zstd.WithDecoderConcurrency(1),
			zstd.WithDecoderLowmem(true), zstd.WithDecoderMaxWindow(uint64(window)))
		if err != nil {
			return err
		}
		defer decoder.Close()
		_, err = io.Copy(dst, decoder)
		return err
	}
	ok, speed := zstd.EncoderLevelFromString(level)
	if !ok {
		return fmt.Errorf("unknown encoder level %q", level)
	}
	encoder, err := zstd.NewWriter(dst, zstd.WithEncoderConcurrency(1), zstd.WithLowerEncoderMem(true),
		zstd.WithEncoderLevel(speed), zstd.WithWindowSize(window), zstd.WithEncoderCRC(true))
	if err != nil {
		return err
	}
	if _, err := io.Copy(encoder, src); err != nil {
		return err
	}
	return encoder.Close()
}
