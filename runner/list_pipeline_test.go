package runner_test

import (
	"strings"
	"testing"

	"github.com/titpetric/atkins/internal/assert"
	"github.com/titpetric/atkins/model"
	"github.com/titpetric/atkins/runner"
)

func TestListPipelines(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "", runner.ListPipelines(nil))

	pipeline := &model.Pipeline{Name: "Project", Jobs: map[string]*model.Job{
		"default": {Name: "default", Desc: "Run everything", DependsOn: []string{"build"}},
		"build":   {Name: "build", Aliases: []string{"b"}},
	}}

	out := runner.ListPipelines([]*model.Pipeline{pipeline})

	assert.Contains(t, out, "Project")
	assert.Contains(t, out, "Run everything")
	assert.Contains(t, out, "depends_on:")
	assert.Contains(t, out, "aliases:")
	assert.True(t, strings.HasSuffix(out, "\n"))
}
