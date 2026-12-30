# Which tools should share a server?

- [AAAP-004 · Privilege-separated MCP tools](mcp-tool-infrastructure/privilege-separated-tools.md) — Keep diagnostics available when write access is disabled.

## Field example

### Separate tools by privilege

A troubleshooting agent needs logs on every incident. Restarting a workload requires separate approval. Putting both operations behind one server credential gives that server enough access to do both.

Group tools that share permissions and failure modes. Run diagnostic tools under a read-only identity. Put actions that change resources behind a separate MCP endpoint with its own authorization checks.

**Trade-off.** More endpoints mean more credentials, health checks, and routing rules. Splitting the servers lets diagnostics keep working while operators disable write access.

**Check the boundary.** Disable the write endpoint. Verify the agent can still read logs and that a direct restart request to the diagnostic endpoint fails.

## Hands-On Labs

- [Set Up MCP Server Tool](../platform-engineering-assistant/mcp-server-tool-setup.md)
- [Connect a kagent Agent to an MCP Server Running in an Actor](../isolated-agent/connect-actor-to-mcp.md)

## Related patterns

[Identity & Security](identity-security.md) covers authorization for each request.
