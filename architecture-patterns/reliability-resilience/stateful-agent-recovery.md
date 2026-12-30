# What happens when the ticket exists but the receipt is missing?

**AAAP-001** · [Reliability & Resilience](../reliability-resilience.md) · Advanced complexity

**Maturity** — Proposed · **Evidence** — [Local process experiment](../field-tests.md)

Reconcile tool effects before replaying a turn.

## Engineering problem

A support agent creates ticket 901. The service commits the write, then the worker disappears before saving its reply. The last checkpoint says “ready to create.” A naive replay creates ticket 902 and pages a second responder.

**Recovery contract.** Resume the latest committed turn and account for every external action that might already have happened. The user should see one ticket reference or a clear request for review. A successful process restart proves neither.

## Architecture

![The coordinator can restart work from a snapshot. Only the ticket service can confirm which tickets exist.](images/stateful-agent-recovery.svg)

The coordinator can restart work from a snapshot. Only the ticket service can confirm which tickets exist.

Use two records with different lifetimes. A checkpoint holds computational state and can be rolled back. An operation ledger survives that rollback. Persist the tenant, session, logical action ID, normalized arguments, authorization context and status before dispatch. Keep the provider receipt once known.

Give each intended action its own identity. Two deliberate requests for identical tickets are different actions. A regenerated prompt is an unreliable place to recover that distinction. Allocate the ID in the coordinator and bind it to the approved input before invoking the model-selected tool.

## Request flow

1. Acquire exclusive ownership of the session. Issue a new fencing token and require the state store to reject stale writers.
2. Load the last committed checkpoint and enumerate later operations. Carry completed receipts into the restored session.
3. For an unresolved operation, check current authorization. Query the provider by operation ID or retry the original request only within its documented deduplication window.
4. If the provider cannot establish the outcome, mark the operation for human review. Keep the original ID and block dependent work.
5. Commit the receipt and the next checkpoint reference before acknowledging completion. A retry of the same turn should return that committed outcome.

![A replacement reuses the first worker’s operation ID after an ambiguous outcome.](images/stateful-agent-recovery-sequence.svg)

A replacement reuses the first worker’s operation ID after an ambiguous outcome.

## Design choices

| Approach | When to choose it | Trade-off |
| --- | --- | --- |
| Replay the whole turn | Read-only, deterministic work | May repeat an external write |
| Checkpoint and reconcile | Stateful sessions with queryable tools | Requires a durable ledger and provider cooperation |
| Durable workflow engine | Long-running work with explicit stages | Workflow history still needs safe external actions |

**When to avoid this pattern** — For a stateless lookup, retrying an authorized read can be cheaper than checkpointing. For money movement with no lookup or replay guarantee, stop on an ambiguous response and reconcile out of band.

## Failure modes

![The worker loses its reply while the ticket service retains ticket 901.](images/missing-receipt.svg)

The ledger still shows operation 42 as pending in both of the first two columns. Looking only at the ledger cannot distinguish a request that never arrived from one that succeeded. Query the destination before deciding whether to retry.

| Failure | Consequence | Response |
| --- | --- | --- |
| Old worker returns | Two active owners | Reject its stale generation at every protected write boundary |
| Provider forgets the key | Late retry may repeat an action | Stop automatic retries before retention expires |
| Corrupt checkpoint | Restore fails validation | Fall back to an earlier verified snapshot and reconcile a larger interval |
| Ledger unreachable | Cannot establish pending actions | Pause mutations until the ledger is available |

## Security, scale and observability

Partition by tenant and session. Control restore concurrency so a node failure cannot saturate the snapshot store. Protect receipts like business data. A fence on the session database cannot stop an old worker calling an unrelated API. Require tool-side deduplication or a fenced dispatcher.

Measure checkpoint age at failure, time until the next successful turn, unresolved operations by age and duplicate effects observed at the destination. A five-minute snapshot interval does not guarantee a five-minute recovery point if uploads fail. Alert on the age of the last **verified** checkpoint.

## Validation

In the local ticket experiment, crashing after the write produced duplicates in **30 of 30** unkeyed replays and **0 of 30** keyed replays. A crash before the write produced none in either arm. The fixture uses a single writer. It cannot establish safety for concurrent owners.

For a staging drill, interrupt the next turn at each commit boundary. Compare provider receipts, session identity, workspace version and recovery time against your objectives. Intentionally expire a key and confirm that review replaces replay.

## Production readiness

- [ ] Document provider key scope, retention and conflict behavior.
- [ ] Demonstrate stale-owner rejection and an observable review queue.
- [ ] Keep a read-only recovery mode available if automatic replay is disabled.

## Agent Substrate example

Source review of `main` at `e25999d93`. Check the version pinned in each lab before comparing behavior.

The [revert workflow](https://github.com/agent-substrate/substrate/blob/e25999d9378a3ea22b66ef61b6bc9bb90c92c818/cmd/ateapi/internal/controlapi/workflow_revert.go#L249-L273) moves a crashed Actor back to a suspended state and retains its last completed durable snapshot. A later resume restores execution. Neither step can cancel a ticket already accepted by a separate service.

The [revert request](https://github.com/agent-substrate/substrate/blob/e25999d9378a3ea22b66ef61b6bc9bb90c92c818/api/ateapi/v1/ateapi.proto#L2717-L2745) supports UID and version guards. If the request fails, read the Actor again before deciding whether to retry. Those guards protect the Actor record. The ticket service still needs its own replay policy.

## Reference labs

These labs cover individual parts of the design. Check each lab’s prerequisites and validation status before using it.

- [Recover a kagent Session From Worker Loss](../../isolated-agent/recover-session-worker-loss.md) — Contrast turn-level recovery with manual checkpoints.
- [Substrate Observability](../../isolated-agent-substrate/observability.md) — Find the signals available during a worker transition.
- [Multi-Cluster Placement and Failover](../../isolated-agent-substrate/multi-cluster-failover.md) — Examine how to fence the old writer when a cluster becomes unreachable.
- [Recover an Actor From Worker Loss](../../isolated-agent-substrate/recover-worker-loss.md) — Compare process state, file contents and worker identity after a revert.

## Related patterns

- [AAAP-006 · Versioned agent workspaces](../state-memory/durable-workspace.md) — Resume a conversation and its files at a consistent revision.
- [AAAP-008 · Bounded autonomous remediation](../reliability-resilience/bounded-remediation.md) — Authorize a narrow repair and verify its outcome.

## References

- [AWS Builders’ Library · Making retries safe with idempotent APIs](https://aws.amazon.com/builders-library/making-retries-safe-with-idempotent-APIs/)
- [RFC 9110 · HTTP semantics, section 9.2.2](https://www.rfc-editor.org/rfc/rfc9110.html)
