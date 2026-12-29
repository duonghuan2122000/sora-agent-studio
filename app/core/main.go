package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := application.New(application.Options{
		Name: "sora-agent-studio",
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
	})

	app.RegisterService(application.NewService(NewApp(app)))

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "sora-agent-studio",
		Width:            1024,
		Height:           768,
		BackgroundColour: application.NewRGBA(27, 38, 54, 255),
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
