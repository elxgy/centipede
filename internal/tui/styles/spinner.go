package styles

import (
	"time"

	"github.com/charmbracelet/lipgloss"
)

var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

func GetSpinnerFrame() string {
	frame := int(time.Now().UnixNano()/100000000) % len(spinnerFrames)
	return spinnerFrames[frame]
}

func RenderLoadingWithSpinner(message string) string {
	spinner := lipgloss.NewStyle().Foreground(Yellow).Render(GetSpinnerFrame())
	return lipgloss.JoinHorizontal(lipgloss.Left, spinner, " ", message)
}