package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/menu/keys"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// Create an instance of the App struct
	app := NewApp()

	// Build the application menu
	appMenu := createMenu(app)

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
		Menu:       appMenu,       // Application menu bar
		Bind: []interface{}{
			app, // Expose all public methods on App to the frontend
		},
		DragAndDrop: &options.DragAndDrop{
			EnableFileDrop: true,
		},
	})
	if err != nil {
		log.Fatal(err)
	}
}

// createMenu builds the application menu bar with File and View menus.
func createMenu(app *App) *menu.Menu {
	appMenu := menu.NewMenu()

	// File menu
	fileMenu := appMenu.AddSubmenu("File")
	fileMenu.AddText("Open…", keys.CmdOrCtrl("o"), func(_ *menu.CallbackData) {
		// The OpenFile method uses the Wails runtime file dialog,
		// which requires the context. We emit an event that the
		// frontend listens for and calls the bound Go method.
		_, _ = app.OpenFile()
	})
	fileMenu.AddSeparator()
	fileMenu.AddText("Close Window", keys.CmdOrCtrl("w"), func(_ *menu.CallbackData) {
		// TODO: close current file / clear content
	})

	// View menu
	viewMenu := appMenu.AddSubmenu("View")
	viewMenu.AddText("Toggle Theme", keys.Key("t"), func(_ *menu.CallbackData) {
		app.ToggleTheme()
	})

	return appMenu
}
