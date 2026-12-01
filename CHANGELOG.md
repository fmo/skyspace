# Changelog

## Unreleased

### Added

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
