package main

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
)

type Entry struct {
	name      string
	kind      string
	sizeBytes int64
}

// SummarizeDirectory lists the immediate files and folders in dir, largest first.
// Folder sizes include all regular files at every depth.
func SummarizeDirectory(dir string) ([]Entry, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return []Entry{}, err
	}

	list := make([]Entry, 0, len(entries))
	for _, entry := range entries {
		if !entry.Type().IsRegular() && !entry.Type().IsDir() {
			continue
		}
		if entry.Type().IsRegular() {
			fileInfo, err := entry.Info()
			if err != nil {
				return []Entry{}, err
			}
			list = append(list, Entry{name: entry.Name(), sizeBytes: fileInfo.Size(), kind: "file"})
			continue
		}
		total, err := DirectorySize(filepath.Join(dir, entry.Name()))
		if err != nil {
			return []Entry{}, err
		}
		list = append(list, Entry{name: entry.Name(), sizeBytes: total, kind: "folder"})
	}

	slices.SortFunc(list, func(x, y Entry) int {
		if order := cmp.Compare(y.sizeBytes, x.sizeBytes); order != 0 {
			return order
		}
		return cmp.Compare(x.name, y.name)
	})

	return list, nil
}
