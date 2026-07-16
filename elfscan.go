package main

import (
	"debug/elf"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Dep is a single DT_NEEDED edge found in one binary.
type Dep struct {
	Binary string `json:"binary"`
	Lib    string `json:"lib"`
	Found  bool   `json:"found"`
	Path   string `json:"path,omitempty"`
}

// errNotELF marks files that are not ELF objects.
var errNotELF = errors.New("not an elf file")

// isELF reports whether the first four bytes carry the ELF magic.
func isELF(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	var magic [4]byte
	if _, err := f.Read(magic[:]); err != nil {
		return false
	}
	return magic[0] == 0x7f && magic[1] == 'E' && magic[2] == 'L' && magic[3] == 'F'
}

// needed returns the sorted DT_NEEDED names for one ELF file.
func needed(path string) ([]string, error) {
	f, err := elf.Open(path)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	defer f.Close()
	libs, err := f.ImportedLibraries()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	sort.Strings(libs)
	return libs, nil
}

// resolve looks the library up in the search directories.
func resolve(lib string, dirs []string) string {
	for _, dir := range dirs {
		cand := filepath.Join(dir, lib)
		if info, err := os.Stat(cand); err == nil && !info.IsDir() {
			return cand
		}
	}
	return ""
}

// Options controls the tree walk.
type Options struct {
	Root       string
	Search     []string
	IncludeAll bool
}

// Scan walks root and returns every dependency edge it finds.
func Scan(opts Options) ([]Dep, []error) {
	var deps []Dep
	var problems []error
	walkErr := filepath.WalkDir(opts.Root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			problems = append(problems, err)
			return nil
		}
		if entry.IsDir() || !entry.Type().IsRegular() {
			return nil
		}
		if !opts.IncludeAll && !looksRunnable(path) {
			return nil
		}
		if !isELF(path) {
			return nil
		}
		libs, err := needed(path)
		if err != nil {
			problems = append(problems, err)
			return nil
		}
		for _, lib := range libs {
			found := resolve(lib, opts.Search)
			deps = append(deps, Dep{Binary: path, Lib: lib, Found: found != "", Path: found})
		}
		return nil
	})
	if walkErr != nil {
		problems = append(problems, walkErr)
	}
	sort.Slice(deps, func(i, j int) bool {
		if deps[i].Binary != deps[j].Binary {
			return deps[i].Binary < deps[j].Binary
		}
		return deps[i].Lib < deps[j].Lib
	})
	return deps, problems
}

// looksRunnable skips obvious non-executables to keep the walk cheap.
func looksRunnable(path string) bool {
	if strings.HasSuffix(path, ".so") || strings.Contains(path, ".so.") {
		return true
	}
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.Mode().Perm()&0o111 != 0
}
