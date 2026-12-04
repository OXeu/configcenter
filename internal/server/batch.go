package server

import (
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/OXeu/configcenter/internal/auth"
	"github.com/OXeu/configcenter/internal/slug"
	"github.com/OXeu/configcenter/internal/store"
	"github.com/gin-gonic/gin"
)

func selectBatchKeys(values []string) []string {
	keys := []string{}
	seen := map[string]bool{}
	for _, value := range values {
		for segment := range strings.SplitSeq(value, ",") {
			key := strings.TrimSpace(segment)
			if key != "" && !seen[key] {
				keys = append(keys, key)
				seen[key] = true
			}
		}
	}
	return keys
}

func validateBatchKeys(keys []string) error {
	if len(keys) == 0 || len(keys) > 500 {
		return fmt.Errorf("%w: keys must contain 1 to 500 entries", errBadRequest)
	}
	seen := make(map[string]bool, len(keys))
	for _, key := range keys {
		if err := slug.ValidateKey(key); err != nil {
			return fmt.Errorf("key %q: %w", key, err)
		}
		if seen[key] {
			return fmt.Errorf("%w: duplicate key %q", errBadRequest, key)
		}
		seen[key] = true
	}
	return nil
}

func (s *Server) readItems(c *gin.Context, project store.Project, env store.Environment) {
	query := c.Request.URL.Query()
	values, selected := query["keys"]
	if !selected {
		items, err := s.store.ListItems(c.Request.Context(), project.ID, env.ID, query.Get("prefix"))
		if err != nil {
			s.fail(c, err)
			return
		}
		s.itemsResponse(c, project, env, items)
		return
	}
	if slices.ContainsFunc(query["prefix"], func(prefix string) bool { return prefix != "" }) {
		s.fail(c, fmt.Errorf("%w: keys and prefix cannot be combined", errBadRequest))
		return
	}
	keys := selectBatchKeys(values)
	if err := validateBatchKeys(keys); err != nil {
		s.fail(c, err)
		return
	}
	items, err := s.store.GetItems(c.Request.Context(), project.ID, env.ID, keys)
	if err != nil {
		s.fail(c, err)
		return
	}
	out := make([]itemJSON, 0, len(items))
	found := make(map[string]bool, len(items))
	for _, item := range items {
		out = append(out, toItemJSON(c, item))
		found[item.Key] = true
	}
	missing := []string{}
	for _, key := range keys {
		if !found[key] {
			missing = append(missing, key)
		}
	}
	s.writeRevision(c, gin.H{"project": project.Slug, "environment": env.Slug, "items": out, "missing_keys": missing})
}

func (s *Server) apiPutItems(c *gin.Context, project store.Project) {
	env, ok := s.resolveEnv(c, project)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
	var input struct {
		Items []itemInput `json:"items"`
	}
	if err := bindJSON(c, &input); err != nil {
		s.fail(c, err)
		return
	}
	keys := make([]string, 0, len(input.Items))
	for _, item := range input.Items {
		if !allowSecretInput(c, item.Secret) {
			return
		}
		keys = append(keys, item.Key)
	}
	if err := validateBatchKeys(keys); err != nil {
		s.fail(c, err)
		return
	}
	identity, _ := auth.FromContext(c.Request.Context())
	items := make([]store.ItemInput, 0, len(input.Items))
	for _, item := range input.Items {
		write := store.ItemInput{
			ProjectID: project.ID, EnvironmentID: env.ID, Key: item.Key,
			KeepSecretValue: item.Value == nil, Secret: item.Secret, Description: item.Description, UpdatedBy: identity.ActorID(),
		}
		if item.Value != nil {
			write.Value = *item.Value
		}
		items = append(items, write)
	}
	if err := s.store.PutItems(c.Request.Context(), items); err != nil {
		s.fail(c, fmt.Errorf("save configuration batch: %w", err))
		return
	}
	c.Status(http.StatusNoContent)
}
