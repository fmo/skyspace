# SkySpace

SkySpace is a terminal disk-space explorer. Browse folders by size, save a snapshot, and compare it later to see which files grew, shrank, appeared, or disappeared.

## Getting started

Download the binary for your platform from the [GitHub releases](https://github.com/fmo/skyspace/releases). For example, on an Apple Silicon Mac, run the following from your download directory.

```sh
chmod +x skyspace-darwin-arm64
./skyspace-darwin-arm64 ~/Downloads
```

To run from a source checkout with Go installed, use `go run . /path/to/directory`.

## Browsing

Use ↑ and ↓ to select an entry, Enter to open a folder, and Backspace to go up. Press `q` to quit.

Entries are sorted largest first. Folder sizes add up the lengths of regular files in bytes. SkySpace skips symbolic links and special files.

## Comparing snapshots

1. Press `s` to save a timestamped JSON snapshot. SkySpace shows the saved file’s path.
2. After files change, press `c` to compare a fresh scan with the newest snapshot for that exact scan root.
3. Review the changes in bytes. Press Esc to return to browsing.

Both keys use the folder you opened SkySpace with, even while you browse a subfolder. You can reopen that folder in a later session to compare again.

See the [changelog](CHANGELOG.md) for release details.
