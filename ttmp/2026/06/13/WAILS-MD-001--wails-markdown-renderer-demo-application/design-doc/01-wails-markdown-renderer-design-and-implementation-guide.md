---
Title: ""
Ticket: ""
Status: ""
Topics: []
DocType: ""
Intent: ""
Owners: []
RelatedFiles:
    - Path: ttmp/2026/06/13/WAILS-MD-001--wails-markdown-renderer-demo-application/sources/advanced-markdown-processing-go.md
      Note: Advanced gomarkdown patterns including AST hooks
    - Path: ttmp/2026/06/13/WAILS-MD-001--wails-markdown-renderer-demo-application/sources/gomarkdown-markdown-readme.md
      Note: Markdown parser library API and usage
    - Path: ttmp/2026/06/13/WAILS-MD-001--wails-markdown-renderer-demo-application/sources/markdown-editor-wails-react-tailwind.md
      Note: Real-world Wails Markdown editor example
    - Path: ttmp/2026/06/13/WAILS-MD-001--wails-markdown-renderer-demo-application/sources/wails-v2-application-development.md
      Note: Wails v2 app dev guide with binding patterns
    - Path: ttmp/2026/06/13/WAILS-MD-001--wails-markdown-renderer-demo-application/sources/wails-v2-dialog-runtime.md
      Note: Wails v2 file dialog API reference
    - Path: ttmp/2026/06/13/WAILS-MD-001--wails-markdown-renderer-demo-application/sources/wails-v2-how-it-works.md
      Note: Core Wails v2 architecture reference
    - Path: ttmp/2026/06/13/WAILS-MD-001--wails-markdown-renderer-demo-application/sources/wails-v3-architecture.md
      Note: Wails v3 architecture for migration planning
ExternalSources: []
Summary: ""
LastUpdated: 0001-01-01T00:00:00Z
WhatFor: ""
WhenToUse: ""
---


# Wails Markdown Renderer — Design and Implementation Guide

## Executive Summary

This document is a complete, self-contained guide for building **MarkDown Viewer**, a cross-platform desktop application that opens `.md` files and renders them as styled HTML. The application is built with **Wails v2** (Go backend + web frontend) and uses the **gomarkdown/markdown** library for server-side Markdown-to-HTML conversion. The guide assumes you are a new intern with basic Go and JavaScript knowledge but no prior experience with Wails or desktop application frameworks.

The application does three things well: **open** a Markdown file from disk, **convert** its content to styled HTML on the Go side, and **display** the result in a native desktop window with a clean, readable layout. There is no edit mode—this is a viewer, not an editor—so the architecture stays simple and the focus is on rendering quality and correct file handling.

---

## 1. Problem Statement and Scope

### 1.1 The Problem

Markdown is the lingua franca of developer documentation, yet viewing `.md` files on a desktop still requires either opening them in a text editor (losing all formatting) or firing up a web browser with a preview extension (clunky, no native feel). We need a lightweight, single-binary desktop application that renders Markdown files with full formatting support—headings, tables, code blocks with syntax highlighting, images, and links—without requiring an internet connection or a separate browser.

### 1.2 Scope

- **In scope:**
  - Opening `.md` files via a native file dialog
  - Parsing and rendering Markdown to styled HTML (Go-side)
  - Displaying the rendered HTML in a WebView window
  - Supporting CommonMark plus extensions: tables, fenced code blocks, autolinks, strikethrough, footnotes, heading IDs
  - Syntax highlighting in code blocks
  - Drag-and-drop file opening
  - Recent files list
  - Dark/light theme switching
  - Single-binary distribution (no external dependencies)

- **Out of scope:**
  - Markdown editing
  - Export to PDF
  - Real-time collaborative editing
  - Custom Markdown extensions
  - Plugin system

---

## 2. Technology Stack and Why Each Piece Matters

### 2.1 Wails v2 — The Desktop Framework

**What it is:** Wails is a Go framework for building desktop applications with web frontends. Unlike Electron (which bundles Chromium + Node.js for ~150MB), Wails uses the operating system's native WebView and compiles Go to a native binary. The result is a ~15MB application that starts in under 0.5 seconds.

**Why Wails over alternatives:**

| Feature | Wails | Electron | Qt/GTK |
|---------|-------|----------|--------|
| Language | Go | JavaScript | C++/Python |
| App size | ~15MB | ~150MB | Varies |
| Memory | ~10MB | ~100MB+ | ~30MB |
| Startup | <0.5s | 2-3s | ~1s |
| Browser engine | OS WebView | Bundled Chromium | None (native) |
| Frontend | Any web framework | Any web framework | Native widgets |

**How Wails works — the bridge model:**

The core insight is that Wails runs Go and JavaScript in the same process. There is no HTTP server, no IPC pipe, no network overhead. When JavaScript calls a Go method, the call travels through an **in-memory bridge** that:

1. Encodes the call as JSON (method name + arguments)
2. Routes it to the registered Go struct method
3. Executes the Go method
4. Returns the result back through the bridge as a Promise resolution

This is fast—sub-millisecond for typical calls—and type-safe, because Wails auto-generates TypeScript bindings from your Go struct methods.

**The native WebView per platform:**

- **Windows:** WebView2 (Microsoft Edge, based on Chromium). Pre-installed on Windows 10/11.
- **macOS:** WKWebView (Safari engine, WebKit). Built into macOS.
- **Linux:** WebKitGTK. Requires `libwebkit2gtk-4.0-dev` to be installed.

This means your frontend code runs in a real browser engine with full CSS/JS support, but without the overhead of bundling one.

### 2.2 Go — The Backend Language

Go is the language of the Wails backend. Every piece of application logic—file I/O, Markdown parsing, HTML generation, state management—lives in Go. The frontend is purely a presentation layer.

Why Go is a good fit:
- **Single binary output:** `go build` produces one executable. No runtime dependencies.
- **Cross-compilation:** `GOOS=windows go build` works from Linux.
- **Standard library:** `embed.FS`, `os`, `io`, `fmt` cover most needs without third-party packages.
- **Concurrency:** Goroutines make background tasks (like file watching) trivial.
- **Type safety:** The Wails binding generator uses Go type information to produce TypeScript declarations.

### 2.3 gomarkdown/markdown — The Markdown Parser

**Package:** `github.com/gomarkdown/markdown`

This is the engine that converts Markdown text into HTML. It is a pure Go library (no C dependencies) that implements a full Markdown parser with an extensible AST and a customizable HTML renderer.

**Why gomarkdown over alternatives:**

| Library | Language | Extensions | Customizable | Speed |
|---------|----------|------------|--------------|-------|
| gomarkdown/markdown | Go | Tables, footnotes, MathJax, etc. | AST + renderer hooks | Fast |
| russross/blackfriday/v2 | Go | Limited | Moderate | Fast |
| yuin/goldmark | Go | Extensible | Plugin system | Fast |

We chose gomarkdown because:
1. It supports the most extensions out of the box (tables, footnotes, definition lists, attributes)
2. Its `RenderNodeHook` API lets us customize HTML output for specific AST nodes (e.g., add syntax highlighting to code blocks)
3. It has a clean separation of parser → AST → renderer, which makes the code easy to understand and extend

**Key API surface:**

```go
// Pseudocode: the core markdown → HTML pipeline
import (
    "github.com/gomarkdown/markdown"
    "github.com/gomarkdown/markdown/parser"
    "github.com/gomarkdown/markdown/html"
)

func RenderMarkdown(mdText []byte) []byte {
    // Step 1: Create parser with desired extensions
    extensions := parser.CommonExtensions | parser.AutoHeadingIDs
    p := parser.NewWithExtensions(extensions)
    
    // Step 2: Parse markdown text into an AST
    doc := p.Parse(mdText)
    
    // Step 3: Create HTML renderer with options
    htmlFlags := html.CommonFlags | html.HrefTargetBlank
    opts := html.RendererOptions{Flags: htmlFlags}
    renderer := html.NewRenderer(opts)
    
    // Step 4: Render AST to HTML
    return markdown.Render(doc, renderer)
}
```

### 2.4 Chroma — Syntax Highlighting

**Package:** `github.com/alecthomas/chroma`

Chroma is a pure Go syntax highlighter that supports 200+ languages. We hook it into the gomarkdown renderer via `RenderNodeHook` to replace plain `<pre><code>` blocks with Chroma-highlighted HTML.

The integration pattern:
1. When gomarkdown encounters a `*ast.CodeBlock` node, our hook intercepts it
2. We extract the language tag (e.g., `go` from ` ```go `)
3. We pass the source code through Chroma's lexer + formatter
4. We output the highlighted HTML instead of the default plain-text rendering

### 2.5 Bluemonday — HTML Sanitization

**Package:** `github.com/microcosm-cc/bluemonday`

Markdown files can contain raw HTML, and when rendering untrusted content, you must sanitize it to prevent XSS attacks. Bluemonday is an HTML sanitizer that strips dangerous elements and attributes while preserving safe formatting.

```go
// Pseudocode: sanitize rendered HTML
import "github.com/microcosm-cc/bluemonday"

maybeUnsafeHTML := markdown.ToHTML(md, nil, nil)
safeHTML := bluemonday.UGCPolicy().SanitizeBytes(maybeUnsafeHTML)
```

### 2.6 Frontend: Vanilla JS + CSS (No Framework)

For this demo application, we deliberately avoid React, Vue, or Svelte. The frontend is plain HTML, CSS, and JavaScript. This keeps the build simple (no bundler required), the binary small, and the code easy to understand for an intern.

The frontend's responsibilities are minimal:
- Call Go methods to open files and get rendered HTML
- Display the HTML in a styled container
- Handle drag-and-drop events
- Toggle dark/light theme

---

## 3. Architecture

### 3.1 High-Level Architecture Diagram

```
┌──────────────────────────────────────────────────────────────────┐
│                      MarkDown Viewer Application                 │
│                                                                  │
│  ┌─────────────────────────────┐  ┌───────────────────────────┐ │
│  │         Go Backend          │  │     Web Frontend          │ │
│  │                             │  │                           │ │
│  │  ┌───────────────────────┐  │  │  ┌─────────────────────┐  │ │
│  │  │      App struct       │  │  │  │    index.html       │  │ │
│  │  │  - OpenFile()         │◄─┼──┼──┤  - #content div     │  │ │
│  │  │  - GetRenderedHTML()  │──┼──┼─►│  - #toolbar div     │  │ │
│  │  │  - GetRecentFiles()   │◄─┼──┼──┤  - #dropzone div    │  │ │
│  │  │  - ToggleTheme()      │──┼──┼─►│  - app.js           │  │ │
│  │  └───────────────────────┘  │  │  │  - style.css        │  │ │
│  │           │                 │  │  └─────────────────────┘  │ │
│  │           ▼                 │  │                           │ │
│  │  ┌───────────────────────┐  │  │  Communication:          │ │
│  │  │   Markdown Renderer   │  │  │  - Go bindings (auto)   │ │
│  │  │  - gomarkdown parser  │  │  │  - Runtime events       │ │
│  │  │  - Chroma highlighter │  │  │  - window.runtime       │ │
│  │  │  - Bluemonday sanitize│  │  │                           │ │
│  │  └───────────────────────┘  │  │                           │ │
│  │           │                 │  │                           │ │
│  │           ▼                 │  │                           │ │
│  │  ┌───────────────────────┐  │  │                           │ │
│  │  │    File System I/O    │  │  │                           │ │
│  │  │  - os.ReadFile()      │  │  │                           │ │
│  │  │  - runtime dialog     │  │  │                           │ │
│  │  └───────────────────────┘  │  │                           │ │
│  └─────────────────────────────┘  └───────────────────────────┘ │
│                                                                  │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │                    Wails Bridge                             │ │
│  │  In-memory JSON bridge between Go methods and JS Promises  │ │
│  └─────────────────────────────────────────────────────────────┘ │
│                                                                  │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │               Native WebView (OS-provided)                  │ │
│  │  Windows: WebView2  │  macOS: WKWebView  │  Linux: WebKit  │ │
│  └─────────────────────────────────────────────────────────────┘ │
└──────────────────────────────────────────────────────────────────┘
```

### 3.2 Data Flow: Opening and Rendering a File

This is the most important flow to understand. When a user opens a Markdown file, the following sequence occurs:

```
User clicks "Open File" button
        │
        ▼
┌─── JavaScript ───────────────────────────────────────────┐
│  import { OpenFile } from '../wailsjs/go/main/App'       │
│  const result = await OpenFile()                          │
│        │                                                  │
│        │  Wails Bridge: JSON encode call                  │
│        ▼                                                  │
└──────────────────────────────────────────────────────────┘
        │
        ▼
┌─── Go ───────────────────────────────────────────────────┐
│  func (a *App) OpenFile() (string, error) {              │
│    // 1. Show native file dialog                          │
│    path := runtime.OpenFileDialog(a.ctx, ...)            │
│                                                           │
│    // 2. Read file from disk                              │
│    content, _ := os.ReadFile(path)                        │
│                                                           │
│    // 3. Parse markdown → AST → HTML                      │
│    html := renderMarkdown(content)                        │
│                                                           │
│    // 4. Return rendered HTML string                      │
│    return html, nil                                       │
│  }                                                        │
│        │                                                  │
│        │  Wails Bridge: JSON decode result                │
│        ▼                                                  │
└──────────────────────────────────────────────────────────┘
        │
        ▼
┌─── JavaScript ───────────────────────────────────────────┐
│  document.getElementById('content').innerHTML = result    │
│  // HTML is rendered in the WebView                       │
└──────────────────────────────────────────────────────────┘
```

**Key insight:** The Markdown-to-HTML conversion happens entirely in Go. The frontend never sees raw Markdown—it only receives and displays the final HTML. This separation means:
- The Go backend owns all business logic
- The frontend is a thin presentation layer
- You can test the rendering pipeline in pure Go without a GUI

### 3.3 Component Responsibilities

| Component | File | Responsibility |
|-----------|------|----------------|
| `main.go` | Entry point | Configure Wails app, embed frontend assets, bind App struct |
| `app.go` | Application logic | File dialogs, file I/O, Markdown rendering, state management |
| `render.go` | Markdown pipeline | Parser configuration, Chroma integration, HTML sanitization |
| `frontend/index.html` | HTML shell | Page structure, content container, toolbar |
| `frontend/app.js` | Frontend logic | Call Go bindings, handle UI events, drag-and-drop |
| `frontend/style.css` | Styling | Typography, layout, dark/light themes, code highlighting |
| `wails.json` | Project config | Build commands, frontend install/build steps |

---

## 4. Project Structure

### 4.1 Directory Layout

```
markdown-viewer/
├── build/                      # Build output directory
│   └── bin/                    # Compiled binaries
├── frontend/                   # Web frontend (embedded into binary)
│   ├── index.html              # Main HTML page
│   ├── app.js                  # Application JavaScript
│   ├── style.css               # Main stylesheet
│   └── src/                    # (optional) Additional JS/CSS modules
├── wailsjs/                    # AUTO-GENERATED — do not edit
│   └── go/
│     └── main/
│       ├── App.js              # JavaScript bindings for App struct
│       └── App.d.ts            # TypeScript declarations
├── app.go                      # Application struct and bound methods
├── main.go                     # Application entry point
├── render.go                   # Markdown rendering pipeline
├── wails.json                  # Wails project configuration
├── go.mod                      # Go module definition
└── go.sum                      # Go module checksums
```

### 4.2 What `wailsjs/` Is and Why It Exists

When you run `wails dev` (or `wails generate module`), Wails scans the Go structs you've bound (via the `Bind` option in `wails.Run()`) and generates:

- **`App.js`**: JavaScript wrapper functions that call through the Wails bridge to your Go methods
- **`App.d.ts`**: TypeScript type declarations so your IDE knows the exact signatures

For example, if your Go code has:

```go
func (a *App) OpenFile() (string, error) { ... }
```

Wails generates:

```javascript
// App.js
export function OpenFile() {
  return window["go"]["main"]["App"]["OpenFile"]();
}
```

```typescript
// App.d.ts
export function OpenFile(): Promise<string>;
```

**Important:** Never manually edit files in `wailsjs/`. They are regenerated every time you run `wails dev` or `wails generate module`. If you change a Go method signature, the bindings update automatically.

---

## 5. Implementation Guide — File by File

### 5.1 `main.go` — The Entry Point

The entry point does exactly one thing: configure and run the Wails application. There is no business logic here.

```go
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
    // Create an instance of our App struct
    app := NewApp()

    // Run the Wails application
    err := wails.Run(&options.App{
        Title:            "MarkDown Viewer",
        Width:            1024,
        Height:           768,
        MinWidth:         480,
        MinHeight:        360,
        AssetServer: &assetserver.Options{
            Assets: assets,  // Embedded frontend files
        },
        OnStartup:  app.startup,   // Called when window is created
        OnShutdown: app.shutdown,   // Called when app is quitting
        Bind: []interface{}{
            app,  // Expose App struct methods to frontend
        },
    })
    if err != nil {
        log.Fatal(err)
    }
}
```

**Line-by-line explanation:**

- `//go:embed all:frontend/dist` — This is a Go compiler directive. It tells the Go toolchain to embed all files from the `frontend/dist/` directory into the compiled binary at build time. The `all:` prefix includes subdirectories. This is how Wails creates a single executable with no external files—your HTML, CSS, and JS are literally compiled into the binary.

- `embed.FS` — A Go type that represents an embedded filesystem. At runtime, `assets` behaves like a read-only filesystem containing your frontend files. When the user runs your application, Wails serves these files to the WebView as if they were on a web server.

- `wails.Run()` — The main Wails function. It creates the native window, sets up the WebView, starts the bridge, and blocks until the application exits.

- `options.App` — A configuration struct. Key fields:
  - `Title`: Window title bar text
  - `Width`/`Height`: Initial window dimensions in pixels
  - `AssetServer.Assets`: The embedded filesystem to serve
  - `OnStartup`: Callback when the WebView is ready (before loading frontend)
  - `OnShutdown`: Callback when the app is closing
  - `Bind`: Slice of struct instances whose public methods become callable from JavaScript

### 5.2 `app.go` — Application Logic

This file defines the `App` struct, which is the bridge between the Go backend and the JavaScript frontend. Every method you want callable from JavaScript must be a **public method** (uppercase first letter) on a struct that is passed to `Bind`.

```go
package main

import (
    "context"
    "fmt"
    "os"
    "path/filepath"
    "strings"

    "github.com/wailsapp/wails/v2/pkg/runtime"
)

// App is the main application struct. Its public methods are exposed
// to the frontend via Wails bindings.
type App struct {
    ctx         context.Context  // Required for Wails runtime calls
    currentFile string           // Path of the currently open file
    theme       string           // "light" or "dark"
    recentFiles []string         // List of recently opened file paths
}

// NewApp creates a new App instance.
func NewApp() *App {
    return &App{
        theme:       "light",
        recentFiles: []string{},
    }
}

// startup is called when the Wails application starts. The context
// is required for all runtime operations (dialogs, events, etc.).
func (a *App) startup(ctx context.Context) {
    a.ctx = ctx
}

// shutdown is called when the application is closing.
func (a *App) shutdown(ctx context.Context) {
    a.saveRecentFiles()
}

// OpenFile shows a native file dialog and returns the rendered HTML.
// This is the primary method called from the frontend.
func (a *App) OpenFile() (string, error) {
    // Show native "Open File" dialog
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

    // Read and render the file
    return a.openFileAtPath(path)
}

// OpenFileAtPath opens a specific file (used for drag-and-drop
// and recent files). The path must be an absolute path.
func (a *App) OpenFileAtPath(path string) (string, error) {
    return a.openFileAtPath(path)
}

// openFileAtPath is the internal implementation shared by OpenFile
// and OpenFileAtPath.
func (a *App) openFileAtPath(path string) (string, error) {
    // Validate file extension
    ext := strings.ToLower(filepath.Ext(path))
    if ext != ".md" && ext != ".markdown" && ext != ".mdown" && ext != ".mkd" {
        return "", fmt.Errorf("not a markdown file: %s", path)
    }

    // Read the file contents
    content, err := os.ReadFile(path)
    if err != nil {
        return "", fmt.Errorf("failed to read file: %w", err)
    }

    // Render markdown to HTML
    htmlContent, err := RenderMarkdown(content)
    if err != nil {
        return "", fmt.Errorf("failed to render markdown: %w", err)
    }

    // Update application state
    a.currentFile = path
    a.addToRecentFiles(path)

    // Update window title to show the current file
    filename := filepath.Base(path)
    runtime.WindowSetTitle(a.ctx, fmt.Sprintf("MarkDown Viewer — %s", filename))

    return htmlContent, nil
}

// GetCurrentFile returns the path of the currently open file.
func (a *App) GetCurrentFile() string {
    return a.currentFile
}

// GetRecentFiles returns the list of recently opened files.
func (a *App) GetRecentFiles() []string {
    return a.recentFiles
}

// ToggleTheme switches between light and dark themes and returns
// the new theme name.
func (a *App) ToggleTheme() string {
    if a.theme == "light" {
        a.theme = "dark"
    } else {
        a.theme = "light"
    }
    return a.theme
}

// GetTheme returns the current theme name.
func (a *App) GetTheme() string {
    return a.theme
}

// addToRecentFiles adds a file path to the recent files list,
// avoiding duplicates and limiting the list size.
func (a *App) addToRecentFiles(path string) {
    // Remove duplicate if exists
    for i, f := range a.recentFiles {
        if f == path {
            a.recentFiles = append(a.recentFiles[:i], a.recentFiles[i+1:]...)
            break
        }
    }
    // Prepend to list
    a.recentFiles = append([]string{path}, a.recentFiles...)
    // Limit to 10 items
    if len(a.recentFiles) > 10 {
        a.recentFiles = a.recentFiles[:10]
    }
}

// saveRecentFiles persists the recent files list to disk.
// (Simplified — in production, use a config directory.)
func (a *App) saveRecentFiles() {
    // TODO: Save to ~/.markdown-viewer/recent.json
}
```

**Key patterns to understand:**

1. **The `ctx context.Context` field:** This is absolutely critical. Wails runtime functions (file dialogs, events, window operations) all require this context. It is set in the `startup` callback and must be saved as a struct field. If you forget to save it, every runtime call will panic.

2. **Public methods = JavaScript bindings:** Any method on a bound struct whose name starts with an uppercase letter (e.g., `OpenFile`, `ToggleTheme`) will be automatically exposed to JavaScript. Private methods (lowercase, e.g., `openFileAtPath`, `addToRecentFiles`) are invisible to the frontend and can only be called from Go.

3. **Return values → Promises:** In Go, `OpenFile()` returns `(string, error)`. In JavaScript, this becomes a `Promise<string>` that resolves with the string on success or rejects with the error. The Wails bridge handles this conversion automatically.

4. **No nil interfaces:** Wails bindings require concrete return types. Don't return `interface{}`; use specific types like `string`, `[]string`, etc.

### 5.3 `render.go` — The Markdown Rendering Pipeline

This file is the heart of the application's functionality. It configures the gomarkdown parser, integrates Chroma for syntax highlighting, and sanitizes the output with Bluemonday.

```go
package main

import (
    "bytes"
    "fmt"
    "io"

    "github.com/alecthomas/chroma"
    chromahtml "github.com/alecthomas/chroma/formatters/html"
    "github.com/alecthomas/chroma/lexers"
    "github.com/alecthomas/chroma/styles"
    "github.com/gomarkdown/markdown"
    "github.com/gomarkdown/markdown/ast"
    "github.com/gomarkdown/markdown/html"
    "github.com/gomarkdown/markdown/parser"
    "github.com/microcosm-cc/bluemonday"
)

// RenderMarkdown converts raw Markdown bytes to sanitized HTML.
func RenderMarkdown(mdContent []byte) (string, error) {
    // Step 1: Parse Markdown into AST
    extensions := parser.CommonExtensions | parser.AutoHeadingIDs |
        parser.NoEmptyLineBeforeBlock | parser.Footnotes |
        parser.Attributes | parser.SuperSubscript
    p := parser.NewWithExtensions(extensions)
    doc := p.Parse(mdContent)

    // Step 2: Create HTML renderer with Chroma highlighting
    renderer := createRenderer()

    // Step 3: Render AST to HTML
    rawHTML := markdown.Render(doc, renderer)

    // Step 4: Sanitize HTML to prevent XSS
    policy := bluemonday.UGCPolicy()
    // Allow syntax highlighting classes and styles
    policy.AllowAttrs("class").OnElements("code", "span", "pre", "div")
    policy.AllowAttrs("style").OnElements("span")
    policy.AllowElements("sup", "sub")
    safeHTML := policy.SanitizeBytes(rawHTML)

    return string(safeHTML), nil
}

// createRenderer builds a gomarkdown HTML renderer with
// syntax highlighting via Chroma.
func createRenderer() *html.Renderer {
    opts := html.RendererOptions{
        Flags:     html.CommonFlags | html.HrefTargetBlank,
        RenderNodeHook: chromaRenderHook,
    }
    return html.NewRenderer(opts)
}

// chromaRenderHook intercepts CodeBlock nodes and renders them
// with syntax highlighting instead of the default plain text.
func chromaRenderHook(
    w io.Writer,
    node ast.Node,
    entering bool,
) (ast.WalkStatus, bool) {
    codeBlock, ok := node.(*ast.CodeBlock)
    if !ok {
        // Not a code block — let the default renderer handle it
        return ast.GoToNext, false
    }

    // We handle rendering, so tell the renderer to skip default
    if !entering {
        return ast.GoToNext, true
    }

    // Extract language from the info string (e.g., "go" from ```go)
    lang := string(codeBlock.Info)
    source := string(codeBlock.Literal)

    // Highlight with Chroma
    highlighted, err := highlightCode(source, lang)
    if err != nil {
        // Fallback: render as plain text code block
        fmt.Fprintf(w, "<pre><code class=\"language-%s\">%s</code></pre>",
            lang, escapeHTML(source))
        return ast.GoToNext, true
    }

    io.WriteString(w, highlighted)
    return ast.GoToNext, true
}

// highlightCode uses Chroma to syntax-highlight source code.
func highlightCode(source, lang string) (string, error) {
    // Get the lexer for the language
    lexer := lexers.Get(lang)
    if lexer == nil {
        lexer = lexers.Analyse(source)
    }
    if lexer == nil {
        lexer = lexers.Fallback
    }
    lexer = chroma.Coalesce(lexer)

    // Use HTML formatter with CSS classes
    formatter := chromahtml.New(
        chromahtml.WithClasses(true),
        chromahtml.TabWidth(4),
        chromahtml.WrapLongLines(true),
    )

    // Choose a style
    style := styles.Get("github")
    if style == nil {
        style = styles.Fallback
    }

    // Tokenize and format
    iterator, err := lexer.Tokenise(nil, source)
    if err != nil {
        return "", err
    }

    var buf bytes.Buffer
    err = formatter.Format(&buf, style, iterator)
    if err != nil {
        return "", err
    }

    // Wrap in a <pre> tag with language class
    return fmt.Sprintf(
        `<pre class="chroma"><code class="language-%s">%s</code></pre>`,
        lang, buf.String(),
    ), nil
}

// escapeHTML provides basic HTML escaping for fallback rendering.
func escapeHTML(s string) string {
    var buf bytes.Buffer
    for _, c := range s {
        switch c {
        case '&':
            buf.WriteString("&amp;")
        case '<':
            buf.WriteString("&lt;")
        case '>':
            buf.WriteString("&gt;")
        case '"':
            buf.WriteString("&quot;")
        default:
            buf.WriteRune(c)
        }
    }
    return buf.String()
}
```

**The rendering pipeline in order:**

1. **Parse:** The Markdown text is parsed into an Abstract Syntax Tree (AST). The AST is a tree of nodes—`Heading`, `Paragraph`, `CodeBlock`, `Link`, `Image`, etc. Each node represents a structural element of the document.

2. **Render:** The HTML renderer walks the AST tree and outputs HTML for each node. Our `chromaRenderHook` intercepts `CodeBlock` nodes to replace them with syntax-highlighted HTML. All other nodes use the default renderer.

3. **Sanitize:** The raw HTML output may contain dangerous elements (e.g., `<script>` tags from raw HTML in the Markdown). Bluemonday strips these while preserving safe formatting.

**Understanding the AST hook pattern:**

The `chromaRenderHook` function follows a specific contract:
- It receives `w io.Writer` (where to write HTML), `node ast.Node` (which node we're rendering), and `entering bool` (whether we're entering or leaving the node in the tree walk).
- It returns `(ast.WalkStatus, bool)`.
  - The `bool`: `true` means "I handled this node, don't use the default renderer." `false` means "I didn't handle it, use the default."
  - The `ast.WalkStatus`: Usually `ast.GoToNext` (continue walking the tree).

For `CodeBlock` nodes (which are leaf nodes, not containers), we only need to render on `entering`. We return `true` to indicate we handled the rendering, and the default renderer is skipped.

### 5.4 `frontend/index.html` — The HTML Shell

```html
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>MarkDown Viewer</title>
    <link rel="stylesheet" href="style.css">
</head>
<body data-theme="light">
    <!-- Toolbar -->
    <div id="toolbar">
        <button id="open-btn" title="Open File (Ctrl+O)">📂 Open</button>
        <span id="filename">No file open</span>
        <button id="theme-btn" title="Toggle Theme">🌙 Dark</button>
    </div>

    <!-- Main content area -->
    <div id="main">
        <!-- Drop zone (shown when no file is open) -->
        <div id="dropzone">
            <div id="dropzone-inner">
                <p>📄 Drop a Markdown file here</p>
                <p class="hint">or click Open to browse</p>
            </div>
        </div>

        <!-- Rendered content (shown when a file is open) -->
        <div id="content" class="markdown-body" style="display:none"></div>
    </div>

    <!-- Recent files sidebar (optional) -->
    <div id="sidebar" style="display:none">
        <h3>Recent Files</h3>
        <ul id="recent-list"></ul>
    </div>

    <script src="app.js"></script>
</body>
</html>
```

**Notes:**
- `data-theme="light"` on `<body>` is used by CSS to switch between light and dark themes.
- The `#dropzone` and `#content` elements are mutually exclusive—you show one or the other.
- The `markdown-body` class on `#content` scopes all Markdown styling to the rendered output area, preventing styles from leaking into the toolbar.

### 5.5 `frontend/app.js` — Frontend Logic

```javascript
// Import Wails-generated bindings for our Go App struct
import { OpenFile, OpenFileAtPath, ToggleTheme, GetTheme,
         GetCurrentFile, GetRecentFiles } from '../wailsjs/go/main/App';

// Import Wails runtime for events
import { EventsOn } from '../wailsjs/runtime/runtime';

// ---- DOM References ----
const openBtn = document.getElementById('open-btn');
const themeBtn = document.getElementById('theme-btn');
const contentDiv = document.getElementById('content');
const dropzone = document.getElementById('dropzone');
const filenameSpan = document.getElementById('filename');

// ---- Event Handlers ----

// Open File button
openBtn.addEventListener('click', async () => {
    try {
        const html = await OpenFile();
        if (html) {
            showContent(html);
        }
    } catch (err) {
        console.error('Failed to open file:', err);
    }
});

// Theme toggle button
themeBtn.addEventListener('click', async () => {
    const theme = await ToggleTheme();
    document.body.setAttribute('data-theme', theme);
    themeBtn.textContent = theme === 'dark' ? '☀️ Light' : '🌙 Dark';
});

// Keyboard shortcut: Ctrl+O to open file
document.addEventListener('keydown', (e) => {
    if ((e.ctrlKey || e.metaKey) && e.key === 'o') {
        e.preventDefault();
        openBtn.click();
    }
});

// ---- Drag and Drop ----

// Prevent default browser drag behavior
document.addEventListener('dragover', (e) => {
    e.preventDefault();
    dropzone.classList.add('drag-over');
});

document.addEventListener('dragleave', () => {
    dropzone.classList.remove('drag-over');
});

document.addEventListener('drop', async (e) => {
    e.preventDefault();
    dropzone.classList.remove('drag-over');

    // Get the dropped file path from Wails
    // Note: Wails v2 supports drag-and-drop via events
    const files = e.dataTransfer.files;
    if (files.length > 0) {
        // In Wails v2, we can't get the full path from the File API
        // for security reasons. We use the runtime event system instead.
        // The file path is sent via a Wails event.
    }
});

// Listen for file drop events from Wails runtime
EventsOn('wails:file-drop', async (path) => {
    try {
        const html = await OpenFileAtPath(path);
        if (html) {
            showContent(html);
        }
    } catch (err) {
        console.error('Failed to open dropped file:', err);
    }
});

// ---- Helper Functions ----

function showContent(html) {
    contentDiv.innerHTML = html;
    contentDiv.style.display = 'block';
    dropzone.style.display = 'none';

    // Update filename display
    GetCurrentFile().then((path) => {
        if (path) {
            const parts = path.split(/[/\\]/);
            filenameSpan.textContent = parts[parts.length - 1];
        }
    });

    // Scroll to top
    contentDiv.scrollTop = 0;
}

// ---- Initialization ----

// Load theme preference
GetTheme().then((theme) => {
    document.body.setAttribute('data-theme', theme);
    themeBtn.textContent = theme === 'dark' ? '☀️ Light' : '🌙 Dark';
});

// Load recent files
GetRecentFiles().then((files) => {
    if (files && files.length > 0) {
        const list = document.getElementById('recent-list');
        files.forEach((path) => {
            const li = document.createElement('li');
            li.textContent = path.split(/[/\\]/).pop();
            li.title = path;
            li.addEventListener('click', async () => {
                try {
                    const html = await OpenFileAtPath(path);
                    if (html) showContent(html);
                } catch (err) {
                    console.error('Failed to open recent file:', err);
                }
            });
            list.appendChild(li);
        });
        document.getElementById('sidebar').style.display = 'block';
    }
});
```

**Key patterns:**

1. **Async/await for Go calls:** Every Wails binding returns a Promise. Use `await` to write clean, sequential code.

2. **Error handling:** Go errors become JavaScript Promise rejections. Always wrap Go calls in `try/catch`.

3. **No direct DOM manipulation from Go:** Go cannot directly modify the DOM. Go returns data; JavaScript updates the UI. This is a fundamental Wails constraint.

### 5.6 `frontend/style.css` — Styling and Theming

```css
/* ---- CSS Custom Properties for Theming ---- */
:root {
    --bg-primary: #ffffff;
    --bg-secondary: #f6f8fa;
    --text-primary: #1f2328;
    --text-secondary: #656d76;
    --border-color: #d1d9e0;
    --accent-color: #0969da;
    --toolbar-bg: #f6f8fa;
    --code-bg: #f6f8fa;
    --dropzone-bg: #f6f8fa;
    --dropzone-border: #d1d9e0;
}

[data-theme="dark"] {
    --bg-primary: #0d1117;
    --bg-secondary: #161b22;
    --text-primary: #e6edf3;
    --text-secondary: #8b949e;
    --border-color: #30363d;
    --accent-color: #58a6ff;
    --toolbar-bg: #161b22;
    --code-bg: #161b22;
    --dropzone-bg: #161b22;
    --dropzone-border: #30363d;
}

/* ---- Base Layout ---- */
* {
    margin: 0;
    padding: 0;
    box-sizing: border-box;
}

body {
    font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Helvetica, Arial, sans-serif;
    background-color: var(--bg-primary);
    color: var(--text-primary);
    height: 100vh;
    display: flex;
    flex-direction: column;
    overflow: hidden;
}

/* ---- Toolbar ---- */
#toolbar {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 8px 16px;
    background-color: var(--toolbar-bg);
    border-bottom: 1px solid var(--border-color);
    flex-shrink: 0;
}

#toolbar button {
    padding: 6px 14px;
    border: 1px solid var(--border-color);
    border-radius: 6px;
    background-color: var(--bg-primary);
    color: var(--text-primary);
    cursor: pointer;
    font-size: 14px;
}

#toolbar button:hover {
    background-color: var(--bg-secondary);
}

#filename {
    flex: 1;
    text-align: center;
    color: var(--text-secondary);
    font-size: 14px;
}

/* ---- Main Content ---- */
#main {
    flex: 1;
    overflow-y: auto;
    padding: 0;
}

/* ---- Drop Zone ---- */
#dropzone {
    display: flex;
    align-items: center;
    justify-content: center;
    height: 100%;
    background-color: var(--dropzone-bg);
}

#dropzone.drag-over {
    border: 3px dashed var(--accent-color);
    background-color: var(--bg-secondary);
}

#dropzone-inner {
    text-align: center;
    color: var(--text-secondary);
}

#dropzone-inner p {
    font-size: 18px;
    margin: 8px 0;
}

#dropzone-inner .hint {
    font-size: 14px;
    opacity: 0.7;
}

/* ---- Markdown Content ---- */
.markdown-body {
    max-width: 980px;
    margin: 0 auto;
    padding: 45px;
    line-height: 1.6;
}

.markdown-body h1 { font-size: 2em; border-bottom: 1px solid var(--border-color); padding-bottom: 0.3em; margin: 24px 0 16px; }
.markdown-body h2 { font-size: 1.5em; border-bottom: 1px solid var(--border-color); padding-bottom: 0.3em; margin: 24px 0 16px; }
.markdown-body h3 { font-size: 1.25em; margin: 24px 0 16px; }
.markdown-body h4 { font-size: 1em; margin: 24px 0 16px; }

.markdown-body p { margin: 0 0 16px; }

.markdown-body a {
    color: var(--accent-color);
    text-decoration: none;
}

.markdown-body a:hover {
    text-decoration: underline;
}

.markdown-body code {
    padding: 0.2em 0.4em;
    margin: 0;
    font-size: 85%;
    background-color: var(--code-bg);
    border-radius: 6px;
}

.markdown-body pre {
    padding: 16px;
    overflow: auto;
    font-size: 85%;
    line-height: 1.45;
    background-color: var(--code-bg);
    border-radius: 6px;
    margin: 0 0 16px;
}

.markdown-body pre code {
    padding: 0;
    margin: 0;
    font-size: 100%;
    background-color: transparent;
    border-radius: 0;
}

.markdown-body blockquote {
    padding: 0 1em;
    color: var(--text-secondary);
    border-left: 0.25em solid var(--border-color);
    margin: 0 0 16px;
}

.markdown-body table {
    border-collapse: collapse;
    width: 100%;
    margin: 0 0 16px;
}

.markdown-body th, .markdown-body td {
    padding: 6px 13px;
    border: 1px solid var(--border-color);
}

.markdown-body th {
    background-color: var(--bg-secondary);
    font-weight: 600;
}

.markdown-body tr:nth-child(even) {
    background-color: var(--bg-secondary);
}

.markdown-body img {
    max-width: 100%;
    height: auto;
}

.markdown-body ul, .markdown-body ol {
    padding-left: 2em;
    margin: 0 0 16px;
}

.markdown-body hr {
    border: 0;
    border-top: 1px solid var(--border-color);
    margin: 24px 0;
}
```

---

## 6. Wails v2 vs v3 — What You Need to Know

This project uses **Wails v2** because v3 is still in alpha. However, understanding the differences helps you plan for future migration.

### 6.1 Key Differences

| Aspect | v2 | v3 |
|--------|----|----|
| App creation | `wails.Run(&options.App{...})` | `application.New(application.Options{...})` + `app.Run()` |
| Binding model | `Bind: []interface{}{app}` | `Services: []application.Service{application.NewService(&svc)}` |
| Context | `context.Context` from `OnStartup` | `context.Context` from `ServiceStartup` |
| File dialogs | `runtime.OpenFileDialog(ctx, ...)` | `app.Dialogs.OpenFile(...)` (no context needed) |
| Events | `runtime.EventsEmit(ctx, ...)` | `app.Event.Emit(...)` |
| Generated bindings | `wailsjs/go/` directory | `frontend/bindings/` directory |
| CLI | `wails dev` / `wails build` | `wails3 dev` / `wails3 build` |

### 6.2 Migration Path (Future)

When v3 becomes stable, migration involves:
1. Replace `wails.Run()` with `application.New()` + `app.Run()`
2. Convert `Bind` structs to `Service` registration
3. Replace `runtime.*` calls with service-level methods
4. Update generated bindings (automatic on `wails3 dev`)

The business logic (rendering, file I/O) does not change at all.

---

## 7. Getting Started: Step-by-Step Setup

### 7.1 Prerequisites

```bash
# 1. Install Go 1.21+
go version  # Should print go1.21 or higher

# 2. Install Node.js 18+ (for frontend dev server)
node --version  # Should print v18 or higher

# 3. Install platform dependencies
# Linux (Ubuntu/Debian):
sudo apt install libgtk-3-dev libwebkit2gtk-4.0-dev

# macOS: Xcode Command Line Tools
xcode-select --install

# Windows: WebView2 (pre-installed on Windows 10/11)

# 4. Install Wails CLI
go install github.com/wailsapp/wails/v2/cmd/wails@latest
wails version  # Should print v2.x.x
```

### 7.2 Create the Project

```bash
# Create a new Wails project using the vanilla template
wails init -n markdown-viewer -t vanilla

# Enter the project directory
cd markdown-viewer

# Run in development mode (hot reload)
wails dev
```

### 7.3 Development Workflow

```bash
# Run with hot reload (frontend + backend)
wails dev

# Build a production binary
wails build

# The binary is saved to build/bin/
```

When `wails dev` is running:
- Frontend changes (HTML/CSS/JS) trigger instant hot reload
- Go changes trigger a rebuild and app restart
- The Wails bindings in `wailsjs/` are regenerated automatically

### 7.4 Build Configuration (`wails.json`)

```json
{
  "$schema": "https://wails.io/schemas/config.v2.json",
  "name": "markdown-viewer",
  "outputfilename": "markdown-viewer",
  "frontend:install": "npm install",
  "frontend:build": "npm run build",
  "frontend:dev:watcher": "npm run dev",
  "frontend:dev:serverUrl": "auto",
  "author": {
    "name": "Your Name"
  }
}
```

---

## 8. Testing Strategy

### 8.1 Unit Tests: Rendering Pipeline

The rendering pipeline (`render.go`) can be tested entirely in Go without a GUI:

```go
package main

import (
    "testing"
)

func TestRenderMarkdown_Heading(t *testing.T) {
    input := []byte("# Hello World")
    result, err := RenderMarkdown(input)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if !contains(result, "<h1") || !contains(result, "Hello World") {
        t.Errorf("expected h1 heading, got: %s", result)
    }
}

func TestRenderMarkdown_CodeBlock(t *testing.T) {
    input := []byte("```go\nfmt.Println(\"hello\")\n```")
    result, err := RenderMarkdown(input)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    // Should contain Chroma highlighting classes
    if !contains(result, "chroma") {
        t.Errorf("expected syntax highlighting, got: %s", result)
    }
}

func TestRenderMarkdown_Table(t *testing.T) {
    input := []byte("| Name | Age |\n|------|-----|\n| Bob  | 27  |")
    result, err := RenderMarkdown(input)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if !contains(result, "<table>") || !contains(result, "Bob") {
        t.Errorf("expected table, got: %s", result)
    }
}

func TestRenderMarkdown_SanitizesScript(t *testing.T) {
    input := []byte("# Title\n<script>alert('xss')</script>")
    result, err := RenderMarkdown(input)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if contains(result, "<script>") {
        t.Errorf("expected script tag to be sanitized, got: %s", result)
    }
}

func contains(s, substr string) bool {
    return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsStr(s, substr))
}

func containsStr(s, substr string) bool {
    for i := 0; i <= len(s)-len(substr); i++ {
        if s[i:i+len(substr)] == substr {
            return true
        }
    }
    return false
}
```

### 8.2 Integration Tests: App Methods

Test the App struct methods by providing a mock context:

```go
func TestApp_ToggleTheme(t *testing.T) {
    app := NewApp()
    
    // Initial theme should be light
    if app.GetTheme() != "light" {
        t.Errorf("expected light theme, got %s", app.GetTheme())
    }
    
    // Toggle to dark
    newTheme := app.ToggleTheme()
    if newTheme != "dark" {
        t.Errorf("expected dark, got %s", newTheme)
    }
    
    // Toggle back to light
    newTheme = app.ToggleTheme()
    if newTheme != "light" {
        t.Errorf("expected light, got %s", newTheme)
    }
}
```

### 8.3 Manual Testing Checklist

- [ ] App launches with correct window title
- [ ] Open File dialog shows only .md files by default
- [ ] Selecting a file renders its content correctly
- [ ] Window title updates to show the filename
- [ ] Drag-and-drop a .md file opens it
- [ ] Theme toggle switches between light and dark
- [ ] Code blocks have syntax highlighting
- [ ] Tables render correctly
- [ ] Links are clickable
- [ ] Images display (if paths are valid)
- [ ] Headings have IDs for anchor linking
- [ ] Keyboard shortcut Ctrl+O opens file dialog
- [ ] Closing and reopening preserves recent files

---

## 9. Common Pitfalls and How to Avoid Them

### 9.1 Forgetting to Save the Context

**The problem:** Wails runtime functions require a `context.Context`. If you call `runtime.OpenFileDialog(a.ctx, ...)` before `a.ctx` is set (i.e., before `startup` is called), the application will crash.

**The fix:** Always save the context in `startup`:

```go
func (a *App) startup(ctx context.Context) {
    a.ctx = ctx  // CRITICAL: Save this!
}
```

### 9.2 Method Not Appearing in Frontend

**The problem:** You added a new Go method but it's not available in `wailsjs/go/main/App.js`.

**The fix:**
1. The method must be **public** (start with uppercase letter): `func (a *App) DoSomething()` ✓, `func (a *App) doSomething()` ✗
2. The struct must be in the `Bind` list in `main.go`
3. Run `wails dev` (or `wails generate module`) to regenerate bindings

### 9.3 Struct Fields Missing in TypeScript

**The problem:** You return a Go struct from a bound method, but some fields are missing in the generated TypeScript model.

**The fix:** All struct fields must have a `json` tag:

```go
// ✗ Missing json tags — fields won't appear in TypeScript
type FileInfo struct {
    Name string
    Size int64
}

// ✓ Correct — json tags are required
type FileInfo struct {
    Name string `json:"name"`
    Size int64  `json:"size"`
}
```

### 9.4 Frontend Build Fails After Go Changes

**The problem:** You changed a Go method signature and now the frontend won't compile because the TypeScript types are out of sync.

**The fix:** Restart `wails dev`. It regenerates bindings on startup.

### 9.5 Blank Window on Linux

**The problem:** The application window opens but shows nothing.

**The fix:** Ensure WebKitGTK is installed:
```bash
sudo apt install libgtk-3-dev libwebkit2gtk-4.0-dev
```

### 9.6 Images Not Loading

**The problem:** Markdown contains image references like `![](./image.png)` but images don't appear.

**The explanation:** Wails serves files from the embedded `frontend/dist/` directory. Relative image paths in Markdown refer to the Markdown file's location on disk, not the embedded assets. To support images, you have two options:

1. **Simple:** Use absolute paths in your Markdown files
2. **Advanced:** Implement an `AssetsHandler` in `options.App` that resolves image paths relative to the currently open Markdown file

```go
// Pseudocode: AssetsHandler for resolving images relative to the markdown file
AssetServer: &assetserver.Options{
    Assets: assets,
    Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // If current file is /home/user/docs/readme.md
        // and the image path is ./images/diagram.png
        // resolve to /home/user/docs/images/diagram.png
        imagePath := filepath.Join(filepath.Dir(a.currentFile), r.URL.Path)
        http.ServeFile(w, r, imagePath)
    }),
},
```

---

## 10. API Reference

### 10.1 Go Bound Methods (Exposed to JavaScript)

| Method | Signature | Description |
|--------|-----------|-------------|
| `OpenFile` | `() → (string, error)` | Shows file dialog, reads and renders Markdown, returns HTML |
| `OpenFileAtPath` | `(path: string) → (string, error)` | Renders a specific Markdown file, returns HTML |
| `GetCurrentFile` | `() → string` | Returns the path of the currently open file |
| `GetRecentFiles` | `() → []string` | Returns the list of recently opened files |
| `ToggleTheme` | `() → string` | Toggles dark/light theme, returns new theme name |
| `GetTheme` | `() → string` | Returns the current theme name ("light" or "dark") |

### 10.2 Wails Runtime Functions Used

| Function | Package | Purpose |
|----------|---------|---------|
| `OpenFileDialog` | `runtime` | Shows native "Open File" dialog |
| `WindowSetTitle` | `runtime` | Updates the window title bar |
| `EventsEmit` | `runtime` | Emits an event to the frontend |
| `EventsOn` | `runtime` | Registers a frontend event listener |

### 10.3 gomarkdown Parser Extensions

| Constant | Effect |
|----------|--------|
| `parser.CommonExtensions` | Baseline CommonMark + tables, fenced code, autolinks, strikethrough |
| `parser.AutoHeadingIDs` | Generate `id` attributes on headings (`# My Title` → `<h1 id="my-title">`) |
| `parser.Footnotes` | Support `[^1]` footnote syntax |
| `parser.Attributes` | Support `{#id .class}` attribute syntax |
| `parser.SuperSubscript` | Support `2^10^` and `H~2~O` |
| `parser.NoEmptyLineBeforeBlock` | Relax paragraph-before-block requirement |

### 10.4 gomarkdown HTML Renderer Flags

| Constant | Effect |
|----------|--------|
| `html.CommonFlags` | Baseline HTML output |
| `html.HrefTargetBlank` | Add `target="_blank"` to all links |

---

## 11. Decision Records

### DR-1: Server-side rendering (Go) vs. client-side rendering (JS)

**Context:** We need to convert Markdown to HTML. This can be done in Go (before sending to the frontend) or in JavaScript (using a library like marked.js).

**Options:**
1. **Go-side rendering** (chosen): Use gomarkdown in Go, send HTML to frontend
2. **JS-side rendering**: Send raw Markdown to frontend, use marked.js to convert

**Decision:** Go-side rendering.

**Rationale:** 
- Single source of truth for rendering logic (no Go/JS divergence)
- Go's type system and testability make the rendering pipeline more reliable
- Reduces frontend complexity (the JS is purely a display layer)
- Security: HTML sanitization happens in Go before the data reaches the WebView
- The downside is that live-preview (showing rendered output as the user types) requires a round-trip through Go, but since this is a viewer (not an editor), that doesn't matter

**Consequences:** Every visual change requires a Go rebuild + frontend refresh, but for a viewer this is acceptable.

### DR-2: Vanilla JS vs. React/Vue/Svelte

**Context:** The frontend needs to display rendered HTML and handle a few button clicks.

**Options:**
1. **Vanilla JS** (chosen): Plain HTML + CSS + JS, no build step
2. **React**: Component-based, rich ecosystem, but adds build complexity
3. **Svelte**: Compiled, minimal runtime, but requires a bundler

**Decision:** Vanilla JS.

**Rationale:**
- The frontend has <100 lines of logic. A framework is overkill.
- No build step means `frontend/dist/` can contain plain files.
- Easier for an intern to understand the full stack.
- Smaller binary size (no framework bundle).

### DR-3: Chroma vs. highlight.js for syntax highlighting

**Context:** Code blocks need syntax highlighting.

**Options:**
1. **Chroma** (chosen): Pure Go, 200+ languages, integrates with gomarkdown's render hook
2. **highlight.js**: JavaScript-based, would require client-side rendering of code blocks

**Decision:** Chroma.

**Rationale:** Keeps all rendering in Go (consistent with DR-1). Chroma's CSS class output integrates cleanly with our styling.

---

## 12. Phased Implementation Plan

### Phase 1: Minimal Viable Viewer (Day 1-2)

**Goal:** Open a Markdown file and display it as HTML.

- [ ] Install Wails CLI and create project from vanilla template
- [ ] Create `render.go` with basic `RenderMarkdown()` using gomarkdown
- [ ] Add `OpenFile()` method to `app.go`
- [ ] Create minimal `index.html` with content div and open button
- [ ] Create `app.js` to call `OpenFile()` and display result
- [ ] Create basic `style.css` with GitHub-like typography
- [ ] Test with a sample `.md` file

**Validation:** Run `wails dev`, click Open, select a `.md` file, see rendered HTML.

### Phase 2: Syntax Highlighting (Day 3)

**Goal:** Code blocks have colored syntax.

- [ ] Add `chroma` dependency: `go get github.com/alecthomas/chroma`
- [ ] Implement `chromaRenderHook` in `render.go`
- [ ] Add Chroma CSS classes to `style.css`
- [ ] Test with Markdown files containing code blocks in various languages

**Validation:** Open a `.md` file with ` ```go ` code blocks and see colored output.

### Phase 3: HTML Sanitization and Polish (Day 4)

**Goal:** The app is safe and looks professional.

- [ ] Add `bluemonday` dependency: `go get github.com/microcosm-cc/bluemonday`
- [ ] Integrate sanitization into `RenderMarkdown()`
- [ ] Add dark/light theme toggle
- [ ] Add drag-and-drop support
- [ ] Add keyboard shortcuts (Ctrl+O)
- [ ] Polish CSS (responsive layout, proper spacing)

**Validation:** Open a `.md` file containing `<script>` tags and verify they're stripped.

### Phase 4: Recent Files and Sidebar (Day 5)

**Goal:** Users can quickly reopen previously viewed files.

- [ ] Implement `recentFiles` list in `app.go`
- [ ] Add sidebar to `index.html`
- [ ] Persist recent files to disk (JSON config file)
- [ ] Wire up recent file clicks in `app.js`

**Validation:** Open several files, close the app, reopen, and verify recent files appear in the sidebar.

---

## 13. File Reference Summary

| File | Absolute Path (in project) | Purpose |
|------|---------------------------|---------|
| `main.go` | `/project/main.go` | Entry point, Wails configuration |
| `app.go` | `/project/app.go` | Application struct, bound methods |
| `render.go` | `/project/render.go` | Markdown → HTML pipeline |
| `frontend/index.html` | `/project/frontend/index.html` | HTML shell |
| `frontend/app.js` | `/project/frontend/app.js` | Frontend JavaScript logic |
| `frontend/style.css` | `/project/frontend/style.css` | Styles and themes |
| `wails.json` | `/project/wails.json` | Wails project configuration |
| `go.mod` | `/project/go.mod` | Go module definition |

---

## 14. Key External References

- **Wails v2 Documentation:** https://wails.io/docs/introduction
- **Wails v3 Architecture:** https://v3.wails.io/concepts/architecture/
- **gomarkdown API:** https://pkg.go.dev/github.com/gomarkdown/markdown
- **gomarkdown Parser Extensions:** https://pkg.go.dev/github.com/gomarkdown/markdown/parser#Extensions
- **gomarkdown HTML Flags:** https://pkg.go.dev/github.com/gomarkdown/markdown/html#Flags
- **Chroma Documentation:** https://github.com/alecthomas/chroma
- **Bluemonday Documentation:** https://github.com/microcosm-cc/bluemonday
- **Wails v2 Runtime Dialog:** https://wails.io/docs/reference/runtime/dialog
- **Wails v3 Events Guide:** https://v3.wails.io/guides/events-reference/
- **Markdown Editor with Wails (article):** https://www.ersin.nz/articles/markdown-editor-with-wails-react-tailwind
- **Advanced Markdown Processing in Go:** https://blog.kowalczyk.info/article/cxn3/advanced-markdown-processing-in-go.html
- **EaGitro/wails-markdown (reference project):** https://github.com/EaGitro/wails-markdown

---

## 15. Risks, Alternatives, and Open Questions

### 15.1 Risks

- **WebView compatibility:** Different platforms' WebViews have slightly different CSS/JS support. Test on all target platforms.
- **Large files:** Very large Markdown files (10MB+) may cause memory pressure since the entire content is loaded into memory. Consider streaming for production use.
- **Image paths:** Relative image paths in Markdown won't resolve unless the AssetsHandler is configured (see §9.6).

### 15.2 Alternatives Considered

- **Electron + marked.js:** Would work but produces 10x larger binaries and uses 10x more memory.
- **Qt/GTK native widgets:** No WebView means you'd need to implement Markdown rendering entirely in native code—much harder.
- **TUI viewer (glow):** Terminal-based, no GUI. Not what we want.
- **Wails v3:** Not yet stable. Will migrate when it reaches GA.

### 15.3 Open Questions

- Should the app support live preview (auto-reload when the file changes on disk)?
- Should the app support multiple tabs (multiple files open simultaneously)?
- Should recent files be stored per-user in XDG_CONFIG_DIR (Linux), ~/Library (macOS), or %APPDATA% (Windows)?
- Should the app support exporting rendered Markdown to PDF?
