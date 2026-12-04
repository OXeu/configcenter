package server

import (
	"html"
	"html/template"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/OXeu/configcenter"
)

const docPublicURLPlaceholder = "https://config.example.com"

func (s *Server) mountDocs(r *gin.Engine) {
	r.GET("/docs", func(c *gin.Context) { c.Redirect(http.StatusMovedPermanently, "/docs/") })
	r.GET("/docs/*page", s.serveDocs)
}

func (s *Server) serveDocs(c *gin.Context) {
	name, raw := strings.CutSuffix(strings.TrimPrefix(c.Param("page"), "/"), ".md")
	if name == "" {
		name = "index"
	}
	switch name {
	case "index", "api", "sdk", "mcp":
	default:
		c.Status(http.StatusNotFound)
		return
	}
	replacements := s.docReplacements(c, raw)
	if raw {
		source, err := configcenter.Documentation.ReadFile("docs/" + name + ".md")
		if err != nil {
			c.Status(http.StatusInternalServerError)
			return
		}
		c.Data(http.StatusOK, "text/markdown; charset=utf-8", []byte(replacements.Replace(string(source))))
		return
	}
	body, err := configcenter.RenderedDocumentation.ReadFile(".tmp/docs/" + name + ".html")
	if err != nil {
		c.Status(http.StatusInternalServerError)
		return
	}
	s.render(c, http.StatusOK, gin.H{
		"Page": "docs", "Title": "nav.docs", "DocPage": name,
		"DocumentHTML": template.HTML(replacements.Replace(string(body))), //nolint:gosec // The embedded HTML is rendered with raw Markdown HTML disabled, and runtime values are escaped.
	})
}

func (s *Server) docReplacements(c *gin.Context, raw bool) *strings.Replacer {
	publicURL := strings.TrimRight(s.cfg.PublicURL, "/")
	if publicURL == "" {
		scheme := "http"
		if c.Request.TLS != nil {
			scheme = "https"
		}
		publicURL = scheme + "://" + c.Request.Host
	}
	if !raw {
		publicURL = html.EscapeString(publicURL)
	}
	return strings.NewReplacer(docPublicURLPlaceholder, publicURL)
}

func serveDocStyles(c *gin.Context) {
	c.Header("Cache-Control", "public, max-age=3600")
	serveStaticFile(c, configcenter.RenderedDocumentation, ".tmp/docs/shiki.css")
}
