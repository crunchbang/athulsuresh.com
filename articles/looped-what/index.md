+++
id = "looped-what"
title = "Looped What?"
author = ["Athul Suresh"]
date = "2026-11-27"
slug = "looped-what"
url = "/notes/looped-what/"
article_kind = "note"
draft = false
+++

There was a [HN thread](https://news.ycombinator.com/item?id=50581260) about the latest Inkling model where folks were excitedly talking about how the model used a Looped Transformer architecture to get impressive benchmark results. The excitement was infectious, but I was lacking a lot of context in order to truly understand what they were talking about. In fact, I was familiar with LLMs merely as a consumer, and had no idea about what went on behind the scenes to train and serve them. 

This lead me down a rabbit hole of research, where the first phase is a brief period of anxiety and anguish as I come to terms with how much I don't know. My research cycles spend a lot of time, maybe unreasonable amounts of time, finding the absolute best resource that would explain the required material, at a level that I could understand. 

And that lead me to Andrej Karpathy's YT channel and specifically his deep dive into LLMs.

{{< youtube 7xTGNNLPyMI >}}

The best educators are those who not only explain the concepts in an intuitive and digestible manner, but who inspires in the student an innate curiosity to dig deeper into the subject matter. 

He gives an excellent overview of all of the common terms that come up in discussions involving LLMs including:
- the data that's used for training LLMs, what they are, how they're accumulated and cleaned up.
- about tokenization, the vocabulary of the model, and how pretraining is done with the accumulated data to produce a base model.
- how the base model goes through supervised fine tuning (sft) to get something that mimics the question / answer style model that we are familiar with today.
- about reinforcement learning and other post training methods

An important insight for me was around the explanation around non-reasoning vs reasoning models, and how reasoning gave the models a way to break free from the fixed compute constraints imposed by the earlier question / answer paradigm, allowing the model to spend more compute via the generation of reasoning tokens to come up with a better answer. 

There's still a lot that I do not know. But, now I have a better map of the territory, which makes navigation easier. 