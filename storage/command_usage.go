package storage

import (
	"context"
	"sort"
)

// CommandUsage is a command key in a time bucket: a point of a chart stacked by command.
type CommandUsage struct {
	// Bucket is the start of the window, as the database spells a time.
	Bucket string

	// Command is the key, as Key names it, and Tool its first word.
	Command string
	Tool    string

	// Runs and TotalMs are how often it ran in the window and for how
	// long altogether.
	Runs    int64
	TotalMs int64
}

// commandUsageRow is a normalized form in a time bucket, folded by key.
type commandUsageRow struct {
	Bucket     string `db:"bucket"`
	Normalized string `db:"normalized"`
	Runs       int64  `db:"runs"`
	TotalMs    int64  `db:"total_ms"`
}

// CommandUsage reports runs and time per command key per bucket, oldest first, costliest first within a bucket.
func (s *Storage) CommandUsage(ctx context.Context, req UsageRequest) ([]CommandUsage, error) {
	rows, err := selectRows[commandUsageRow](ctx, s.db, commandUsageQuery(req))
	return foldRows(rows, err, foldCommandUsage)
}

// commandUsageQuery builds the statement CommandUsage runs, or the unknown bucket error.
func commandUsageQuery(req UsageRequest) rowQuery {
	expression, err := bucketExpression(req.Bucket)
	if err != nil {
		return rowQuery{err: err}
	}

	where, args := commandWhere(req.Since, req.Until, req.Tool, req.Dir)

	return rowQuery{
		statement: `SELECT
			` + expression + ` AS bucket,
			normalized,
			COUNT(*) AS runs,
			SUM(duration_ms) AS total_ms
		FROM command` + where + `
		GROUP BY bucket, normalized`,
		args: args,
	}
}

// foldCommandUsage folds each normalized form into its key and sorts the result.
func foldCommandUsage(rows []commandUsageRow) []CommandUsage {
	var (
		order []string
		byKey = map[string]*CommandUsage{}
	)
	for _, row := range rows {
		key, tool := Key(row.Normalized)
		if key == "" {
			continue
		}
		id := row.Bucket + "\x00" + key
		entry, ok := byKey[id]
		if !ok {
			entry = &CommandUsage{Bucket: row.Bucket, Command: key, Tool: tool}
			byKey[id] = entry
			order = append(order, id)
		}
		entry.Runs += row.Runs
		entry.TotalMs += row.TotalMs
	}

	usage := make([]CommandUsage, 0, len(order))
	for _, id := range order {
		usage = append(usage, *byKey[id])
	}
	sort.SliceStable(usage, func(i, j int) bool {
		if usage[i].Bucket != usage[j].Bucket {
			return usage[i].Bucket < usage[j].Bucket
		}
		if usage[i].TotalMs != usage[j].TotalMs {
			return usage[i].TotalMs > usage[j].TotalMs
		}
		return usage[i].Command < usage[j].Command
	})

	return usage
}
