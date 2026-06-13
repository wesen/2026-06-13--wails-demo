package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// Create an instance of the App struct
	app := NewApp()

	// Run the Wails application with configuration
	err := wails.Run(&options.App{
		Title:     "MarkDown Viewer",
		Width:     1024,
		Height:    768,
		MinWidth:  480,
		MinHeight: 360,
		AssetServer: &assetserver.Options{
			Assets: assets, // Embedded frontend files
		},
		OnStartup:  app.startup,  // Called when the WebView is ready
		OnShutdown: app.shutdown,  // Called when the app is quitting
		Bind: []interface{}{
			app, // Expose all public methods on App to the frontend
		},
	})
	if err != nil {
		log.Fatal(err)
	}
}
