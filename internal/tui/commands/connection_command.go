// Package commands contains commands
package commands

import (
	"database/sql"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/m00n3r-dev/mysql-tui.git/internal/config"
	"github.com/m00n3r-dev/mysql-tui.git/internal/db"
)

type ConnectionResultMessage struct {
	DB  *sql.DB
	Err error
}

func ConnectCmd(cfg config.ConnectionConfig) tea.Cmd {
	return func() tea.Msg {
		db, err := db.ConnectToDatabase(cfg)
		return ConnectionResultMessage{DB: db, Err: err}
	}
}
