package main

import (
	"io"
	"os"
	"strings"

	"github.com/spf13/pflag"
	"golang.org/x/term"

	"github.com/titpetric/atkins/helpdoc"
)

// HelpRequested reports whether a command line requests the help
// document and no run.
//
// A -h or --help that is the value of a string flag is a flag value:
// `atkins -x "--help"` runs a prompt. The flag set says which flags take
// a value, and HelpRequested reads the arguments by the same rules pflag
// parses by. Everything after a bare -- is an argument.
func HelpRequested(flags *pflag.FlagSet, args []string) bool {
	for index := 0; index < len(args); index++ {
		arg := args[index]

		switch {
		case arg == "--":
			return false
		case arg == "-h", arg == "--help":
			return true
		case takesValue(flags, arg):
			index++
		}
	}

	return false
}

// takesValue reports whether an argument names a flag that consumes the
// argument after it. A flag written as --name=value carries its own.
func takesValue(flags *pflag.FlagSet, arg string) bool {
	if flags == nil || len(arg) < 2 || arg[0] != '-' {
		return false
	}
	if strings.Contains(arg, "=") {
		return false
	}

	if arg[1] == '-' {
		flag := flags.Lookup(arg[2:])
		return flag != nil && flag.Value.Type() != "bool"
	}

	// A non-boolean shorthand takes the rest of the cluster, or the next argument.
	shorthands := arg[1:]
	for i := 0; i < len(shorthands); i++ {
		flag := flags.ShorthandLookup(shorthands[i : i+1])
		if flag == nil {
			return false
		}
		if flag.Value.Type() == "bool" {
			continue
		}
		return i == len(shorthands)-1
	}
	return false
}

// HelpFlags returns one flag set carrying every flag atkins defines.
// Help detection has to tell which of them take a value.
func HelpFlags() *pflag.FlagSet {
	flags := pflag.NewFlagSet("atkins", pflag.ContinueOnError)
	NewOptions().Bind(flags)
	return flags
}

// WriteHelp renders `atkins --help` to a writer.
func WriteHelp(w io.Writer) error {
	pipelineFlags := pflag.NewFlagSet("run", pflag.ContinueOnError)
	NewOptions().Bind(pipelineFlags)

	return helpdoc.Write(w, &helpdoc.Options{
		Name:    "atkins",
		Version: "Version " + Version + ", commit " + Commit + ".",
		Commands: []helpdoc.Command{
			{Name: "run", Title: "Run jobs from a pipeline file", Default: true, Flags: pipelineFlags},
		},
		Color: isTerminal(w),
	})
}

// isTerminal reports whether a writer is a terminal. A help document on
// its way to a file or a pipe stays plain markdown.
func isTerminal(w io.Writer) bool {
	file, ok := w.(*os.File)
	return ok && term.IsTerminal(int(file.Fd()))
}
