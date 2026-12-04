package server

import (
	"crypto/rand"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/OXeu/configcenter"
	"github.com/OXeu/configcenter/internal/auth"
	"github.com/OXeu/configcenter/internal/config"
	"github.com/OXeu/configcenter/internal/store"
)

func TestDocumentation(t *testing.T) {
	const publicURL = "https://cfg.acme.test"
	databaseName := "docs-" + rand.Text()
	cfg := config.Config{
		DatabaseDSN:   "file:" + databaseName + "?mode=memory&cache=shared",
		PublicURL:     publicURL + "///",
		SessionSecret: "private-docs-test-session-secret",
		Languages:     []string{"en"},
		Bootstrap:     config.Bootstrap{AdminEmail: "admin@localhost", AdminName: "admin"},
		OAuth: auth.Config{
			IssuerURL:    "https://idp.acme.test",
			ClientID:     "docs-test-client",
			ClientSecret: "private-docs-test-oauth-secret",
		},
	}
	srv := newTestServer(t, cfg, slog.New(slog.DiscardHandler))
	r := srv.router()
	const (
		apiKey     = "cc_private_docs_test_api_key"
		password   = "private-docs-test-database-password"
		privateKey = "private-docs-test-signing-key"
	)
	project, err := srv.store.ProjectBySlug(t.Context(), "configcenter")
	if err != nil {
		t.Fatal(err)
	}
	if err := srv.store.PutItems(t.Context(), []store.ItemInput{
		{ProjectID: project.ID, EnvironmentID: project.PrimaryEnvironmentID, UpdatedBy: project.OwnerID, Key: "db.password", Value: password, Secret: new(true)},
		{ProjectID: project.ID, EnvironmentID: project.PrimaryEnvironmentID, UpdatedBy: project.OwnerID, Key: "signing.private_key", Value: privateKey, Secret: new(true)},
	}); err != nil {
		t.Fatal(err)
	}
	secrets := map[string]string{
		"API key": apiKey, "session secret": cfg.SessionSecret, "OAuth client secret": cfg.OAuth.ClientSecret,
		"database name": databaseName, "database password": password, "private key": privateKey,
	}
	layout := regexp.MustCompile(`<div id="app"></div>\s*<main id="main" tabindex="-1">\s*<article class="document-content"`)
	for _, name := range []string{"index", "api", "sdk", "mcp"} {
		source, err := configcenter.Documentation.ReadFile("docs/" + name + ".md")
		if err != nil {
			t.Fatal(err)
		}
		rendered, err := configcenter.RenderedDocumentation.ReadFile(".tmp/docs/" + name + ".html")
		if err != nil {
			t.Fatal(err)
		}
		wantCount := strings.Count(string(source), docPublicURLPlaceholder)
		if got := strings.Count(string(rendered), docPublicURLPlaceholder); wantCount == 0 || got != wantCount {
			t.Fatalf("%s: found %d intact URLs in rendered HTML, with %d in Markdown", name, got, wantCount)
		}
		for _, suffix := range []string{"", ".md"} {
			path := "/docs/" + name + suffix
			t.Run(path, func(t *testing.T) {
				rec := httptest.NewRecorder()
				req := httptest.NewRequest(http.MethodGet, "http://request.acme.test"+path, http.NoBody)
				req.Header.Set("Authorization", "Bearer "+apiKey)
				r.ServeHTTP(rec, req)
				body := rec.Body.String()
				contentType := "text/html"
				marker := "<h1>"
				if suffix == ".md" {
					contentType = "text/markdown"
					marker = "# "
				}
				if rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Content-Type"), contentType) || !strings.Contains(body, marker) {
					t.Fatalf("unexpected documentation response: %d %s", rec.Code, rec.Header().Get("Content-Type"))
				}
				if strings.Contains(body, docPublicURLPlaceholder) || !strings.Contains(body, publicURL) {
					t.Fatal("public URL placeholder was not replaced with the configured URL")
				}
				for label, value := range secrets {
					if strings.Contains(body, value) {
						t.Errorf("documentation exposed %s", label)
					}
				}
				if suffix == ".md" {
					if want := strings.ReplaceAll(string(source), docPublicURLPlaceholder, publicURL); body != want {
						t.Fatal("Markdown differs from source after URL substitution")
					}
					return
				}
				if want := strings.ReplaceAll(string(rendered), docPublicURLPlaceholder, publicURL); !strings.Contains(body, want) {
					t.Fatal("HTML differs from the built document after URL substitution")
				}
				if !strings.Contains(body, `/static/app/main-`) || strings.Contains(body, `/static/docs.css`) {
					t.Fatal("documentation must use the shared stylesheet")
				}
				if !strings.Contains(body, `/static/docs/shiki.css`) {
					t.Fatal("missing static token stylesheet")
				}
				if name != "index" && (!strings.Contains(body, `class="shiki `) || !strings.Contains(body, `shiki-token-`)) {
					t.Fatal("code blocks were not prerendered")
				}
				if strings.Contains(body, ` style="`) {
					t.Fatal("inline styles violate the CSP")
				}
				if !layout.Match(rec.Body.Bytes()) {
					t.Fatal("missing server rendered document beside the app root")
				}
				_, tail, ok := strings.Cut(body, `<script id="page-data" type="application/json">`)
				if !ok {
					t.Fatal("missing shared bootstrap")
				}
				raw, _, _ := strings.Cut(tail, "</script>")
				var data struct {
					Page     string `json:"page"`
					DocPage  string `json:"docPage"`
					LoggedIn bool   `json:"loggedIn"`
				}
				if err := json.Unmarshal([]byte(raw), &data); err != nil {
					t.Fatal(err)
				}
				if data.Page != "docs" || data.DocPage != name || data.LoggedIn {
					t.Fatalf("invalid public page data: %+v", data)
				}
			})
		}
	}
	for _, path := range []string{"/docs/commits.md", "/docs/missing", "/docs/../README.md"} {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, http.NoBody))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("%s: status %d", path, rec.Code)
		}
	}
}

func TestDocumentationURLFallbackAndEscaping(t *testing.T) {
	srv, router, _ := testServer(t, false)
	const configURL = `https://cfg.acme.test/<img src=x onerror="alert('doc')">&`
	const escapedURL = `https://cfg.acme.test/&lt;img src=x onerror=&#34;alert(&#39;doc&#39;)&#34;&gt;&amp;`
	for _, tc := range []struct {
		name       string
		requestURL string
		publicURL  string
		wantHTML   string
		wantRaw    string
	}{
		{name: "HTTP fallback", requestURL: "http://docs.acme.test:8080", wantHTML: "http://docs.acme.test:8080", wantRaw: "http://docs.acme.test:8080"},
		{name: "HTTPS fallback", requestURL: "https://docs.acme.test", wantHTML: "https://docs.acme.test", wantRaw: "https://docs.acme.test"},
		{name: "configured value", requestURL: "http://docs.acme.test", publicURL: configURL, wantHTML: escapedURL, wantRaw: configURL},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv.cfg.PublicURL = tc.publicURL
			for _, doc := range []struct{ suffix, endpoint string }{
				{suffix: "", endpoint: "<code>" + tc.wantHTML + "/mcp</code>"},
				{suffix: ".md", endpoint: "`" + tc.wantRaw + "/mcp`"},
			} {
				rec := httptest.NewRecorder()
				router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.requestURL+"/docs/mcp"+doc.suffix, http.NoBody))
				if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), doc.endpoint) {
					t.Fatalf("/docs/mcp%s: status %d, expected endpoint %q", doc.suffix, rec.Code, doc.endpoint)
				}
				if doc.suffix == "" && strings.Contains(rec.Body.String(), `<img src=x`) {
					t.Fatal("configured URL injected markup into the document")
				}
			}
		})
	}
}

func TestDocumentationTokenStyles(t *testing.T) {
	_, router, _ := testServer(t, false)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/static/docs/shiki.css", http.NoBody))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Content-Type"), "text/css") {
		t.Fatalf("styles = %d", rec.Code)
	}
	for _, marker := range []string{".shiki-token-", "--shiki-light:", "--shiki-dark:"} {
		if !strings.Contains(rec.Body.String(), marker) {
			t.Fatalf("missing %s", marker)
		}
	}
}
