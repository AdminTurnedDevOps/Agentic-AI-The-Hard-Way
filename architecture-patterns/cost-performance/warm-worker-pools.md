# How much capacity does a burst need?

**AAAP-007** · [Cost & Performance](../cost-performance.md) · Intermediate complexity

**Maturity** — Proposed · **Evidence** — [Capacity simulation](../field-tests.md)

Budget for correlated bursts as well as idle time.

## Engineering problem

A team sees 24 active support conversations but only a few simultaneous turns. Keeping one worker ready per user wastes capacity between messages. Reducing the pool based on average traffic looks economical until an incident causes all 24 users to send a message together.

**Service contract.** A turn must either finish within its deadline or receive an explicit overload response early enough to make another choice. Saving capacity is useful only while completion rate and tail latency remain acceptable.

## Architecture

![Only active work reserves execution capacity. The queue has a finite wait budget and can refuse excess load.](images/warm-worker-pools.svg)

Only active work reserves execution capacity. The queue has a finite wait budget and can refuse excess load.

Separate durable session records from clean execution slots. An admission controller estimates remaining queue delay plus restore, execution and cleanup time. Use a bounded, fair queue for bursts. Scale the pool using queue age and occupied capacity while reserving a minimum for interactive traffic.

Treat a slot as a resource budget, not a machine count. If a large job occupies several slots, account for memory and accelerator constraints before promising capacity. Keep separate pools for incompatible isolation classes.

## Request flow

1. Attach a deadline and tenant budget at admission. Remove cancelled requests before assigning resources.
2. Estimate whether the turn can finish in time. Reject excess work before queuing it indefinitely.
3. Reserve a compatible slot, restore the chosen revision and begin work. Keep queue wait and restore time separately observable.
4. Save the next checkpoint before acknowledging a durable turn. Return the result and revoke access before reuse.
5. Release the slot after cleanup. Scale down only after a quiet interval and drain active sessions first.

![A slot remains occupied during restore and cleanup. Both costs belong in the capacity model.](images/warm-worker-pools-sequence.svg)

A slot remains occupied during restore and cleanup. Both costs belong in the capacity model.

## Design choices

| Approach | When to choose it | Trade-off |
| --- | --- | --- |
| Dedicated capacity | Tight response bounds or sustained utilization | Pays for idle periods |
| Warm shared pool | Bursty, independent turns | Needs admission control and clean reuse |
| Start on demand | Infrequent jobs with flexible deadlines | Cold starts consume the request budget |

**When to avoid this pattern** — Keep dedicated workers for workloads with stable high utilization, strict physical separation or state that is too expensive to move. Pooling long-running streams can starve short requests unless capacity is partitioned.

## Failure modes

| Failure | Consequence | Response |
| --- | --- | --- |
| All sessions wake together | Queue wait consumes the deadline | Cap admission and reserve capacity for priority callers |
| Restore store slows down | Slots sit occupied before execution | Bound restore concurrency and reduce admission |
| Client retries immediately | Overload feeds more demand | Set a retry budget and apply jitter |
| Worker never reports release | Capacity slowly disappears | Expire leases and verify cleanup before reassigning |

## Security, scale and observability

Estimate average occupied slots from arrival rate times mean time holding a slot. Then replay measured bursts. Averages cannot size the tail. Graph accepted, rejected, abandoned and completed turns separately. Report slot-seconds per successful turn alongside latency and rejection rate.

Pause scale-down if the restore backlog grows. A safe rollback can increase the warm floor without changing session identity or replaying queued requests.

## Validation

The local simulation compared equal workloads under a 500 ms completion budget. With staggered arrivals, four warm slots completed all 2,400 requests. With synchronized arrivals they rejected **1,600**. Twelve slots accepted the full burst at a modeled p95 of 440 ms. Both burst cases show the same p95 among accepted turns.

Before using those numbers for sizing, substitute a measured arrival trace and distributions for service and restore time. Include failed work, storage and network charges in a real cost comparison.

## Production readiness

- [ ] Set explicit targets for both rejection rate and latency.
- [ ] Prove cancellation releases queued and active capacity.
- [ ] Exercise burst recovery with slow storage and one unavailable worker.

## Agent Substrate example

Source review of `main` at `e25999d93`. Check the version pinned in each lab before comparing behavior.

The [router’s parking logic](https://github.com/agent-substrate/substrate/blob/e25999d9378a3ea22b66ef61b6bc9bb90c92c818/cmd/atenet/internal/router/ingress/parking.go#L55-L82) can hold a request during temporary saturation and retry the Actor resume. It bounds both the wait and the number of parked requests. Distinguish an expired request deadline from an exhausted parking budget when investigating failures. The field test’s 500 ms limit is a simulation input, independent of these router settings.

## Reference labs

These labs cover individual parts of the design. Check each lab’s prerequisites and validation status before using it.

- [Request Parking](../../isolated-agent-substrate/parking-autoscaling.md) — Follow a request when every worker is occupied.
- [Multiplexing Actors](../../isolated-agent-substrate/multiplexing.md) — Compare sequential reuse with concurrent packing.
- [Substrate Observability](../../isolated-agent-substrate/observability.md) — Identify signals for capacity and waiting time.
- [One Worker, Many Actors](../../isolated-agent-substrate/worker-packing.md) — Inspect per-worker memory reservations.
- [Cost Optimization With Substrate](../../isolated-agent-substrate/cost-comparison.md) — Use a common workload to compare occupancy.

## Related patterns

- [AAAP-002 · One sandbox per run](../agent-execution-isolation/sandbox-per-run.md) — Choose the lifetime of a trust boundary.
- [AAAP-006 · Versioned agent workspaces](../state-memory/durable-workspace.md) — Resume a conversation and its files at a consistent revision.

## References

- [Google SRE · Handling overload](https://sre.google/sre-book/handling-overload/)
