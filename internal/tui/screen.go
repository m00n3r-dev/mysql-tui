package tui

type Screen int

const (
	ScreenConnections Screen = iota
	ScreenDatabase
	ScreenTables
	ScreenRows
)
