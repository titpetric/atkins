package runner

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/titpetric/atkins/colors"
	"github.com/titpetric/atkins/model"
	"github.com/titpetric/atkins/treeview"
)

// ListPipelines returns the pipelines as plain text, each job on a line.
func ListPipelines(pipelines []*model.Pipeline) string {
	var sections []string
	for _, p := range pipelines {
		if s := formatPipelineSection(withoutInactiveJobs(p)); s != "" {
			sections = append(sections, s)
		}
	}

	if len(sections) == 0 {
		return ""
	}
	return strings.Join(sections, "\n\n") + "\n"
}

// formatPipelineSection formats a pipeline header and its job list.
func formatPipelineSection(p *model.Pipeline) string {
	if p == nil || !p.HasJobs() {
		return ""
	}

	return fmt.Sprintf("%s\n\n%s", colors.BrightWhite(p.Name), strings.Join(formatJobLines(p.GetJobs()), "\n"))
}

// formatJobLines produces a formatted line per job with description, deps, and aliases.
func formatJobLines(jobs map[string]*model.Job) []string {
	names := treeview.SortJobsByDepth(slices.Collect(maps.Keys(jobs)))
	for i, name := range names {
		if name == "default" {
			names = append([]string{name}, append(names[:i], names[i+1:]...)...)
			break
		}
	}

	maxLen := 0
	for _, name := range names {
		if len(name) > maxLen {
			maxLen = len(name)
		}
	}

	lines := make([]string, len(names))
	for i, jobName := range names {
		job := jobs[jobName]
		padding := maxLen - len(jobName) + 2
		coloredName := colors.BrightGreen(jobName)

		depsStr := formatDependsOn(job)
		aliasStr := ""
		if len(job.Aliases) > 0 {
			items := make([]string, len(job.Aliases))
			for j, a := range job.Aliases {
				items[j] = colors.BrightGreen(a)
			}
			aliasStr = fmt.Sprintf(" (aliases: %s)", strings.Join(items, ", "))
		}

		switch {
		case job.Desc != "":
			lines[i] = fmt.Sprintf("* %s:%*s%s%s%s", coloredName, padding, "", job.Desc, depsStr, aliasStr)
		case depsStr != "" || aliasStr != "":
			lines[i] = fmt.Sprintf("* %s%*s%s%s", coloredName, padding+1, "", depsStr, aliasStr)
		default:
			lines[i] = fmt.Sprintf("* %s", coloredName)
		}
	}
	return lines
}

func formatDependsOn(job *model.Job) string {
	deps := GetDependencies(job.DependsOn)
	if len(deps) == 0 {
		return ""
	}
	items := make([]string, len(deps))
	for i, dep := range deps {
		items[i] = colors.BrightOrange(dep)
	}
	return fmt.Sprintf(" (depends_on: %s)", strings.Join(items, ", "))
}
