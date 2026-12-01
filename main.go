package main

import (
	"flag"
	"log"
	"path/filepath"

	tea "charm.land/bubbletea/v2"
)

func main() {
	flag.Parse()

	if flag.NArg() != 1 {
		log.Fatalf("there has to be one argument")
	}

	scanDir, err := filepath.Abs(flag.Arg(0))
	if err != nil {
		log.Fatalf("cant resolve directory path: %v", err)
	}

	entries, err := SummarizeDirectory(scanDir)
	if err != nil {
		log.Fatalf("cant get the summary: %v", err)
	}

	m := model{
		mainDir: scanDir,
		nav:     scanDir,
		list:    entries,
	}

	program := tea.NewProgram(m)
	if _, err := program.Run(); err != nil {
		log.Fatalf("cant run the bubbletea")
	}
}
