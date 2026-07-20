package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

// searchPaths collects repeatable --search values.
type searchPaths []string

func (s *searchPaths) String() string { return strings.Join(*s, ",") }

func (s *searchPaths) Set(v string) error {
	for _, part := range strings.Split(v, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		*s = append(*s, part)
	}
	return nil
}

// defaults returns the usual loader search path for the host.
func defaults() []string {
	out := []string{"/lib", "/usr/lib", "/lib64", "/usr/lib64", "/usr/local/lib"}
	for _, env := range []string{"LD_LIBRARY_PATH", "DYLD_LIBRARY_PATH"} {
		for _, dir := range strings.Split(os.Getenv(env), ":") {
			if dir != "" {
				out = append(out, dir)
			}
		}
	}
	return out
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run parses arguments and returns the process exit code.
func run(args []string, stdout, stderr *os.File) int {
	flags := flag.NewFlagSet("sysdeps", flag.ContinueOnError)
	flags.SetOutput(stderr)
	missingOnly := flags.Bool("missing-only", false, "report only libraries that were not found")
	asJSON := flags.Bool("json", false, "emit JSON instead of a table")
	includeAll := flags.Bool("all-files", false, "inspect every regular file, not just executables")
	strict := flags.Bool("strict", false, "exit 1 when any library is missing")
	var search searchPaths
	flags.Var(&search, "search", "extra library directories, comma separated")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	rest := flags.Args()
	if len(rest) != 1 {
		fmt.Fprintln(stderr, "usage: sysdeps [flags] <root>")
		return 2
	}
	dirs := append(defaults(), search...)
	deps, problems := Scan(Options{Root: rest[0], Search: dirs, IncludeAll: *includeAll})
	for _, p := range problems {
		fmt.Fprintf(stderr, "warn: %v\n", p)
	}
	deps = FilterMissing(deps, *missingOnly)
	sum := Summarize(deps)
	if *asJSON {
		if err := WriteJSON(stdout, deps, sum); err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
	} else if err := WriteText(stdout, deps, rest[0]); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	if *strict && sum.Missing > 0 {
		return 1
	}
	return 0
}
