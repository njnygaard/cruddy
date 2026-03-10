package runner

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/njnygaard/cruddy/internal/sensitive"
)

// HTTPMeta holds metadata captured from curl responses.
type HTTPMeta struct {
	StatusCode   int
	TimeTotal    float64 // seconds
	SizeDownload int64   // bytes
	ContentType  string
}

// Result holds the output from script execution.
type Result struct {
	Stdout    string
	Stderr    string
	ExitCode  int
	HTTP      *HTTPMeta
	MetaCount int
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

	bashEnvFile, err := createCurlWrapper()
	if err != nil {
		return nil, fmt.Errorf("creating curl wrapper: %w", err)
	}
	defer os.Remove(bashEnvFile)

	cmd := exec.CommandContext(ctx, "bash", absScript)
	cmd.Dir = filepath.Dir(absScript)
	env := buildEnv(opts.Env)
	env = append(env, "BASH_ENV="+bashEnvFile)
	cmd.Env = env

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()

	result := &Result{
		Stdout: stdout.String(),
		Stderr: stderr.String(),
	}

	parseHTTPMeta(result)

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

const curlWrapperScript = `_cruddy_real_curl=$(command -v curl)
curl() {
    "$_cruddy_real_curl" "$@" -w '%{stderr}
_CRUDDY_META_:%{http_code}	%{time_total}	%{size_download}	%{content_type}
'
}
unset BASH_ENV
`

const metaPrefix = "_CRUDDY_META_:"

func createCurlWrapper() (string, error) {
	f, err := os.CreateTemp("", "cruddy-bash-env-*.sh")
	if err != nil {
		return "", err
	}
	if _, err := f.WriteString(curlWrapperScript); err != nil {
		f.Close()
		os.Remove(f.Name())
		return "", err
	}
	f.Close()
	return f.Name(), nil
}

func parseHTTPMeta(result *Result) {
	lines := strings.Split(result.Stderr, "\n")
	var filtered []string
	var meta *HTTPMeta
	var metaCount int

	for _, line := range lines {
		if strings.HasPrefix(line, metaPrefix) {
			parsed := parseMetaLine(line)
			if parsed != nil {
				meta = parsed
				metaCount++
			}
		} else {
			filtered = append(filtered, line)
		}
	}

	result.Stderr = strings.Join(filtered, "\n")
	result.HTTP = meta
	result.MetaCount = metaCount
}

func parseMetaLine(line string) *HTTPMeta {
	data := strings.TrimPrefix(line, metaPrefix)
	fields := strings.Split(data, "\t")
	if len(fields) < 4 {
		return nil
	}

	statusCode, err := strconv.Atoi(fields[0])
	if err != nil {
		return nil
	}

	timeTotal, err := strconv.ParseFloat(fields[1], 64)
	if err != nil {
		return nil
	}

	sizeDownload, err := strconv.ParseInt(fields[2], 10, 64)
	if err != nil {
		return nil
	}

	return &HTTPMeta{
		StatusCode:   statusCode,
		TimeTotal:    timeTotal,
		SizeDownload: sizeDownload,
		ContentType:  strings.TrimSpace(fields[3]),
	}
}

func dryRun(scriptPath string, vars map[string]string) *Result {
	out := fmt.Sprintf("Script: %s\n", scriptPath)
	out += "Environment variables:\n"

	for k, v := range vars {
		out += fmt.Sprintf("  %s=%s\n", k, sensitive.Mask(k, v))
	}

	return &Result{
		Stdout:   out,
		ExitCode: 0,
	}
}
