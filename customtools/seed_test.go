package customtools

import (
	"strings"
	"testing"
)

// requiredKeys are the shipped tools every build must carry. Kept explicit so a
// missing file or a bad embed fails the build instead of silently shipping fewer
// tools.
var requiredKeys = []string{
	"cve_lookup",
	"tech_fingerprint",
	"tls_inspect",
	"jwt_decode",
	"jwt_alg_none",
	"jwt_crack",
	"ssti_probe",
	"xss_reflection_check",
	"open_redirect_check",
	"cors_check",
	"subdomain_takeover_check",
	"dns_axfr_check",
	"s3_bucket_check",
	"secret_scan",
	"graphql_introspect",
	"payload_encode",
	"hash_identify",
	"robots_sitemap",
	"wordlist_inventory",
	"decoy_detect",
}

// Shipped must return every required tool with a non-empty script exec whose
// code speaks the executor contract (params from stdin JSON + TOOL_* env).
func TestShippedParsesCleanly(t *testing.T) {
	tools, err := Shipped()
	if err != nil {
		t.Fatalf("Shipped: %v", err)
	}
	byKey := map[string]bool{}
	for _, tool := range tools {
		byKey[tool.Key] = true
		if tool.Kind != "script" {
			t.Errorf("%s: kind = %q, want script", tool.Key, tool.Kind)
		}
		if tool.Key == "" || len(tool.Exec) == 0 {
			t.Errorf("%s: empty key or exec", tool.Key)
		}
		if len(tool.Agents) == 0 || !tool.Enabled {
			t.Errorf("%s: expected non-empty agents and enabled", tool.Key)
		}
		if !strings.Contains(string(tool.Exec), `sys.stdin`) ||
			!strings.Contains(string(tool.Exec), `TOOL_`) {
			t.Errorf("%s: script does not match the stdin/TOOL_* executor contract", tool.Key)
		}
	}
	for _, want := range requiredKeys {
		if !byKey[want] {
			t.Errorf("Shipped missing tool %q", want)
		}
	}
	if len(tools) != len(requiredKeys) {
		t.Errorf("Shipped returned %d tools, want %d (stray file?)", len(tools), len(requiredKeys))
	}
}
