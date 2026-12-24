package blog

import (
	"bytes"
	"html/template"
	"io"
	"net/url"
	"strings"

	"github.com/alecthomas/chroma/v2"
	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/extension"
	extast "github.com/yuin/goldmark/v2/extension/ast"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer"
	"github.com/yuin/goldmark/v2/renderer/html"
	"github.com/yuin/goldmark/v2/text"
	"github.com/yuin/goldmark/v2/util"

	"github.com/rustatian/rustatian.me/internal/profile"
)

const calloutAttr = "data-callout"

var (
	siteHost = func() string {
		u, err := url.Parse(profile.SiteURL)
		if err != nil {
			return ""
		}
		return u.Hostname()
	}()
	codeFormatter = chromahtml.New(
		chromahtml.WithClasses(true),
		chromahtml.WithAllClasses(true),
		chromahtml.PreventSurroundingPre(true),
		chromahtml.ClassPrefix("tok-"),
	)
	mdParser = parser.New(
		parser.WithExtensions(extension.NewTableParser()),
		parser.WithAutoHeadingID(),
		parser.WithASTTransformers(util.Prioritized[parser.ASTTransformer](blogTransformer{}, 100)),
	)
	mdRenderer = html.New(
		html.WithExtensions(
			extension.NewTableHTMLRenderer(
				extension.WithTableCellAlignMethod(extension.TableCellAlignNone),
			),
		),
		html.WithNodeRendererDecorator(extast.KindTable, decorateTable),
		html.WithNodeRenderer(ast.KindCodeBlock, html.NodeRendererFunc(renderCodeBlock)),
		html.WithNodeRendererDecorator(ast.KindBlockquote, decorateBlockquote),
	)
)

type blogTransformer struct{}

func (blogTransformer) Transform(doc *ast.Document, reader text.Reader, _ parser.Context) {
	source := reader.Source()
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch v := n.(type) {
		case *extast.TableCell:
			applyTableCellClass(v)
		case *ast.Link:
			applyLinkAttrs(v, source)
		case *ast.Blockquote:
			applyCalloutAttr(v, source)
		}
		return ast.WalkContinue, nil
	})
}

func applyTableCellClass(cell *extast.TableCell) {
	var cls string
	switch cell.Alignment {
	case extast.AlignRight:
		cls = "col-right tabular"
	case extast.AlignCenter:
		cls = "col-center"
	case extast.AlignLeft:
		cls = "col-left"
	default:
		return
	}
	cell.SetAttribute("class", text.NewMultiLineValueFromString(cls, text.IdentityDecoder))
}

func applyLinkAttrs(link *ast.Link, source []byte) {
	link.SetAttribute("class", text.NewMultiLineValueFromString("doc-link", text.IdentityDecoder))
	if !isExternalHTTPURL(link.Destination.Value(source)) {
		return
	}
	link.SetAttribute("target", text.NewMultiLineValueFromString("_blank", text.IdentityDecoder))
	link.SetAttribute("rel", text.NewMultiLineValueFromString("noopener noreferrer", text.IdentityDecoder))
}

func isExternalHTTPURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	if (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return false
	}
	return !strings.EqualFold(u.Hostname(), siteHost)
}

func applyCalloutAttr(bq *ast.Blockquote, source []byte) {
	firstPara, ok := bq.FirstChild().(*ast.Paragraph)
	if !ok {
		return
	}

	var raw strings.Builder
	var consumed []*ast.Text
	var last *ast.Text
	// Goldmark splits leading '[' into a separate Text node when scanning link syntax.
	for node := firstPara.FirstChild(); node != nil; node = node.NextSibling() {
		t, ok := node.(*ast.Text)
		if !ok {
			break
		}
		raw.WriteString(t.Value.Value(source))
		consumed = append(consumed, t)
		last = t
		if t.SoftLineBreak() || t.HardLineBreak() || raw.Len() >= len("[!WARNING]") {
			break
		}
	}

	s := raw.String()
	var kind, rest string
	if trimmed, ok := strings.CutPrefix(s, "[!NOTE]"); ok {
		kind = "info"
		rest = trimmed
	} else if trimmed, ok := strings.CutPrefix(s, "[!WARNING]"); ok {
		kind = "warning"
		rest = trimmed
	} else {
		return
	}

	if rest == "" && last.NextSibling() != nil && !last.SoftLineBreak() && !last.HardLineBreak() {
		return
	}
	if rest != "" && !strings.HasPrefix(rest, " ") && !strings.HasPrefix(rest, "\t") {
		return
	}
	if rest == "" {
		for _, t := range consumed {
			firstPara.RemoveChild(t)
		}
		if firstPara.ChildCount() == 0 {
			bq.RemoveChild(firstPara)
		}
	} else {
		for _, t := range consumed[:len(consumed)-1] {
			firstPara.RemoveChild(t)
		}
		trimmed := strings.TrimLeft(rest, " \t")
		last.Value = text.NewSingleLineValueFromString(trimmed, text.IdentityDecoder)
	}
	bq.SetAttribute(calloutAttr, text.NewMultiLineValueFromString(kind, text.IdentityDecoder))
}

func decorateTable(next html.NodeRenderer) html.NodeRenderer {
	return html.NodeRendererFunc(func(w io.Writer, source []byte, n ast.Node, entering bool, rc renderer.Context) (ast.WalkStatus, error) {
		bw := w.(util.BufWriter)
		if entering {
			_, _ = bw.WriteString(`<div class="table-wrap" tabindex="0" role="region" aria-label="Data table">` + "\n")
		}
		status, err := next.Render(w, source, n, entering, rc)
		if !entering && err == nil {
			_, _ = bw.WriteString("</div>\n")
		}
		return status, err
	})
}

func decorateBlockquote(next html.NodeRenderer) html.NodeRenderer {
	return html.NodeRendererFunc(func(w io.Writer, source []byte, n ast.Node, entering bool, rc renderer.Context) (ast.WalkStatus, error) {
		val, ok := n.Attribute(calloutAttr)
		if !ok {
			return next.Render(w, source, n, entering, rc)
		}
		bw := w.(util.BufWriter)
		if entering {
			switch val.Value(source) {
			case "warning":
				_, _ = bw.WriteString(`<aside class="callout callout-warning" role="note">` + "\n")
			default:
				_, _ = bw.WriteString(`<aside class="callout callout-info" role="note">` + "\n")
			}
			return ast.WalkContinue, nil
		}
		_, _ = bw.WriteString("</aside>\n")
		return ast.WalkContinue, nil
	})
}

func renderCodeBlock(w io.Writer, source []byte, n ast.Node, entering bool, rc renderer.Context) (ast.WalkStatus, error) {
	cb, ok := n.(*ast.CodeBlock)
	if !ok {
		return ast.WalkContinue, nil
	}
	bw := w.(util.BufWriter)
	lang, hasLang := cb.Language(source)
	if hasLang && lang == "figure" {
		if figHTML, ok := renderFigure(strings.TrimSpace(cb.Value.Str(source))); ok {
			if entering {
				_, _ = bw.WriteString(figHTML)
			}
			return ast.WalkSkipChildren, nil
		}
	}
	if !entering {
		_, _ = bw.WriteString("</code></pre></div>\n")
		return ast.WalkContinue, nil
	}

	tw := html.ContextTextWriter(rc)
	_, _ = bw.WriteString(`<div class="code-block"><pre tabindex="0"><code`)
	if hasLang && lang != "" {
		_, _ = bw.WriteString(` class="language-`)
		_, _ = tw.WriteString(lang)
		_ = bw.WriteByte('"')
	}
	_ = bw.WriteByte('>')
	if !hasLang || lang == "" || !highlightCode(bw, lang, cb.Value.Str(source)) {
		_, _ = cb.Value.WriteTo(tw, source)
	}
	return ast.WalkContinue, nil
}

func highlightCode(w io.Writer, lang, code string) bool {
	lexer := lexers.Get(lang)
	if lexer == nil {
		return false
	}
	lexer = chroma.Coalesce(lexer)
	iter, err := lexer.Tokenise(nil, code)
	if err != nil {
		return false
	}
	var buf bytes.Buffer
	if err := codeFormatter.Format(&buf, styles.Fallback, iter); err != nil {
		return false
	}
	_, _ = w.Write(buf.Bytes())
	return true
}

func renderMarkdown(source []byte) (template.HTML, error) {
	doc := mdParser.Parse(source)
	var buf bytes.Buffer
	if err := mdRenderer.Render(&buf, source, doc); err != nil {
		return "", err
	}
	return template.HTML(buf.String()), nil
}
