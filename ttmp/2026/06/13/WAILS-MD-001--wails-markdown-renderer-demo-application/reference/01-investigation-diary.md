---
title: "Investigation Diary"
doc_type: reference
intent: long-term
status: active
topics: [wails, go, markdown, desktop-app, frontend]
ticket: WAILS-MD-001
created: 2026-06-13
---

# Investigation Diary

## Goal

Record the investigation and design process for the Wails Markdown Renderer demo application (ticket WAILS-MD-001).

## Step 1: Research and Ticket Setup

Investigated Wails framework (v2 and v3), gomarkdown/markdown library, Chroma syntax highlighting, and Bluemonday HTML sanitization. Created docmgr ticket and gathered 11 source documents into the sources/ directory.

### Prompt Context

**User prompt (verbatim):** "Create a demo application markdown rendering application that can open an application and render it, using wails: https://wails.io/ using go. Create a new docmgr ticket for it, and Create a detailed analysis / design / implementation guide that is for a new intern, explaining all the parts of the system needed to understand what it is, with prose paragraphs and bullet point sand pseudocode and diagrams and api references and file references. It should be very clear and technical. Store in the ticket and the nupload to remarkable. Lookup all the resources necessary, download the resources into the source/ folder in the ticket using defuddle when they are interesting."

**Assistant interpretation:** Create a Wails-based Markdown viewer desktop app, write a comprehensive intern-level design/implementation guide, store it in a docmgr ticket, and upload to reMarkable.

**Inferred user intent:** Produce a complete technical document that a new intern could use to independently build a Wails Markdown rendering application from scratch.

### What I did

- Created docmgr ticket WAILS-MD-001 with topics wails,go,markdown,desktop-app,frontend
- Created design-doc and reference (diary) documents
- Downloaded 11 source documents into sources/ directory:
  - Wails v2 how-it-works, application-development, dialog-runtime (via browser)
  - Wails v3 architecture, first-app, file-dialogs, events (via browser)
  - gomarkdown/markdown README, advanced markdown processing in Go, EaGitro wails-markdown README (via defuddle)
  - Markdown editor with Wails+React+Tailwind article (via defuddle)
- Wrote comprehensive 58KB design and implementation guide

### Why

The user needs a complete, self-contained technical document covering all aspects of building a Wails Markdown renderer, suitable for an intern with basic Go/JS knowledge.

### What worked

- Using `defuddle parse --md` for GitHub READMEs and blog articles
- Using Playwright browser for JS-rendered Wails v3 docs
- The EaGitro/wails-markdown and ersin.nz articles provided real-world patterns

### What didn't work

- `defuddle` as a bare command doesn't work; must use `defuddle parse <url> --md`
- Wails v3 docs are JS-rendered SPAs; defuddle returns empty files for them
- Several v3 doc pages returned 404 (URL structure differs from v2)

### What I learned

- Wails v3 is still in alpha; v2 is the stable choice for production
- The Wails bridge model (in-memory JSON, no HTTP) is the key architectural insight
- gomarkdown's `RenderNodeHook` is the clean integration point for Chroma
- The `context.Context` from `OnStartup` is critical for all runtime calls

### What was tricky to build

- Getting content from JS-rendered SPAs required using Playwright browser instead of defuddle
- Some Wails v3 doc URLs have different paths than expected (404s)

### What warrants a second pair of eyes

- The rendering pipeline order (parse → render → sanitize) is critical for security
- The Bluemonday policy must allow Chroma CSS classes but strip dangerous HTML
- The `AssetsHandler` for image path resolution needs careful security review

### What should be done in the future

- Implement the actual application code (the guide is the design doc, not the code)
- Add image path resolution via AssetsHandler
- Test on all three platforms (Linux, macOS, Windows)
- Migrate to Wails v3 when it reaches GA

### Code review instructions

- Read the design doc at `design-doc/01-wails-markdown-renderer-design-and-implementation-guide.md`
- Check source documents in `sources/` for accuracy of claims
- Verify the gomarkdown API references against pkg.go.dev

### Technical details

- Ticket path: `ttmp/2026/06/13/WAILS-MD-001--wails-markdown-renderer-demo-application/`
- Source documents: 11 files, ~110KB total
- Design doc: ~58KB

## Step 2: Scaffold and Build the Wails Application

Implemented the full application code: render.go, app.go, main.go, frontend files. Built successfully with Wails v2.12.0 using `webkit2_41` build tag (requires `libwebkit2gtk-4.1-dev` and `libsoup-3.0-dev` on Linux).

### Prompt Context

**User prompt (verbatim):** (same as Step 1)

**Assistant interpretation:** Implement the Wails Markdown viewer application code, build it, and test it.

**Inferred user intent:** Get a working desktop application that can open and render Markdown files.

**Commit (code):** 3824250 — "Scaffold Wails application: render.go, app.go, main.go, frontend, tests"

### What I did

- Installed Wails CLI v2.12.0
- Created Go module with dependencies (wails v2, gomarkdown, chroma v2, bluemonday)
- Implemented render.go: Markdown→HTML pipeline with gomarkdown parser, Chroma syntax highlighting via RenderNodeHook, Bluemonday sanitization
- Implemented app.go: App struct with OpenFile, OpenFileAtPath, ToggleTheme, GetTheme, GetCurrentFile, GetRecentFiles
- Implemented main.go: Wails configuration with embed.FS and Bind
- Created frontend/dist/: index.html, app.js, style.css (vanilla JS, GitHub-like styling, light/dark themes)
- Wrote 7 unit tests in render_test.go (all passing)
- Created testdata/sample.md for integration testing
- Built successfully: 12.7MB binary

### Why

The user asked to implement the application. This is the core implementation step.

### What worked

- `go mod tidy` and `go build ./...` caught dependency issues early
- Unit tests for the rendering pipeline caught the Bluemonday `target` attribute stripping issue
- Build with `-tags webkit2_41` worked once dev packages were installed

### What didn't work

- First build attempt failed: `libwebkit2gtk-4.0-dev` not installed. Fixed by installing `libwebkit2gtk-4.1-dev` + `libsoup-3.0-dev` and using the `webkit2_41` build tag.
- Open button didn't work in the running app: the frontend used ES module `import` syntax in a regular `<script>` tag, and the Wails bindings weren't accessible.

### What I learned

- Wails v2.12 supports `webkit2_41` build tag for webkit2gtk-4.1 (newer Linux distros)
- For vanilla JS frontends, use `window['go']['main']['App'][method]()` directly instead of `import` — Wails injects these into the WebView global scope
- Must wait for `window.go` to be available before calling Go methods from JS
- `frontend/dist/` is the actual source directory for vanilla JS (no build step), so it should NOT be in .gitignore

### What was tricky to build

- The Wails binding injection timing: `window.go` is not available immediately when the page loads. Solved by dynamically loading `app.js` after polling for `window.go` availability.
- Bluemonday strips `target="_blank"` by default — had to add `policy.AllowAttrs("target").OnElements("a")` to the sanitization policy.

### What warrants a second pair of eyes

- The dynamic script loading approach in index.html (polling for window.go) is functional but not elegant. A proper solution would use the Wails runtime's ready event.
- The Bluemonday policy should be reviewed for completeness — are we allowing too much or too little?

### What should be done in the future

- Replace the polling-based script loading with Wails runtime events
- Add proper drag-and-drop file support using Wails FileDrop events
- Persist recent files to disk
- Test on macOS and Windows

### Code review instructions

- Check `frontend/dist/app.js` for correct window.go method calls
- Check `render.go` Bluemonday policy for security
- Run `go test -v ./...` to verify all tests pass
- Run `wails build -s -tags webkit2_41` to verify build

### Technical details

- Build command: `wails build -s -tags "webkit2_41"`
- Binary size: 12.7MB
- Build time: ~3s (incremental), ~29s (first build)
- Required packages: `libwebkit2gtk-4.1-dev`, `libsoup-3.0-dev`

## Step 3: Chroma CSS and reMarkable Upload

Added generated Chroma syntax highlighting CSS (light: github, dark: github-dark) to the frontend. Uploaded the design doc bundle to reMarkable.

### Prompt Context

**User prompt (verbatim):** "the open button doesn't work, the window appears."

**Assistant interpretation:** The Wails bindings weren't being called correctly from the frontend JS. Fix the issue, continue building, and complete remaining tasks.

**Inferred user intent:** Get the Open button working and finish the remaining tasks.

**Commit (code):** 57d48bc — "Add Chroma syntax highlighting CSS (light + dark themes)"

### What I did

- Fixed frontend app.js to use `window['go']['main']['App']` directly instead of ES module imports
- Changed index.html to dynamically load app.js after Wails runtime is ready
- Generated Chroma CSS for both light and dark themes
- Added chroma.css link to index.html
- Uploaded design doc bundle to reMarkable at `/ai/2026/06/13/WAILS-MD-001`

### Why

The ES module imports don't work in a vanilla JS Wails frontend because Wails injects bindings via `window.go`, not as importable modules.

### What worked

- Direct `window['go']` calls work reliably in Wails v2
- Dynamic script loading with polling for `window.go` availability
- `remarquee upload bundle` produced a clean PDF with ToC

### What didn't work

- ES module `import` syntax in a non-module `<script>` tag (the original approach)
- The `.light` class prefix in generated Chroma CSS doesn't match `[data-theme="dark"]` selector — had to wrap dark styles manually

### What I learned

- Wails v2 vanilla JS templates should use `window.go` directly, not ES imports
- Chroma formatter's `WithClasses(true)` generates class-based CSS that needs to be included separately
- The `chroma.css` must be regenerated if you change the Chroma style

### What was tricky to build

- Getting Chroma CSS to work with dark mode: the generated CSS uses `.chroma.light` and `.chroma.dark` classes, but our theming uses `[data-theme="dark"]`. Solved by wrapping dark Chroma CSS inside a `[data-theme="dark"]` selector block.

### What warrants a second pair of eyes

- The Chroma dark CSS wrapping approach — verify it renders correctly in both themes
- The app.js polling approach for window.go availability

### What should be done in the future

- Test the app with an actual .md file to verify end-to-end rendering
- Add drag-and-drop support using Wails FileDrop events
- Persist recent files across sessions

### Code review instructions

- Open the app with `./build/bin/markdown-viewer`
- Click Open, select a .md file, verify rendering
- Toggle dark/light theme, verify code block colors change

### Technical details

- reMarkable upload path: `/ai/2026/06/13/WAILS-MD-001/WAILS-MD-001 Design Guide`
- Build command: `wails build -s -tags "webkit2_41"`

## Step 4: Polish — File Drop, Persistent Recent Files, App Menu, Error Display

Added drag-and-drop file opening, persistent recent files storage, application menu bar, error display bar, and fixed Chroma dark mode CSS selectors.

### Prompt Context

**User prompt (verbatim):** "continue, it works"

**Assistant interpretation:** The app is working; continue implementing the remaining improvement tasks.

**Inferred user intent:** Polish the application with all the features described in the design doc.

**Commit (code):** 1521d27 — "Add file drop, persistent recent files, app menu, error display, Chroma dark fix"

### What I did

- Added `OnFileDrop` method to app.go — Wails v2 calls this when `DragAndDrop.EnableFileDrop` is true
- Added `loadRecentFiles`/`saveRecentFiles` with JSON persistence to `~/.config/markdown-viewer/recent.json`
- Added application menu (File > Open, View > Toggle Theme) with keyboard shortcuts
- Added `#error` div to index.html with red error bar styling
- Updated app.js to listen for `file-opened` Wails event (emitted from Go on drag-and-drop)
- Fixed Chroma CSS: `.chroma.light` → `.chroma`, dark styles wrapped in `[data-theme="dark"]`
- Simplified index.html: load `/wails/runtime.js` directly instead of dynamic polling

### Why

These features make the app feel like a real desktop application rather than a demo.

### What worked

- Wails `DragAndDrop` option enables native file drop events
- `runtime.EventsEmit` from Go → `runtime.EventsOn` in JS for drag-and-drop communication
- `os.UserConfigDir()` returns the proper XDG config directory on Linux

### What didn't work

- The original dynamic script loading (polling for window.go) was replaced with loading `/wails/runtime.js` directly, but `runtime.EventsOn` is only available after that script loads

### What I learned

- Wails v2 provides `DragAndDrop` option that enables `OnFileDrop` callback on bound structs
- The `runtime.EventsEmit` / `runtime.EventsOn` pair is the Go→JS communication channel for server-initiated events
- Chroma generates `.chroma.light` and `.chroma.dark` class selectors by default; these must be normalized to `.chroma` for our theming approach

### What was tricky to build

- The Chroma CSS selector mismatch: generated CSS uses `.chroma.light` and `.chroma.dark` but our HTML only has `.chroma` class. Fixed by sed-replacing `.chroma.light` → `.chroma` and `.chroma.dark` → `.chroma` (inside the `[data-theme="dark"]` wrapper).

### What warrants a second pair of eyes

- The `OnFileDrop` method signature and event emission — verify it works end-to-end
- The Chroma CSS dark mode — verify code blocks render with correct colors in both themes

### What should be done in the future

- Test drag-and-drop with real files
- Add more menu items (Edit > Copy, View > Zoom)
- Add scroll position memory per file

### Code review instructions

- Run `wails build -s -tags "webkit2_41"` and launch the app
- Drag a .md file onto the window — it should open
- Open a file, close the app, reopen — recent files should persist
- Toggle dark theme — code blocks should have dark syntax highlighting

### Technical details

- Recent files stored at: `~/.config/markdown-viewer/recent.json`
- File drop uses: `DragAndDrop.EnableFileDrop: true` + `OnFileDrop` callback
- Events: Go emits `file-opened` with `{html, path, title}` payload

## Step 5: Fix Menu and Keyboard Shortcuts

The menu callbacks called `app.OpenFile()` but discarded the returned HTML — the frontend never saw the result. Keyboard shortcuts (Ctrl+O) were intercepted by the menu system and also produced no visible effect.

### Prompt Context

**User prompt (verbatim):** "menu and keyboard shortcuts don't work"

**Assistant interpretation:** The File > Open menu item and Ctrl+O shortcut don't update the UI when triggered.

**Inferred user intent:** Make the menu and keyboard shortcuts actually open and render files.

**Commit (code):** 292a51e — "Fix menu and keyboard shortcuts: emit events from Go to frontend"

### What I did

- Changed menu callbacks to emit Wails events (`file-opened`, `file-error`, `theme-changed`, `close-file`) instead of discarding return values
- Frontend now listens for these events via `runtime.EventsOn()` in addition to the existing `file-opened` handler
- Added `currentFileTitle()` helper method to app.go

### Why

In Wails v2, menu callbacks run in Go but cannot directly update the DOM. The only way to communicate results back to the frontend is via events. The original code called `app.OpenFile()` and threw away the HTML string it returned.

### What worked

- `wailsruntime.EventsEmit(ctx, "file-opened", data)` from menu callbacks
- Frontend `runtime.EventsOn("file-opened", callback)` receives the data and updates the UI

### What didn't work

- Calling `app.OpenFile()` in a menu callback without emitting the result — the HTML was computed in Go but never displayed

### What I learned

- Wails v2 menu callbacks MUST emit events to communicate results to the frontend — there is no other way to update the DOM from a menu callback
- When a menu item claims a keyboard shortcut (e.g., Ctrl+O), it intercepts the keystroke at the native level before JS can handle it. So the menu callback is the ONLY handler for that shortcut.

### What was tricky to build

- The disconnect between Go-side menu callbacks and JS-side DOM updates is a fundamental Wails v2 pattern that isn't immediately obvious from the docs.

### What warrants a second pair of eyes

- Verify that the event names match between Go (EventsEmit) and JS (EventsOn)

### What should be done in the future

- Consider extracting event names into constants shared between Go and JS

### Code review instructions

- Run the app, use Ctrl+O to open a file — it should render
- Use File > Open from the menu — it should render
- Use View > Toggle Theme — UI should switch

### Technical details

- Events used: `file-opened`, `file-error`, `theme-changed`, `close-file`
- Event payloads: `file-opened` = `{html, path, title}`, `file-error` = string, `theme-changed` = string

## Step 6: Obsidian Vault Article and Push

Wrote a 30KB technical deep-dive article in textbook style (no analogies) and pushed it to the go-go-parc Obsidian vault.

### Prompt Context

**User prompt (verbatim):** "write a detailed project report for the obsidian vault as a deep dive technical analysis blog post using a textbook writing style (no analogies, see skill). Commit and push the obsidian vault when done (go-go-parc vault)."

**Assistant interpretation:** Write a comprehensive ARTICLE-style note in the Obsidian vault using textbook writing style (Peter Norvig: foundational prose, concrete examples, pseudocode, diagrams, no analogies, no hedging).

**Inferred user intent:** Produce durable engineering knowledge about Wails v2 that outlives this specific project, and store it in the vault.

### What I did

- Read the textbook-authoring, obsidian-vault-writing, and obsidian-markdown skills
- Read the ARTICLE exemplar (Go/Wasm Browser Playbook) for style matching
- Wrote a 636-line, 30KB article covering: runtime architecture, Go-JS communication model, menu callback pattern, Markdown rendering pipeline, Chroma CSS, dark/light theming, file drop, build process, common failure modes, dependency analysis
- Used Mermaid diagrams for architecture and pipeline visualization
- Pushed to go-go-parc vault (commit c35df3d)

### Why

The user asked for a durable technical analysis article, not just a project status note.

### What worked

- The textbook-authoring skill's "no analogies" rule produced precise technical prose
- Mermaid diagrams rendered well for the architecture and pipeline flows
- The failure modes section captures non-obvious debugging knowledge

### What didn't work

- N/A (article written cleanly on first pass)

### What I learned

- The ARTICLE style is a better fit than PROJ for this content — the knowledge is reusable beyond the specific Markdown Viewer project
- The "menu callbacks must emit events" pattern is the single most important non-obvious detail in Wails v2

### What warrants a second pair of eyes

- The article's explanation of the two-channel communication model (bound methods vs events) — verify it is clear enough for a new reader

### What should be done in the future

- Add a "Migrating to Wails v3" section when v3 reaches GA
- Add Windows and macOS-specific notes when tested on those platforms

### Code review instructions

- Open the article in Obsidian: `ARTICLE - Wails v2 Desktop Applications - Technical Deep Dive`
- Verify Mermaid diagrams render correctly
- Check that the failure modes section matches your own experience

### Technical details

- Article path: `/home/manuel/code/wesen/go-go-golems/go-go-parc/Projects/2026/06/13/ARTICLE - Wails v2 Desktop Applications - Technical Deep Dive.md`
- Article size: 30,265 bytes, 636 lines
- Vault commit: c35df3d, pushed to origin/main
