---
title: "Stop Selling AI. Sell What AI Can't Get Without You."
date: 2026-12-09T21:20:00-05:00
draft: false
summary: "Your customers already pay for Claude and ChatGPT. Selling AI as the feature erodes your moat and puts the model bill on you. The durable play is the data layer, and carrying the burden for your customer."
tags: ["ai", "platform-engineering", "sre", "strategy"]
---

## Your customers already pay for AI

Almost everyone who might buy your software already has a Claude or ChatGPT subscription open in another tab. So when your product launches an "AI assistant," you invite one question: why can't Claude just do this?

A chat box bolted onto your app has no good answer to that. The rest of this post is about what does.

## The trap: selling the model

Putting AI in the product and selling it as the feature costs you twice.

1. **It erodes your moat.** A general-purpose model is better at being a general-purpose model than you will ever be. Every capability you wrap in a prompt is one release away from being free in the customer's own subscription.
2. **You absorb the AI bill.** Your customer already pays a lab for their model. Your embedded feature has you paying per token, for usage you can't predict. A flat-priced plan with metered inference underneath means your heaviest users are your least profitable ones.

It's a hard position for any software company to be in, and an easy one to drift into. The feature your customer values most is also on offer from the lab directly, at a margin set by someone else's pricing.

## The better pitch: make their AI cheaper to run

Don't ship a model. Make your platform agent-ready, so whatever model the customer already uses gets to the answer with less work.

Most of the tokens in an agent workflow go to discovery: listing tables, guessing schemas, pulling raw records, reading things that turn out to be irrelevant, retrying. An agent-ready platform removes that work with three things:

- **A data layer that is already shaped.** Entities are named, joined and current, so the model reads an answer instead of reconstructing one.
- **A system prompt and context layer that encodes your domain.** What the objects mean, how they relate, and what "healthy" looks like are written down once, in the platform, not rediscovered on every request.
- **Narrow, well-described tools.** One call returns the joined view instead of five calls returning raw fragments. An MCP server or clean API does this.

Take an SRE example. Ask a generic agent why checkout is slow and it queries metrics, dumps logs, reads dashboards, and infers the service topology as it goes. Ask the same question against a platform that already exposes the service with its dependencies, recent deploys and SLO state joined together, and it makes one call. The answer arrives faster, with fewer tokens spent and fewer chances to guess wrong.

That gives you a pitch that doesn't depend on being the smartest model in the room: a platform built this way lowers the customer's token spend, and their AI gets better answers from it. Back the claim with numbers. Publish tokens per task with and without your platform.

## The moat is still the data

Your durable advantage is how your company collects data and how it transforms it.

- **Collection.** The integrations, instrumentation and access nobody else has. A model can't conjure data it was never given.
- **Transformation.** Normalizing, resolving entities, joining sources, keeping history and enforcing permissions. This is slow, unglamorous work, and it is exactly what a prompt can't replace.

The same applies to AI operational tools. An AI SRE or incident product isn't valuable because it calls an LLM. Anyone can point a model at a monitoring API. It's valuable because the telemetry underneath is correlated, trustworthy and current, so the model starts from facts instead of searching for them.

This also changes how you should think about model progress. Better and cheaper models threaten a product whose value is the model. They help a product whose value is the data layer, because every improvement makes your context more useful and cheaper to consume.

## Access isn't the moat. Carrying the burden is.

There's a hole in the data argument. If your advantage is data reachable through an MCP server or a web UI, it's a pipe, and pipes can be rerouted. The skills and context you attach to the customer's agent ride on that connection too: break it and they go with it.

So the customer has a real choice:

1. **Do it themselves.** Point their own agents at the raw data and accept a bigger cloud bill and more token spend while the model searches for facts. Then build and maintain a tuned workflow to replicate what you already run.
2. **Let someone act as an extension of their team.** A vendor carries the transformation, the tuning and the upkeep, so the customer's people never take on that burden.

A third option is also growing: fine-tuning an open-weight model on their own data. Smaller open-weight models need fewer resources to serve, so token spend drops. The work moves into curating training data, building evals, hosting and retraining, and it still depends on clean, joined data underneath.

Sell the second option. The pitch isn't access to your data. It's that you do the fact-finding as part of their team, keep it tuned as their systems change, and cost them less than the do-it-yourself path in cloud spend, tokens and engineer time. That is stickier than any connector, because what they'd have to replace is an operating capability, not an integration.

It only works if the math holds, so show it: your price against the full cost of the in-house route.

## AI isn't the product. Removing the fact-finding is.

Nobody wants AI for its own sake. They want the answer without the forty minutes of gathering context first: which service, which deploy, which customer, what changed. Your product's job is to take that fact-finding off their plate.

Whether a model, a query or a script does the last step is an implementation detail. Here's a test: if Claude got ten times better tomorrow, would your product get better, or would it disappear? If it disappears, you're selling the model. If it gets better, you're selling the data, and that's the business worth building.
