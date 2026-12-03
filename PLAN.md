# Next task: compare with a saved snapshot

**Status:** Ready to start.
**Branch:** `feat/snapshot-comparison`

## End result

Launch as usual: `go run . <directory>`.

### 1. Browse

```text
SkySpace
Directory: /Users/fmo/Projects/test

  Name       Type      Bytes
> sub        folder       12
  a.txt      file          3

Total: 15 bytes

↑/↓ select • Enter open • Backspace parent • s save • c compare • q quit
```

The row cursor selects files/folders as before. Press `c` to open the comparison
prompt; the selected folder does not determine which snapshot is used.

### 2. Choose a snapshot by path

```text
Compare snapshot
Snapshot path: /tmp/before.json

Relative paths start at: /Users/fmo/Projects
Enter compare • Esc cancel • Ctrl+C quit
```

The text cursor is in the path input. There is no snapshot list or picker in this
task. You may have several saved JSON files; enter the path of one to compare.
Esc returns to browsing without comparing.

### 3. Read the comparison

Enter loads that snapshot, freshly scans the original root, and opens a report:

```text
Changes since saved snapshot
Root: /Users/fmo/Projects/test
Compared with: /tmp/before.json
Saved at: 2026-12-01 12:00 UTC

Status    Path              Change (bytes)
removed   gone.txt                     -5
added     new.txt                      +4
grown     sub/grow.txt                 +5
shrunk    sub/shrink.txt               -7
added     zero.txt                      0

Esc back to browsing • q/Ctrl+C quit
```

The report has no row selection in this task. Unchanged files are omitted. If
nothing changed, show `No changes since this snapshot.` Esc returns to the same
browsed directory and selection. Press `c` again to choose another snapshot.

## Rules

- Compare the saved snapshot against a fresh scan of the **original root**,
  even when `c` is pressed inside a subfolder.
- Require matching absolute, clean roots. A different-root snapshot is an error.
- Match files by relative path; sort results by path ascending.
- Added: path exists only now. Removed: path existed only before.
  Grown/shrunk: path exists in both, but its size changed.
- Change = current bytes minus previous bytes. Zero-byte additions/removals still
  appear; equal-size files are unchanged. Renames count as removed plus added.
- Comparing never modifies a snapshot or the browser's entries and selection.
- On failure, keep the path prompt editable and show the error. Esc cancels;
  retrying successfully clears the error. Ctrl+C quits from any state.
- Use synchronous scanning. No new flags, scrolling, folder deltas, or background work.

## Implementation: three small checkpoints

1. **Load a snapshot — `snapshot.go`, `snapshot_test.go`.**
   Read JSON into the existing snapshot format. Reject unreadable/malformed files,
   missing required fields, invalid timestamps, negative/missing sizes, duplicate
   paths, and absolute or escaping file paths. Accept an empty `files` array.
   Return errors to the caller; do not log or update the UI here.

2. **Compare records — new `comparison.go`, `comparison_test.go`.**
   Define a change record: path, status, before size, after size, signed delta.
   Write a pure function taking before/after file records. Use maps keyed by path
   and check presence separately from size, then sort changes by path.
   Test all four statuses, unchanged omission, zero-byte files, and empty inputs.

3. **Connect the TUI — `model.go`, `view.go`, new `model_compare_test.go`.**
   Add comparison-prompt and results states. Reuse the Bubbles input pattern from
   saving: `c` opens, Enter submits, Esc cancels. Resolve relative input against
   the displayed working directory. Load and check the baseline root before calling
   `CollectFiles(m.mainDir, m.mainDir)`. Show the report above and preserve browser
   state. In the prompt, letters are input; in results, Esc returns and q quits.
   Keep existing saving/navigation working and add `c compare` to browsing controls.

## Done when

- Save a baseline, then add a 4-byte file, remove a 5-byte file, grow one by 5 bytes,
  shrink one by 7 bytes, and add a zero-byte file. Comparing shows exactly those
  five changes with correct signs, even when launched from a browsed subfolder.
- Comparing an unchanged scan shows the no-changes message.
- Tests cover bad input, root mismatch, retry, cancellation, and preserved browser
  state. `go test ./...` and `go vet ./...` pass.
- Manually verify the prompt, report, Esc return, saving, and quitting.
- Update README and Unreleased changelog after the feature works.

You write the code; Codex provides guidance and reviews unless asked to implement.
Start with checkpoint 1; no UI changes are needed until checkpoint 3.
