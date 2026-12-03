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

1. Press `s`, enter a JSON path outside the scanned folder, and press Enter. The parent folder must already exist.
2. Later, open SkySpace on the same scan root. Press `c`, enter the saved path, and press Enter.
3. Review the changed files and their size differences in bytes. Press Esc to return to browsing.

Saving and comparing always scan the entire original root, even when you're browsing a subfolder. Relative snapshot paths start in the working directory shown in the prompt.

See the [changelog](CHANGELOG.md) for release details.
