# Who authorized the tool call?

**AAAP-003** · [Identity & Security](../identity-security.md) · Advanced complexity

**Maturity** — Proposed · **Evidence** — [Proposed staging check](../field-tests.md)

Limit an agent to the authority of its caller and its own workload identity.

## Engineering problem

A platform engineer asks for deployment status. The agent also has access to a restart tool for incident response. The engineer’s permission to open a conversation says nothing about the right to restart a particular service. Using a shared administrative identity for every request turns a helpful agent into a confused deputy.

**Authorization contract.** A delegated action must satisfy the caller’s current entitlements, workload policy, target resource policy and any required approval. A missing fact is a denial for a privileged action.

## Architecture

![The issuer limits the grant. The tool makes the final resource decision using verified caller and workload context.](images/delegated-authorization.svg)

The issuer limits the grant. The tool makes the final resource decision using verified caller and workload context.

Keep the user and the software acting for them distinguishable. Authenticate the workload independently. A trusted issuer can exchange caller evidence for a short-lived credential intended for one downstream service. RFC 8693 describes token exchange. Your authorization design still defines which scopes, actor chains and audiences are acceptable.

Keep credentials outside model context. Have the executor resolve the resource from a typed request. Recheck the final resource after aliases resolve. A proposal that names a different tenant or action requires a new decision.

## Request flow

1. Verify the caller at entry. Record the session’s tenant and authenticated subject using server-controlled state.
2. Authenticate the executor and request a narrowly scoped grant for the chosen tool. Apply a scope ceiling per workload.
3. At the tool, verify issuer, audience, expiry and delegation semantics. Resolve the canonical target and authorize the requested verb.
4. For a consequential write, bind approval to the final request and consume it once. Reject argument changes.
5. Record the decision, policy version, actor, subject and target reference. Exclude raw credentials from traces.

![A grant for one tenant cannot authorize a substituted target in another tenant.](images/delegated-authorization-sequence.svg)

A grant for one tenant cannot authorize a substituted target in another tenant.

## Design choices

| Approach | When to choose it | Trade-off |
| --- | --- | --- |
| Shared service identity | A fixed background task with no human principal | Cannot establish per-user delegation |
| Online policy lookup | Rapid revocation or complex relationships | Adds a synchronous dependency |
| Scoped delegated grant | Independent services with explicit trust contracts | Permission changes can lag until revalidation or expiry |

**When to avoid this pattern** — For an autonomous maintenance process with its own charter, assign a dedicated workload identity and policy. Fabricating a human subject makes review harder. If the downstream tool cannot validate delegation, place enforcement in a trusted adapter and block alternate routes.

## Failure modes

| Failure | Consequence | Response |
| --- | --- | --- |
| Membership revoked mid-turn | Stale grant remains usable | Recheck before sensitive writes and bound cache lifetime |
| Token intended for another service | Wrong recipient accepts a request | Reject audience mismatch before evaluating scopes |
| Policy service unavailable | Authorization cannot be established | Deny the write and surface a retryable dependency error |
| Approval reused with new arguments | Caller authorizes the wrong action | Bind approval to canonical arguments and expire it |

## Security, scale and observability

Separate cache entries by tenant, subject, actor, resource, action and policy revision. Measure policy latency and time from revocation to the last successful authorized request. Investigate unexpected cross-tenant denials and grants with missing actor records. Avoid principal IDs as unbounded metric dimensions.

During rollout, compare proposed decisions against existing enforcement in shadow mode. Do not let a shadow allow override an enforced deny.

## Validation

Build a table of two callers, two tenants, two verbs and two workloads. Specify the expected outcome for all 16 combinations before exercising the tool. Revoke one relationship during a delayed request. Confirm denials at the destination and verify that audit records distinguish caller from actor.

## Production readiness

- [ ] Inventory services that can bypass the policy point.
- [ ] Set a maximum acceptable revocation delay and test it under cache load.
- [ ] Provide an emergency switch that disables delegated writes while preserving approved reads.

## Agent Substrate example

Source review of `main` at `e25999d93`. Check the version pinned in each lab before comparing behavior.

An [Actor JWT](https://github.com/agent-substrate/substrate/blob/e25999d9378a3ea22b66ef61b6bc9bb90c92c818/docs/guides/actor-jwts.md#L57-L70) names the Actor as its subject. The token also identifies the Actor UID, which helps distinguish a replacement that reuses the same name. This establishes a workload identity. A service handling a human request still needs separate, trustworthy evidence of the caller’s authority. Test two users invoking the same Actor against the same resource.

## Reference labs

These labs cover individual parts of the design. Check each lab’s prerequisites and validation status before using it.

- [Egress With Agentgateway For Substrate](../../isolated-agent/inference-with-agw.md) — Compare inbound permission with the agent’s outbound identity.
- [Multi-Tenant Actors](../../isolated-agent-substrate/multi-tenancy-teleport.md) — Test how a second tenant changes the target.
- [ReBAC With OpenFGA and Substrate](../../isolated-agent-substrate/openfga-permissions.md) — Explore relationship checks at the point of entry.

## Related patterns

- [AAAP-004 · Privilege-separated MCP tools](../mcp-tool-infrastructure/privilege-separated-tools.md) — Keep diagnostics available when write access is disabled.
- [AAAP-005 · Gateway credential injection](../ai-gateway-inference/credential-injection.md) — Bind provider credentials to one approved upstream.

## References

- [RFC 8693 · OAuth 2.0 Token Exchange](https://www.rfc-editor.org/rfc/rfc8693.html)
- [RFC 9700 · OAuth 2.0 security best practices](https://www.rfc-editor.org/rfc/rfc9700.html)
