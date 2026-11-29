package helpdoc

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/pflag"

	"github.com/titpetric/atkins/colors"
	"github.com/titpetric/atkins/markdown"
)

// Write renders the whole help document to w.
func Write(w io.Writer, opts *Options) error {
	name := opts.Name
	if name == "" {
		name = "atkins"
	}

	var buf bytes.Buffer
	d := &document{w: &buf, color: opts.Color}

	d.heading(1, name)
	if opts.Version != "" {
		d.text(opts.Version)
	}
	d.raw(fmt.Sprintf("```\nUsage: %s [flags] [job...]\n       %s <command> [flags]\n```", name, name))
	d.gap()
	d.text(fmt.Sprintf(
		"A job is a name from atkins.yml. Several may be named at once. With none, %s runs the job called `default`. `%s -l` lists them.",
		name, name))

	d.commands(opts.Commands)
	d.flags(opts.Commands)

	d.heading(2, "atkins.yml")
	d.raw(Schema())

	// Every table above is plain GFM: markdown.Render redraws
	// them as bordered ANSI tables for a terminal, and leaves the
	// document as markdown for a file or a pipe.
	_, err := io.WriteString(w, markdown.Render(buf.String(), opts.Color))
	return err
}

// document writes the help sections to one writer.
type document struct {
	w       io.Writer
	color   bool
	started bool
	blank   bool
}

// gap writes the blank line between two blocks, once.
func (d *document) gap() {
	if d.started && !d.blank {
		fmt.Fprintln(d.w)
	}
	d.blank = true
}

// heading writes a markdown heading, coloured for a terminal.
func (d *document) heading(level int, text string) {
	line := strings.Repeat("#", level) + " " + text
	if d.color {
		switch level {
		case 1:
			line = colors.BrightCyan(line)
		default:
			line = colors.BrightWhite(line)
		}
	}

	d.gap()
	d.started = true

	fmt.Fprintf(d.w, "%s\n\n", line)
	d.blank = true
}

// text writes one paragraph.
func (d *document) text(text string) {
	fmt.Fprintf(d.w, "%s\n\n", text)
	d.started = true
	d.blank = true
}

// raw writes a block that is already markdown.
func (d *document) raw(text string) {
	fmt.Fprintf(d.w, "%s\n", strings.TrimSpace(text))
	d.started = true
	d.blank = false
}

// commands writes the subcommand table.
func (d *document) commands(commands []Command) {
	if len(commands) == 0 {
		return
	}

	d.heading(2, "Commands")

	t := newTable(d.w, "Command", "What it does")
	for _, command := range commands {
		title := command.Title
		if command.Default {
			title += " (the default; the word is optional)"
		}
		t.row("`"+command.Name+"`", title)
	}
	t.flush()
	d.blank = false
}

// flags writes a flag table for each command that takes flags.
func (d *document) flags(commands []Command) {
	for _, command := range commands {
		if command.Flags == nil || !command.Flags.HasFlags() {
			continue
		}

		if command.Default {
			d.heading(2, "Flags")
		} else {
			d.heading(2, "Flags for "+command.Name)
		}

		t := newTable(d.w, "Flag", "Default", "What it does")
		command.Flags.VisitAll(func(f *pflag.Flag) {
			name := "--" + f.Name
			if f.Shorthand != "" {
				name = "-" + f.Shorthand + ", " + name
			}

			value := f.DefValue
			switch value {
			case "", "false", "0", "0s", "[]":
				value = ""
			default:
				value = "`" + value + "`"
			}

			t.row("`"+name+"`", value, f.Usage)
		})
		t.flush()
		d.blank = false
	}
}
