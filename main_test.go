package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/titpetric/atkins/internal/assert"
)

// --help anywhere on the command line writes the help document and runs nothing.
func TestStartHelp(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer
	assert.NoError(t, start(&out, []string{"go:fmt", "--help"}))
	assert.Contains(t, out.String(), "Usage: atkins [flags] [job...]")
}

// The app strips the registered run name, so "atkins run <job>" runs the job.
func TestStartExplicitRun(t *testing.T) {
	file := filepath.Join(t.TempDir(), "atkins.yml")
	assert.NoError(t, os.WriteFile(file, []byte("name: test\njobs:\n  ok:\n    steps:\n      - run: true\n"), 0o644))

	var out bytes.Buffer
	assert.NoError(t, start(&out, []string{"run", "--file", file, "--list"}))
}
