---
title:
type: case-study
status: draft
confidence:
sources: []
researched-with: []
verified-on:
tags: []
created:
updated:
---

# Requirements

## Functional
-

## Non-functional
-

# Scale estimates (back-of-envelope)

- Users:
- RPS:
- Data volume:
- Latency target:

# Architecture diagram

```mermaid
graph LR
    Client --> LB
    LB --> App1
    LB --> App2
    App1 --> Cache
    App1 --> DB
    App2 --> Cache
    App2 --> Queue
    Queue --> Worker
    Worker --> DB
```

# API design

# Data model

# Bottlenecks

# Failure modes

| Failure | Symptom | Mitigation |
|---------|---------|------------|
| | | |

# Alternatives rejected

# What I'd do differently