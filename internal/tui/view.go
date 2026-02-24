package tui

import (
	"strings"
)

func (m Model) View() string {
	if m.errMessage != "" {
		return m.errMessage
	}

	switch m.screen {
	case ScreenConnections:
		return renderConnections(m)
	case ScreenDatabase:
		return renderDatabase(m)
	default:
		return "no screen found!"
	}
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

	if m.selected != -1 {
		msg.WriteString(" Selected : " + m.items[m.cursor])
	} else {
		for index, item := range items {

			msg.WriteString(" ")
			if index == m.cursor {
				msg.WriteString("> ")
			}

			msg.WriteString(item)
			msg.WriteString("\n")
		}
	}
	return msg.String()
}
