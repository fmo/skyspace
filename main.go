package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"

	tea "charm.land/bubbletea/v2"
)

func snapshotDir() (string, error) {
	var base string

	switch runtime.GOOS {
	case "darwin":
		dir, err := os.UserConfigDir()
		if err != nil {
			return "", err
		}
		base = dir
	case "linux":
		base = os.Getenv("XDG_DATA_HOME")
		if !filepath.IsAbs(base) {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}

			base = filepath.Join(home, ".local", "share")
		}
	default:
		return "", fmt.Errorf("unsupported OS: %s", runtime.GOOS)
	}

	return filepath.Join(base, "skyspace", "snapshots"), nil
}

func main() {
	flag.Parse()

	if flag.NArg() != 1 {
		log.Fatalf("scanRoot has to be given")
	}

	snapshotDir, err := snapshotDir()
	if err != nil {
		log.Fatalf("cant get the snapshot dir: %v", err)
	}

	if err := os.MkdirAll(snapshotDir, 0o700); err != nil {
		log.Fatalf("cant create the snapshot paths: %v", err)
	}

	scanRoot, err := filepath.Abs(flag.Arg(0))
	if err != nil {
		log.Fatalf("cant resolve directory path: %v", err)
	}

	list, err := SummarizeDirectory(scanRoot)
	if err != nil {
		log.Fatalf("cant get the summary: %v", err)
	}

	m := model{
		snapshotDir: snapshotDir,
		scanRoot:    scanRoot,
		currentDir:  scanRoot,
		list:        list,
	}

	program := tea.NewProgram(m)
	if _, err := program.Run(); err != nil {
		log.Fatalf("cant run the bubbletea")
	}
}
