// Package psexec runs processes with support for interactive terminals,
// PTY allocation, and streaming output over transports such as websockets.
package psexec

import (
	"bytes"
	"time"
)

// Result reports the outcome of a process execution.
type Result interface {
	// Output returns the combined stdout content.
	Output() string
	// ErrorOutput returns the stderr content.
	ErrorOutput() string
	// ExitCode returns the process exit code.
	ExitCode() int
	// Err returns any error that occurred during execution.
	Err() error
	// Success returns true if the process completed with exit code 0.
	Success() bool
	// Duration returns the execution duration.
	Duration() time.Duration
}

// processResult implements the Result interface.
type processResult struct {
	stdout   *bytes.Buffer
	stderr   *bytes.Buffer
	exitCode int
	err      error
	duration time.Duration
}

// Output returns the captured stdout.
func (r *processResult) Output() string {
	if r.stdout == nil {
		return ""
	}
	return r.stdout.String()
}

// ErrorOutput returns the captured stderr.
func (r *processResult) ErrorOutput() string {
	if r.stderr == nil {
		return ""
	}
	return r.stderr.String()
}

// ExitCode returns the process exit code.
func (r *processResult) ExitCode() int {
	return r.exitCode
}

// Err returns any error that occurred.
func (r *processResult) Err() error {
	return r.err
}

// Success returns true if exit code is 0 and no error occurred.
func (r *processResult) Success() bool {
	return r.exitCode == 0 && r.err == nil
}

// Duration returns the execution duration.
func (r *processResult) Duration() time.Duration {
	return r.duration
}

// EmptyResult is a Result for empty/no-op commands.
type EmptyResult struct{}

// Output returns "", a no-op command having written nothing.
func (EmptyResult) Output() string { return "" }

// ErrorOutput returns "", a no-op command having reported nothing.
func (EmptyResult) ErrorOutput() string { return "" }

// ExitCode returns 0, a no-op command having exited cleanly.
func (EmptyResult) ExitCode() int { return 0 }

// Err returns nil.
func (EmptyResult) Err() error { return nil }

// Success returns true.
func (EmptyResult) Success() bool { return true }

// Duration returns 0, a no-op command having taken no time.
func (EmptyResult) Duration() time.Duration { return 0 }
