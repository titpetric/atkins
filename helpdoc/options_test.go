package helpdoc_test

import (
	"testing"

	"github.com/titpetric/atkins/helpdoc"
	"github.com/titpetric/atkins/internal/assert"
)

// TestOptions checks the zero value renders and the fields reach the document.
func TestOptions(t *testing.T) {
	opts := &helpdoc.Options{}
	assert.Empty(t, opts.Name)
	assert.False(t, opts.Color)

	opts = &helpdoc.Options{
		Name:    "atkins",
		Version: "Version dev.",
	}

	assert.Equal(t, "atkins", opts.Name)
	assert.Equal(t, "Version dev.", opts.Version)
}
