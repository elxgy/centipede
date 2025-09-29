package main

import (
	"github.com/elxgy/centipede/internal/app"
)

func InitializeApplication() (*app.Application, error) {
	factory := app.NewFactory()
	return factory.CreateApplication()
}

func InitializeApplicationForTUI() (*app.Application, error) {
	factory := app.NewFactory()
	return factory.CreateApplicationForTUI()
}
