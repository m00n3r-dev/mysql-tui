package main

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/m00n3r-dev/mysql-tui.git/internal/config"
	"github.com/m00n3r-dev/mysql-tui.git/internal/tui"
)

func main() {
	config := config.Load()

	model := tui.NewModel(config)

	p := tea.NewProgram(model)

	if _, err := p.Run(); err != nil {
		panic(err)
	}
}
