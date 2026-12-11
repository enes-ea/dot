// Package runner executes and logs external commands.
package runner

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sort"
	"strings"

	"github.com/enes-ea/dot/internal/shell"
	"github.com/enes-ea/dot/internal/ui"
)

// Runner runs external commands. Output is streamed to Out while optionally
// being mirrored to Log. In dry-run mode commands are printed but not run.
type Runner struct {
	DryRun  bool
	Verbose bool
	Out     io.Writer
	Log     io.Writer
	Stdin   io.Reader
	UI      *ui.UI
	Shell   shell.Shell
}

// New returns a runner writing to out.
func New(out io.Writer) *Runner {
	return &Runner{Out: out, Stdin: os.Stdin}
}

// Printf writes human-readable output.
func (r *Runner) Printf(format string, args ...any) {
	fmt.Fprintf(r.Out, format, args...)
}

func (r *Runner) ui() *ui.UI {
	if r.UI == nil {
		r.UI = ui.New(r.Out)
	}
	return r.UI
}

// Step prints a section header.
func (r *Runner) Step(format string, args ...any) {
	r.ui().Heading(fmt.Sprintf(format, args...))
}

// Command runs name with args in the current directory.
func (r *Runner) Command(ctx context.Context, name string, args ...string) error {
	return r.Run(ctx, "", nil, name, args...)
}

// Run executes a command. dir and env may be empty/nil.
func (r *Runner) Run(ctx context.Context, dir string, env []string, name string, args ...string) error {
	if r.DryRun {
		r.ui().Bulletf("would run: %s", ShellQuote(append([]string{name}, args...)...))
		return nil
	}
	if r.Verbose {
		r.ui().Dimf("+ %s", ShellQuote(append([]string{name}, args...)...))
	}

	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	if len(env) > 0 {
		cmd.Env = append(os.Environ(), env...)
	}
	cmd.Stdin = r.Stdin
	w := r.Out
	if r.Log != nil {
		w = io.MultiWriter(r.Out, r.Log)
	}
	cmd.Stdout = w
	cmd.Stderr = w
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", ShellQuote(append([]string{name}, args...)...), err)
	}
	return nil
}

// Output runs a command and returns its combined output. Queries are always
// executed, including in dry-run mode, so plans can be computed.
func (r *Runner) Output(ctx context.Context, dir string, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	if err := cmd.Run(); err != nil {
		return buf.String(), fmt.Errorf("%s: %w: %s", ShellQuote(append([]string{name}, args...)...), err, strings.TrimSpace(buf.String()))
	}
	return buf.String(), nil
}

// RunShell runs a shell snippet with the platform default shell.
func (r *Runner) RunShell(ctx context.Context, dir string, env []string, script string) error {
	return r.RunShellIn(ctx, dir, env, "", script)
}

// RunShellIn runs a shell snippet with the named shell. An empty name uses the
// runner default (or the platform default).
func (r *Runner) RunShellIn(ctx context.Context, dir string, env []string, shellName, script string) error {
	if strings.TrimSpace(script) == "" {
		return nil
	}
	sh, err := r.shell(shellName)
	if err != nil {
		return err
	}
	argv := sh.Command(script)
	return r.Run(ctx, dir, env, argv[0], argv[1:]...)
}

// OutputShell runs a shell snippet and returns its combined output.
func (r *Runner) OutputShell(ctx context.Context, dir, shellName, script string) (string, error) {
	sh, err := r.shell(shellName)
	if err != nil {
		return "", err
	}
	argv := sh.Command(script)
	return r.Output(ctx, dir, argv[0], argv[1:]...)
}

func (r *Runner) shell(name string) (shell.Shell, error) {
	if name != "" {
		return shell.Parse(name)
	}
	if r.Shell.Name != "" {
		return r.Shell, nil
	}
	return shell.Default(), nil
}

// ShellQuote renders a command line for humans.
func ShellQuote(parts ...string) string {
	quoted := make([]string, len(parts))
	for i, p := range parts {
		quoted[i] = quote(p)
	}
	return strings.Join(quoted, " ")
}

func quote(s string) string {
	if s == "" {
		return "''"
	}
	if !strings.ContainsAny(s, " \t\n'\"$`\\!*?[]#&;|<>(){}") {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// EnvMap converts a map to KEY=VALUE pairs.
func EnvMap(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	env := make([]string, 0, len(keys))
	for _, k := range keys {
		env = append(env, k+"="+m[k])
	}
	return env
}
