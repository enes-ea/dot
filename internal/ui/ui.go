// Package ui renders human-readable, colorized terminal output.
package ui

import (
	"fmt"
	"io"
	"os"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
)

// UI writes styled output. Colors are automatically downsampled when the
// destination is not a terminal or when NO_COLOR is set.
type UI struct {
	Out   io.Writer
	w     *colorprofile.Writer
	plain bool
}

// Option customizes a UI.
type Option func(*UI)

// NoColor disables colors and text styling.
func NoColor(v bool) Option {
	return func(u *UI) {
		u.plain = v
	}
}

// New returns a UI writing to out.
func New(out io.Writer, opts ...Option) *UI {
	if out == nil {
		out = os.Stdout
	}
	u := &UI{Out: out, w: colorprofile.NewWriter(out, os.Environ())}
	for _, opt := range opts {
		opt(u)
	}
	return u
}

var (
	titleStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#f5bde6"))
	sectionStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#8aadf4"))
	okStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("#a6da95"))
	warnStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#eed49f"))
	errStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("#ed8796"))
	accentStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#c6a0f6"))
	dimStyle     = lipgloss.NewStyle().Faint(true)
)

func (u *UI) render(style lipgloss.Style, s string) string {
	if u.plain {
		return s
	}
	return style.Render(s)
}

// Title renders a bold, pink heading.
func (u *UI) Title(s string) string { return u.render(titleStyle, s) }

// Section renders a bold, blue section name.
func (u *UI) Section(s string) string { return u.render(sectionStyle, s) }

// Accent renders emphasized text.
func (u *UI) Accent(s string) string { return u.render(accentStyle, s) }

// Dim renders de-emphasized text.
func (u *UI) Dim(s string) string { return u.render(dimStyle, s) }

// Arrow returns a dimmed arrow.
func (u *UI) Arrow() string { return u.Dim("→") }

// Printf writes formatted output.
func (u *UI) Printf(format string, args ...any) {
	fmt.Fprintf(u.w, format, args...)
}

// Println writes a line.
func (u *UI) Println(args ...any) {
	fmt.Fprintln(u.w, args...)
}

// Heading prints a blank line followed by a section header.
func (u *UI) Heading(s string) {
	fmt.Fprintf(u.w, "\n%s\n", u.Section(s))
}

// OKf prints an indented success line.
func (u *UI) OKf(format string, args ...any) {
	u.item(okStyle.Render("✓"), format, args...)
}

// Warnf prints an indented warning line.
func (u *UI) Warnf(format string, args ...any) {
	u.item(warnStyle.Render("!"), format, args...)
}

// Errf prints an indented error line.
func (u *UI) Errf(format string, args ...any) {
	u.item(errStyle.Render("✗"), format, args...)
}

// Errorf prints a top-level error line in red.
func (u *UI) Errorf(format string, args ...any) {
	fmt.Fprintf(u.w, "%s\n", u.render(errStyle, fmt.Sprintf(format, args...)))
}

// Infof prints a plain indented line.
func (u *UI) Infof(format string, args ...any) {
	fmt.Fprintf(u.w, "  "+format+"\n", args...)
}

// Dimf prints a dimmed indented line.
func (u *UI) Dimf(format string, args ...any) {
	fmt.Fprintf(u.w, "  %s\n", u.Dim(fmt.Sprintf(format, args...)))
}

// Bulletf prints a dimmed bullet line.
func (u *UI) Bulletf(format string, args ...any) {
	u.item(u.Dim("•"), format, args...)
}

func (u *UI) item(mark, format string, args ...any) {
	fmt.Fprintf(u.w, "  %s %s\n", mark, fmt.Sprintf(format, args...))
}

// Success prints a summary line in green.
func (u *UI) Success(s string) {
	fmt.Fprintln(u.w, u.render(okStyle, s))
}
