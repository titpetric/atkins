package runner_test

import (
	"testing"

	"github.com/titpetric/atkins/internal/assert"
	"github.com/titpetric/atkins/model"
	"github.com/titpetric/atkins/runner"
)

// resolverPipeline is a pipeline with a build job and its alias.
func resolverPipeline() *model.Pipeline {
	return &model.Pipeline{Name: "main", Jobs: map[string]*model.Job{
		"build":       {Name: "build", Aliases: []string{"b"}},
		"integration": {Name: "integration"},
	}}
}

func TestTaskResolver(t *testing.T) {
	t.Parallel()

	pipeline := resolverPipeline()
	var resolver *runner.TaskResolver = runner.NewTaskResolver([]*model.Pipeline{pipeline})

	resolved, err := resolver.Resolve("build")
	assert.NoError(t, err)
	assert.Equal(t, pipeline, resolved.Pipeline)
	assert.Equal(t, "build", resolved.Name)
}

func TestNewTaskResolver(t *testing.T) {
	t.Parallel()

	pipeline := resolverPipeline()
	resolved, err := runner.NewTaskResolver([]*model.Pipeline{pipeline}).Resolve("build")
	assert.NoError(t, err)
	assert.Equal(t, pipeline, resolved.Pipeline)
}

func TestTaskResolver_Resolve(t *testing.T) {
	t.Parallel()

	pipeline := resolverPipeline()
	resolver := runner.NewTaskResolver([]*model.Pipeline{pipeline})

	resolved, err := resolver.Resolve(":build")
	assert.NoError(t, err)
	assert.Equal(t, pipeline, resolved.Pipeline)

	_, err = resolver.Resolve(":b")
	assert.Error(t, err, "a leading colon takes exact names, no aliases")
}

func TestTaskResolver_ResolveName(t *testing.T) {
	t.Parallel()

	pipeline := resolverPipeline()
	resolver := runner.NewTaskResolver([]*model.Pipeline{pipeline})

	resolved, err := resolver.ResolveName("b", false)
	assert.NoError(t, err)
	assert.Equal(t, "build", resolved.Name, "an alias resolves to its job")

	resolved, err = resolver.ResolveName("gration", false)
	assert.NoError(t, err)
	assert.Equal(t, "integration", resolved.Name, "a suffix resolves fuzzily")

	_, err = resolver.ResolveName("b", true)
	assert.Error(t, err, "strict resolution takes exact names alone")

	_, err = resolver.ResolveName("missing", false)
	assert.ErrorContains(t, err, "not found")
}
