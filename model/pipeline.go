package model

import (
	"maps"
	"slices"
	"sort"

	yaml "gopkg.in/yaml.v3"
)

// Pipeline represents the root structure of an atkins.yml file.
type Pipeline struct {
	*Decl

	Name string `yaml:"name,omitempty"`
	Dir  string `yaml:"dir,omitempty"`

	// Help is one or two sentences on what the pipeline is for, and the
	// files it reads and writes.
	Help string `yaml:"help,omitempty"`

	Jobs  map[string]*Job `yaml:"jobs,omitempty"`
	Tasks map[string]*Job `yaml:"tasks,omitempty"`

	// Path is the file the pipeline loads from, empty for stdin.
	Path string `yaml:"-"`
}

// UnmarshalYAML implements custom unmarshalling for Pipeline to handle Decl.
func (p *Pipeline) UnmarshalYAML(node *yaml.Node) error {
	type rawPipeline Pipeline
	if err := node.Decode((*rawPipeline)(p)); err != nil {
		return err
	}

	// Ensure Decl exists and vars/include decode properly
	if err := ensureDeclInitialized(node, &p.Decl); err != nil {
		return err
	}

	return nil
}

// GetJobs returns Jobs, or Tasks when Jobs is empty.
func (p *Pipeline) GetJobs() map[string]*Job {
	if len(p.Jobs) > 0 {
		return p.Jobs
	}
	return p.Tasks
}

// GetKeys returns the sorted job names, "default" first, prefixed with "ID:" for a pipeline with an ID.
func (p *Pipeline) GetKeys() []string {
	var hasDefault bool
	jobs := p.GetJobs()
	result := make([]string, 0, len(jobs))

	for key := range jobs {
		if key == "default" {
			hasDefault = true
			continue
		}

		result = append(result, key)
	}

	sort.Strings(result)

	if hasDefault {
		result = append([]string{"default"}, result...)
	}

	return result
}

// HasJobs returns true if the pipeline has any jobs or tasks defined.
func (p *Pipeline) HasJobs() bool {
	return len(p.GetJobs()) > 0
}

// JobNames returns the names of all jobs (or tasks) in the pipeline.
func (p *Pipeline) JobNames() []string {
	return slices.Collect(maps.Keys(p.GetJobs()))
}

// GetAliases returns alias => job name for every alias a job declares.
func (p *Pipeline) GetAliases() map[string]string {
	result := map[string]string{}
	for key, job := range p.GetJobs() {
		for _, alias := range job.GetAliases() {
			result[alias] = key
		}
	}
	return result
}
