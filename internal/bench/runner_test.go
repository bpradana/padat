package bench

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestFilesExcludeReportsAndCheckpoints(t *testing.T) {
	root := t.TempDir()
	filesToWrite := []string{"synthetic/sample", "summary.input", "summary.json", "summary.csv", "summary.md", ".summary.checkpoints/measurement.json"}
	for _, name := range filesToWrite {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	inputs, err := files(t.Context(), root, root+string(os.PathSeparator)+"."+string(os.PathSeparator)+"summary")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range inputs {
		names = append(names, filepath.ToSlash(entry.name))
	}
	if !slices.Equal(names, []string{"summary.input", "synthetic/sample"}) {
		t.Fatalf("unexpected corpus input list %v", names)
	}
}
