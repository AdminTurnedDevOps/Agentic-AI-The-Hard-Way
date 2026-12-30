# Which service should hold the provider key?

**AAAP-005** · [AI Gateway & Inference](../ai-gateway-inference.md) · Advanced complexity

**Maturity** — Proposed · **Evidence** — [Proposed staging check](../field-tests.md)

Bind provider credentials to one approved upstream.

## Engineering problem

A code-review agent executes repository-supplied tests and requests explanations from an external model. Storing the provider credential in the same environment as the tests gives untrusted code a path to use that credential independently. Rotating a shared key also requires finding every copy.

**Routing contract.** Only the trusted gateway can combine a provider credential with an authorized request. The caller may select a supported model alias. It cannot name the upstream host or override the credential.

## Architecture

![The gateway resolves the destination before it attaches any provider credential. The agent receives only the response.](images/credential-injection.svg)

The gateway resolves the destination before it attaches any provider credential. The agent receives only the response.

Maintain a route table keyed by tenant, workload and model alias. Each entry binds an upstream origin, allowed path, provider account, credential reference, data policy and budget. Authenticate callers before resolving a route. Keep credential management separate from model selection.

A gateway that can read inference traffic can also read sensitive prompts. Treat it as a data-processing boundary. Encrypt both hops, verify upstream identity, restrict administrators and keep request bodies out of default logs. An opaque transport tunnel alone cannot rewrite application credentials.

## Request flow

1. Accept a bounded request from an authenticated workload. Strip caller-supplied provider authentication and reject conflicting routing headers.
2. Resolve a fixed destination and check model access, allowed data classes and budget. Deny an unknown alias locally.
3. Load the authorized credential from a restricted store. Attach it only to the outgoing request for the selected origin. Disable unsolicited redirects.
4. Stream the result under a deadline. Propagate cancellation and avoid replay after partial output.
5. Record the policy version, route, usage and outcome. Reconcile incomplete streams against provider accounting.

![A denied route never reaches the credential store. An approved route uses the identity selected by policy.](images/credential-injection-sequence.svg)

A denied route never reaches the credential store. An approved route uses the identity selected by policy.

## Design choices

| Approach | When to choose it | Trade-off |
| --- | --- | --- |
| Per-workload provider identity | Provider supports narrowly scoped federation | Requires provider-specific identity support |
| Explicit shared gateway | Applications can configure a model endpoint | Requires route ownership and high availability |
| Managed egress proxy | Existing clients cannot change their endpoint | Interception requires explicit trust and careful TLS management |

**When to avoid this pattern** — Where native workload federation already enforces per-model permissions and cost limits, a credential-injecting proxy may add more sensitive infrastructure than it removes. Keep a direct path only if it satisfies the same data policy.

## Failure modes

| Failure | Consequence | Response |
| --- | --- | --- |
| Key rotation during a stream | New requests fail authorization | Refresh the affected credential and test with a canary |
| Upstream sends a redirect | Credential could reach another origin | Refuse redirects and review the destination change |
| Provider fails after partial output | Retried prompt can double cost | Return an interrupted result and retain the usage record |
| Route policy unavailable | Model access cannot be evaluated | Reject unknown or expired routes and never fall back to direct egress |

## Security, scale and observability

Scale for open streams and buffered bytes as well as request rate. Reserve capacity per tenant so one slow consumer cannot occupy all connections. Track gateway processing delay, provider time to first token, cancellation delay, unauthorized routes and unattributed spend.

Test rotation against both new connections and reused connections. During rollback restore the last known route policy while keeping revoked keys disabled.

## Validation

Use a synthetic request and two controlled upstreams. Have the approved one record whether the expected test credential arrived, without logging its value. Try an unapproved alias, an alternate host header and a redirect. The second upstream should see zero requests. Compare first-token latency with and without mediation under the same load.

## Production readiness

- [ ] Enforce network restrictions that prevent clients from bypassing the gateway.
- [ ] Exercise a key rotation and a policy rollback independently.
- [ ] Verify that error logs and distributed traces contain no credential material.

## Agent Substrate example

Source review of `main` at `e25999d93`. Check the version pinned in each lab before comparing behavior.

The [egress handler](https://github.com/agent-substrate/substrate/blob/e25999d9378a3ea22b66ef61b6bc9bb90c92c818/cmd/atenet/internal/router/egress/credentials.go#L97-L145) replaces only a matching header already present on the request. A client can send a placeholder. If the header is missing, that replacement is skipped. If credential resolution fails for a requested replacement, the gateway denies the request.

Test both cases separately. For a private model, confirm that a request missing the header cannot gain anonymous access upstream. Ensure any earlier sanitization step preserves the required placeholder while discarding caller-supplied credentials.

## Reference labs

These labs cover individual parts of the design. Check each lab’s prerequisites and validation status before using it.

- [Egress With Agentgateway For Substrate](../../isolated-agent/inference-with-agw.md) — Examine the separate egress injection example.
- [Deploy kagent](../../platform-engineering-assistant/deploy-kagent.md) — Setup for the platform assistant.
- [Create an Agent](../../platform-engineering-assistant/create-agent.md) — Identify how an agent selects its model.
- [Deploy Agentgateway](../../platform-engineering-assistant/deploy-agw.md) — Gateway setup for the explicit routing example.
- [Create a Gateway and update the Model Config](../../platform-engineering-assistant/gateway-creation-update-modelconfig.md) — Trace an application configured to use a gateway.
- [Deploy kagent with OpenAI](../../autonomous-k8s-engineer/openai-install.md) — Compare the model-provider setup in the autonomous scenario.

## Related patterns

- [AAAP-003 · Delegated authorization](../identity-security/delegated-authorization.md) — Limit an agent to the authority of its caller and its own workload identity.
- [AAAP-007 · Warm worker pools](../cost-performance/warm-worker-pools.md) — Budget for correlated bursts as well as idle time.

## References

- [RFC 8707 · Resource Indicators for OAuth 2.0](https://www.rfc-editor.org/rfc/rfc8707.html)
- [Kubernetes good practices for Secrets](https://kubernetes.io/docs/concepts/security/secrets-good-practices/)
