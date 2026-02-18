package styles

import (
	"github.com/charmbracelet/lipgloss"
)

var (
	Accent    = lipgloss.Color("#7C3AED")
	Purple    = lipgloss.Color("#9966CC")
	Yellow    = lipgloss.Color("#EAB308")
	Grey      = lipgloss.Color("#64748B")
	DarkGrey  = lipgloss.Color("#1E293B")
	LightGrey = lipgloss.Color("#E2E8F0")
	Green     = lipgloss.Color("#10B981")
	Red       = lipgloss.Color("#EF4444")
	Subtle    = lipgloss.Color("#94A3B8")
)

func HeaderStyle(width int) lipgloss.Style {
	w := width
	if w < 1 {
		w = 1
	}
	return lipgloss.NewStyle().
		Foreground(Accent).
		Bold(true).
		Width(w).
		Align(lipgloss.Center)
}

func SearchListPanelStyle(focused bool) lipgloss.Style {
	if focused {
		return ResultsPanelStyleFocused
	}
	return ResultsPanelStyleUnfocused
}

func SearchDetailPanelStyle(focused bool) lipgloss.Style {
	if focused {
		return ResultsPanelStyleFocused
	}
	return ResultsPanelStyleUnfocused
}

func ResultsContainerStyle(width, height int) lipgloss.Style {
	w := width
	h := height
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(Subtle).
		Padding(1).
		MaxWidth(w).
		MaxHeight(h)
}

func InputStyleForCommand(cmd string, focused bool) lipgloss.Style {
	if !focused {
		return InputStyleUnfocused
	}
	switch cmd {
	case "ask":
		return InputStyleAsk
	case "help":
		return InputStyleHelp
	case "index":
		return InputStyleIndex
	default:
		return InputStyleSearch
	}
}

var (
	InputStyleFocused = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(Accent).
				Padding(0, 1)

	InputStyleUnfocused = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(Subtle).
				Padding(0, 1)

	InputStyleSearch = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(Accent).
				Padding(0, 1)

	InputStyleAsk = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(Purple).
			Padding(0, 1)

	InputStyleHelp = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(Green).
			Padding(0, 1)

	InputStyleIndex = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(Yellow).
			Padding(0, 1)

	ResultsPanelStyleFocused = lipgloss.NewStyle().
					Border(lipgloss.RoundedBorder()).
					BorderForeground(Accent).
					Padding(1)

	ResultsPanelStyleUnfocused = lipgloss.NewStyle().
					Border(lipgloss.RoundedBorder()).
					BorderForeground(Subtle).
					Padding(1)

	PromptStyle = lipgloss.NewStyle().
			Foreground(Accent).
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
