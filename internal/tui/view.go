package tui

import (
	"strings"
)

func (m Model) View() string {
	var msg strings.Builder

	if m.selected != -1 {
		msg.WriteString(" Selected : " + m.items[m.cursor])
	} else {
		for index, item := range m.items {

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
