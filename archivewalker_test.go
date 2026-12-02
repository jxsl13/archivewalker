package archivewalker_test

import (
	"archive/tar"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/jxsl13/archivewalker"
)

func TestWalk(t *testing.T) {
	const name = "test.txt"
	const body = "archivewalker test fixture\n"
	path := filepath.Join(t.TempDir(), "test.tar")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w := tar.NewWriter(f)
	if err := w.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body)), Typeflag: tar.TypeReg, Format: tar.FormatUSTAR}); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(w, body); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	seen := 0
	if err := archivewalker.Walk(path, func(path string, info fs.FileInfo, r io.Reader, err error) error {
		if err != nil {
			return err
		}
		seen++
		if path != name || !info.Mode().IsRegular() {
			t.Errorf("unexpected entry %q: %v", path, info.Mode())
		}
		got, err := io.ReadAll(r)
		if err != nil {
			return err
		}
		if string(got) != body {
			t.Errorf("entry content = %q, want %q", got, body)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if seen != 1 {
		t.Errorf("walked %d entries, want 1", seen)
	}
}
