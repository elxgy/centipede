package styles

import (
	"github.com/charmbracelet/lipgloss"
)

var (
	Yellow    = lipgloss.Color("#f5e298")
	Purple    = lipgloss.Color("#9966CC")
	Grey      = lipgloss.Color("#808080")
	DarkGrey  = lipgloss.Color("#2D2D2D")
	LightGrey = lipgloss.Color("#E0E0E0")
	Green     = lipgloss.Color("#00AA00")
	Red       = lipgloss.Color("#DD4444")
)

var (
	HeaderStyle = lipgloss.NewStyle().
			Foreground(Purple).
			Bold(true).
			Width(80).
			Align(lipgloss.Center)

	BorderStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(DarkGrey).
			Padding(1)

	InputStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(Yellow).
			Padding(0, 1)

	ResultsPanelStyle = lipgloss.NewStyle().
				Padding(1)

	StatusStyle = lipgloss.NewStyle().
			Background(DarkGrey).
			Foreground(LightGrey).
			Padding(0, 1)

	PromptStyle = lipgloss.NewStyle().
			Foreground(Yellow).
			Bold(true)

	ErrorStyle = lipgloss.NewStyle().
			Foreground(Red).
			Bold(true)

	SuccessStyle = lipgloss.NewStyle().
			Foreground(Green).
			Bold(true)

	CodeStyle = lipgloss.NewStyle().
			Background(DarkGrey).
			Foreground(LightGrey).
			Padding(1)

	HelpStyle = lipgloss.NewStyle().
			Foreground(Grey).
			Italic(true)
)

func GetCentipedeTitle() string {
	return `
 ██████ ███████ ███   ██ ████████ ██ ██████  ███████ ██████  ███████ 
██      ██      ████  ██    ██    ██ ██   ██ ██      ██   ██ ██      
██      █████   ██ ██ ██    ██    ██ ██████  █████   ██   ██ █████   
██      ██      ██  ████    ██    ██ ██      ██      ██   ██ ██      
██████ ███████ ██   ███    ██    ██ ██      ███████ ██████  ███████`
}
