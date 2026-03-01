package utils

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"

	log "github.com/sirupsen/logrus"
)

// ReadLimitedBody reads up to maxBytes from an HTTP response body.
func ReadLimitedBody(resp *http.Response, maxBytes int64) string {
	if resp == nil || resp.Body == nil {
		return ""
	}
	limited := io.LimitReader(resp.Body, maxBytes)
	data, err := io.ReadAll(limited)
	if err != nil {
		return ""
	}
	return string(data)
}

// ReadLines reads a file and returns non-empty trimmed lines.
func ReadLines(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	var lines []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line != "" && !strings.HasPrefix(line, "#") {
			lines = append(lines, line)
		}
	}
	return lines, sc.Err()
}

// WriteLines writes lines to a file, one per line.
func WriteLines(path string, lines []string) error {
	return os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0644)
}

// EnsureDir creates a directory (and parents) if it doesn't exist.
func EnsureDir(dir string) error {
	return os.MkdirAll(dir, 0755)
}

// RunCmd executes a CLI command with context support, stderr capture,
// and proper process group management.
func RunCmd(ctx context.Context, name string, args []string, timeout time.Duration) (string, error) {
	log.Debugf("exec: %s %s", name, strings.Join(args, " "))

	// Create a timeout context derived from the caller's context.
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, name, args...)

	// Use process group so we can kill child processes too.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("%s: failed to start: %w", name, err)
	}

	err := cmd.Wait()

	if stderrStr := strings.TrimSpace(stderr.String()); stderrStr != "" {
		log.Debugf("%s stderr: %s", name, stderrStr)
	}

	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			killProcessGroup(cmd)
			return stdout.String(), fmt.Errorf("%s timed out after %s", name, timeout)
		}
		if ctx.Err() == context.Canceled {
			killProcessGroup(cmd)
			return stdout.String(), fmt.Errorf("%s canceled", name)
		}
		return stdout.String(), fmt.Errorf("%s failed: %w (stderr: %s)", name, err, strings.TrimSpace(stderr.String()))
	}

	return stdout.String(), nil
}

// RunCmdLines is like RunCmd but returns output split into lines.
func RunCmdLines(ctx context.Context, name string, args []string, timeout time.Duration) ([]string, error) {
	raw, err := RunCmd(ctx, name, args, timeout)
	if err != nil {
		return nil, err
	}
	var lines []string
	for _, l := range strings.Split(raw, "\n") {
		l = strings.TrimSpace(l)
		if l != "" {
			lines = append(lines, l)
		}
	}
	return lines, nil
}

// killProcessGroup sends SIGKILL to the entire process group.
func killProcessGroup(cmd *exec.Cmd) {
	if cmd.Process == nil {
		return
	}
	pgid, err := syscall.Getpgid(cmd.Process.Pid)
	if err == nil {
		_ = syscall.Kill(-pgid, syscall.SIGKILL)
	} else {
		_ = cmd.Process.Kill()
	}
}

// ToolExists checks whether a CLI tool is available on PATH.
func ToolExists(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

// CheckTools verifies that the given tools are installed and returns
// which ones are missing.
func CheckTools(tools []string) []string {
	var missing []string
	for _, t := range tools {
		if !ToolExists(t) {
			missing = append(missing, t)
		}
	}
	return missing
}

// HTTPClient returns a reusable HTTP client with sensible defaults.
func HTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout: timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("too many redirects")
			}
			return nil
		},
	}
}
