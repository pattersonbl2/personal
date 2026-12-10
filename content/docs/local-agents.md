---
title: "Local Ops Agents on a Second MacBook (MLX)"
date: 2026-12-09T21:40:00-05:00
draft: false
summary: "How the local agent experiment is laid out: a second MacBook Pro running MLX, layered on top of sre-reflex."
---

Companion to the post [Laid Off, Now Running Ops Agents on a Second MacBook](/posts/local-agents-mlx-sre-reflex/). Status: **experimental**.

## Overview

| Piece | Role |
|---|---|
| Second MacBook Pro | Dedicated machine for running agents locally |
| [MLX](https://github.com/ml-explore/mlx) | Runtime for local models on Apple silicon |
| [sre-reflex](https://github.com/pattersonbl2/sre-reflex) | Scores Prometheus alerts in shadow mode; the agents layer on top of it |

## Principles

1. **Shadow first.** Agents observe and suggest. They do not take action on real systems.
2. **sre-reflex stays the source of truth** for alert scoring.
3. **Local only.** Alert data is not sent to outside services.
4. **No claims without data.** Results get published only with labelled evidence behind them.

## Current Status

- Running agents for ops tasks locally on the second MacBook Pro: testing
- Added as a layer on sre-reflex: in progress
- Measured accuracy, latency and comparison with the decision model alone: not yet

## Next

Collect labelled outcomes, compare the agent layer against sre-reflex alone, then write up the results.
