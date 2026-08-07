package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsELFOnTestBinary(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Skip("no executable path")
	}
	if !isELF(exe) {
		t.Skip("test binary is not ELF on this platform")
	}
	if _, err := needed(exe); err != nil {
		t.Fatalf("needed: %v", err)
	}
}

func TestResolveFindsLibrary(t *testing.T) {
	dir := t.TempDir()
	lib := filepath.Join(dir, "libdemo.so.1")
	if err := os.WriteFile(lib, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := resolve("libdemo.so.1", []string{dir}); got != lib {
		t.Fatalf("resolve = %q, want %q", got, lib)
	}
	if got := resolve("libnope.so", []string{dir}); got != "" {
		t.Fatalf("resolve missing = %q", got)
	}
}

func TestFilterMissing(t *testing.T) {
	deps := []Dep{{Lib: "a", Found: true}, {Lib: "b", Found: false}}
	got := FilterMissing(deps, true)
	if len(got) != 1 || got[0].Lib != "b" {
		t.Fatalf("unexpected filter result: %+v", got)
	}
	if len(FilterMissing(deps, false)) != 2 {
		t.Fatal("filter should be a no-op when disabled")
	}
}

func TestSummarize(t *testing.T) {
	deps := []Dep{
		{Binary: "bin/a", Found: true},
		{Binary: "bin/a", Found: false},
		{Binary: "bin/b", Found: true},
	}
	sum := Summarize(deps)
	if sum.Binaries != 2 || sum.Links != 3 || sum.Missing != 1 {
		t.Fatalf("summary = %+v", sum)
	}
}

func TestScanSkipsNonELF(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("hello"), 0o755); err != nil {
		t.Fatal(err)
	}
	deps, problems := Scan(Options{Root: dir, Search: []string{dir}, IncludeAll: true})
	if len(deps) != 0 || len(problems) != 0 {
		t.Fatalf("deps=%v problems=%v", deps, problems)
	}
}

func TestRunRequiresRoot(t *testing.T) {
	devnull, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer devnull.Close()
	if code := run(nil, devnull, devnull); code != 2 {
		t.Fatalf("run without root = %d, want 2", code)
	}
}
