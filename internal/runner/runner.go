package runner

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Result holds the output from script execution.
type Result struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

// Options configures script execution.
type Options struct {
	ScriptPath string
	Env        map[string]string
	Timeout    time.Duration
	DryRun     bool
}

// Run executes a bash script with the given environment variables.
func Run(opts Options) (*Result, error) {
	if opts.Timeout == 0 {
		opts.Timeout = 30 * time.Second
	}

	absScript, err := filepath.Abs(opts.ScriptPath)
	if err != nil {
		return nil, fmt.Errorf("resolving script path: %w", err)
	}

	if opts.DryRun {
		return dryRun(absScript, opts.Env), nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "bash", absScript)
	cmd.Dir = filepath.Dir(absScript)
	cmd.Env = buildEnv(opts.Env)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()

	result := &Result{
		Stdout: stdout.String(),
		Stderr: stderr.String(),
	}

	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			result.ExitCode = exitErr.ExitCode()
		} else if ctx.Err() == context.DeadlineExceeded {
			return result, fmt.Errorf("script timed out after %s", opts.Timeout)
		} else {
			return result, fmt.Errorf("executing script: %w", err)
		}
	}

	return result, nil
}

// buildEnv constructs the environment variable slice by starting with the
// current process environment and overlaying the given variables.
func buildEnv(vars map[string]string) []string {
	env := os.Environ()
	for k, v := range vars {
		env = append(env, k+"="+v)
	}
	return env
}

func dryRun(scriptPath string, vars map[string]string) *Result {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Script: %s\n", scriptPath))
	sb.WriteString("Environment variables:\n")

	sensitivePatterns := []string{"TOKEN", "SECRET", "PASSWORD", "KEY"}
	for k, v := range vars {
		masked := false
		upper := strings.ToUpper(k)
		for _, p := range sensitivePatterns {
			if strings.Contains(upper, p) {
				masked = true
				break
			}
		}
		if masked {
			sb.WriteString(fmt.Sprintf("  %s=****\n", k))
		} else {
			sb.WriteString(fmt.Sprintf("  %s=%s\n", k, v))
		}
	}

	return &Result{
		Stdout:   sb.String(),
		ExitCode: 0,
	}
}
