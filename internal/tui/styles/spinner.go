package styles

import (
	"time"

	"github.com/charmbracelet/lipgloss"
)

var (
	spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	spinnerStyle  = lipgloss.NewStyle().Foreground(Yellow)
)

func GetSpinnerFrame() string {
	frame := int(time.Now().UnixNano()/50000000) % len(spinnerFrames)
	return spinnerFrames[frame]
}

func RenderLoadingWithSpinner(message string) string {
	spinner := spinnerStyle.Render(GetSpinnerFrame())
	return lipgloss.JoinHorizontal(lipgloss.Left, spinner, " ", message)
}
