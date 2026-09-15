package main

import (
	"embed"
	"io/fs"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := NewUIApp()
	dist, err := fs.Sub(assets, "frontend/dist")
	if err != nil {
		println("rangoon-ui:", err.Error())
		return
	}

	err = wails.Run(&options.App{
		Title:  "Rangoon",
		Width:  1440,
		Height: 900,
		AssetServer: &assetserver.Options{
			Assets: dist,
		},
		BackgroundColour: &options.RGBA{R: 12, G: 16, B: 23, A: 1},
		OnStartup:        app.startup,
		Bind: []interface{}{
			app,
		},
	})
	if err != nil {
		println("rangoon-ui:", err.Error())
	}
}
