# Next task: save a scan snapshot

**Status:** Complete. Recorded under Unreleased in CHANGELOG.md.

## Goal

Save the paths and sizes from one completed scan as JSON, ready for a later
snapshot comparison.

## Scope

- Add `--save <snapshot.json> <directory>` as a command mode that saves and exits
  without starting Bubble Tea. Without `--save`, preserve the existing interface.
- Accept an explicit output path; require its parent directory to exist and keep
  the snapshot outside the scan root so future scans do not count it.
- Record the absolute, clean scan root, completion time in UTC, and each regular
  file's path relative to the root and length in bytes.
- Include nested files and zero-byte files. Skip symlinks, special files, and
  directory metadata as before. Sort records by relative path ascending.
- Finish scanning successfully before writing. A scan or save failure exits nonzero
  with a useful error and does not print a success message.
- Write through a temporary file beside the destination, replacing the destination
  only once writing succeeds. Preserve any previous snapshot if scanning or writing
  fails, and clean up temporary files on handled failures.
- On success, print the saved snapshot path.

No loading snapshots into the interface, comparisons, automatic baseline selection,
progress, cancellation, or directory records in this task.

## Data

A snapshot has `root`, `scanned_at`, and `files`. Each file has `path` and `size`.
Use an empty JSON array for `files` when the scan contains no regular files.
Use slash-separated relative paths in JSON, such as `sub/b.txt`.

## Flow

Parse arguments → normalize paths → validate destination → collect file records
→ build snapshot → encode and save safely → print destination.
Keep file collection, saving, and command-line handling separate for testing.

## Ownership

You write the code. Codex provides guidance and reviews unless asked to implement.

## Steps

1. Define the snapshot data and collect relative paths and sizes recursively.
2. Add JSON saving and wire the `--save` command mode.
3. Test collection and failure behavior, then verify the command on a small fixture.

## Done when

- A root with `a.txt` (3 bytes), `sub/b.txt` (5), and `zero.txt` (0) saves exactly
  those three relative paths and sizes in name order, with the absolute root and
  a valid UTC completion timestamp.
- An empty root saves `files: []`; symlinks and special files add no records.
- An output inside the scan root is rejected before writing.
- A missing root, file root, or unreadable descendant produces an error without
  creating or replacing a snapshot.
- A save failure returns an error, preserves an existing snapshot, and leaves no
  temporary files after the error is handled.
- Existing tests and focused snapshot tests pass with `go test ./...`.
- `go run . --save /tmp/skyspace-snapshot.json <fixture-directory>` saves valid JSON
  and exits; `go run . <fixture-directory>` still opens the existing interface.

Stop here; loading and comparing snapshots is the next separate task.
