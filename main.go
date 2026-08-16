package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"doc-diff/internal/diff"
	"doc-diff/internal/format"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "doc-diff:", err)
		os.Exit(2)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("doc-diff", flag.ContinueOnError)
	oldPath := fs.String("old", "", "path to the original document")
	newPath := fs.String("new", "", "path to the new document")
	ctx := fs.Int("ctx", 3, "context lines around changes")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *oldPath == "" || *newPath == "" {
		return fmt.Errorf("both -old and -new are required")
	}
	oldText, err := os.ReadFile(*oldPath)
	if err != nil {
		return fmt.Errorf("read old: %w", err)
	}
	newText, err := os.ReadFile(*newPath)
	if err != nil {
		return fmt.Errorf("read new: %w", err)
	}
	a := splitLines(string(oldText))
	b := splitLines(string(newText))
	edits := diff.Diff(a, b)
	out, err := format.RenderUnified(edits, *ctx)
	if err != nil {
		return fmt.Errorf("render: %w", err)
	}
	fmt.Print(out)
	return nil
}

func splitLines(s string) []string {
	s = strings.TrimRight(s, "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}
