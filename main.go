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

	scanRoot, err := filepath.Abs(flag.Arg(0))
	if err != nil {
		log.Fatalf("cant resolve directory path: %v", err)
	}

	list, err := SummarizeDirectory(scanRoot)
	if err != nil {
		log.Fatalf("cant get the summary: %v", err)
	}

	m := model{
		scanRoot:   scanRoot,
		currentDir: scanRoot,
		list:       list,
	}

	program := tea.NewProgram(m)
	if _, err := program.Run(); err != nil {
		log.Fatalf("cant run the bubbletea")
	}
}
