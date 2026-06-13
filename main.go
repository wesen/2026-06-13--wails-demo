package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/menu/keys"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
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
// Menu callbacks emit Wails events so the frontend can update the UI.
// We cannot directly update the DOM from Go — the frontend must do that.
func createMenu(app *App) *menu.Menu {
	appMenu := menu.NewMenu()

	// File menu
	fileMenu := appMenu.AddSubmenu("File")
	fileMenu.AddText("Open…", keys.CmdOrCtrl("o"), func(_ *menu.CallbackData) {
		html, err := app.OpenFile()
		if err != nil {
			if app.ctx != nil {
				wailsruntime.EventsEmit(app.ctx, "file-error", err.Error())
			}
			return
		}
		if html != "" {
			if app.ctx != nil {
				wailsruntime.EventsEmit(app.ctx, "file-opened", map[string]string{
					"html":  html,
					"path":  app.currentFile,
					"title": app.currentFileTitle(),
				})
			}
		}
	})
	fileMenu.AddSeparator()
	fileMenu.AddText("Close Window", keys.CmdOrCtrl("w"), func(_ *menu.CallbackData) {
		if app.ctx != nil {
			wailsruntime.EventsEmit(app.ctx, "close-file", nil)
		}
	})

	// View menu
	viewMenu := appMenu.AddSubmenu("View")
	viewMenu.AddText("Toggle Theme", keys.Key("t"), func(_ *menu.CallbackData) {
		theme := app.ToggleTheme()
		if app.ctx != nil {
			wailsruntime.EventsEmit(app.ctx, "theme-changed", theme)
		}
	})

	return appMenu
}
