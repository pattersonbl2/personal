---
title: "Laid Off, Now Running Ops Agents on a Second MacBook"
date: 2026-12-09T21:40:00-05:00
draft: false
summary: "After the layoff I finally had time for the home lab. Here is the latest experiment: a second MacBook Pro running MLX, testing local agents for ops as an added layer on top of sre-reflex."
tags: ["homelab", "sre", "observability"]
---

Getting laid off in December was not the plan. What it did give me is time, and most of that time has gone into the home lab and into writing about it. This post is the newest experiment, and it is still an experiment.

## The Setup

I added a second MacBook Pro to the lab and use it to run agents locally with [MLX](https://github.com/ml-explore/mlx), Apple's machine learning framework for Apple silicon. The goal is narrow: see whether local agents can handle real ops work without sending any of it off the machine.

I am testing it, not shipping it. Treat everything here as early notes.

## Where It Fits: A Layer on sre-reflex

[sre-reflex](https://github.com/pattersonbl2/sre-reflex) is my Prometheus alert scorer. It runs in shadow mode and scores every alert with a small decision model instead of a giant context window. I wrote about why in [Alert Triage Doesn't Need a Giant Context Window](/posts/alert-triage-decision-models/).

The local agents sit on top of it as an added layer. sre-reflex decides how much an alert deserves my attention. The agents are the experiment in what could happen next. The scoring stays the source of truth, and the agents never replace it.

## Why Local

- **The data stays home.** Alerts, logs and runbooks describe my infrastructure. I would rather not ship that around.
- **Local-first is the point of the lab.** I prefer tooling I can run, inspect and break on my own hardware.
- **The cost is predictable.** The hardware is already paid for.

## What I Do Not Know Yet

I have no numbers to share. I have not measured how often the agents are right, how fast they are, or whether they beat the decision model on its own. After the [empty evaluation table last time](/posts/shadow-mode-zero-labels/), I will not publish a result I cannot back up. When there is data, including the unflattering parts, it gets its own post.

The step-by-step setup is in the [local agents doc](/docs/local-agents/).
