# Where should model requests and credentials meet?

- [AAAP-005 · Gateway credential injection](ai-gateway-inference/credential-injection.md) — Bind provider credentials to one approved upstream.

## Field example

### Inject provider credentials at the gateway

An agent needs model access while running code supplied by a user. A provider key available to the agent process could also be read by that code.

Route inference through a gateway that authenticates the workload and checks the requested destination and model. Have the gateway attach the provider credential only to the approved upstream request. Restrict direct outbound access from the sandbox.

**Trade-off.** Centralized credential rotation simplifies agent configuration. The gateway now handles sensitive traffic and can interrupt inference for every caller that depends on it.

**Check the boundary.** Use a test credential and a controlled upstream. Verify the intended upstream receives it, an unapproved destination receives nothing, and logs omit the credential.

## Hands-On Labs

- [Create a Gateway and update the Model Config](../platform-engineering-assistant/gateway-creation-update-modelconfig.md)
- [Egress With Agentgateway For Substrate](../isolated-agent/inference-with-agw.md)

## Related patterns

[Identity & Security](identity-security.md) covers how to distinguish the caller from the workload.
