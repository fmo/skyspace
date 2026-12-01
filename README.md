# SkySpace

A terminal disk-space explorer built in Go with Bubble Tea. Explore directory
sizes and save file snapshots for future comparisons.

**Status:** Early development. Directory navigation and JSON snapshot saving work.
Snapshot comparisons, scan progress, and cancellation are planned.

## Why SkySpace?

Knowing that a folder uses 40 GB is helpful. Knowing that it grew by 12 GB
since yesterday tells you where to investigate.

SkySpace currently provides directory navigation and size summaries in a terminal
interface. Saved scan comparisons are the next part of that goal.

## How it works

1. Choose a directory to scan.
2. Explore its immediate files and folders, sorted by size, with a combined total.
3. Enter folders or return to their parent within the original scan root.
4. Press `s` to save a fresh snapshot of the original scan root as JSON.

Sizes are shown in raw bytes. Equal-size entries are ordered by name.
Scanning finishes before the interface opens; navigating into a folder scans it
synchronously.

## Usage

Run from the repository with Go installed:

```sh
go run . /path/to/directory
```

- Up/Down: select an entry.
- Enter: open a selected folder; files do nothing.
- Backspace: return to the parent, stopping at the original scan root.
- `s`: open the snapshot save prompt.
- `q` or Ctrl+C: quit.

To save a snapshot, press `s`, enter an output path such as
`/tmp/skyspace-snapshot.json`, and press Enter. Esc cancels; Ctrl+C quits.
The previous `--save` command mode has been removed; all actions use the interface.

Relative output paths resolve against the working directory shown in the prompt,
where you launched SkySpace. Saving always scans the entire original root, even
while browsing a subfolder. Success shows the saved path and returns to browsing;
failure keeps the path editable for retrying. Your browsed directory and selection
stay unchanged.

The output's parent directory must already exist, and the output must be outside
the scan root. A successful save replaces an existing snapshot at that path;
a failed scan or save preserves it. Temporary files are cleaned up on handled
save failures.

Saving is synchronous and may pause interaction for large scans. Each save
collects fresh file data; it does not refresh the currently displayed browser list.

Snapshots contain the absolute root, UTC completion time, and each regular file's
relative path and size, sorted by path:

```json
{
  "root": "/path/to/directory",
  "scanned_at": "2026-12-01T12:00:00Z",
  "files": [
    {"path": "a.txt", "size": 3},
    {"path": "sub/b.txt", "size": 5}
  ]
}
```

Empty scans save `"files": []`. Directories have no separate records, so empty
directories are not recorded. Snapshots cannot yet be loaded or compared.

Run the tests with `go test ./...`.

## Planned comparison example

    ~/Projects                         Current      Change

    spreadlane/node_modules             12 GB        +3 GB
    old-project/dist                     8 GB        +5 GB
    skytui/dist                          3 GB        +1 GB
    test-data                            2 GB        unchanged

    Compared with: yesterday, 18:30

The planned comparison view will let you explore directories to find the files
responsible for growth.

## First-version target

- Scan a selected directory and its descendants.
- Display file sizes and cumulative directory sizes.
- Navigate directories and sort entries by size or growth.
- Show scan progress and allow cancellation.
- Save scan snapshots locally.
- Compare snapshots for the same scan root.
- Highlight added, removed, larger, and smaller entries.
- Reveal a selected location in the system file manager.

## Planned comparison rules

- Compare entries by their path relative to the scan root.
- Show absolute size changes, such as `+250 MB` or `-1.2 GB`.
- Treat the first scan as a baseline, without inventing a change.
- Treat moved or renamed files as removed and added in the first version.
- Compare sizes and presence, not file contents: equal size does not mean
  identical content.
- Label unreadable or skipped locations so they are not mistaken for empty
  or deleted directories.
- Cancelled or incomplete scans do not replace the last completed baseline.

## Filesystem behavior

SkySpace reads your files and writes only its own scan snapshots.

Symbolic links and special files are skipped without following link targets.
Directory metadata is excluded. Reported sizes
represent file lengths; they may differ from physical disk usage because of
compression, sparse files, hard links, or filesystem features.

Files can change during scanning, so a scan is a best-effort observation,
not an atomic filesystem snapshot.

## Outside the first version

- Deleting files or emptying caches.
- Automatic cleanup.
- Duplicate-file detection.
- Content hashing.
- Continuous filesystem monitoring.
- Scheduled scans or cloud synchronization.

## Success criteria

SkySpace is useful when you can answer:

- Which directories consume the most space?
- What grew since my previous scan?
- Which new files account for that growth?
- Where should I investigate next?

All without modifying the files being inspected.

## Development approach

- Use Go and Bubble Tea.
- Start by defining a focused PLAN.md: goal, success criteria, flow,
  ownership, milestones, and verification.
- Work one small milestone at a time.
- Discuss design decisions before implementing substantial changes.
- The owner wants to write code and understand the flow; provide guidance
  and reviews rather than complete implementations unless requested.
- Start with one directory scan and size navigation. Add saved snapshots
  and comparisons afterward.
- Keep the first version read-only toward scanned files.
- Use the status and usage sections for current behavior; comparison examples
  and first-version targets describe planned features.
