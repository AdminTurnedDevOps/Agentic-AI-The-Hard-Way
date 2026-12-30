# Writing a pattern that another engineer can evaluate

Choose one recurring decision. Describe a concrete failure, who is affected and what must remain true after a fix. Give readers enough detail to reject the design when their constraints differ. See [Stateful agent recovery](reliability-resilience/stateful-agent-recovery.md) for a complete example.

## Publishing workflow

1. Pick an unused AAAP number. Keep it stable even if the title changes. Add a Markdown file in the category directory and two labeled SVGs in its `images/` directory.
2. Link the new file from the category index and as a child of that category in the root README. Use the existing GitHub file URL format in the README. The title there becomes the website title, so use the first Markdown heading for the design question.
3. Link specific labs in the body using relative Markdown paths, or GitHub folder URLs for directory labs. Explain the part each lab demonstrates. The site derives return links from these references.
4. Record the test environment and scope. Keep credentials, private hostnames and customer traces out of the artifacts. Link supporting measurements or explicitly describe the checks as proposed.
5. Follow the website verification steps in the site README. Compare diagrams and tables at phone and desktop widths.

## Maturity levels

| Level | Evidence required |
| --- | --- |
| Proposed | Design, assumptions and observable acceptance criteria |
| Implemented | A runnable implementation of the full pattern with setup and cleanup |
| Validated | Reproducible measurements and failure tests against stated objectives in the target environment |
| Production-proven | Documented operating history, limitations and incident outcomes at a stated scale |

A simulation can support a design choice while the complete pattern remains proposed. Keep complexity separate from maturity. Explain which operational dependencies make the design difficult to run.

## Copy this outline

```markdown
# What decision does the reader face?

**AAAP-NNN** · Category · Complexity

**Maturity** — Proposed · **Evidence** — Scope, date and results link

State the design in one sentence.

## Engineering problem

Describe the incident, the current approach, why it fails and the required invariant.

## Architecture

![Components, ownership and trust boundaries](images/pattern.svg)

Explain the state owner, enforcement point and assumptions behind each boundary.

## Request flow

1. Name the caller, the input and the first decision.
2. Show where state changes and how the operation is identified.
3. Describe the acknowledgment, cancellation and retry behavior.

![Successful and interrupted requests](images/pattern-sequence.svg)

Explain the irreversible step and how a caller learns its outcome.

## Design choices

| Approach | When to choose it | Trade-off |
| --- | --- | --- |
| Baseline | Conditions | Limitation |
| Proposed approach | Conditions | Limitation |
| Alternative | Conditions | Limitation |

**When to avoid this pattern** — Give a concrete counterexample.

## Failure modes

| Failure | Consequence | Response |
| --- | --- | --- |
| Failure point | Observable symptom | Containment or recovery |

## Security, scale and observability

Explain permissions, trust boundaries, load limits, metrics and actionable alerts.

## Validation

Specify a control, fault, observable pass conditions, limitations and evidence.

## Production readiness

- [ ] Assign ownership and define a rollout threshold.
- [ ] Exercise at least one failure case.
- [ ] Verify a rollback or safe stop.

## Reference labs

Link implementation steps and identify which claims they test.

## Related patterns

Explain how another design changes this decision.

## References

Cite the relevant specifications and implementation versions.
```
