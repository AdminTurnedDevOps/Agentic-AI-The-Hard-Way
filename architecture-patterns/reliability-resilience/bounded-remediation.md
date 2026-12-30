# When is an automatic repair safe?

**AAAP-008** · [Reliability & Resilience](../reliability-resilience.md) · Advanced complexity

**Maturity** — Proposed · **Evidence** — [Proposed staging check](../field-tests.md)

Authorize a narrow repair and verify its outcome.

## Engineering problem

A service usually runs three replicas. A scheduled assistant sees zero and proposes scaling it back up. An outage and an intentional maintenance window can produce the same observation. A prompt that says “always restore three” can undo an operator’s deliberate change.

**Control contract.** A repair requires fresh evidence, current desired state, an allowed operation and a verifiable outcome. A conflicting change ends the current plan. The agent cannot expand its permissions to make a failed plan succeed.

## Architecture

![The planner can suggest a change. A separate executor enforces the policy and the verifier checks the result.](images/bounded-remediation.svg)

The planner can suggest a change. A separate executor enforces the policy and the verifier checks the result.

Keep a trusted source of desired state outside the model. A deterministic observer collects resource identity, revision, health and maintenance flags. The agent may classify symptoms or propose a repair. A narrow executor accepts structured actions under explicit limits and revalidates inputs at execution time.

Use a conventional controller for known invariants. Reserve model reasoning for ambiguous signals such as competing diagnoses in logs. The authority to mutate stays in the controller or policy enforcement layer.

## Request flow

1. Read intended replica count and maintenance policy. Capture the live resource identity and version with its observed state.
2. Compare intent with observation. Exit if healthy, paused, owned by a conflicting controller or missing evidence.
3. Request a typed proposal with one target, permitted field, bounded change and expiry. Route larger changes for review.
4. Recheck policy and issue a conditional write against the observed version. On conflict, abandon the proposal.
5. Wait for a fresh health signal within a fixed deadline. Record whether service recovered. Escalate rather than making repeated changes when the health check fails.

![A version conflict ends the attempted repair. Fresh evidence must precede any replacement plan.](images/bounded-remediation-sequence.svg)

A version conflict ends the attempted repair. Fresh evidence must precede any replacement plan.

## Design choices

| Approach | When to choose it | Trade-off |
| --- | --- | --- |
| Deterministic controller | A known desired state and repair | Requires explicit rules for each condition |
| Advisory agent | Uncertain symptoms or significant blast radius | Operator response determines time to repair |
| Policy-gated automation | Repeated, narrow, reversible interventions | Needs fresh state, conditional writes and independent verification |

**When to avoid this pattern** — If an autoscaler owns replica count, let it reconcile that field. For an irreversible migration, ambiguous resource ownership or an unexplained security event, collect evidence and hand off to a human.

## Failure modes

| Failure | Consequence | Response |
| --- | --- | --- |
| Old observation | Operator changed intent during planning | Reject stale proposals and read current policy |
| Two checks overlap | Both propose the same repair | Serialize by resource and require conditional updates |
| API accepts a write but health stays poor | Controller might escalate blindly | Stop at the action budget and open review |
| Diagnostic data is unavailable | Model fills gaps from prior context | Require fresh, attributable observations before acting |

## Security, scale and observability

Separate read access from the identity allowed to change a resource. Limit permissions by tenant, namespace, verb and target. Where access control lacks field-level restrictions, add admission policy. Keep audit records of the evidence revision, proposed diff, authorization and observed result.

Measure detection delay, stale-plan rejection, repairs per resource, repeated interventions and time to verified health. Apply per-target cooldowns and a global budget to avoid correlated repairs across a fleet.

## Validation

Replay a known failure in a disposable fixture. Between diagnosis and execution, change the target version and mark maintenance active. The original repair must make zero writes. Then run an authorized repair where health never improves. Verify one bounded action and a visible escalation. These are proposed staging checks.

## Production readiness

- [ ] Name one authoritative owner for every writable field.
- [ ] Exercise the global stop switch and confirm observation continues.
- [ ] Rehearse a rollback that respects newer operator changes.

## Reference labs

These labs cover individual parts of the design. Check each lab’s prerequisites and validation status before using it.

- [Deploy the broken app](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/tree/main/the-broken-apps/pe-assistant-app) — Alternative failure fixture for diagnosis.
- [Researcher Agent + Agent Evals For Platform Engineering Tasks](../../platform-engineering-assistant/platform-assistant-agent-evals.md) — Evaluate the reasoning and tool choices separately from the outcome.
- [Deploy kagent with OpenAI](../../autonomous-k8s-engineer/openai-install.md) — Provider setup for the autonomous scenario.
- [Deploy demo app](../../autonomous-k8s-engineer/demo-app.md) — Establish the workload under observation.
- [Scale Pods down](../../autonomous-k8s-engineer/scale-down.md) — Introduce replica drift in the lab scenario.
- [Deploy the self-healing agent](../../autonomous-k8s-engineer/self-healing-agent.md) — Inspect the action set and the declared target.
- [Log checks](../../autonomous-k8s-engineer/logs.md) — Compare observed execution with the plan.
- [Deploy the self-healing checker](../../autonomous-k8s-engineer/self-healing-checker.md) — Inspect how periodic checks can overlap.

## Related patterns

- [AAAP-003 · Delegated authorization](../identity-security/delegated-authorization.md) — Limit an agent to the authority of its caller and its own workload identity.
- [AAAP-004 · Privilege-separated MCP tools](../mcp-tool-infrastructure/privilege-separated-tools.md) — Keep diagnostics available when write access is disabled.
- [AAAP-001 · Stateful agent recovery](../reliability-resilience/stateful-agent-recovery.md) — Reconcile tool effects before replaying a turn.

## References

- [Kubernetes controllers](https://kubernetes.io/docs/concepts/architecture/controller/)
- [Kubernetes API concepts and resource versions](https://kubernetes.io/docs/reference/using-api/api-concepts/)
