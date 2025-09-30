package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/elxgy/centipede/internal/app"
	"github.com/elxgy/centipede/internal/tui/models"
)

func NewApp(application *app.Application) tea.Model {
	return models.NewMainModel(application)
}
