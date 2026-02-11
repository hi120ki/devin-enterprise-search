package server

import (
	"bytes"
	"html/template"
	"log"
	"net/http"

	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
)

type Handler struct {
	server    Server
	tmpl      *template.Template
	markdown  goldmark.Markdown
	sanitizer *bluemonday.Policy
}

func NewHandler(srv Server) (*Handler, error) {
	tmpl, err := template.New("index").Parse(indexTemplate)
	if err != nil {
		return nil, err
	}

	// Configure markdown renderer with extensions
	md := goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
			extension.Footnote,
		),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
		),
		goldmark.WithRendererOptions(
			html.WithHardWraps(),
			html.WithXHTML(),
		),
	)

	// Configure HTML sanitizer to allow safe HTML from markdown
	sanitizer := bluemonday.UGCPolicy()

	return &Handler{
		server:    srv,
		tmpl:      tmpl,
		markdown:  md,
		sanitizer: sanitizer,
	}, nil
}

type PageData struct {
	Query         string
	VectorQuery   string
	TopResults    []VectorResult
	SearchedRepos []string
	AnswerHTML    template.HTML
	Error         string
	HasResult     bool
}

func (h *Handler) HandleIndex(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		// Render empty form
		data := PageData{}
		if err := h.tmpl.Execute(w, data); err != nil {
			log.Printf("Error rendering template: %v", err)
		}
		return
	}

	if r.Method == http.MethodPost {
		// Handle search
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}

		query := r.FormValue("query")
		if query == "" {
			data := PageData{
				Error: "Please enter a search query",
			}
			if err := h.tmpl.Execute(w, data); err != nil {
				log.Printf("Error rendering template: %v", err)
			}
			return
		}

		// Perform search
		result, err := h.server.Search(r.Context(), query)
		if err != nil {
			log.Printf("Search error: %v", err)
			data := PageData{
				Query: query,
				Error: "Search failed: " + err.Error(),
			}
			if err := h.tmpl.Execute(w, data); err != nil {
				log.Printf("Error rendering template: %v", err)
			}
			return
		}

		// Convert markdown to HTML
		var buf bytes.Buffer
		if err := h.markdown.Convert([]byte(result.Answer), &buf); err != nil {
			log.Printf("Markdown conversion error: %v", err)
			data := PageData{
				Query: query,
				Error: "Failed to render answer",
			}
			if err := h.tmpl.Execute(w, data); err != nil {
				log.Printf("Error rendering template: %v", err)
			}
			return
		}

		// Sanitize HTML to prevent XSS
		safeHTML := h.sanitizer.Sanitize(buf.String())

		data := PageData{
			Query:         query,
			VectorQuery:   result.VectorQuery,
			TopResults:    result.TopResults,
			SearchedRepos: result.SearchedRepos,
			AnswerHTML:    template.HTML(safeHTML),
			HasResult:     true,
		}

		if err := h.tmpl.Execute(w, data); err != nil {
			log.Printf("Error rendering template: %v", err)
		}
		return
	}

	http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
}
