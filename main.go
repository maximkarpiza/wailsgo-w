package main

import (
	"embed"
	"log"
	"os"

	"github.com/wailsapp/wails/v3/pkg/application"

	"wailsgo/internal/runner"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	studio := NewStudioService()
	r := runner.New()

	app := application.New(application.Options{
		Name:        "WailsGo Studio",
		Description: "Визуальный редактор Wails-проектов с полной поддержкой Go",
		Services: []application.Service{
			application.NewService(studio),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		OnShutdown: func() {
			studio.Shutdown()
		},
	})

	studio.SetApp(app)
	studio.SetRunner(r)
	if len(os.Args) > 1 {
		if st, err := os.Stat(os.Args[1]); err == nil && st.IsDir() {
			studio.SetInitialProject(os.Args[1])
		}
	}
	r.SetEmitter(func(ev runner.JobEvent) {
		app.Event.Emit("studio:job", ev)
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "WailsGo Studio",
		Width:            1500,
		Height:           940,
		MinWidth:         1100,
		MinHeight:        680,
		InitialPosition:  application.WindowCentered,
		BackgroundColour: application.NewRGB(13, 15, 20),
		URL:              "/",
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
