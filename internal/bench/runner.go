package bench

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

type inputFile struct {
	path, group, name, hash string
	size                    int64
}

func files(ctx context.Context, root, prefix string) ([]inputFile, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	prefix, err = filepath.Abs(prefix)
	if err != nil {
		return nil, err
	}
	var inputs []inputFile
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if d.IsDir() && path != root && strings.HasPrefix(d.Name(), ".") {
			return fs.SkipDir
		}
		if !d.Type().IsRegular() || strings.HasPrefix(d.Name(), ".") ||
			path == prefix+".csv" || path == prefix+".json" || path == prefix+".md" {
			return nil
		}
		name, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if name == "." {
			name = d.Name()
		}
		group, _, ok := strings.Cut(filepath.ToSlash(name), "/")
		if !ok {
			group = "ungrouped"
		}
		n, hash, err := fingerprint(path)
		if err != nil {
			return err
		}
		inputs = append(inputs, inputFile{path, group, name, hash, n})
		return nil
	})
	return inputs, err
}

func resolveCodecs(ctx context.Context, all []codec) (available []codec, unavailable []string) {
	for _, c := range all {
		path, err := exec.LookPath(c.exe)
		if err != nil {
			if !slices.Contains(unavailable, c.name) {
				unavailable = append(unavailable, c.name)
			}
			continue
		}
		c.exe = path
		if c.name == "lz4" {
			help, _ := exec.CommandContext(ctx, c.exe, "--help").CombinedOutput()
			if !strings.Contains(string(help), "-T#") {
				c.encode = slices.DeleteFunc(c.encode, func(arg string) bool { return arg == "-T1" })
			}
		}
		available = append(available, c)
	}
	return
}

// A checkpoint is published only after both exact equality and SHA verification.
func checkpoint(path string, r row) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".entry-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(r)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

func measureFile(ctx context.Context, file inputFile, list []codec, scratch, journal string, jobs, reps int, digests map[string]string, order int) ([]row, error) {
	results := make([]row, 0, len(list))
	fmt.Fprintf(os.Stderr, "Benchmarking %s (%d bytes)\n", file.name, file.size)
	// Rotate starts across the sorted file order to avoid systematically
	// giving a codec the coldest or warmest placement.
	for offset := range list {
		c := list[(offset+order)%len(list)]
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		var saved string
		if journal != "" {
			key := fmt.Sprintf("%q %q %q %q %q %q %q %d %d", file.name, file.hash, c.name, c.level, digests[c.exe], c.encode, c.decode, jobs, reps)
			saved = filepath.Join(journal, fmt.Sprintf("%x.json", sha256.Sum256([]byte(key))))
			b, err := os.ReadFile(saved)
			if err == nil {
				var r row
				if err := json.Unmarshal(b, &r); err == nil && r.SHA256 == file.hash && r.Dataset == file.name && r.Algorithm == c.name && r.Level == c.level {
					results = append(results, r)
					continue
				}
			} else if !errors.Is(err, fs.ErrNotExist) {
				return nil, err
			}
		}
		r, err := sample(ctx, c, scratch, file.path, file.group, file.name, file.size, file.hash, reps)
		if err != nil {
			return nil, fmt.Errorf("%s %s/%s: %w", file.name, c.name, c.level, err)
		}
		if saved != "" {
			if err := checkpoint(saved, r); err != nil {
				return nil, err
			}
		}
		results = append(results, r)
	}
	return results, nil
}

// Run measures formats and writes a joined report in deterministic input order.
func Run(ctx context.Context, root, prefix, profile, baseline string, reps, jobs int, resume bool) error {
	if reps < 1 || reps > 20 {
		return fmt.Errorf("repeat must be in 1..20")
	}
	if jobs < 1 || jobs > 32 {
		return fmt.Errorf("jobs must be in 1..32")
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	all, err := matrix(profile, self)
	if err != nil {
		return err
	}
	if baseline != "" {
		path, err := exec.LookPath(baseline)
		if err != nil {
			return fmt.Errorf("benchmark baseline: %w", err)
		}
		path, err = filepath.Abs(path)
		if err != nil {
			return err
		}
		old := codec{name: "padat-baseline", level: "balanced", exe: path, native: true,
			encode: []string{"compress", "--workers", "1", "--seed", "42", "--mode", "balanced"}, decode: []string{"decompress"}}
		all = append([]codec{old}, all...)
	}
	available, unavailable := resolveCodecs(ctx, all)
	inputs, err := files(ctx, root, prefix)
	if err != nil {
		return err
	}
	if len(inputs) == 0 {
		return fmt.Errorf("no benchmark files found in %s", root)
	}
	jobs = min(jobs, len(inputs))
	result := report{NativeFormat: "unmeasured", Repetitions: reps, Jobs: jobs, Unavailable: unavailable}
	if err := os.MkdirAll(filepath.Dir(prefix), 0755); err != nil {
		return err
	}
	var journal string
	digests := make(map[string]string)
	if resume {
		journal = filepath.Join(filepath.Dir(prefix), "."+filepath.Base(prefix)+".checkpoints")
		if err := os.MkdirAll(journal, 0755); err != nil {
			return err
		}
		for _, c := range available {
			if _, ok := digests[c.exe]; ok {
				continue
			}
			_, hash, err := fingerprint(c.exe)
			if err != nil {
				return err
			}
			digests[c.exe] = hash
		}
	}
	scratch, err := os.MkdirTemp("", "padat-benchmark-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(scratch)
	cctx, cancel := context.WithCancel(ctx)
	defer cancel()
	order := make([]int, len(inputs))
	rank := make([]int, len(inputs))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(i, j int) int {
		if inputs[i].size > inputs[j].size {
			return -1
		}
		if inputs[i].size < inputs[j].size {
			return 1
		}
		return 0
	})
	pending := make(chan int, len(order))
	for position, i := range order {
		rank[i] = position
		pending <- i
	}
	close(pending)
	batches := make([][]row, len(inputs))
	failures := make(chan error, 1)
	var pool sync.WaitGroup
	for i := range jobs {
		temp, err := os.MkdirTemp(scratch, fmt.Sprintf("%d-*", i))
		if err != nil {
			cancel()
			pool.Wait()
			return err
		}
		pool.Go(func() {
			for index := range pending {
				if cctx.Err() != nil {
					return
				}
				rows, err := measureFile(cctx, inputs[index], available, temp, journal, jobs, reps, digests, rank[index])
				if err != nil {
					select {
					case failures <- err:
					default:
					}
					cancel()
					return
				}
				batches[index] = rows
			}
		})
	}
	pool.Wait()
	select {
	case err := <-failures:
		return err
	default:
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	for _, batch := range batches {
		result.Rows = append(result.Rows, batch...)
		for _, row := range batch {
			if row.Algorithm == "padat" && row.ContainerFormat != "" {
				result.NativeFormat = row.ContainerFormat
			}
		}
	}
	b, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(prefix+".json", append(b, '\n'), 0644); err != nil {
		return err
	}
	if err := writeCSV(prefix+".csv", result.Rows); err != nil {
		return err
	}
	return os.WriteFile(prefix+".md", []byte(markdown(result)), 0644)
}
