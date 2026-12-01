package main

import (
	"flag"
	"fmt"
	"log"
	"path/filepath"
	"time"

	tea "charm.land/bubbletea/v2"
)

func main() {
	outputPath := flag.String("save", "", "save the snapshot")
	flag.Parse()

	if flag.NArg() != 1 {
		log.Fatalf("there has to be one argument")
	}

	scanDir, err := filepath.Abs(flag.Arg(0))
	if err != nil {
		log.Fatalf("cant resolve directory path: %v", err)
	}

	if *outputPath != "" {
		files, err := CollectFiles(scanDir, scanDir)
		if err != nil {
			log.Fatalf("cant get the summary: %v", err)
		}

		if err := saveSnapshot(*outputPath, scanDir, snapshot{
			Root:      scanDir,
			ScannedAt: time.Now().UTC(),
			Files:     files,
		}); err != nil {
			log.Fatalf("cant save the snapshot: %v", err)
		}

		fmt.Printf("successfully created the snapshot: %s\n", *outputPath)

		return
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
