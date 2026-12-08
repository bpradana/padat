//go:build !linux

package bench

import "os"

func peakRSS(_ *os.ProcessState) int64 { return 0 }
