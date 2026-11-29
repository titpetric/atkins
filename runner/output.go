package runner

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"sort"

	yaml "gopkg.in/yaml.v3"

	"github.com/titpetric/atkins/model"
	"github.com/titpetric/atkins/treeview"
)

// KindPipeline names the list output's section.
const KindPipeline = "pipeline"

// OutputItem represents a single command in the list output.
type OutputItem struct {
	ID string `json:"id" yaml:"id"`

	// Name is the job name inside its pipeline.
	Name string `json:"name" yaml:"name"`

	Desc string `json:"desc,omitempty" yaml:"desc,omitempty"`
	Cmd  string `json:"cmd" yaml:"cmd"`

	// Interactive reports a job that reads from the terminal.
	Interactive bool `json:"interactive" yaml:"interactive"`

	// Args reports a job that takes arguments after a bare --.
	Args bool `json:"args" yaml:"args"`

	// Exec is the argv of the first exec: step of a job that takes
	// arguments, as the file writes it: the command the arguments
	// follow, for a caller to show before it runs the job.
	Exec []string `json:"exec,omitempty" yaml:"exec,omitempty"`

	// Aliases are the other names the job answers to.
	Aliases []string `json:"aliases,omitempty" yaml:"aliases,omitempty"`

	// DependsOn names the jobs that run before this one.
	DependsOn []string `json:"depends_on,omitempty" yaml:"depends_on,omitempty"`

	// Steps are the step labels, the lines `atkins -l` prints under the
	// job. A caller can show what a job does without reading the
	// file itself.
	Steps []string `json:"steps,omitempty" yaml:"steps,omitempty"`

	// Env are the dotenv files the job reads on top of the pipeline's.
	Env []string `json:"env,omitempty" yaml:"env,omitempty"`

	// Hidden reports a job with show: false, a job the file keeps out of
	// menus. The listing carries it, and a caller decides whether to show it.
	Hidden bool `json:"hidden,omitempty" yaml:"hidden,omitempty"`
}

// OutputSection represents the pipeline in the list output.
type OutputSection struct {
	// Kind names the section, pipeline.
	Kind string `json:"kind" yaml:"kind"`

	// Path is the file the section loads from, empty for a pipeline
	// read from stdin.
	Path string `json:"path,omitempty" yaml:"path,omitempty"`

	// Dir is the folder the section's jobs run in.
	Dir string `json:"dir,omitempty" yaml:"dir,omitempty"`

	Desc string `json:"desc" yaml:"desc"`

	// Help is the pipeline's help: block, the purpose it states.
	Help string `json:"help,omitempty" yaml:"help,omitempty"`

	// Include are the files the pipeline reads into its variables, and
	// Env the dotenv files it reads into the environment.
	Include []string `json:"include,omitempty" yaml:"include,omitempty"`
	Env     []string `json:"env,omitempty" yaml:"env,omitempty"`

	Cmds []OutputItem `json:"cmds" yaml:"cmds"`
}

// OutputOptions adjusts the list output.
type OutputOptions struct {
	// Dir is the folder the pipeline runs in when it sets no dir: of its
	// own. Empty means the folder of its file.
	Dir string
}

// OutputError is the list output for a pipeline that fails the linter.
type OutputError struct {
	Error string            `json:"error" yaml:"error"`
	Lint  []OutputLintError `json:"lint" yaml:"lint"`
}

// OutputLintError is one linter finding in OutputError.
type OutputLintError struct {
	Pipeline string `json:"pipeline" yaml:"pipeline"`
	Path     string `json:"path,omitempty" yaml:"path,omitempty"`
	Job      string `json:"job" yaml:"job"`
	Issue    string `json:"issue" yaml:"issue"`
	Detail   string `json:"detail" yaml:"detail"`
}

// NewOutputError builds the list output for lint findings in a pipeline.
func NewOutputError(pipeline *model.Pipeline, lintErrors []LintError) OutputError {
	result := OutputError{
		Error: fmt.Sprintf("pipeline '%s' has errors", pipeline.Name),
		Lint:  make([]OutputLintError, 0, len(lintErrors)),
	}
	lintErrors = slices.Clone(lintErrors)
	sort.SliceStable(lintErrors, func(i, j int) bool {
		return lintErrors[i].Job < lintErrors[j].Job
	})
	for _, lintErr := range lintErrors {
		result.Lint = append(result.Lint, OutputLintError{
			Pipeline: pipeline.Name,
			Path:     pipeline.Path,
			Job:      lintErr.Job,
			Issue:    lintErr.Issue,
			Detail:   lintErr.Detail,
		})
	}
	return result
}

// PrintJSON writes v as indented JSON to stdout.
func PrintJSON(v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}

// PrintYAML writes v as YAML to stdout.
func PrintYAML(v any) error {
	data, err := yaml.Marshal(v)
	if err != nil {
		return err
	}
	fmt.Print(string(data))
	return nil
}

// ListPipelinesJSON outputs pipelines in JSON format.
func ListPipelinesJSON(pipelines []*model.Pipeline, opts ...OutputOptions) error {
	return PrintJSON(buildListOutput(pipelines, opts...))
}

// ListPipelinesYAML outputs pipelines in YAML format.
func ListPipelinesYAML(pipelines []*model.Pipeline, opts ...OutputOptions) error {
	return PrintYAML(buildListOutput(pipelines, opts...))
}

// withoutInactiveJobs returns p, or a copy whose job map leaves out the jobs a when: block excludes.
func withoutInactiveJobs(p *model.Pipeline) *model.Pipeline {
	jobs := p.GetJobs()
	inactive := false
	for _, job := range jobs {
		if job != nil && job.Inactive {
			inactive = true
			break
		}
	}
	if !inactive {
		return p
	}

	active := make(map[string]*model.Job, len(jobs))
	for name, job := range jobs {
		if job == nil || !job.Inactive {
			active[name] = job
		}
	}

	clone := *p
	if len(p.Jobs) > 0 {
		clone.Jobs = active
	} else {
		clone.Tasks = active
	}
	return &clone
}

// buildListOutput builds the structured list output from pipelines.
func buildListOutput(pipelines []*model.Pipeline, opts ...OutputOptions) []OutputSection {
	var opt OutputOptions
	if len(opts) > 0 {
		opt = opts[0]
	}

	var sections []OutputSection
	for _, p := range pipelines {
		if !p.HasJobs() {
			continue
		}
		section := buildPipelineSection(withoutInactiveJobs(p))
		section.Kind = KindPipeline
		section.Path = p.Path
		section.Dir = pipelineDir(p, opt.Dir)
		sections = append(sections, section)
	}
	return sections
}

// pipelineDir returns the folder the pipeline's jobs run in.
func pipelineDir(p *model.Pipeline, fallback string) string {
	base := fallback
	if base == "" && p.Path != "" {
		base = filepath.Dir(p.Path)
	}
	switch {
	case p.Dir == "":
		return base
	case filepath.IsAbs(p.Dir) || base == "":
		return p.Dir
	default:
		return filepath.Join(base, p.Dir)
	}
}

// argsExec returns the argv of the first exec: step of a job that takes arguments.
func argsExec(job *model.Job) []string {
	if job == nil || !job.Args {
		return nil
	}
	for _, step := range job.Children() {
		if step != nil && len(step.Exec) > 0 {
			return step.Exec
		}
	}
	return nil
}

// buildPipelineSection builds a section for a pipeline.
func buildPipelineSection(p *model.Pipeline) OutputSection {
	jobs := p.GetJobs()
	names := treeview.SortJobsByDepth(p.JobNames())

	// Move "default" to front
	for i, name := range names {
		if name == "default" {
			names = append([]string{name}, append(names[:i], names[i+1:]...)...)
			break
		}
	}

	var cmds []OutputItem
	for _, name := range names {
		job := jobs[name]

		cmds = append(cmds, OutputItem{
			ID:          name,
			Desc:        job.Desc,
			Cmd:         "atkins " + name,
			Name:        name,
			Interactive: job.Interactive,
			Args:        job.Args,
			Exec:        argsExec(job),
			Aliases:     job.Aliases,
			DependsOn:   GetDependencies(job.DependsOn),
			Steps:       stepLabels(job),
			Env:         envFiles(job.Decl),
			Hidden:      job.Show != nil && !*job.Show,
		})
	}

	return OutputSection{
		Desc:    p.Name,
		Help:    p.Help,
		Include: includeFiles(p.Decl),
		Env:     envFiles(p.Decl),
		Cmds:    cmds,
	}
}

// stepLabels returns the labels of a job's steps.
func stepLabels(job *model.Job) []string {
	var labels []string
	for _, step := range job.Children() {
		if label := step.DisplayLabel(); label != "" {
			labels = append(labels, label)
		}
	}
	return labels
}

// includeFiles returns the files a declaration reads into its vars.
func includeFiles(decl *model.Decl) []string {
	if decl == nil || decl.Include == nil {
		return nil
	}
	return decl.Include.Files
}

// envFiles returns the dotenv files a declaration reads into the environment.
func envFiles(decl *model.Decl) []string {
	if decl == nil || decl.Env == nil || decl.Env.Include == nil {
		return nil
	}
	return decl.Env.Include.Files
}
