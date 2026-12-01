package main

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
)

type Entry struct {
	entityName string
	size       int64
	entityType string
}

func SummarizeDirectory(dir string) ([]Entry, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return []Entry{}, err
	}

	result := make([]Entry, 0, len(entries))
	for _, entry := range entries {
		if !entry.Type().IsRegular() && !entry.Type().IsDir() {
			continue
		}
		if entry.Type().IsRegular() {
			fileInfo, err := entry.Info()
			if err != nil {
				return []Entry{}, err
			}
			result = append(result, Entry{entityName: entry.Name(), size: fileInfo.Size(), entityType: "file"})
			continue
		}
		total, err := Scan(filepath.Join(dir, entry.Name()))
		if err != nil {
			return []Entry{}, err
		}
		result = append(result, Entry{entityName: entry.Name(), size: total, entityType: "folder"})
	}

	slices.SortFunc(result, func(x, y Entry) int {
		if order := cmp.Compare(y.size, x.size); order != 0 {
			return order
		}
		return cmp.Compare(x.entityName, y.entityName)
	})

	return result, nil
}
