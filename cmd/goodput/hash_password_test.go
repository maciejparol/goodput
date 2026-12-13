package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/maciejparol/goodput/internal/password"
)

func input(t *testing.T, text string) *os.File {
	t.Helper()
	path := filepath.Join(t.TempDir(), "input")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = file.Close() })
	return file
}

func TestHashPasswordFromAPipe(t *testing.T) {
	var out strings.Builder
	if err := hashPassword(input(t, "correct horse\r\n"), &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	hash, err := password.Parse(strings.TrimSpace(out.String()))
	if err != nil {
		t.Fatalf("%q: %v", out.String(), err)
	}
	if !hash.Matches("correct horse") {
		t.Error("the hash is of something else")
	}
}

func TestHashPasswordRefusesNothing(t *testing.T) {
	if err := hashPassword(input(t, "\n"), io.Discard, io.Discard); !errors.Is(err, password.ErrEmpty) {
		t.Errorf("got %v", err)
	}
}
