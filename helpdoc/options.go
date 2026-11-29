package helpdoc

// Options is what Write renders.
type Options struct {
	// Name is the executable name in the usage line.
	Name string

	// Version prints under the usage line, empty to leave it out.
	Version string

	// Commands are the subcommands, the default one first.
	Commands []Command

	// Color turns on ANSI colour for headings. Callers set it from a
	// terminal check on the writer. A redirected help document is
	// plain markdown.
	Color bool
}
