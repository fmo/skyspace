# Next task: save snapshots inside the terminal interface

**Status:** Complete. Recorded under Unreleased in CHANGELOG.md.

## Goal

Use one launch command, `go run . <directory>`, and save snapshots from inside
the explorer: `s` → enter destination → save or cancel.

## Scope

- Remove the existing `--save` command mode. Do not add a `--snapshot` flag.
- Press `s` while browsing to open a text input for the snapshot output path.
- Enter submits the path; Esc cancels and returns to browsing without writing.
- While the prompt is open, route typing and editing to the input rather than
  browser shortcuts. Ctrl+C still quits; `q` is ordinary text in the prompt.
- Resolve relative output paths against the process's working directory, not the
  currently browsed folder. Show that working directory beside the prompt.
- Reject an empty path with a useful message and keep the prompt open.
- Save a fresh snapshot of the original scan root, even when browsing a subfolder.
- Reuse the existing collection, destination validation, and safe-saving functions.
- After success, close the prompt and show the saved path alongside the list.
- After failure, keep the prompt and entered path available for correction, and
  show the error. A later success clears it; Esc dismisses it without writing.
- Preserve the browsed directory, entries, and selection throughout this flow.
- Show `s save snapshot` in browsing controls and Enter/Esc controls in the prompt.

Use synchronous collection and saving for this iteration. Large scans may pause
interaction. No background work, progress, cancellation of an active save,
automatic saving, destination history, or snapshot comparisons. Existing save
semantics still apply: a successful save replaces a snapshot at the chosen path;
a failed scan or save preserves it.

## Flow

Launch explorer → press `s` → edit output path → Enter validates, collects the
original root, and saves → show outcome; Esc returns to browsing without saving.
Keep the save operation separate from rendering so it can be tested directly.

## Ownership

You write the code. Codex provides guidance and reviews unless asked to implement.

## Steps

1. Simplify startup to one directory argument and add browsing/save-prompt states.
2. Implement path input, submit/cancel, and outcome messages using existing saving.
3. Add focused tests and verify the interaction on a small fixture.

## Done when

- `go run . <fixture-directory>` opens the explorer; `--save` is no longer supported.
- `s` opens a usable path input; typing `q` or `s` edits the path without triggering
  browsing shortcuts, and Ctrl+C still exits.
- Esc cancels without writing or changing the current browser state.
- Empty input shows an error; corrected input can be submitted.
- From a nested folder, submitting a valid destination saves the entire original
  root with relative file paths, sizes, and a fresh UTC completion timestamp.
- Relative destinations resolve against the working directory shown in the prompt.
- Success closes the prompt, displays the saved path, and preserves selection.
- A failed save preserves any previous snapshot and leaves the path editable;
  correcting it and retrying succeeds and clears the error.
- Changing a fixture file and saving again updates the snapshot.
- Existing scan, navigation, and snapshot tests still pass. Focused tests cover
  prompt routing, cancellation, saving from a subfolder, and failure recovery.
- `go test ./...` passes; manually verify saving, continued navigation, and quitting.

Stop here; comparing saved snapshots is a separate task.
