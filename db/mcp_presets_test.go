package db

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestSeedMCPPresets(t *testing.T) {
	d, err := Open(testDSN(t))
	if err != nil {
		SkipPGUnavailable(t, err)
	}
	t.Cleanup(func() { d.Close() })

	t.Run("all presets seeded disabled", func(t *testing.T) {
		for _, p := range mcpPresets {
			var transport, command, url, args, env string
			var enabled bool
			err := d.QueryRow(`SELECT transport, COALESCE(command,''), COALESCE(url,''), args::text, env::text, enabled FROM mcp_servers WHERE name=$1`, p.name).
				Scan(&transport, &command, &url, &args, &env, &enabled)
			if err != nil {
				t.Fatalf("%s: %v", p.name, err)
			}
			if transport != p.transport {
				t.Errorf("%s: transport = %q, want %q", p.name, transport, p.transport)
			}
			if command != p.command {
				t.Errorf("%s: command = %q, want %q", p.name, command, p.command)
			}
			if url != p.url {
				t.Errorf("%s: url = %q, want %q", p.name, url, p.url)
			}
			if !jsonSemanticEqual(args, p.args) {
				t.Errorf("%s: args = %s, want %s", p.name, args, p.args)
			}
			if !jsonSemanticEqual(env, p.env) {
				t.Errorf("%s: env = %s, want %s", p.name, env, p.env)
			}
			if enabled {
				t.Errorf("%s: enabled = true, want false", p.name)
			}
		}
	})

	t.Run("operator edits are not clobbered", func(t *testing.T) {
		cleanupExec(t, d, `UPDATE mcp_servers SET command=$1, enabled=true WHERE name=$2`, "custom-rea-bridge", "rea")
		if err := d.seedMCPPresets(); err != nil {
			t.Fatal(err)
		}
		var command string
		var enabled bool
		if err := d.QueryRow(`SELECT COALESCE(command,''), enabled FROM mcp_servers WHERE name=$1`, "rea").Scan(&command, &enabled); err != nil {
			t.Fatal(err)
		}
		if command != "custom-rea-bridge" || !enabled {
			t.Fatalf("rea clobbered: command=%q enabled=%v", command, enabled)
		}
	})
}

// jsonSemanticEqual compares two JSON documents semantically, so JSONB's
// canonical whitespace (e.g. a space after each object colon) does not cause
// false mismatches against the plain Go string literals in mcpPresets.
func jsonSemanticEqual(a, b string) bool {
	var av, bv any
	if err := json.Unmarshal([]byte(a), &av); err != nil {
		return false
	}
	if err := json.Unmarshal([]byte(b), &bv); err != nil {
		return false
	}
	return reflect.DeepEqual(av, bv)
}
