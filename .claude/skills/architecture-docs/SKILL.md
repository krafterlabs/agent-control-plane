---
name: architecture-docs
description: Write or update architecture documents and draw.io diagrams - system context, components, domain model, data model, sequences, deployment. Use when asked for a design, architecture, high-level or low-level document, or a diagram.
---

# Architecture documents

## Read first

Read the code, existing docs and decision records. State what you verified and what you assume.

## What a design must answer

1. Actors and external systems.
2. Every service or component: what it does and what it may access.
3. Authentication and authorisation for each caller.
4. APIs, webhooks and callbacks: caller, authentication, safe to repeat, rate limit.
5. Domain model and database tables.
6. Main flows and failure flows.
7. Where input data, run records and outputs are stored, and for how long.
8. Security: trust zones, secrets, untrusted input.
9. Monitoring, targets and alerts.
10. Deployment, cost and open decisions.

Say "not designed yet" for a missing answer. Do not invent one.

## Diagrams

| Diagram | Shows |
| --- | --- |
| Context | Actors and external systems |
| Components | Services, data stores, trust zones, protocol on each arrow |
| Domain model | Contexts, aggregates, relations |
| Data model | Tables and keys |
| Sequence | One flow per diagram, failures included |
| State | Each thing with a lifecycle |
| Deployment | What runs where |

- One `.drawio` file per diagram in `docs/diagrams/`, kebab-case names, a title inside the diagram.
- Same service names in every diagram.
- Export, then look at the image. Fix lines crossing boxes and clipped text before committing.

```sh
drawio -x -f svg -e -b 10 -o docs/diagrams/name.svg docs/diagrams/name.drawio
```

On a machine without a display: `xvfb-run -a drawio -x -f svg -e -b 10 -o name.svg name.drawio --no-sandbox`.

In the page:

```markdown
![System context](diagrams/context.svg)

Edit: [`context.drawio`](diagrams/context.drawio)
```

## Review

Before asking for approval, have a second reviewer (person or agent) challenge the design against the list above.
