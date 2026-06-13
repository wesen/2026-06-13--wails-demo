package main

import (
	"bytes"
	"fmt"
	"io"

	"github.com/alecthomas/chroma/v2"
	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/gomarkdown/markdown"
	"github.com/gomarkdown/markdown/ast"
	"github.com/gomarkdown/markdown/html"
	"github.com/gomarkdown/markdown/parser"
	"github.com/microcosm-cc/bluemonday"
)

// RenderMarkdown converts raw Markdown bytes to sanitized, syntax-highlighted HTML.
// This is the core rendering pipeline: parse → render → sanitize.
func RenderMarkdown(mdContent []byte) (string, error) {
	// Step 1: Parse Markdown into an AST
	extensions := parser.CommonExtensions | parser.AutoHeadingIDs |
		parser.NoEmptyLineBeforeBlock | parser.Footnotes |
		parser.Attributes | parser.SuperSubscript
	p := parser.NewWithExtensions(extensions)
	doc := p.Parse(mdContent)

	// Step 2: Create HTML renderer with Chroma highlighting hook
	renderer := createRenderer()

	// Step 3: Render AST to HTML
	rawHTML := markdown.Render(doc, renderer)

	// Step 4: Sanitize HTML to prevent XSS attacks
	policy := bluemonday.UGCPolicy()
	// Allow syntax highlighting classes and inline styles
	policy.AllowAttrs("class").OnElements("code", "span", "pre", "div")
	policy.AllowAttrs("style").OnElements("span")
	policy.AllowElements("sup", "sub")
	// Allow id attributes on headings (for anchor links)
	policy.AllowAttrs("id").OnElements("h1", "h2", "h3", "h4", "h5", "h6")
	// Allow target="_blank" on links (added by HrefTargetBlank renderer flag)
	policy.AllowAttrs("target").OnElements("a")
	safeHTML := policy.SanitizeBytes(rawHTML)

	return string(safeHTML), nil
}

// createRenderer builds a gomarkdown HTML renderer with syntax highlighting
// via a RenderNodeHook that intercepts CodeBlock nodes.
func createRenderer() *html.Renderer {
	opts := html.RendererOptions{
		Flags:          html.CommonFlags | html.HrefTargetBlank,
		RenderNodeHook: chromaRenderHook,
	}
	return html.NewRenderer(opts)
}

// chromaRenderHook intercepts CodeBlock AST nodes and renders them with
// Chroma syntax highlighting. All other node types fall through to the
// default gomarkdown HTML renderer.
func chromaRenderHook(w io.Writer, node ast.Node, entering bool) (ast.WalkStatus, bool) {
	codeBlock, ok := node.(*ast.CodeBlock)
	if !ok {
		// Not a code block — let the default renderer handle it
		return ast.GoToNext, false
	}

	// Only render on entering (CodeBlock is a leaf node)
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

// highlightCode uses Chroma to produce syntax-highlighted HTML for a code block.
func highlightCode(source, lang string) (string, error) {
	// Get the lexer for the given language
	lexer := lexers.Get(lang)
	if lexer == nil {
		lexer = lexers.Analyse(source)
	}
	if lexer == nil {
		lexer = lexers.Fallback
	}
	lexer = chroma.Coalesce(lexer)

	// HTML formatter with CSS classes (no inline styles for cleaner output)
	formatter := chromahtml.New(
		chromahtml.WithClasses(true),
		chromahtml.TabWidth(4),
		chromahtml.WrapLongLines(true),
	)

	// Use GitHub-style color scheme
	style := styles.Get("github")
	if style == nil {
		style = styles.Fallback
	}

	// Tokenize and format
	iterator, err := lexer.Tokenise(nil, source)
	if err != nil {
		return "", fmt.Errorf("chroma tokenise error: %w", err)
	}

	var buf bytes.Buffer
	if err := formatter.Format(&buf, style, iterator); err != nil {
		return "", fmt.Errorf("chroma format error: %w", err)
	}

	// Wrap in a <pre> tag with language class for CSS targeting
	return fmt.Sprintf(
		`<pre class="chroma"><code class="language-%s">%s</code></pre>`,
		lang, buf.String(),
	), nil
}

// escapeHTML provides basic HTML entity escaping for fallback code rendering.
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
