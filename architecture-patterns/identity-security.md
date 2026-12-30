# Who can call an agent, and what can it access?

- [AAAP-003 · Delegated authorization](identity-security/delegated-authorization.md) — Limit an agent to the authority of its caller and its own workload identity.

## Field example

### Separate caller permissions from agent permissions

An engineer can ask a deployment agent for status. That permission alone should never let the engineer trigger a rollout through the agent.

Check the caller's permission for the requested action and target before dispatch. Give the agent a separate workload identity. At the tool boundary, check whether that identity can perform the operation on behalf of this caller.

**Trade-off.** Separate checks give operators finer control over access. They also require a trusted way to carry caller context across each hop.

**Check the boundary.** Try the same operation with two callers who have different permissions. Then keep the caller fixed and change the target tenant. Confirm denied requests produce no tool side effects.

## Hands-On Labs

- [ReBAC With OpenFGA and Substrate](../isolated-agent-substrate/openfga-permissions.md)
- [Egress With Agentgateway For Substrate](../isolated-agent/inference-with-agw.md)

## Related patterns

[MCP & Tool Infrastructure](mcp-tool-infrastructure.md) covers how to group tools by privilege.
