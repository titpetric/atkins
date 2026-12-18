package runner

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/expr-lang/expr"

	"github.com/titpetric/atkins/eventlog"
	"github.com/titpetric/atkins/psexec"
)

// Matches ${{ variable_name }}
var interpolationRegex = regexp.MustCompile(`\$\{\{\s*([^}]+?)\s*\}\}`)

// InterpolateString returns s with each ${{ expression }} replaced: a variable, a dotted path, or an expr expression with ?? and ||.
func InterpolateString(s string, ctx *ExecutionContext) (string, error) {
	return interpolateString(s, ctx, false)
}

// interpolateIfString interpolates an if expression. Failed commands become
// false, while successful commands with no output become true.
func interpolateIfString(s string, ctx *ExecutionContext) (string, error) {
	return interpolateString(s, ctx, true)
}

// interpolateIfDisplay resolves variables for condition output without executing
// command substitutions a second time.
func interpolateIfDisplay(s string, ctx *ExecutionContext) string {
	interpolated, err := interpolateVariablesInString(s, ctx)
	if err != nil {
		return s
	}
	return interpolated
}

func interpolateString(s string, ctx *ExecutionContext, commandStatusAsCondition bool) (string, error) {
	result := s

	// Handle command execution: $(command)
	// Use manual parsing to handle nested parentheses correctly
	var cmdErr error
	result = extractAndProcessCommandSubstitutions(ctx, result, &cmdErr, commandStatusAsCondition)

	if cmdErr != nil {
		return "", cmdErr
	}

	// Handle variable interpolation: ${{ expression }}
	result = interpolationRegex.ReplaceAllStringFunc(result, func(match string) string {
		exprStr := interpolationRegex.FindStringSubmatch(match)[1]
		exprStr = strings.TrimSpace(exprStr)

		// Run the expression using expr-lang
		val, err := evaluateExpression(exprStr, ctx)
		if err != nil {
			// If expression evaluation fails, return original match
			return match
		}

		// Convert result to string
		if val != nil {
			return fmt.Sprintf("%v", val)
		}

		// Return original if result is nil
		return match
	})

	return result, nil
}

// runSubstitution executes one `$(...)` and records it in the event log.
//
// The first pass over a step to reach a substitution runs it; the memo in
// the context answers the rest. The event log holds one row per command
// that ran, and the statistics count those rows.
func runSubstitution(ctx *ExecutionContext, command string) substitutionResult {
	startTime := time.Now()
	var startOffset float64
	if ctx.EventLogger != nil {
		startOffset = ctx.EventLogger.GetElapsed()
	}

	exec := psexec.NewWithOptions(&psexec.Options{
		DefaultDir: ctx.Dir,
		DefaultEnv: ctx.Env.Environ(),
	})
	runCtx := ctx.Context
	if runCtx == nil {
		runCtx = context.Background()
	}
	cmdResult := exec.Run(runCtx, exec.ShellCommand(command))
	durationMs := time.Since(startTime).Milliseconds()

	outcome := substitutionResult{
		output:   strings.TrimSpace(cmdResult.Output()),
		success:  cmdResult.Success(),
		exitCode: cmdResult.ExitCode(),
	}
	if !outcome.success && cmdResult.Err() != nil {
		outcome.err = cmdResult.Err().Error()
	}

	if ctx.EventLogger != nil {
		var parentID string
		if ctx.CurrentStep != nil {
			parentID = ctx.CurrentStep.ID
		} else if ctx.Job != nil {
			parentID = ctx.Job.Name
		}
		ctx.EventLogger.LogCommand(eventlog.LogEntry{
			Type:       eventlog.EventTypeSubstitution,
			ID:         fmt.Sprintf("subst-%d", startTime.UnixNano()),
			ParentID:   parentID,
			Command:    command,
			Dir:        ctx.Dir,
			Output:     outcome.output,
			Error:      outcome.err,
			ExitCode:   outcome.exitCode,
			Start:      startOffset,
			DurationMs: durationMs,
		})
	}

	return outcome
}

// extractAndProcessCommandSubstitutions handles $(...) by properly matching nested parentheses
func extractAndProcessCommandSubstitutions(ctx *ExecutionContext, s string, cmdErr *error, commandStatusAsCondition bool) string {
	if *cmdErr != nil {
		return s
	}

	result := ""
	i := 0
	for i < len(s) {
		// Look for $(
		if i < len(s)-1 && s[i] == '$' && s[i+1] == '(' {
			// Found start of command substitution
			// Find the matching closing paren
			closeIdx := findMatchingParen(s, i+2)
			if closeIdx == -1 {
				// No matching paren, treat as literal
				result += string(s[i])
				i++
				continue
			}

			// Extract the command (without the $( and ))
			cmd := s[i+2 : closeIdx]
			cmd = strings.TrimSpace(cmd)

			// First interpolate ${{ }} inside the command before executing it
			interpolatedCmd, err := interpolateVariablesInString(cmd, ctx)
			if err != nil {
				// Log the error but continue with original command
				interpolatedCmd = cmd
			}

			// The runner interpolates a step more than once before it
			// runs, and every pass reads this same text. The memo is what
			// keeps the shell command inside it to one execution: a hit logs no
			// second event, because nothing ran to log.
			key := substitutionKey(ctx.Dir, interpolatedCmd)
			outcome, cached := ctx.substitutions.lookup(key)
			if !cached {
				outcome = runSubstitution(ctx, interpolatedCmd)
				ctx.substitutions.store(key, outcome)
			}

			if !outcome.success && !commandStatusAsCondition {
				// Capture error with better context showing the command that ran
				*cmdErr = fmt.Errorf("command execution failed in $(%s): %s", interpolatedCmd, outcome.err)
				return s
			}

			output := outcome.output
			if commandStatusAsCondition {
				if !outcome.success {
					output = "false"
				} else if output == "" {
					output = "true"
				}
			}
			result += output
			i = closeIdx + 1
		} else {
			result += string(s[i])
			i++
		}
	}
	return result
}

// findMatchingParen finds the index of the closing parenthesis that matches the opening one.
// startIdx points to the character after the opening (
func findMatchingParen(s string, startIdx int) int {
	depth := 1
	i := startIdx

	for i < len(s) && depth > 0 {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i
			}
		case '"', '\'':
			// Skip quoted strings to avoid counting parens inside quotes
			quote := s[i]
			i++
			for i < len(s) {
				if s[i] == quote {
					// Check if it's escaped
					if i > 0 && s[i-1] != '\\' {
						break
					}
					// Handle escaped backslash (\\")
					if i > 1 && s[i-2] == '\\' && s[i-1] == '\\' {
						break
					}
				}
				i++
			}
		}
		i++
	}

	if depth == 0 {
		return i - 1
	}
	return -1
}

// interpolateVariablesInString handles ${{ }} substitution within command strings
func interpolateVariablesInString(s string, ctx *ExecutionContext) (string, error) {
	result := s

	// Handle variable interpolation: ${{ expression }}
	result = interpolationRegex.ReplaceAllStringFunc(result, func(match string) string {
		exprStr := interpolationRegex.FindStringSubmatch(match)[1]
		exprStr = strings.TrimSpace(exprStr)

		// Run the expression using expr-lang
		val, err := evaluateExpression(exprStr, ctx)
		if err != nil {
			// If expression evaluation fails, log it but return original
			return match
		}

		// Convert result to string
		if val != nil {
			return fmt.Sprintf("%v", val)
		}

		// Return original if result is nil
		return match
	})

	return result, nil
}

// InterpolateMap recursively interpolates all string values in a map.
func InterpolateMap(ctx *ExecutionContext, m map[string]any) error {
	for k, v := range m {
		switch val := v.(type) {
		case string:
			interpolated, err := InterpolateString(val, ctx)
			if err != nil {
				return err
			}
			m[k] = interpolated
		case map[string]any:
			if err := InterpolateMap(ctx, val); err != nil {
				return err
			}
		case []any:
			for i, item := range val {
				if str, ok := item.(string); ok {
					interpolated, err := InterpolateString(str, ctx)
					if err != nil {
						return err
					}
					val[i] = interpolated
				}
			}
		}
	}
	return nil
}

// InterpolateCommand interpolates a command string.
func InterpolateCommand(cmd string, ctx *ExecutionContext) (string, error) {
	return InterpolateString(cmd, ctx)
}

// evaluateExpression evaluates an expr expression with access to variables and environment.
// Uses expr-lang/expr for evaluation with support for:
//   - Simple variable access: varName
//   - Dot notation: user.name
//   - Null coalescing (RECOMMENDED): var ?? default
//   - Returns second value only if first is nil/missing
//   - Empty strings, false, 0 are valid and won't trigger default
//   - Complex expressions: (var1 ?? var2) ?? 'fallback'
//
// Note: The ?? (null coalescing) operator is the preferred pattern for defaults
// since it explicitly handles nil/missing values without side effects on falsy values.
func evaluateExpression(exprStr string, ctx *ExecutionContext) (any, error) {
	// Build environment from variables (via Get for lazy evaluation) and env
	env := make(map[string]any)

	// Walk evaluated variables
	ctx.Variables.Walk(func(k string, v any) {
		env[k] = v
	})

	// Also check if expr references vars the walk hasn't reached yet (pending)
	// by calling Get which triggers lazy evaluation
	for _, name := range extractVarNames(exprStr) {
		if _, exists := env[name]; !exists {
			if val := ctx.Variables.Get(name); val != nil {
				env[name] = val
			}
		}
	}

	// Add environment variables
	for k, v := range ctx.Env {
		env[k] = v
	}

	// Compile and run the expression
	program, err := expr.Compile(exprStr)
	if err != nil {
		return nil, fmt.Errorf("failed to compile expression: %w", err)
	}

	result, err := expr.Run(program, env)
	if err != nil {
		return nil, fmt.Errorf("failed to evaluate expression: %w", err)
	}

	return result, nil
}

// extractVarNames extracts potential variable names from an expression.
// This is a simple extraction that looks for identifiers.
func extractVarNames(exprStr string) []string {
	// Match word characters that could be variable names
	re := regexp.MustCompile(`\b([a-zA-Z_][a-zA-Z0-9_]*)\b`)
	matches := re.FindAllStringSubmatch(exprStr, -1)
	seen := make(map[string]bool)
	var names []string
	for _, m := range matches {
		name := m[1]
		if !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	return names
}
