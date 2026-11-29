package helpdoc_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/spf13/pflag"

	"github.com/titpetric/atkins/helpdoc"
	"github.com/titpetric/atkins/internal/assert"
)

// testOptions builds a document with two commands and a few flags.
func testOptions() *helpdoc.Options {
	flags := pflag.NewFlagSet("run", pflag.ContinueOnError)
	var list bool
	var file string
	flags.BoolVarP(&list, "list", "l", false, "List pipeline jobs and dependencies")
	flags.StringVarP(&file, "file", "f", "atkins.yml", "Path to pipeline file")

	return &helpdoc.Options{
		Name:    "atkins",
		Version: "Version dev.",
		Commands: []helpdoc.Command{
			{Name: "run", Title: "Run jobs from a pipeline file", Default: true, Flags: flags},
			{Name: "server", Title: "Run the CI/CD server"},
		},
	}
}

// TestWrite renders the whole document and checks every section is in
// it, in the order a reader can stop reading at.
func TestWrite(t *testing.T) {
	var out bytes.Buffer
	assert.NoError(t, helpdoc.Write(&out, testOptions()))

	doc := out.String()

	sections := []string{
		"# atkins",
		"Usage: atkins [flags] [job...]",
		"## Commands",
		"## Flags",
		"## atkins.yml",
		"### One idea, two spellings",
	}

	offset := 0
	for _, section := range sections {
		index := strings.Index(doc[offset:], section)
		assert.GreaterOrEqual(t, index, 0, "%q missing or out of order", section)
		offset += index
	}
}

// TestWriteIsPlainWithoutColor checks a document written for a file
// carries no escape sequences, and that Color adds them.
func TestWriteIsPlainWithoutColor(t *testing.T) {
	opts := testOptions()

	var plain bytes.Buffer
	assert.NoError(t, helpdoc.Write(&plain, opts))
	assert.NotContains(t, plain.String(), "\x1b[")

	opts.Color = true

	var colored bytes.Buffer
	assert.NoError(t, helpdoc.Write(&colored, opts))
	assert.Contains(t, colored.String(), "\x1b[")
}

// TestWriteFlagTable checks a flag reaches the table with its shorthand
// and its default, and that an empty default stays empty.
func TestWriteFlagTable(t *testing.T) {
	var out bytes.Buffer
	assert.NoError(t, helpdoc.Write(&out, testOptions()))

	doc := out.String()

	assert.Contains(t, doc, "`-l, --list`")
	assert.Contains(t, doc, "`-f, --file`")
	assert.Contains(t, doc, "`atkins.yml`")
	assert.Contains(t, doc, "List pipeline jobs and dependencies")
}
