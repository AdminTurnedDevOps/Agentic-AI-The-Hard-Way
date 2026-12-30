# Can diagnostics survive a write shutdown?

**AAAP-004** · [MCP & Tool Infrastructure](../mcp-tool-infrastructure.md) · Intermediate complexity

**Maturity** — Proposed · **Evidence** — [Proposed staging check](../field-tests.md)

Keep diagnostics available when write access is disabled.

## Engineering problem

An on-call assistant needs to inspect logs continuously. It should restart a service only after an operator approves the target. A single general-purpose tool server can couple a read-only troubleshooting path to the availability and credentials of the repair system.

**Privilege contract.** Disabling every write capability must leave approved diagnostics working. A client that knows an undisclosed tool name must still be unable to invoke it without authorization.

## Architecture

![The read and write servers use different identities, even when they operate on the same resource.](images/privilege-separated-tools.svg)

The read and write servers use different identities, even when they operate on the same resource.

Split servers along credential, data sensitivity and failure boundaries. A diagnostic process runs with read-only access to approved resources. A separate process accepts a small set of repair operations with strict schemas and server-side policy. Do not expose a general shell to implement a supposedly narrow repair.

In MCP, clients can use `tools/list` to discover capabilities and `tools/call` to request execution. Bind a tool to its configured server identity and schema revision. An identical tool name on a newly discovered server must never silently replace an approved binding.

## Request flow

1. Establish a session with each approved endpoint. Retrieve the permitted tools, following pagination where needed.
2. Expose only the relevant subset to the model. Invalidate cached descriptions when the catalog changes or authorization expires.
3. Validate the selected operation and normalize its arguments outside the model. Treat diagnostic output as untrusted data.
4. Send writes through the approval path. Recheck authorization, target and schema at the receiving endpoint.
5. Record the server identity, tool version, outcome and receipt. Return only the minimum useful output to the agent.

![The write server validates the final action. A tool appearing in discovery grants no permission to invoke it.](images/privilege-separated-tools-sequence.svg)

The write server validates the final action. A tool appearing in discovery grants no permission to invoke it.

## Design choices

| Approach | When to choose it | Trade-off |
| --- | --- | --- |
| Client filter | Reduce context size and irrelevant choices | A different client can ask for hidden tools |
| Shared server with per-call policy | Tools with identical operating trust | One credential or process failure has a larger blast radius |
| Separate servers and identities | Independent write shutdown and access review | Additional endpoints, releases and authentication paths |

**When to avoid this pattern** — Keep tightly related read operations together when they have the same permissions, lifecycle and latency budget. One server per function creates connection overhead without creating a meaningful trust boundary.

## Failure modes

| Failure | Consequence | Response |
| --- | --- | --- |
| Write endpoint unavailable | Repair cannot complete | Keep reads available and report the failed repair |
| Tool definition changes after approval | Prior approval becomes ambiguous | Reject the stale schema and request fresh review |
| Duplicate names across servers | Request reaches the wrong service | Resolve an explicit server and operation pair |
| Diagnostic result contains instructions | Agent proposes an unrelated change | Treat output as data and gate every mutation independently |

## Security, scale and observability

Budget connection pools, queue limits and deadlines independently for reads and writes. Cache discovery only within one permission context. Bound result size before returning it to the model. Record tool latency, policy denials, schema mismatches and unavailable endpoints by operation class.

A revoked workload credential should disable a write path without a client release. Watch the actual target API for mutations under the diagnostic identity.

## Validation

Disable the repair endpoint and repeat a log query. Call the write operation directly using the read credential and confirm rejection at the destination. Change a parameter after approval and verify that no mutation occurs. Compare the tool trace to the approved plan.

## Production readiness

- [ ] Verify that no read endpoint has downstream write credentials.
- [ ] Test duplicate names, stale schemas and unavailable dependencies.
- [ ] Document how to revoke one endpoint without disabling diagnosis.

## Reference labs

These labs cover individual parts of the design. Check each lab’s prerequisites and validation status before using it.

- [Connect a kagent Agent to an MCP Server Running in an Actor](../../isolated-agent/connect-actor-to-mcp.md) — Follow a remote MCP server into an isolated runtime.
- [Set Up MCP Server Tool](../../platform-engineering-assistant/mcp-server-tool-setup.md) — Inspect the tool list exposed to an assistant.
- [Researcher Agent + Agent Evals For Platform Engineering Tasks](../../platform-engineering-assistant/platform-assistant-agent-evals.md) — Use evaluation traces to check which tools were selected.
- [Create an Agent](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/tree/main/the-observer/create-agent) — Observer example with a client-side filter. Compare it with server-side enforcement.

## Related patterns

- [AAAP-003 · Delegated authorization](../identity-security/delegated-authorization.md) — Limit an agent to the authority of its caller and its own workload identity.
- [AAAP-008 · Bounded autonomous remediation](../reliability-resilience/bounded-remediation.md) — Authorize a narrow repair and verify its outcome.

## References

- [MCP tools, 2025-11-25](https://modelcontextprotocol.io/specification/2025-11-25/server/tools)
- [MCP security best practices, 2025-11-25](https://modelcontextprotocol.io/specification/2025-11-25/basic/security_best_practices)
