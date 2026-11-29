package runner

import (
	"strings"

	"github.com/titpetric/atkins/model"
)

// FuzzyMatchError reports a pattern with more than one fuzzy match.
type FuzzyMatchError struct {
	Matches []*model.ResolvedTask
}

// Error returns the error as a user message.
func (e *FuzzyMatchError) Error() string {
	return "multiple jobs match the pattern; use -l to see all jobs"
}

// findFuzzyMatches returns the jobs matching pattern, exact names first, then suffixes.
func findFuzzyMatches(pipelines []*model.Pipeline, pattern string) []*model.ResolvedTask {
	var exactMatches, suffixMatches []*model.ResolvedTask
	lowerPattern := strings.ToLower(pattern)

	for _, p := range pipelines {
		for jobName, job := range p.GetJobs() {
			lowerJobName := strings.ToLower(jobName)
			match := model.NewResolvedTask(p, job, jobName)

			if lowerJobName == lowerPattern {
				exactMatches = append(exactMatches, match)
			} else if strings.HasSuffix(lowerJobName, lowerPattern) {
				suffixMatches = append(suffixMatches, match)
			}
		}
	}

	if len(exactMatches) > 0 {
		return exactMatches
	}
	return suffixMatches
}
