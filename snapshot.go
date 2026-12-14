package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type file struct {
	Path string `json:"path"`
	Size int64  `json:"size"`
}

type snapshot struct {
	Root      string    `json:"root"`
	ScannedAt time.Time `json:"scanned_at"`
	Files     []file    `json:"files"`
}

func nextSnapshotPath(snapshotDir, scanRootName string) (string, error) {
	snapshotStem := fmt.Sprintf("%s-%s", scanRootName, time.Now().UTC().Format("20060102T150405Z"))

	var filename string

	for suffixNum := 0; ; suffixNum++ {
		filename = snapshotStem + ".json"
		if suffixNum > 0 {
			filename = fmt.Sprintf("%s-%d.json", snapshotStem, suffixNum)
		}

		_, err := os.Stat(filepath.Join(snapshotDir, filename))
		if errors.Is(err, os.ErrNotExist) {
			return filepath.Join(snapshotDir, filename), nil
		}
		if err != nil {
			return "", fmt.Errorf("check snapshot path: %w", err)
		}
	}
}

func saveSnapshot(outputPath, scanDir string, data snapshot) error {
	outputPath, err := filepath.Abs(outputPath)
	if err != nil {
		return fmt.Errorf("cant get the absoulute path for the saving directory: %w", err)
	}

	parentDir, err := parentExist(outputPath)
	if err != nil {
		return fmt.Errorf("parent directory should exist: %w", err)
	}

	outside, err := isOutside(parentDir, scanDir)
	if err != nil {
		return fmt.Errorf("cant check if the directory is outside of scan dir: %w", err)
	}
	if !outside {
		return fmt.Errorf("saving directory should be outside the scanning dir, outputpath: %s", outputPath)
	}

	tempFile, err := os.CreateTemp(parentDir, "snapshot-*.json")
	if err != nil {
		return fmt.Errorf("cant create the file: %w", err)
	}
	defer tempFile.Close()
	defer os.Remove(tempFile.Name())

	jsonEncoder := json.NewEncoder(tempFile)
	if err := jsonEncoder.Encode(&data); err != nil {
		return fmt.Errorf("cant encode summary: %w", err)
	}

	if err := tempFile.Close(); err != nil {
		return fmt.Errorf("cant close the tmp file: %w", err)
	}

	if err := os.Rename(tempFile.Name(), outputPath); err != nil {
		return fmt.Errorf("cant rename the snapshot: %w", err)
	}

	return nil
}

func isOutside(outputPath, scanDir string) (bool, error) {
	rel, err := filepath.Rel(scanDir, outputPath)
	if err != nil {
		return false, fmt.Errorf("cant get the rel of the directories: %w", err)
	}

	if rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return false, nil
	}

	return true, nil
}

func parentExist(path string) (string, error) {
	parentDir := filepath.Dir(path)

	parentInfo, err := os.Stat(parentDir)
	if err != nil {
		return "", err
	}

	if !parentInfo.IsDir() {
		return "", fmt.Errorf("parent has to be a directory")
	}

	return parentDir, nil
}

func latestSnapshotForRoot(snapshotDir, scanRoot string) (*snapshot, string, error) {
	entries, err := os.ReadDir(snapshotDir)
	if err != nil {
		return nil, "", fmt.Errorf("read snapshot directory: %w", err)
	}

	prefix := filepath.Base(scanRoot) + "-"
	var latest *snapshot
	var latestPath string
	var readErr error
	for _, entry := range entries {
		name := entry.Name()
		if !entry.Type().IsRegular() || !strings.HasPrefix(name, prefix) || filepath.Ext(name) != ".json" {
			continue
		}
		path := filepath.Join(snapshotDir, name)
		ss, err := getSnapshotJSON(path)
		if err != nil {
			readErr = fmt.Errorf("load %s: %w", name, err)
			continue
		}
		if ss.Root != scanRoot {
			continue
		}
		if latest == nil || ss.ScannedAt.After(latest.ScannedAt) {
			latest = ss
			latestPath = path
		}
	}
	if latest != nil {
		return latest, latestPath, nil
	}
	if readErr != nil {
		return nil, "", readErr
	}
	return nil, "", errors.New("No snapshot for this folder yet. Press s to save one.")
}

func getSnapshotJSON(snapshotPath string) (*snapshot, error) {
	contents, err := os.ReadFile(snapshotPath)
	if err != nil {
		return nil, fmt.Errorf("read snapshot failure: %w", err)
	}

	// Pointers distinguish missing/null fields from valid zero-byte files.
	var data struct {
		Root      *string    `json:"root"`
		ScannedAt *time.Time `json:"scanned_at"`
		Files     *[]struct {
			Path *string `json:"path"`
			Size *int64  `json:"size"`
		} `json:"files"`
	}
	if err := json.Unmarshal(contents, &data); err != nil {
		return nil, fmt.Errorf("decode snapshot: %w", err)
	}
	if data.Root == nil || !filepath.IsAbs(*data.Root) {
		return nil, fmt.Errorf("snapshot root must be an absolute path")
	}
	if data.ScannedAt == nil || data.ScannedAt.IsZero() {
		return nil, fmt.Errorf("snapshot must have a completion timestamp")
	}
	if data.Files == nil {
		return nil, fmt.Errorf("snapshot files must be an array")
	}

	snapshot := snapshot{
		Root: filepath.Clean(*data.Root), ScannedAt: *data.ScannedAt,
		Files: make([]file, 0, len(*data.Files)),
	}
	seen := make(map[string]bool, len(*data.Files))
	for index, record := range *data.Files {
		if record.Path == nil || *record.Path == "" || *record.Path == "." ||
			path.IsAbs(*record.Path) || filepath.IsAbs(*record.Path) ||
			strings.Contains(*record.Path, "\\") || path.Clean(*record.Path) != *record.Path ||
			*record.Path == ".." || strings.HasPrefix(*record.Path, "../") {
			return nil, fmt.Errorf("snapshot file %d must have a clean relative file path", index)
		}
		if record.Size == nil || *record.Size < 0 {
			return nil, fmt.Errorf("snapshot file %q must have a nonnegative byte size", *record.Path)
		}
		if seen[*record.Path] {
			return nil, fmt.Errorf("duplicate snapshot path %q", *record.Path)
		}
		seen[*record.Path] = true
		snapshot.Files = append(snapshot.Files, file{Path: *record.Path, Size: *record.Size})
	}

	return &snapshot, nil
}

func defaultSnapshotDir() (string, error) {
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
