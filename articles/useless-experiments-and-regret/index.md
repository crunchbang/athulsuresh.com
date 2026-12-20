+++
id = "useless-experiments-and-regret"
title = "Useless Experiments and Regret"
author = ["Athul Suresh"]
date = "2026-12-18"
slug = "useless-experiments-and-regret"
url = "/notes/useless-experiments-and-regret/"
article_kind = "note"
draft = false
+++

I have returned to where I started 3 hours back. I'm filled with a bit of regret.

The intelligence leaps with the latest models have been a boon for me and my home server setup. I have now completely moved the upkeep and maintenance of my local server to codex/gemini/whatever model is currently at the price/intelligence frontier. 

I have a simple setup, NixOS with btrfs, running on an old laptop that is plugged to the power supply and hidden away under my bed. It's reliable, with exhaustive NixOS configurations that immaculately record every facet of the setup so that I can spawn everything from scratch, or rollback, if required. 

I wanted to go one step further, and have an agent running on the box that I could chat with, on the move, to make updates to my setup. OpenClaw seemed like a viable option. 

And so, I have spent the last 3 hours, exhausting my codex credits, trying to set it up just so, while running into the limitations enforced (for good measure) by NixOS and its declarative, immutable setup. 

It did not yield the result I wanted. The simple-enough-solution was to give the agent full root access. But, I was not comfortable giving an always-on agent, that's in my network, and connected to the internet, full root access on the machine. 

In the end, I ended up scrapping the whole project, restoring my server to an earlier configuration. 

Normally, I would've been fine with these failed experiments. Because, I usually pick up technical details of the underlying systems, that expand my understanding in some way, even if the ultimate objective was not achieved. 

But, in the agent of prompting, I feel like I got very little out of this experiment, besides a mild sense of regret over wasting my time. 

Perhaps, I was too caught up with the vision of my end objective in sight, that I did not slow down to read and reflect on the approaches that I tried with my agents.
