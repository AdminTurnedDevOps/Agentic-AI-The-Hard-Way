# What needs to survive between turns?

- [AAAP-006 · Versioned agent workspaces](state-memory/durable-workspace.md) — Resume a conversation and its files at a consistent revision.

## Field example

### Keep the workspace independent of the worker

An agent edits a file during one turn and opens it during the next. Restoring the conversation alone can make the agent remember the edit even when the file is gone.

Separate conversation history, process checkpoints, and workspace files. Decide which version of each belongs to a completed turn. Store files independently when they need to survive worker replacement or process rollback.

**Trade-off.** Independent storage can preserve newer files when an older checkpoint is restored. Record file versions at each checkpoint so the agent can detect that mismatch before continuing.

**Check the boundary.** Save a file, record its checksum, and resume on another worker. Compare file contents and conversation history separately.

## Hands-On Labs

- [Session and Storage Persistence With kagent](../isolated-agent/session-storage-persistence.md)
- [Agent Workspaces That Outlive Their Worker](../isolated-agent-substrate/external-volumes.md)

## Related patterns

[Reliability & Resilience](reliability-resilience.md) covers recovery after an interrupted turn.
