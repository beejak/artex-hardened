// Package customtools ships the repository's default custom tools (CVE lookup
// and technology fingerprinting) as embedded JSON definitions. The server seeds
// them into the tools table on startup (first-insert only), so a user's later
// edit or delete is never resurrected.
package customtools

import (
	"embed"
	"encoding/json"
	"fmt"

	"github.com/Autumn-27/artex/db"
)

//go:embed *.json
var fsys embed.FS

// Shipped returns the embedded custom tool definitions parsed into db.Tool rows.
// Each file must be a JSON object with key/kind/exec (and optionally description,
// schema, agents, enabled, deferred) in the same shape the custom tool editor
// stores, so the seed path and the UI share one representation.
func Shipped() ([]db.Tool, error) {
	entries, err := fsys.ReadDir(".")
	if err != nil {
		return nil, err
	}
	var out []db.Tool
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		raw, err := fsys.ReadFile(e.Name())
		if err != nil {
			return nil, err
		}
		var t db.Tool
		if err := json.Unmarshal(raw, &t); err != nil {
			return nil, fmt.Errorf("custom tool %s: %w", e.Name(), err)
		}
		if t.Key == "" || t.Kind == "" || len(t.Exec) == 0 {
			return nil, fmt.Errorf("custom tool %s: missing key/kind/exec", e.Name())
		}
		out = append(out, t)
	}
	return out, nil
}
