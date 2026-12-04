---
title: CLI Flags
subtitle: Command-line options reference
layout: page
---

Atkins command-line flags select the pipeline file, the jobs to run, and the output format.

## Usage

```bash
atkins [flags] [job-names...] [-- job-args...]
```

Running jobs is the default: `atkins build` and `atkins run build` are the same command.

## Flag Reference

### Choosing what runs

| Flag                  | Short | Description                                 |
|-----------------------|-------|---------------------------------------------|
| `--file`              | `-f`  | Pipeline file to use; skips discovery       |
| `--working-directory` | `-w`  | Change to this directory before running     |
| `--list`              | `-l`  | List the jobs and dependencies and exit     |
| `--all`               |       | With `--stats`, list every recorded command |
| `--lint`              |       | Check the pipeline for errors and exit      |

### Output

| Flag        | Short | Description                                        |
|-------------|-------|----------------------------------------------------|
| `--json`    | `-j`  | Emit the run, or the listing, as JSON              |
| `--yaml`    | `-y`  | Emit the run, or the listing, as YAML              |
| `--puml`    |       | Print the job graph as a PlantUML diagram and exit |
| `--final`   |       | Print the tree once at the end, without redrawing  |
| `--log`     |       | Write an execution log to this file                |
| `--debug`   |       | Print interpolation, evaluation and timing detail  |
| `--version` | `-v`  | Print the version and build information            |
| `--help`    | `-h`  | Print the reference document and exit              |

### Statistics

| Flag           | Description                                                                                                               |
|----------------|---------------------------------------------------------------------------------------------------------------------------|
| `--stats`      | Report the recorded commands by the time they have taken, and run nothing                                                 |
| `--all`        | With `--stats`, list every recorded command of the window, oldest first                                                   |
| `--limit`      | With `--stats --all`, list only the newest N commands; 0, the default, lists them all                                     |
| `--local`      | Run without recording anything in the event database                                                                      |
| `--prune`      | Remove the runs and commands older than `--older-than` from the database `--db` names, release the space, and run nothing |
| `--db`         | With `--prune`, the database file to prune                                                                                |
| `--older-than` | With `--prune`, the age past which a run goes: days, such as `31d`, or a duration, such as `720h`; `31d` unless set       |
| `--dry-run`    | With `--prune`, count what would go and change nothing                                                                    |

### Project setup

| Flag       | Description                                           |
|------------|-------------------------------------------------------|
| `--config` | Open the configuration menu over `.atkins/config.yml` |

## File Discovery

By default, Atkins auto-discovers pipeline files in this order:

1. `.atkins.yml`
2. `.atkins.yaml`
3. `atkins.yml`
4. `atkins.yaml`

Name another file with `-f`:

```bash
# Use a specific file
atkins -f ci/build.yml

# Use a Taskfile
atkins -f Taskfile.yml
```

## Running Jobs

```bash
# Run default job
atkins

# Run specific job
atkins build

# Run multiple jobs in sequence
atkins lint test build

# Pass arguments to a job with args: true
atkins custom -- ps -a
```

Everything after a bare `--` is an argument for the job, never a job name or a pipeline file. The job must be the only one named and must set `args: true`; its `exec:` steps get the arguments appended as literal argv, and no shell parses them.

## Listing Jobs

```bash
# List all jobs (interactive display)
atkins -l

# List as YAML (for scripting/LLMs)
atkins -l -y

# List as JSON
atkins -l -j
```

The JSON and YAML listings name the pipeline's kind, file and run folder, and each job's `name`, `interactive` and `args`.

Example output with `-l`:

```text
My Project

* default:     Run all checks (depends_on: lint, test)
* build:       Build the application (aliases: b)
* test:        Run tests
* lint:        Run linters
```

## Diagram

`--puml` prints the job graph as PlantUML and exits without running anything.

```bash
atkins --puml > pipeline.puml
plantuml -tsvg pipeline.puml
```

An edge joins a job to each `depends_on` entry, each `task:` reference and each command that runs `atkins`. A bare `atkins` command links the default job. `atkins run build`, `atkins -f other.yml build` and `atkins build` all link `build`.

A node is keyed by its pipeline path and job name. The same target in two files stays distinct. With `--json` or `--yaml`, `--puml` prints the nodes and edges the diagram is built from instead:

```json
{
  "nodes": [{"id": "/ws/atkins.yml#default", "path": "/ws/atkins.yml", "target": "default"}],
  "edges": [{"from": "/ws/atkins.yml#default", "to": "/ws/atkins.yml#build", "kind": "task"}]
}
```

`kind` is `depends_on`, `task` or `atkins`.

## Linting

Check pipeline syntax without running:

```bash
atkins --lint
```

Checks for:
- Missing job dependencies
- Invalid task references
- Ambiguous step definitions
- `contains:` expressions in a `when:` block that don't compile

`-l` runs the same checks first. With `--json` or `--yaml`, a failure prints the findings in that format and exits with status 1:

```json
{
  "error": "pipeline 'Broken' has errors",
  "lint": [
    {
      "pipeline": "Broken",
      "path": "/home/user/proj/atkins.yml",
      "job": "default",
      "issue": "missing task reference",
      "detail": "step references task 'missing', but job \"missing\" not found"
    }
  ]
}
```

## Output Modes

### Interactive Tree (Default)

Shows live progress with colors and status indicators:

```bash
atkins
```

### Final Only

Renders tree only after completion (useful for CI logs):

```bash
atkins --final
```

### JSON/YAML Output

For automation and tooling integration:

```bash
# Execution output as JSON
atkins --json

# Execution output as YAML
atkins --yaml

# List jobs as JSON (for LLM tool integration)
atkins -l -j
```

`--json` and `--yaml` are mutually exclusive.

## Logging

Log command execution details to a file:

```bash
atkins --log execution.log
```

The log includes:
- Command start/end times
- Exit codes
- Output captured
- Timing information

## Working Directory

Change to a directory before running:

```bash
atkins -w ./subproject
```

Same as:

```bash
cd ./subproject && atkins
```

## Debug Mode

Enable verbose debug output:

```bash
atkins --debug
```

Shows:
- Variable interpolation
- Command evaluation
- Timing details

## Configuration

```bash
atkins --config
```

Opens a menu over `.atkins/config.yml`, creating it from the built-in defaults if it doesn't exist. The document says where a run records and what it keeps; `ATKINS_*` variables overlay individual fields on top of it.

## Statistics

Every run records a row per job and per command in the event database. A query shows the time a repository spends on its own tooling.

```bash
atkins --stats        # the commands by the time they have taken
atkins --stats --all  # and every recorded command, one by one
atkins --local build  # run this one without recording it
atkins --prune --db ~/.atkins/atkins.db --older-than 90d --dry-run  # what a prune of one database would drop
```

See [Statistics](./stats) for the database, the normalised command, the retention window and `--prune`.

## Combining Flags

Flags combine:

```bash
# List jobs from specific file as YAML
atkins -f ci/pipeline.yml -l -y

# Run with debug and logging
atkins --debug --log debug.log

# Lint a specific file
atkins -f Taskfile.yml --lint
```

## Shebang Execution

On Unix systems, pipeline files can be directly executable:

```yaml
#!/usr/bin/env atkins
name: My Script

tasks:
  default:
    steps:
      - run: echo "Hello!"
```

```bash
chmod +x script.yml
./script.yml
```

## Stdin Input

Atkins also reads a pipeline from stdin:

```bash
cat pipeline.yml | atkins

# Or with here-doc
atkins <<EOF
tasks:
  default:
    steps:
      - run: echo "From stdin"
EOF
```

## See Also

- [Job Targeting](./job-targeting) - Running specific jobs
- [Script Mode](./script-mode) - Executable pipelines
- [Automation](./automation) - JSON/YAML output details
- [Statistics](./stats) - the event database and `--stats`
