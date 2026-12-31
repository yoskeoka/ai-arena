package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadReversiBatch(t *testing.T) {
	for _, input := range []string{
		`{"unrecognized": true}`,
		`{"version":1} {"version":1}`,
	} {
		path := filepath.Join(t.TempDir(), "batch.json")
		if err := os.WriteFile(path, []byte(input), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := loadReversiBatch(path); err == nil {
			t.Fatal("accepted invalid batch file")
		}
	}
}

func TestReversiBatchCLIRequiresDurableQueue(t *testing.T) {
	t.Setenv("ARENA_SERVICE_POSTGRES_DSN", "")
	for _, command := range []string{"reversi-batch-prepare", "reversi-batch-submit"} {
		err := runWithFactory([]string{command}, io.Discard, io.Discard, nil)
		if err == nil || !strings.Contains(err.Error(), "require PostgreSQL") {
			t.Fatalf("%s error = %v, want PostgreSQL requirement", command, err)
		}
	}
}
