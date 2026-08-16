# doc-diff

A dependency-free line-diff / patch / unified-render toolkit and CLI.

- `internal/diff`   — minimal edit script via longest common subsequence
- `internal/patch`  — apply an edit script (round-trips `Diff(a,b)` back to `b`)
- `internal/format` — render a unified-diff view with context windows

## Usage

```bash
# diff two files to stdout
doc-diff -old a.txt -new b.txt

# diff from stdin (one doc per arg is not supported; use files)
doc-diff -old old.md -new new.md -ctx 2
```

Bad input (missing `-old`/`-new`, unreadable file) exits non-zero with a clear
message — it never panics.
