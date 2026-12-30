# Which parts of an agent run need their own sandbox?

- [AAAP-002 · One sandbox per run](agent-execution-isolation/sandbox-per-run.md) — Choose the lifetime of a trust boundary.

## Field example

### One sandbox per run

Two customers ask an agent to inspect repositories that both contain a file named `config.yaml`. If the runs share a working directory, one answer can include the other customer's settings.

Give each run its own filesystem, process space, and network policy. Pass in only the inputs it needs. Copy approved results out before releasing the sandbox.

**Trade-off.** Fresh sandboxes add startup time. Reusing a sandbox across turns can save setup work when those turns belong to the same session and trust boundary.

**Check the boundary.** Write a distinct marker in each workspace. Verify that neither run can read the other marker, including after a worker change.

## Hands-On Labs

- [Multi-Tenant Actors](../isolated-agent-substrate/multi-tenancy-teleport.md)
- [MicroVM As Your Isolation Layer](../isolated-agent-substrate/microvm.md)

## Related patterns

[State & Memory](state-memory.md) covers work that must outlive a sandbox.
