---
title: Job Targeting
subtitle: Running specific jobs with targeting syntax
layout: page
---

Atkins resolves a name on the command line to a job of the pipeline. A name
matches an exact job name, an alias, or a unique suffix of a job name.

## Basic Targeting

### Run by Name

```bash
# Run a job by its name
atkins build

# Run multiple jobs in sequence
atkins lint test build
```

### The Default Job

With no job named, Atkins runs `default`:

```bash
atkins          # runs the default job
atkins default  # the same
```

A pipeline without a `default` job fails and lists the jobs it declares.

## Exact Match (`:` Prefix)

A leading colon makes the name exact, with no alias or suffix matching:

```bash
# Run the job named 'build', never an alias
atkins :build
```

Use it when an alias shadows the job you mean, or when a suffix would match
more than one job.

## Aliases

A job lists other names it answers to with `aliases:`. An alias resolves to
its job wherever the name is unique.

```yaml
jobs:
  build:
    aliases: [b]
    steps:
      - run: go build ./...

  test:
    steps:
      - run: go test ./...
```

```bash
atkins b  # runs build
```

## Job Resolution Order

Atkins resolves a name in this order:

1. **Exact job name** - the job is called exactly that.
2. **Alias** - a job declares the name in `aliases:`.
3. **Exact case-insensitive name** - for a name written in another case.
4. **Suffix match** - a job name ends with the name.

A suffix that matches more than one job is an error, and Atkins lists the
candidates. A leading `:` stops after step 1.

## Fuzzy Matching

A suffix of a job name resolves when it is unique:

```yaml
jobs:
  build:
    steps:
      - run: go build ./...
  build-image:
    steps:
      - run: docker build .
```

```bash
atkins image  # runs build-image
atkins build  # runs build, the exact name
```

## Task References

A `task:` step names a job of the same pipeline, resolved by the same rules:

```yaml
jobs:
  default:
    steps:
      - task: lint test build

  lint:
    steps:
      - run: go vet ./...
```

## See Also

- [Jobs](./jobs) - Job configuration and dependencies
- [CLI Flags](./cli-flags) - Command-line reference
