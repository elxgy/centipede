package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/elxgy/centipede/internal/tui/models"
)

func NewApp(services interface{}) tea.Model {
	return models.NewMainModel(services)
}