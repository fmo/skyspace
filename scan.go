package main

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

// CollectFiles returns all regular files under startDir, sorted by their paths relative to scanRoot.
func CollectFiles(scanRoot string) ([]file, error) {
	files, err := ScanFiles(scanRoot, scanRoot)
	if err != nil {
		return nil, err
	}
	slices.SortFunc(files, func(a, b file) int {
		return cmp.Compare(a.Path, b.Path)
	})
	return files, nil
}

func ScanFiles(scanRoot, currentDir string) ([]file, error) {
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
			childFiles, err := ScanFiles(scanRoot, childDir)
			if err != nil {
				return files, err
			}
			files = append(files, childFiles...)
			continue
		}
		fileInfo, err := entry.Info()
		if err != nil {
			return files, fmt.Errorf("cant get the file info: %w", err)
		}
		rel, err := filepath.Rel(scanRoot, currentDir)
		if err != nil {
			return files, err
		}
		files = append(files, file{Path: filepath.ToSlash(filepath.Join(rel, fileInfo.Name())), Size: fileInfo.Size()})
	}

	return files, nil
}

func DirectorySize(currentDir string) (int64, error) {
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
			subTotalSize, err := DirectorySize(childDir)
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
