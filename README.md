# mcp-schema-pin

Zero-dependency Go CLI that pins and verifies **MCP / tool JSON schemas** against a deterministic SHA-256 lockfile in CI/CD or pre-execution checks to catch silent schema drift ("rug-pulls").

## Why
- Ignores cosmetic whitespace/key-order differences via canonical JSON hashing (or pass \--raw\ for byte-exact pinning).
- Returns exit code \1\ on drift so pipelines fail closed.
- Pure Go standard library; zero third-party dependencies, zero telemetry.

## Quick Start
\\\ash
go test ./...
go build -trimpath -ldflags="-s -w" -o mcp-schema-pin.exe .

./mcp-schema-pin.exe pin --name billing_tool schema.json
./mcp-schema-pin.exe verify --name billing_tool schema.json
\\\

## Verification Notes
Standalone clean-room utility. For broader runtime execution gating and hash-chained audit ledger examples, see \egis-boundary-verifier\ on this profile.