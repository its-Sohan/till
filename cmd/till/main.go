package main

import (
	"fmt"
	"os"

	"github.com/charmbracelet/bubbletea"

	"github.com/its-Sohan/till/internal/db"
	"github.com/its-Sohan/till/internal/ui"
)

func main() {
	dbPath := os.Getenv("TILL_DB")
	if dbPath == "" {
		dbPath = "till.db"
	}

	database, err := db.Open(dbPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to open database: %v\n", err)
		os.Exit(1)
	}
	defer database.Close()

	model := ui.NewCartModel(database)
	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running program: %v\n", err)
		os.Exit(1)
	}
}
