package main

import (
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"text/tabwriter"
)

// Summary aggregates dependency counts for the footer line.
type Summary struct {
	Binaries int `json:"binaries"`
	Links    int `json:"links"`
	Missing  int `json:"missing"`
}

// FilterMissing keeps only unresolved libraries when missingOnly is set.
func FilterMissing(deps []Dep, missingOnly bool) []Dep {
	if !missingOnly {
		return deps
	}
	out := make([]Dep, 0, len(deps))
	for _, d := range deps {
		if !d.Found {
			out = append(out, d)
		}
	}
	return out
}

// Summarize counts binaries and edges after filtering.
func Summarize(deps []Dep) Summary {
	seen := make(map[string]struct{})
	sum := Summary{Links: len(deps)}
	for _, d := range deps {
		seen[d.Binary] = struct{}{}
		if !d.Found {
			sum.Missing++
		}
	}
	sum.Binaries = len(seen)
	return sum
}

// WriteText renders an aligned table of dependencies.
func WriteText(w io.Writer, deps []Dep, root string) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	if _, err := fmt.Fprintln(tw, "BINARY\tLIBRARY\tSTATUS"); err != nil {
		return err
	}
	for _, d := range deps {
		binary := d.Binary
		if rel, err := filepath.Rel(root, d.Binary); err == nil {
			binary = rel
		}
		status := "ok"
		if !d.Found {
			status = "missing"
		}
		if _, err := fmt.Fprintf(tw, "%s\t%s\t%s\n", binary, d.Lib, status); err != nil {
			return err
		}
	}
	return tw.Flush()
}

// WriteJSON renders the dependency list as indented JSON.
func WriteJSON(w io.Writer, deps []Dep, sum Summary) error {
	payload := struct {
		Dependencies []Dep   `json:"dependencies"`
		Summary      Summary `json:"summary"`
	}{Dependencies: deps, Summary: sum}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(payload)
}
