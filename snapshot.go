package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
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
		return fmt.Errorf("saving directory should be outside the scanning dir")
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

func parentExist(outputPath string) (string, error) {
	parentDir := filepath.Dir(outputPath)

	parentInfo, err := os.Stat(parentDir)
	if err != nil {
		return "", err
	}

	if !parentInfo.IsDir() {
		return "", fmt.Errorf("parent has to be a directory")
	}

	return parentDir, nil
}
