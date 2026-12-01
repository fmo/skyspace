package main

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

// CollectFiles returns regular-file records sorted by path relative to base.
func CollectFiles(base, dir string) ([]file, error) {
	files, err := ScanFiles(base, dir)
	if err != nil {
		return nil, err
	}
	slices.SortFunc(files, func(a, b file) int {
		return cmp.Compare(a.Path, b.Path)
	})
	return files, nil
}

func ScanFiles(base, currentDir string) ([]file, error) {
	files := []file{}

	entries, err := os.ReadDir(currentDir)
	if err != nil {
		return files, err
	}

	for _, entry := range entries {
		if !entry.Type().IsRegular() && !entry.IsDir() {
			continue
		}
		if entry.IsDir() {
			childDir := filepath.Join(currentDir, entry.Name())
			resp, err := ScanFiles(base, childDir)
			if err != nil {
				return files, err
			}
			files = append(files, resp...)
			continue
		}
		fileInfo, err := entry.Info()
		if err != nil {
			return files, fmt.Errorf("cant get the file info: %w", err)
		}
		rel, err := filepath.Rel(base, currentDir)
		if err != nil {
			return files, err
		}
		files = append(files, file{Path: filepath.ToSlash(filepath.Join(rel, fileInfo.Name())), Size: fileInfo.Size()})
	}

	return files, nil
}

func Scan(currentDir string) (int64, error) {
	var totalSize int64

	entries, err := os.ReadDir(currentDir)
	if err != nil {
		return 0, err
	}

	for _, entry := range entries {
		if !entry.Type().IsRegular() && !entry.IsDir() {
			continue
		}
		if entry.IsDir() {
			childDir := filepath.Join(currentDir, entry.Name())
			subTotalSize, err := Scan(childDir)
			if err != nil {
				return 0, err
			}
			totalSize += subTotalSize
			continue
		}
		fileInfo, err := entry.Info()
		if err != nil {
			return 0, fmt.Errorf("cant get the file info: %w", err)
		}
		totalSize += fileInfo.Size()
	}

	return totalSize, nil
}
