# When is it worth keeping idle workers ready?

- [AAAP-007 · Warm worker pools](cost-performance/warm-worker-pools.md) — Budget for correlated bursts as well as idle time.

## Field example

### Share warm workers across idle sessions

A support agent may wait minutes for a reply after spending seconds on a request. Reserving a worker for every open conversation ties compute cost to session count, even when little work is running.

Suspend idle sessions and assign workers when requests arrive. Keep enough capacity ready for typical bursts. Bound queue time so callers can tell when capacity runs out.

**Trade-off.** A smaller pool reduces idle cost. More requests will wait for a worker or pay the cost of restoring a session.

**Check the boundary.** Replay the same request trace against dedicated and pooled workers. Compare cost per completed turn, time to first response at the 95th percentile, and timeouts during bursts.

## Hands-On Labs

- [Cost Optimization With Substrate](../isolated-agent-substrate/cost-comparison.md)
- [One Worker, Many Actors](../isolated-agent-substrate/worker-packing.md)
- [Request Parking](../isolated-agent-substrate/parking-autoscaling.md)

## Related patterns

[Agent Execution & Isolation](agent-execution-isolation.md) covers the boundaries each run needs on shared compute.
