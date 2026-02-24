// Package tui desciption
package tui

import (
	"database/sql"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/m00n3r-dev/mysql-tui.git/internal/config"
)

type Database struct {
	connection *sql.DB
	databases  []string
}

type Model struct {
	cursor     int
	items      []string
	selected   int
	config     config.Config
	errMessage string
	screen     Screen
	database   *Database
}

func NewModel(config config.Config) Model {
	return Model{
		cursor:     0,
		items:      []string{"Connect", "Exit"},
		selected:   -1,
		config:     config,
		errMessage: "",
		screen:     ScreenConnections,
		database:   nil,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}
