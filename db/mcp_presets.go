package db

import "fmt"

// Seed the shipped reverse-engineering / offensive-tool MCP presets, disabled by
// default. These are third-party bridge servers the image does not install: they
// exist so an operator can enable one after installing the matching server or
// runner profile (System -> MCP) without hand-entering the command or URL.
// ON CONFLICT (name) DO NOTHING preserves any operator edits on restart.
//
// rea is the one preset the built-in `rea` skill already declares (`mcps: rea`):
// seeding the row is what lets the skill's deferred mcp__rea__* tools resolve
// once the operator enables the server.
//
// The env values are plaintext here and backfilled/encrypted by InitSecrets, the
// same path as the ScopeSentry placeholder seeded in schema.sql.
type mcpPreset struct {
	name      string
	transport string
	command   string // stdio: the bridge binary
	url       string // http/sse: the endpoint
	args      string // JSON array
	env       string // JSON object
}

var mcpPresets = []mcpPreset{
	// Reverse engineering / tooling bridges.
	{name: "rea", transport: "stdio", command: "/usr/local/bin/rea-task", args: `["mcp"]`, env: `{"REA_JADX_HEAP_MIB":"2048"}`},
	{name: "ida-pro-mcp", transport: "stdio", command: "ida-pro-mcp", args: `[]`, env: `{}`},
	{name: "radare2-mcp", transport: "stdio", command: "r2mcp", args: `[]`, env: `{}`},
	{name: "binaryninja-mcp", transport: "stdio", command: "binaryninja-mcp", args: `[]`, env: `{}`},
	{name: "frida-mcp", transport: "stdio", command: "frida-mcp", args: `[]`, env: `{}`},
	{name: "burp-mcp", transport: "sse", url: "http://host.docker.internal:9876/sse", args: `[]`, env: `{}`},
	{name: "metasploit-mcp", transport: "stdio", command: "msf-mcp", args: `[]`, env: `{}`},
	// C2 adapters + redirector (shipped under c2/ and redirector/; deploy to an
	// MCP image or a redirector host, then enable the matching preset and fill in
	// the token placeholder). The http presets carry the Bearer token as an env
	// (header) entry so the operator supplies it before enabling.
	{name: "c2-adapters", transport: "stdio", command: "python3", args: `["/opt/artex-c2/c2_mcp_server.py"]`, env: `{"ARTEX_C2_CONFIG":"/opt/artex-c2/c2-config.json"}`},
	{name: "redirector", transport: "http", url: "http://host.docker.internal:8790/mcp", args: `[]`, env: `{"Authorization":"Bearer REPLACE_ME"}`},
	{name: "redirector-relay", transport: "http", url: "http://host.docker.internal:8791/mcp", args: `[]`, env: `{"Authorization":"Bearer REPLACE_ME","X-Redirector-Target":"redirector-1"}`},
}

func (d *DB) seedMCPPresets() error {
	for _, p := range mcpPresets {
		if _, err := d.Exec(`
INSERT INTO mcp_servers(name, transport, command, url, args, env, enabled, insecure, timeout_seconds)
VALUES ($1, $2, NULLIF($3, ''), NULLIF($4, ''), $5, $6, false, false, 120)
ON CONFLICT (name) DO NOTHING`,
			p.name, p.transport, p.command, p.url, p.args, p.env); err != nil {
			return fmt.Errorf("seed mcp preset %s: %w", p.name, err)
		}
	}
	return nil
}
