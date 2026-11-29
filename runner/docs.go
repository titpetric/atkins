// Package runner loads atkins pipelines and runs their jobs.
//
// A run starts from a pipeline file: DiscoverConfig finds it by walking up
// from the working directory and LoadPipeline parses it.
//
// RunPipeline runs the requested jobs. Before any job starts, the pipeline
// resolves the jobs and their dependencies into a run order and builds a
// tree node for every job a step can invoke. The first render of the tree
// shows the whole run. An Executor then runs each job's steps, with
// their for: loops, task: references and conditions, and the tree and the
// event log record what each step did.
//
// Values reach a command through interpolation: `${{ expression }}` reads
// variables and expressions, and `$(command)` substitutes the output of a
// shell command. ContextVariables holds the variables of a run and can
// resolve a pending one on its first read.
//
// A task reference resolves through a TaskResolver: by exact name, alias
// or unique suffix, with a leading colon making the match exact.
package runner
