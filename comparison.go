package main

import (
	"cmp"
	"slices"
)

type changeStatus string

const (
	changeAdded   changeStatus = "added"
	changeRemoved changeStatus = "removed"
	changeGrown   changeStatus = "grown"
	changeShrunk  changeStatus = "shrunk"
)

type fileChange struct {
	Path       string
	Status     changeStatus
	BeforeSize int64
	AfterSize  int64
	Delta      int64
}

// compareFiles compares validated file records without reading or modifying files.
func compareFiles(before, after []file) []fileChange {
	previous := make(map[string]int64, len(before))
	current := make(map[string]int64, len(after))
	for _, record := range before {
		previous[record.Path] = record.Size
	}
	for _, record := range after {
		current[record.Path] = record.Size
	}

	changes := make([]fileChange, 0)
	for path, afterSize := range current {
		beforeSize, existed := previous[path]
		var status changeStatus
		switch {
		case !existed:
			status = changeAdded
		case afterSize > beforeSize:
			status = changeGrown
		case afterSize < beforeSize:
			status = changeShrunk
		default:
			continue
		}
		changes = append(changes, fileChange{
			Path: path, Status: status, BeforeSize: beforeSize,
			AfterSize: afterSize, Delta: afterSize - beforeSize,
		})
	}
	for path, beforeSize := range previous {
		if _, exists := current[path]; !exists {
			changes = append(changes, fileChange{
				Path: path, Status: changeRemoved, BeforeSize: beforeSize, Delta: -beforeSize,
			})
		}
	}
	slices.SortFunc(changes, func(a, b fileChange) int {
		return cmp.Compare(a.Path, b.Path)
	})
	return changes
}
