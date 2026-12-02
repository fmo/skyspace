package main

import (
	"slices"
	"testing"
)

func TestCompareFiles(t *testing.T) {
	for _, test := range []struct {
		name          string
		before, after []file
		want          []fileChange
	}{
		{
			name: "mixed changes sorted by path",
			before: []file{
				{Path: "sub/shrink.txt", Size: 8}, {Path: "same.txt", Size: 3},
				{Path: "gone.txt", Size: 5}, {Path: "sub/grow.txt", Size: 2},
			},
			after: []file{
				{Path: "zero.txt", Size: 0}, {Path: "sub/shrink.txt", Size: 1},
				{Path: "same.txt", Size: 3}, {Path: "sub/grow.txt", Size: 7},
				{Path: "new.txt", Size: 4},
			},
			want: []fileChange{
				{Path: "gone.txt", Status: changeRemoved, BeforeSize: 5, AfterSize: 0, Delta: -5},
				{Path: "new.txt", Status: changeAdded, BeforeSize: 0, AfterSize: 4, Delta: 4},
				{Path: "sub/grow.txt", Status: changeGrown, BeforeSize: 2, AfterSize: 7, Delta: 5},
				{Path: "sub/shrink.txt", Status: changeShrunk, BeforeSize: 8, AfterSize: 1, Delta: -7},
				{Path: "zero.txt", Status: changeAdded, BeforeSize: 0, AfterSize: 0, Delta: 0},
			},
		},
		{name: "empty inputs"},
		{
			name:   "unchanged including zero bytes",
			before: []file{{Path: "a", Size: 3}, {Path: "zero", Size: 0}},
			after:  []file{{Path: "zero", Size: 0}, {Path: "a", Size: 3}},
		},
		{
			name:  "all added including zero bytes",
			after: []file{{Path: "zero", Size: 0}, {Path: "a", Size: 5}},
			want: []fileChange{
				{Path: "a", Status: changeAdded, AfterSize: 5, Delta: 5},
				{Path: "zero", Status: changeAdded},
			},
		},
		{
			name:   "all removed including zero bytes",
			before: []file{{Path: "zero", Size: 0}, {Path: "a", Size: 5}},
			want: []fileChange{
				{Path: "a", Status: changeRemoved, BeforeSize: 5, Delta: -5},
				{Path: "zero", Status: changeRemoved},
			},
		},
		{
			name:   "grow from and shrink to zero",
			before: []file{{Path: "a", Size: 0}, {Path: "b", Size: 5}},
			after:  []file{{Path: "a", Size: 5}, {Path: "b", Size: 0}},
			want: []fileChange{
				{Path: "a", Status: changeGrown, AfterSize: 5, Delta: 5},
				{Path: "b", Status: changeShrunk, BeforeSize: 5, Delta: -5},
			},
		},
		{
			name:   "rename is removed and added",
			before: []file{{Path: "old.txt", Size: 3}},
			after:  []file{{Path: "new.txt", Size: 3}},
			want: []fileChange{
				{Path: "new.txt", Status: changeAdded, AfterSize: 3, Delta: 3},
				{Path: "old.txt", Status: changeRemoved, BeforeSize: 3, Delta: -3},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			beforeCopy, afterCopy := slices.Clone(test.before), slices.Clone(test.after)
			got := compareFiles(test.before, test.after)
			if !slices.Equal(got, test.want) {
				t.Fatalf("changes: got %+v, want %+v", got, test.want)
			}
			if !slices.Equal(test.before, beforeCopy) || !slices.Equal(test.after, afterCopy) {
				t.Fatal("comparison modified its input records")
			}
		})
	}
}
