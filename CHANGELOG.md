# Changelog

## Unreleased

## v0.2.0

### Changed

- Press `s` to save a timestamped JSON snapshot of the original scan root in
  your snapshot directory. The browser shows the saved path. Saves within the
  same second get numbered suffixes so you can keep each snapshot.
- Press `c` to compare a fresh scan with the newest snapshot for the same full
  scan path, even while browsing a subfolder. If no snapshot matches, the
  browser shows how to save one.

## v0.1.0

### Added

- Compare a saved snapshot with a fresh scan of the original root using `c` in
  the terminal interface, with an editable path prompt and retryable errors.
- Validate loaded snapshot fields, timestamps, relative paths, sizes, and
  duplicates; require the snapshot root to match the current scan root.
- Comparison report with the saved snapshot path and timestamp, added/removed/
  grown/shrunk files, and signed byte changes sorted by relative path.
- Omit unchanged files, retain zero-byte additions/removals, and show an empty
  report message when nothing changed. Esc restores the previous browser state.
- Tests for snapshot loading, comparison rules, submission failure/retry, and
  report controls and browser-state preservation.
- Save a fresh snapshot of the original scan root from the terminal interface
  with `s`, a Bubbles path input, Enter to save, and Esc to cancel.
- Save success and error messages preserve the current browser state; failed
  saves keep the destination editable for retrying.
- Relative snapshot paths resolve against the working directory displayed in
  the prompt. Input supports cursor editing, Unicode, and paste.
- Tests for prompt routing, cancellation, saving from a subfolder, repeated saves,
  state preservation, and failure recovery.
- Snapshots contain the absolute root, UTC completion timestamp, and sorted
  relative paths and byte sizes for regular files, including zero-byte files.
- Save snapshots outside the scan root through a temporary file, preserving
  previous snapshots on save failure and cleaning up temporary files.
- Snapshot tests for JSON contents, empty scans, excluded symlinks, output-path
  validation, failure preservation, and temporary-file cleanup.
- Enter selected folders and return with Backspace, staying within the original
  scan root even when launched with a relative path.
- Navigation errors preserve the current view and appear alongside the list;
  successful navigation clears errors and resets selection.
- Navigation controls hint and tests for nested and empty folders, file entries,
  root boundaries, selection reset, and failure recovery.
- Bubble Tea interface with arrow-key selection and `q`/Ctrl+C to quit.
- Directory heading, entry kinds and byte sizes, combined total, controls hint,
  and an empty-state message.
- Tests for selection movement, first/last-row boundaries, and arrow keys on
  an empty list.
- List immediate files and folders by size descending, with names ascending
  for equal sizes, and print their combined total in bytes.
- Structured entry summaries containing name, kind, and byte count, with tests
  for size sorting and name tie-breaking.
- Go command to recursively total regular-file bytes beneath a directory.
- Skip symbolic links, special files, and directory metadata.
- Report scan failures without printing a partial total.
- Tests for nested and sibling folders, empty directories, external symlinks,
  missing paths, and a file supplied as the scan root.

### Removed

- Standalone `--save` command mode; launch with one directory argument and save
  inside the terminal interface.
