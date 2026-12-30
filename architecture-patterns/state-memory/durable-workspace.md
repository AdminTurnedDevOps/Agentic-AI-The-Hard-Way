# Which revision belongs to this conversation?

**AAAP-006** · [State & Memory](../state-memory.md) · Intermediate complexity

**Maturity** — Proposed · **Evidence** — [Proposed staging check](../field-tests.md)

Resume a conversation and its files at a consistent revision.

## Engineering problem

An assistant edits a deployment file and reports success. On the next turn, the chat records the edit but a replacement worker opens an older file. Asking the model to remember the edit can reproduce the intention while losing exact comments, permissions or concurrent changes.

**Consistency contract.** A completed turn names one recoverable revision. Readers can identify the precise file set and conversation offset associated with that revision. A process snapshot is optional when the program can reconstruct its working state.

## Architecture

![A single committed revision binds the conversation offset, optional process checkpoint and file manifest.](images/durable-workspace.svg)

A single committed revision binds the conversation offset, optional process checkpoint and file manifest.

Separate durable business state from runtime caches. Store immutable file objects, a manifest mapping paths to object versions, an append-only conversation log and a small commit record. Include schema and runtime versions where process restoration matters. Keep mutable scratch files disposable.

Publish a new head only after its referenced objects are durable. Use a conditional update against the expected previous revision. A persistent volume can keep bytes alive when a worker exits, but application-level revision consistency still needs an explicit protocol.

## Request flow

1. Load the current head and give the worker a private staging area for its edits.
2. Upload changed files and verify the resulting manifest. Save the new conversation offset and optional checkpoint reference.
3. Compare the expected head with the stored head. On a conflict, preserve both candidate revisions for reconciliation.
4. Publish the new commit and acknowledge the turn. A crash before publication leaves an unreferenced candidate.
5. On resume, verify tenant, manifest and compatibility before mounting the workspace. Rebuild disposable indexes as needed.

![The replacement reads a committed manifest. Partially uploaded files cannot advance the visible session.](images/durable-workspace-sequence.svg)

The replacement reads a committed manifest. Partially uploaded files cannot advance the visible session.

## Design choices

| Approach | When to choose it | Trade-off |
| --- | --- | --- |
| Snapshot everything together | Fast resume with tightly coupled process state | Large images and runtime compatibility constraints |
| Mutable external workspace | Tools that need ordinary filesystem behavior | An older process may open newer files |
| Immutable versions and commit record | Concurrent editors or exact replay | Requires conflict handling and garbage collection |

**When to avoid this pattern** — For read-only search over reproducible inputs, store the source version and recompute the scratch data. A full workspace history can increase privacy exposure and deletion costs without improving recovery.

## Failure modes

| Failure | Consequence | Response |
| --- | --- | --- |
| Upload stops midway | Objects exist without a committed revision | Resume from the old head and collect abandoned data later |
| Two turns edit the same path | Last writer would erase another edit | Reject the stale update and present a three-way diff |
| Runtime image changes | Old checkpoint cannot resume | Restore files into a compatible clean process |
| Retention job removes pinned data | A valid commit points to missing objects | Trace reachability from retained heads before deletion |

## Security, scale and observability

Partition storage by tenant and authorize every object fetch. Use tenant-specific retention policies for history, snapshots and removed files. Revoke worker access after handoff. Do not let possession of a path serve as authorization.

Track bytes uploaded per turn, restore time by workspace size, head conflicts, orphan age and manifest verification failures. Stress many small files as well as large objects. Bound parallel downloads to prevent a burst of restores from flooding storage.

## Validation

Create revision 17 with a known file, edit it in revision 18 and interrupt publication before the head update. A fresh worker must see revision 17 in both chat and files. Repeat after publication and require revision 18 in both. Race two edits against the same parent and confirm exactly one head advances.

## Production readiness

- [ ] Define which state is authoritative and which can be regenerated.
- [ ] Prove a rollback can still fetch every referenced object.
- [ ] Test deletion across snapshots, conversation history and retained file versions.

## Agent Substrate example

Source review of `main` at `e25999d93`. Check the version pinned in each lab before comparing behavior.

A [durable directory](https://github.com/agent-substrate/substrate/blob/e25999d9378a3ea22b66ef61b6bc9bb90c92c818/api/ateapi/v1/ateapi.proto#L2109-L2116) participates in the Actor snapshot. A [preview external CSI volume](https://github.com/agent-substrate/substrate/blob/e25999d9378a3ea22b66ef61b6bc9bb90c92c818/docs/guides/csi-volumes.md#L13-L24) has a separate lifecycle. The [revert contract](https://github.com/agent-substrate/substrate/blob/e25999d9378a3ea22b66ef61b6bc9bb90c92c818/docs/reference/api-guide.md#L830-L838) leaves the contents of external volumes in place.

Suppose a checkpoint references revision 17 and the worker then writes revision 18 to an external volume. After a revert, compare the stored manifest with the mounted files before accepting another edit. If they differ, reopen the pinned revision or ask the operator to reconcile. Assuming that the files rolled back can silently overwrite newer work.

## Reference labs

These labs cover individual parts of the design. Check each lab’s prerequisites and validation status before using it.

- [Session and Storage Persistence With kagent](../../isolated-agent/session-storage-persistence.md) — Compare turn persistence with the visible conversation.
- [Multi-Tenant Actors](../../isolated-agent-substrate/multi-tenancy-teleport.md) — Verify tenant scoping when work moves.
- [Pick Up Where You Left Off: Suspend and Resume a Session](../../isolated-agent-substrate/suspend-resume-workbench.md) — Inspect memory and files across a pause.
- [Agent Workspaces That Outlive Their Worker](../../isolated-agent-substrate/external-volumes.md) — Contrast independent storage with snapshot contents.

## Related patterns

- [AAAP-001 · Stateful agent recovery](../reliability-resilience/stateful-agent-recovery.md) — Reconcile tool effects before replaying a turn.
- [AAAP-002 · One sandbox per run](../agent-execution-isolation/sandbox-per-run.md) — Choose the lifetime of a trust boundary.

## References

- [Kubernetes persistent volumes and lifecycle](https://kubernetes.io/docs/concepts/storage/persistent-volumes/)
