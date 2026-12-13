package storage

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/titpetric/atkins/internal/assert"
)

func TestSelectRowsReportsBuildError(t *testing.T) {
	want := errors.New("bad bucket")
	if _, err := selectRows[struct{}](context.Background(), nil, rowQuery{err: want}); !errors.Is(err, want) {
		t.Fatalf("selectRows error = %v, want %v", err, want)
	}
}

func TestSelectRowReportsBuildError(t *testing.T) {
	want := errors.New("bad bucket")
	if _, err := selectRow[struct{}](context.Background(), nil, rowQuery{err: want}); !errors.Is(err, want) {
		t.Fatalf("selectRow error = %v, want %v", err, want)
	}
}

func TestFoldRowsReportsQueryError(t *testing.T) {
	want := errors.New("bad query")
	if _, err := foldRows([]int{1}, want, func(rows []int) []int { return rows }); !errors.Is(err, want) {
		t.Fatalf("foldRows error = %v, want %v", err, want)
	}
}

func TestDerefReportsQueryError(t *testing.T) {
	want := errors.New("bad query")
	if _, err := deref[int](nil, want); !errors.Is(err, want) {
		t.Fatalf("deref error = %v, want %v", err, want)
	}
}

func TestFoldRowsFoldsTheRows(t *testing.T) {
	got, err := foldRows([]int{1, 2}, nil, func(rows []int) []int {
		return append(rows, 3)
	})
	assert.NoError(t, err)
	assert.Equal(t, []int{1, 2, 3}, got)
}

func TestDerefReturnsTheValue(t *testing.T) {
	value := 7
	got, err := deref(&value, nil)
	assert.NoError(t, err)
	assert.Equal(t, 7, got)
}

func TestCommandsQueryNarrows(t *testing.T) {
	since := time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC)
	query := commandsQuery(CommandFilter{
		Invocation: "inv",
		Parent:     "run",
		Tool:       "go",
		Normalized: "go test",
		Since:      since,
		Limit:      7,
	})

	assert.NoError(t, query.err)
	for _, clause := range []string{
		"invocation_id = ?",
		"parent_id = ?",
		"tool = ?",
		"normalized = ?",
		"started_at >= ?",
		"LIMIT ?",
	} {
		assert.Contains(t, query.statement, clause)
	}
	assert.Equal(t, []any{"inv", "run", "go", "go test", *stamp(since), 7}, query.args)
}

func TestRunsQueryDefaultsLimit(t *testing.T) {
	query := runsQuery(RunFilter{})
	assert.NoError(t, query.err)
	assert.Contains(t, query.statement, "WHERE 1 = 1")
	assert.Equal(t, 50, query.args[len(query.args)-1])
}

func TestSamplesQueryAppendsLimit(t *testing.T) {
	plain := samplesQuery(SampleRequest{})
	assert.NoError(t, plain.err)
	assert.False(t, strings.Contains(plain.statement, "LIMIT"))

	limited := samplesQuery(SampleRequest{Limit: 5})
	assert.NoError(t, limited.err)
	assert.True(t, strings.HasSuffix(limited.statement, "LIMIT ?"))
	assert.Equal(t, 5, limited.args[len(limited.args)-1])
}

func TestBucketedQueriesRefuseUnknownBucket(t *testing.T) {
	queries := map[string]func(UsageRequest) rowQuery{
		"Usage":        usageQuery,
		"CommandUsage": commandUsageQuery,
	}
	for name, query := range queries {
		assert.Error(t, query(UsageRequest{Bucket: "fortnight"}).err, name)
	}
}
