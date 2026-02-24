package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/m00n3r-dev/mysql-tui.git/internal/db"
	"github.com/m00n3r-dev/mysql-tui.git/internal/tui/commands"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	itemsLen := 0

	switch m.screen {
	case ScreenConnections:
		itemsLen = len(m.config.Connections)

	case ScreenDatabase:
		itemsLen = len(m.database.databases)
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:

		if msg.Type == tea.KeyCtrlC {
			return m, tea.Quit
		}

		switch msg.String() {
		case "up":
			if m.cursor == 0 {
				m.cursor = itemsLen - 1
			} else {
				m.cursor--
			}

		case "down":
			if m.cursor == itemsLen-1 {
				m.cursor = 0
			} else {
				m.cursor++
			}

		case "enter":
			selectedConnection := m.config.Connections[m.cursor]
			return m, commands.ConnectCmd(selectedConnection)
		}

	case commands.ConnectionResultMessage:
		if msg.Err != nil {
			m.errMessage = msg.Err.Error()
			return m, nil
		}

		m.screen = ScreenDatabase

		databases, err := db.GetDatabases(msg.DB)
		if err != nil {
			m.errMessage = "Something went wrong when loading databases!"
		}

		m.database = &Database{
			connection: msg.DB,
			databases:  databases,
		}
		return m, nil

	}

	return m, nil
}
