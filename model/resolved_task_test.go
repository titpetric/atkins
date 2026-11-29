package model_test

import (
	"testing"

	"github.com/titpetric/atkins/internal/assert"
	"github.com/titpetric/atkins/model"
)

// TestNewResolvedTask checks the constructor keeps the name, job and pipeline.
func TestNewResolvedTask(t *testing.T) {
	t.Parallel()

	pipeline, job := &model.Pipeline{}, &model.Job{Desc: "build"}
	task := model.NewResolvedTask(pipeline, job, "build")
	assert.Equal(t, &model.ResolvedTask{Name: "build", Job: job, Pipeline: pipeline}, task)
}
