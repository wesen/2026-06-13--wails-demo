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
