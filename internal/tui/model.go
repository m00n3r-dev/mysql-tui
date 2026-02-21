// Package tui desciption
package tui

import tea "github.com/charmbracelet/bubbletea"

type Model struct {
	cursor   int
	items    []string
	selected int
}

func NewModel() Model {
	return Model{
		cursor:   0,
		items:    []string{"Connect", "Exit"},
		selected: -1,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}
