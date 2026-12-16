# Backlog MCP Go

Set BACKLOG_BASE_URL (HTTPS origin) and BACKLOG_API_KEY in the environment.
Run `go run ./cmd/backlog-mcp` for stdio or append `-port 39150` for loopback HTTP at /mcp.
Only enable on a trusted machine. Local clients can read and write with the account's permissions.
Tool inputs follow backlog-mcp-rs 45bdb5c. Results may include raw Backlog API fields.
Downloads use private temporary files. Remove them after use.
