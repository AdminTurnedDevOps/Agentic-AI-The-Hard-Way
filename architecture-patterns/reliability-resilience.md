# What can an agent safely retry after a crash?

- [AAAP-001 · Stateful agent recovery](reliability-resilience/stateful-agent-recovery.md) — Reconcile tool effects before replaying a turn.
- [AAAP-008 · Bounded autonomous remediation](reliability-resilience/bounded-remediation.md) — Authorize a narrow repair and verify its outcome.

## Field example

### Recover from a checkpoint without repeating a tool call

An agent creates a ticket and crashes before recording the ticket number. Restoring the last completed turn leaves the ticket in place. Replaying the turn can create a duplicate.

Persist an operation ID before calling the tool. Reuse that ID on retries when the tool supports idempotency. Otherwise, reconcile the outcome with the external system before retrying. Escalate ambiguous outcomes for review.

**Trade-off.** More frequent checkpoints reduce the work lost in a crash. They add storage and latency, and they cannot undo actions already accepted by another system.

**Check the boundary.** Interrupt a test run after the tool accepts a request but before the agent saves the result. After recovery, count tickets in the external system and verify the session refers to the original ticket.

## Hands-On Labs

- [Recover an Actor From Worker Loss](../isolated-agent-substrate/recover-worker-loss.md)
- [Recover a kagent Session From Worker Loss](../isolated-agent/recover-session-worker-loss.md)
- [Multi-Cluster Placement and Failover](../isolated-agent-substrate/multi-cluster-failover.md)

## Related patterns

[State & Memory](state-memory.md) covers which state the checkpoint should capture.
