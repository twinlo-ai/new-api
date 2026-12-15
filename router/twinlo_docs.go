package router

// Twinlo: Markdown copies of the API docs page for AI assistants: /llms.txt
// (an index), /llms-full.txt (English) and /llms-full.zh.txt (Chinese). They
// are made from the page itself, so the two never drift apart, and name the
// address they are served from.

import (
	"bytes"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/net/html"
)

// twinloDocsBase stands for the site address in the page and its copies.
const twinloDocsBase = "$TWINLO_BASE_URL"

type twinloDocsMarkdown struct {
	zh string
	en string
}

var twinloSpaces = regexp.MustCompile(`\s+`)

func twinloHasClass(n *html.Node, class string) bool {
	for _, attr := range n.Attr {
		if attr.Key == "class" {
			for _, value := range strings.Fields(attr.Val) {
				if value == class {
					return true
				}
			}
		}
	}
	return false
}

func twinloAttr(n *html.Node, key string) string {
	for _, attr := range n.Attr {
		if attr.Key == key {
			return attr.Val
		}
	}
	return ""
}

// twinloRawText is all text below n, as written (for code blocks).
func twinloRawText(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return b.String()
}

// twinloInline renders the inline content inside n; br becomes newline.
func twinloInline(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		switch n.Type {
		case html.TextNode:
			b.WriteString(twinloSpaces.ReplaceAllString(n.Data, " "))
			return
		case html.ElementNode:
			switch n.Data {
			case "br":
				b.WriteString("\n")
				return
			case "code":
				b.WriteString("`" + strings.TrimSpace(twinloRawText(n)) + "`")
				return
			case "b", "strong":
				b.WriteString("**" + strings.TrimSpace(twinloInline(n)) + "**")
				return
			case "a":
				text := strings.TrimSpace(twinloInline(n))
				if href := twinloAttr(n, "href"); href != "" && !strings.HasPrefix(href, "#") {
					b.WriteString("[" + text + "](" + href + ")")
				} else {
					b.WriteString(text)
				}
				return
			case "span":
				if twinloHasClass(n, "method") {
					b.WriteString(strings.TrimSpace(twinloRawText(n)) + " ")
					return
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	// The children of n: callers render n's own tag themselves.
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		walk(c)
	}
	lines := strings.Split(b.String(), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSpace(line)
	}
	return strings.Join(lines, "\n")
}

func twinloCodeLanguage(code string) string {
	switch {
	case strings.HasPrefix(code, "curl"), strings.HasPrefix(code, "export"):
		return "bash"
	case strings.HasPrefix(code, "from "), strings.HasPrefix(code, "import "):
		return "python"
	case strings.HasPrefix(code, "{"), strings.HasPrefix(code, "\"content\""):
		return "json"
	}
	return ""
}

func twinloTable(n *html.Node, b *strings.Builder) {
	var rows [][]string
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "tr" {
			var cells []string
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				if c.Type == html.ElementNode && (c.Data == "td" || c.Data == "th") {
					cell := strings.ReplaceAll(twinloInline(c), "\n", " ")
					cells = append(cells, strings.ReplaceAll(cell, "|", "\\|"))
				}
			}
			rows = append(rows, cells)
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	for i, row := range rows {
		b.WriteString("| " + strings.Join(row, " | ") + " |\n")
		if i == 0 {
			b.WriteString("|" + strings.Repeat(" --- |", len(row)) + "\n")
		}
	}
	b.WriteString("\n")
}

func twinloBlock(n *html.Node, b *strings.Builder) {
	switch n.Type {
	case html.TextNode:
		if text := strings.TrimSpace(twinloSpaces.ReplaceAllString(n.Data, " ")); text != "" {
			b.WriteString(text + "\n\n")
		}
		return
	case html.ElementNode:
	default:
		return
	}
	switch n.Data {
	case "h1", "h2", "h3":
		level, _ := strconv.Atoi(n.Data[1:])
		b.WriteString(strings.Repeat("#", level) + " " + twinloInline(n) + "\n\n")
	case "p":
		if text := twinloInline(n); text != "" {
			b.WriteString(text + "\n\n")
		}
	case "ol", "ul":
		index := 0
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if c.Type != html.ElementNode || c.Data != "li" {
				continue
			}
			index++
			marker := "- "
			if n.Data == "ol" {
				marker = strconv.Itoa(index) + ". "
			}
			b.WriteString(marker + strings.ReplaceAll(twinloInline(c), "\n", " ") + "\n")
		}
		b.WriteString("\n")
	case "pre":
		code := strings.TrimRight(twinloRawText(n), "\n")
		b.WriteString("```" + twinloCodeLanguage(code) + "\n" + code + "\n```\n\n")
	case "table":
		twinloTable(n, b)
	case "script", "style", "button", "nav":
	default:
		if n.Data == "div" && (twinloHasClass(n, "note") || twinloHasClass(n, "tip")) {
			for _, line := range strings.Split(twinloInline(n), "\n") {
				if line != "" {
					b.WriteString("> " + line + "\n")
				}
			}
			b.WriteString("\n")
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			twinloBlock(c, b)
		}
	}
}

// twinloDocsToMarkdown converts the docs page's Chinese and English parts.
func twinloDocsToMarkdown(page []byte) (twinloDocsMarkdown, error) {
	doc, err := html.Parse(bytes.NewReader(page))
	if err != nil {
		return twinloDocsMarkdown{}, err
	}
	var out twinloDocsMarkdown
	var find func(*html.Node)
	find = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "div" && n.Parent != nil && n.Parent.Data == "main" {
			var b strings.Builder
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				twinloBlock(c, &b)
			}
			if twinloHasClass(n, "zh") {
				out.zh = strings.TrimSpace(b.String()) + "\n"
			} else if twinloHasClass(n, "en") {
				out.en = strings.TrimSpace(b.String()) + "\n"
			}
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			find(c)
		}
	}
	find(doc)
	if out.zh == "" || out.en == "" {
		return out, errors.New("docs page has no Chinese or English part")
	}
	return out, nil
}

const twinloLLMsIndex = `# Twinlo API

> One API key for text and video models. Text models follow the OpenAI API; video models (Seedance) follow the Volcengine Ark video generation API.

## Docs

- [Full documentation (English)](` + twinloDocsBase + `/llms-full.txt): every endpoint, parameter, media limit, error and example
- [完整文档（中文）](` + twinloDocsBase + `/llms-full.zh.txt): 同样内容的中文版
- [Docs page](` + twinloDocsBase + `/docs)
`

// twinloSiteBase is the address a request reached us at.
func twinloSiteBase(c *gin.Context) string {
	scheme := "http"
	if c.Request.TLS != nil {
		scheme = "https"
	}
	if forwarded := strings.TrimSpace(strings.Split(c.GetHeader("X-Forwarded-Proto"), ",")[0]); forwarded != "" {
		scheme = forwarded
	}
	return scheme + "://" + c.Request.Host
}

// setTwinloDocsRoutes serves the Markdown copies of the docs page.
func setTwinloDocsRoutes(router *gin.Engine, page []byte, compress gin.HandlerFunc) error {
	markdown, err := twinloDocsToMarkdown(page)
	if err != nil {
		return err
	}
	serve := func(text string) gin.HandlerFunc {
		return func(c *gin.Context) {
			c.Header("Cache-Control", "no-cache")
			c.Data(http.StatusOK, "text/plain; charset=utf-8",
				[]byte(strings.ReplaceAll(text, twinloDocsBase, twinloSiteBase(c))))
		}
	}
	router.GET("/llms.txt", compress, serve(twinloLLMsIndex))
	router.GET("/llms-full.txt", compress, serve(markdown.en))
	router.GET("/llms-full.zh.txt", compress, serve(markdown.zh))
	return nil
}
