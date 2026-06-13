package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// configDir is the directory for persistent app data.
const appName = "markdown-viewer"

// App is the main application struct. Its public methods are automatically
// exposed to the JavaScript frontend via Wails bindings.
type App struct {
	ctx         context.Context // Required for all Wails runtime calls
	currentFile string          // Absolute path of the currently open file
	theme       string          // "light" or "dark"
	recentFiles []string        // List of recently opened file paths
}

// NewApp creates a new App instance with default values.
func NewApp() *App {
	app := &App{
		theme:       "light",
		recentFiles: []string{},
	}
	app.loadRecentFiles()
	return app
}

// startup is called when the Wails application starts. The context.Context
// is required for all runtime operations (dialogs, events, window control).
// CRITICAL: You must save this context as a struct field.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// shutdown is called when the application is about to quit.
func (a *App) shutdown(ctx context.Context) {
	a.saveRecentFiles()
}

// OnFileDrop is called when the user drops a file onto the application window.
// Wails v2 calls this when FileDrop is enabled in the application options.
func (a *App) OnFileDrop(x, y int, paths []string) {
	for _, path := range paths {
		ext := strings.ToLower(filepath.Ext(path))
		if ext == ".md" || ext == ".markdown" || ext == ".mdown" || ext == ".mkd" {
			html, err := a.openFileAtPath(path)
			if err != nil {
				continue
			}
			// Emit event to frontend with the rendered HTML
			runtime.EventsEmit(a.ctx, "file-opened", map[string]string{
				"html":  html,
				"path":  path,
				"title": filepath.Base(path),
			})
			return // Open the first valid markdown file
		}
	}
}

// OpenFile shows a native file dialog and returns the rendered HTML.
// This is the primary method called from the frontend when the user
// clicks the "Open" button.
func (a *App) OpenFile() (string, error) {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Open Markdown File",
		Filters: []runtime.FileFilter{
			{
				DisplayName: "Markdown Files",
				Pattern:     "*.md;*.markdown;*.mdown;*.mkd",
			},
			{
				DisplayName: "All Files",
				Pattern:     "*.*",
			},
		},
	})
	if err != nil {
		return "", fmt.Errorf("file dialog error: %w", err)
	}

	// User cancelled the dialog
	if path == "" {
		return "", nil
	}

	return a.openFileAtPath(path)
}

// OpenFileAtPath opens a specific Markdown file by absolute path.
// Used for drag-and-drop and recent files list.
func (a *App) OpenFileAtPath(path string) (string, error) {
	return a.openFileAtPath(path)
}

// openFileAtPath is the shared internal implementation for opening and
// rendering a Markdown file.
func (a *App) openFileAtPath(path string) (string, error) {
	// Validate file extension
	ext := strings.ToLower(filepath.Ext(path))
	validExts := map[string]bool{".md": true, ".markdown": true, ".mdown": true, ".mkd": true}
	if !validExts[ext] {
		return "", fmt.Errorf("not a markdown file: %s", path)
	}

	// Read the file from disk
	content, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %w", err)
	}

	// Render Markdown to HTML using our rendering pipeline
	htmlContent, err := RenderMarkdown(content)
	if err != nil {
		return "", fmt.Errorf("failed to render markdown: %w", err)
	}

	// Update application state
	a.currentFile = path
	a.addToRecentFiles(path)

	// Update the window title bar to show the current filename
	filename := filepath.Base(path)
	runtime.WindowSetTitle(a.ctx, fmt.Sprintf("MarkDown Viewer — %s", filename))

	return htmlContent, nil
}

// GetCurrentFile returns the absolute path of the currently open file.
func (a *App) GetCurrentFile() string {
	return a.currentFile
}

// currentFileTitle returns just the filename portion of the current file path.
func (a *App) currentFileTitle() string {
	if a.currentFile == "" {
		return ""
	}
	return filepath.Base(a.currentFile)
}

// GetRecentFiles returns the list of recently opened file paths.
func (a *App) GetRecentFiles() []string {
	return a.recentFiles
}

// ToggleTheme switches between light and dark themes and returns the
// new theme name.
func (a *App) ToggleTheme() string {
	if a.theme == "light" {
		a.theme = "dark"
	} else {
		a.theme = "light"
	}
	return a.theme
}

// GetTheme returns the current theme name ("light" or "dark").
func (a *App) GetTheme() string {
	return a.theme
}

// addToRecentFiles adds a file path to the recent files list, avoiding
// duplicates and limiting the list to 10 entries.
func (a *App) addToRecentFiles(path string) {
	// Remove duplicate if it exists
	for i, f := range a.recentFiles {
		if f == path {
			a.recentFiles = append(a.recentFiles[:i], a.recentFiles[i+1:]...)
			break
		}
	}
	// Prepend (most recent first)
	a.recentFiles = append([]string{path}, a.recentFiles...)
	// Limit to 10 items
	if len(a.recentFiles) > 10 {
		a.recentFiles = a.recentFiles[:10]
	}
}

// configPath returns the path to the app's config directory.
func (a *App) configPath() string {
	configDir, err := os.UserConfigDir()
	if err != nil {
		// Fallback to home directory
		home, _ := os.UserHomeDir()
		return filepath.Join(home, "."+appName)
	}
	return filepath.Join(configDir, appName)
}

// recentFilesPath returns the path to the recent files JSON file.
func (a *App) recentFilesPath() string {
	return filepath.Join(a.configPath(), "recent.json")
}

// loadRecentFiles reads the recent files list from disk at app creation.
func (a *App) loadRecentFiles() {
	path := a.recentFilesPath()
	data, err := os.ReadFile(path)
	if err != nil {
		return // No saved file yet — that's fine
	}
	var files []string
	if err := json.Unmarshal(data, &files); err != nil {
		return // Corrupted file — start fresh
	}
	a.recentFiles = files
}

// saveRecentFiles persists the recent files list to disk.
func (a *App) saveRecentFiles() {
	dir := a.configPath()
	os.MkdirAll(dir, 0755)

	data, err := json.Marshal(a.recentFiles)
	if err != nil {
		return
	}
	os.WriteFile(a.recentFilesPath(), data, 0644)
}
