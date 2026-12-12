module github.com/denny771/mcp-ta-atlas

go 1.27.5

require (
	github.com/google/jsonschema-go v0.4.3
	github.com/modelcontextprotocol/go-sdk v1.9.1
	golang.org/x/sync v0.20.0
	golang.org/x/time v0.15.0
	ta-lib.github.io/go v0.8.4
)

require (
	github.com/segmentio/asm v1.1.3 // indirect
	github.com/segmentio/encoding v0.5.4 // indirect
	github.com/yosida95/uritemplate/v3 v3.0.2 // indirect
	golang.org/x/oauth2 v0.35.0 // indirect
	// Above the SDK's v0.41.0, which has GO-2026-5024 (.agents/DECISIONS.md D11).
	golang.org/x/sys v0.44.0 // indirect
)
