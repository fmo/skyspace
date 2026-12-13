# Next task — automatic snapshot saving and comparison

Open SkySpace on `/Projects/shop` and browse into `src/`.

**Press `s` once.** SkySpace saves the entire `/Projects/shop` scan immediately and shows where the JSON went. Example on macOS:

```text
Scanned:  /Projects/shop
Saved to: /Users/fmo/Library/Application Support/SkySpace/snapshots/shop-20261203T143025Z.json
```

**Press `c` after changing a file.** SkySpace compares a fresh scan of `/Projects/shop` with its newest saved snapshot and opens the report directly:

```text
Changes since saved snapshot
Root: /Projects/shop
Saved at: 2026-12-03 14:30:25 UTC

Status  Path          Change (bytes)
grown   src/main.go              +12
```

## Implementation

1. **Save automatically.** Create a per-user snapshot folder in Application Support on macOS or under `$XDG_DATA_HOME` (default `~/.local/share`) on Linux. Use `SkySpace/snapshots/` under either location. Name each file after the scan root and UTC timestamp. If the name exists, add a unique suffix. Keep the existing atomic save. If the destination is inside the scan root, show an error before creating anything.
2. **Find the latest match.** Check candidate JSON filenames starting with the root folder name and a hyphen. Read their stored `root` and keep exact matches for the full scan root. Pick the greatest `scanned_at`. Keep older snapshots on disk.
3. **Wire up the keys.** Replace both path prompts with the actions above. If there’s no matching snapshot, stay in browsing and show `No snapshot for this folder yet. Press s to save one.` Esc from a report returns to the same folder and selection.

## Done when

- From `shop/src`, press `s` twice in one second. Two distinct files exist, and both include files from across `shop`.
- Save twice for `/Projects/shop`, then once for `/Work/shop`. Pressing `c` in `/Projects/shop/src` while browsing the first root uses its second save.
- Verify the no-snapshot message and the inside-root error. Update the README and changelog, then run `go test ./...` and `go vet ./...`.
