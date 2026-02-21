package main

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/m00n3r-dev/mysql-tui.git/internal/tui"
)

func main() {
	model := tui.NewModel()

	p := tea.NewProgram(model)

	if err := p.Start(); err != nil {
		panic(err)
	}
}
