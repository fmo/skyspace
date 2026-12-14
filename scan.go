package main

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

// CollectFiles returns regular files under scanRoot, sorted by relative path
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

	if err := walkRegularFiles(currentDir, func(path string, size int64) error {
		rel, err := filepath.Rel(scanRoot, path)
		if err != nil {
			return err
		}

		files = append(files, file{Path: filepath.ToSlash(rel), Size: size})

		return nil
	}); err != nil {
		return nil, err
	}

	return files, nil
}

func DirectorySize(currentDir string) (int64, error) {
	var total int64

	if err := walkRegularFiles(currentDir, func(_ string, size int64) error {
		total += size
		return nil
	}); err != nil {
		return 0, err
	}

	return total, nil
}

func walkRegularFiles(dir string, visit func(path string, size int64) error) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		path := filepath.Join(dir, entry.Name())
		if entry.IsDir() {
			if err := walkRegularFiles(path, visit); err != nil {
				return err
			}
			continue
		}
		if !entry.Type().IsRegular() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return fmt.Errorf("read file info for %s: %w", path, err)
		}
		if err := visit(path, info.Size()); err != nil {
			return err
		}
	}

	return nil
}
