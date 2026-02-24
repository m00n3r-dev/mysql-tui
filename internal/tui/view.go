package tui

import (
	"strings"
)

func (m Model) View() string {
	if m.errMessage != "" {
		return m.errMessage
	}

	var msg strings.Builder
	msg.WriteString("• press CTRL + C to quit \n")
	msg.WriteString("• press ENTER ↵  to Select \n")
	msg.WriteString("• press BACKSPACE 󰁮  to go back \n\n")

	var screenMsg string

	switch m.screen {
	case ScreenConnections:
		screenMsg = renderConnections(m)
	case ScreenDatabase:
		screenMsg = renderDatabase(m)
	default:
		screenMsg = "no screen found!"
	}

	msg.WriteString(screenMsg)

	return msg.String()
}

func renderDatabase(m Model) string {
	return buildSelectableString(m, m.database.databases)
}

func renderConnections(m Model) string {
	var connections []string
	for _, connection := range m.config.Connections {
		connections = append(connections, connection.Name)
	}

	return buildSelectableString(m, connections)
}

func buildSelectableString(m Model, items []string) string {
	var msg strings.Builder

	for index, item := range items {

		if index == m.cursor {
			msg.WriteString("> ")
		}

		msg.WriteString(item)
		msg.WriteString("\n")
	}
	return msg.String()
}
