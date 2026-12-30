# What the experiments establish

A worker can lose its reply after a tool has already changed the outside world. A worker pool can meet a latency target by turning away most of its requests. These two experiments show how measuring only successful responses can hide a failure.

| Evidence | What ran | What remains untested |
| --- | --- | --- |
| [AAAP-001 · Stateful agent recovery](reliability-resilience/stateful-agent-recovery.md) | 120 local fault and replay trials with a file-backed ticket service | Distributed ownership, storage outages and provider behavior |
| [AAAP-007 · Warm worker pools](cost-performance/warm-worker-pools.md) | Six deterministic simulations of 2,400 arrivals each | Real service times, autoscaling, resource limits and billing |
| Other patterns | Each pattern specifies a staging check and observable pass conditions | Runtime validation in a representative environment |

## Prerequisites

Use Node.js **22.22.3** and a checkout of this repository. Both programs use built-in Node modules. No cluster, cloud account, external packages or credentials are required. The reference run used macOS 27.2.1 on arm64 on December 30, 2026.

From the repository root, run each command separately. Both print JSON and exit with a nonzero status if an assertion fails. Recovery uses a private temporary directory and removes its fixture files on exit. The capacity model runs entirely in memory.

```bash
node architecture-patterns/experiments/recovery.mjs
node architecture-patterns/experiments/capacity.mjs
```

## Can a restart create a second ticket?

One process writes a pending turn with a stable operation ID. A child worker exits deliberately either immediately before creating the ticket or immediately after saving it but before recording the receipt. A fresh child then retries the pending operation once. Each trial starts with an empty ticket store.

The unkeyed service appends on every call. The keyed service returns the prior ticket for the same operation ID. The parent checks both the receipt and the number of tickets. An expected duplicate in the unkeyed control confirms the test can detect the failure.

| Exit point | Retry strategy | Trials with duplicate tickets | Median restart | p95 restart |
| --- | --- | ---: | ---: | ---: |
| Before write | Unkeyed | 0 / 30 | 31.540 ms | 33.901 ms |
| Before write | Keyed | 0 / 30 | 30.471 ms | 32.436 ms |
| After write | Unkeyed | 30 / 30 | 31.439 ms | 35.336 ms |
| After write | Keyed | 0 / 30 | 27.293 ms | 30.698 ms |

**Interpretation.** The same pending turn needs different treatment depending on whether the external effect exists. Reusing a recorded operation ID lets this service return the first ticket. The result depends on the receiving service honoring that ID.

Timing starts before launching the replacement process and ends after reading its saved turn. It includes process startup and local filesystem overhead. Both percentiles use nearest rank. Thirty sequential samples per case, fixed execution order and a shared machine make small timing differences unreliable. Use the duplicate counts for the correctness comparison. No provider or Kubernetes recovery time was measured.

**Limit.** One worker runs at a time. The file-backed lookup and write are separate operations. Two concurrent callers could both miss the first write. A production service needs an atomic uniqueness constraint or equivalent serialization, plus defined retention and request-conflict behavior.

[Recovery program](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/architecture-patterns/experiments/recovery.mjs) · [All recovery samples](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/architecture-patterns/experiments/recovery.json)

## Can a latency target hide rejected work?

Each of 24 sessions submits one request every two seconds for 100 cycles. Staggered arrivals are 75 ms apart. In the burst case all 24 arrive simultaneously. Each operation occupies a slot for 180 ms plus 40 ms of restore time for shared pools. The 24-slot baseline assumes zero restore time.

The model assigns the earliest free slot if the turn could finish within 500 ms of arrival. Otherwise it rejects the turn immediately. This assumes perfect knowledge of duration. Slot-seconds per completion equal provisioned slots times the 200-second window divided by completed requests.

| Arrivals | Slots | Completed | Rejected | Accepted p95 | Slot-seconds per completion |
| --- | ---: | ---: | ---: | ---: | ---: |
| Staggered | 24 | 2,400 | 0 | 180 ms | 2.000 |
| Staggered | 12 | 2,400 | 0 | 220 ms | 1.000 |
| Staggered | 4 | 2,400 | 0 | 220 ms | 0.333 |
| Burst | 24 | 2,400 | 0 | 180 ms | 2.000 |
| Burst | 12 | 2,400 | 0 | 440 ms | 1.000 |
| Burst | 4 | 800 | 1,600 | 440 ms | 1.000 |

**Interpretation.** A shared slot fits two 220 ms turns into the deadline. Four slots can handle eight simultaneous arrivals. Twelve can handle all 24. Both pools report the same accepted p95 under burst load, even though one rejects two thirds of arrivals. Review rejection rate alongside latency before reducing capacity.

**Limit.** These are modeled times. Slot-seconds describe reserved capacity, not dollars. The model omits retries, changing worker counts, startup variation and service-time tails. For a sizing decision, replay real arrivals with measured durations, including cancelled and failed work.

[Capacity model](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/architecture-patterns/experiments/capacity.mjs) · [Simulation results](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/architecture-patterns/experiments/capacity.json)
