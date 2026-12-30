# Where should one run end and the next begin?

**AAAP-002** · [Agent Execution & Isolation](../agent-execution-isolation.md) · Advanced complexity

**Maturity** — Proposed · **Evidence** — [Proposed staging check](../field-tests.md)

Choose the lifetime of a trust boundary.

## Engineering problem

Two customers ask an agent to run tests against different repositories. Each build writes to the same conventional paths, downloads dependencies and executes repository-supplied code. If a warm process handles both, an innocent cache hit can expose yesterday’s source or credentials.

**Isolation contract.** A new trust domain begins with no readable files, live processes, network connections or ambient credentials left by the preceding run. Define a run as one approved unit of work with a specific tenant and input set.

## Architecture

![Workers may share hosts. Each sandbox gets separate inputs and explicit permission to export results.](images/sandbox-per-run.svg)

Workers may share hosts. Each sandbox gets separate inputs and explicit permission to export results.

Run a trusted broker outside the workload. It chooses an isolation class from policy, allocates a fresh sandbox and supplies only the requested input revision. The workload has no authority to select a host mount, choose a different tenant or expand its own network policy.

Treat the host, the sandbox and the exported artifacts as three separate boundaries. A private filesystem cannot prevent outbound calls. A restricted network cannot stop a malicious output from reaching a downstream parser. Validate file types, size, ownership and paths before publishing artifacts.

## Request flow

1. Resolve tenant, run ID, deadline and resource ceiling from authenticated job metadata.
2. Select an eligible worker and create an empty writable layer above a verified read-only image.
3. Attach scoped inputs. Start with outbound traffic denied and open only destinations required by the job.
4. Run the workload. Collect outputs through a separate exporter and record which input revision produced them.
5. Stop all descendants, revoke leases, detach volumes and discard writable state. Quarantine the worker on uncertain cleanup.

![A slot becomes reusable only after the worker has detached the previous run’s state.](images/sandbox-per-run-sequence.svg)

A slot becomes reusable only after the worker has detached the previous run’s state.

## Design choices

| Approach | When to choose it | Trade-off |
| --- | --- | --- |
| Dedicated process | Trusted calculations with no untrusted code | Shares host-level resources and credentials unless separately constrained |
| Sandboxed container | Short jobs with compatible system calls | Requires runtime compatibility tests and host hardening |
| Per-run microVM | Stronger separation between untrusted guests | Requires virtualization support, image maintenance and capacity planning |

**When to avoid this pattern** — A read-only classifier operating on trusted in-memory data may need only a scoped process. For an interactive user who expects edits across turns, bind the workspace to the session and keep execution environments replaceable.

## Failure modes

| Failure | Consequence | Response |
| --- | --- | --- |
| Timed-out child survives | Resource use continues after cancellation | Terminate the whole execution group and quarantine on timeout |
| Cache shared across tenants | Private paths appear in later output | Isolate writable caches and invalidate affected entries |
| Export interrupted | Partial result appears complete | Publish an immutable result manifest after every upload succeeds |
| Pool lacks the requested class | Scheduler cannot place work | Queue within the deadline or refuse the job. Never silently downgrade |

## Security, scale and observability

Maintain separate capacity budgets for each isolation class. Track admission delay, startup time, peak memory, policy denials and cleanup duration. Alarm on even one worker returning to service after failed cleanup. Keep customer file names out of metric labels.

A warm base image can reduce latency. Keep it free of tenant data and refresh it on security updates. Measure the first run after an image change separately from warm starts.

## Validation

Use two test tenants with the same file names and different sentinel values. Alternate runs on one host. Interrupt one during export and another during teardown. Check the next workspace, process list, output manifest and permitted network paths. Any foreign marker or incomplete published output fails the test.

## Production readiness

- [ ] Specify which identity owns each cache, volume and exported artifact.
- [ ] Exercise cleanup timeouts before enabling worker reuse.
- [ ] Retain a route to dedicated workers if isolation checks fail.

## Agent Substrate example

Source review of `main` at `e25999d93`. Check the version pinned in each lab before comparing behavior.

The [scheduler](https://github.com/agent-substrate/substrate/blob/e25999d9378a3ea22b66ef61b6bc9bb90c92c818/cmd/ateapi/internal/scheduling/scheduling.go#L34-L41) requires a worker with the same sandbox class as the snapshot, even for a volume-only restore. Before the first snapshot, [pool selection](https://github.com/agent-substrate/substrate/blob/e25999d9378a3ea22b66ef61b6bc9bb90c92c818/docs/reference/sandbox-classes.md#L11-L13) determines where an Actor can start. If a job requires hardware isolation, constrain the eligible pools at admission. Test what happens when the last compatible worker is unavailable.

## Reference labs

These labs cover individual parts of the design. Check each lab’s prerequisites and validation status before using it.

- [prereq - learn Substrate](../../isolated-agent/learn-substrate.md) — Background on the execution model.
- [Install Sandbox](../../isolated-agent/installation.md) — Setup for sandbox-backed sessions.
- [Using Kagent Substrate](../../isolated-agent/kagent-substrate.md) — Follow an agent into its runtime.
- [Hermes With Kagent + Agent Substrate](../../isolated-agent/byo-harness-hermes.md) — Identify the trust boundary around a custom harness.
- [Substrate Components](../../isolated-agent-substrate/components.md) — Locate the scheduler and worker roles.
- [Install Agent Substrate](../../isolated-agent-substrate/installation.md) — Standalone setup for the following exercises.
- [Your First Actor](../../isolated-agent-substrate/first-actor.md) — Inspect a first execution environment.
- [Multi-Tenant Actors](../../isolated-agent-substrate/multi-tenancy-teleport.md) — Compare two tenant namespaces.
- [MicroVM As Your Isolation Layer](../../isolated-agent-substrate/microvm.md) — Examine the hardware isolation option.
- [Agentic RL With OpenEnv and Substrate](../../isolated-agent-substrate/agentic-rl-openenv.md) — Consider what must reset between training attempts.

## Related patterns

- [AAAP-003 · Delegated authorization](../identity-security/delegated-authorization.md) — Limit an agent to the authority of its caller and its own workload identity.
- [AAAP-007 · Warm worker pools](../cost-performance/warm-worker-pools.md) — Budget for correlated bursts as well as idle time.

## References

- [Kubernetes multi-tenancy and isolation boundaries](https://kubernetes.io/docs/concepts/security/multi-tenancy/)
