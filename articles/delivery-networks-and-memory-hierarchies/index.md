+++
id = "delivery-networks-and-memory-hierarchies"
title = "Delivery Networks and Memory Hierarchies"
author = ["Athul Suresh"]
date = "2026-12-18"
slug = "delivery-networks-and-memory-hierarchies"
url = "/notes/delivery-networks-and-memory-hierarchies/"
article_kind = "note"
draft = false
+++

I was chatting with some friends about Amazon's supply chain network and they mentioned [Amazon's 1DC system](https://consulterce.com/insights/amazon-1dc). At a high level, it sounded like a way to manage excess inventory outside of a Fulfilment Centre (FC), like a higher layer node in the network which replenished the FCs at a faster rate than the traditional way of waiting for shipments to arrive when inventory was running low on FCs. 

If I took a step back and squinted a bit, this reminded me of the memory hierarchy in traditional computer systems, where data is stored across RAM / L2 / L1 cache to improve efficiency and offset the cost of expensive memory operations. 

The related concept had a technical name in Supply Chain / Operational Research field called [Multi-Echelon Inventory Optimisation](https://arkieva.com/blog/what-is-multi-echelon-inventory-optimization/). Digging around a bit more lead me to the [seminal paper that addressed multi-echelon inventory optimisation problem](http://dido.econ.yale.edu/~hes/pub/echelon1.pdf) in the _1960s!_, albeit under different constraints. 

All of this got me interested in Amazon supply chain and operations, which lead me to this video that covered most of the history, along with a high level view of how they approached this complex problem space.

{{< youtube nceTzlnZ_gk >}}



## SCOT: Supply Chain Optimisation Technologies

### The Amazon Flywheel
- I had heard a lot about this, but never really knew what it was. 
```

       +----------> Growth ----------+
       |                             |
       |                             v
       |                   Lower Cost Structure
       |                             |
       |                             v
       |                       Lower Prices
       |                             |
       +---- Customer Experience <---+
                ^            |
                |            v
            Selection     Traffic
                ^            |
                |            |
                +- Sellers <-+
```
	
- Selection on the platform provides a good customer experience, increasing traffic, which attracts more sellers, and in turn increases selection on the site. 
- The growth from the above allows them to set up lower cost structures which drives down the price and further improves customer experience. 

### SCOT
- They own the technology that has a direct impact on customer experience and business metrics, which is in contrast to a platform team where they're further removed from the business outcomes (shots fired!).
	- Interesting observation on the combination of tech + business and being responsible for both. 
- They're like an orchestator that matches customer demand to supply.
- The first 15y were ad-hoc and non-centralised with each business unit doing their own thing with inventory management. 
	- Surprising given that the company was worth ~40B at the time. 
	- Human beings are not good at complex, non linear optimisation problems. So, they rely on proxies that they can understand and optimise.
### Phase 2
- Phase 2 was codifying the tribal knowledge and reducing human intervention in the calculation of outcomes. Start optimising for long term outcomes. 
	- Inputs could be human generated. The outputs and process could be audited, but the output could not be overridden. 
	- Improve the process instead of making adhoc changes.
- Forecasting
	- Uses techniques like Sparse Quantile Random Forest (SQRF) to make forcecast for existing and new products that have regional and seasonal demand variability.
		- ==what is sqrf? what's the intution behind it?==
- Buying
	- classic newspaper problem in operations research
		- After seeing the calculations, it seems counter inutitive. Perhaps it's because I'm looking at these decisions in the time frame of a single day while the formulae is optimisied over a longer timeframe that absorbs the ups and downs.
		- Critical fractile. ==I'd be interested in mapping out and visualising how the problem looks / changes depending on the distribution of demand.==
	- All of the ways in which the classical model breaks down:
		- Salvage value is non-linear depending on the existing units at hand ie salvage value of 100 units vs 10k units would be different. 
		- Lead time variability.
		- Loss of goodwill.
- Placement
	- Optimization involving routing packages from cross docks (IXD) to fulfilment centres (FC), given constraints. 
		- IXDs: Cross Docks that route invetory from our suppliers to our FCs 
- Fulfilment
	- When the customer places an order, how is it fulfiled, given cusomter experience and service constraints. 
		- Interesting obsv: the system was designed such that new information could be added to the system, so that the plan could be updated, up until the moment the product actually has to be shipped. "so that you can maximise information acquisition before acting"
- As the systems evolved they realised that they would never be "done" and that there would be constant improvements that would need to happen. Yhey had an org to poke holes (QA?) the system internally instead of their customers reaching out to them with edge cases. 
- From running a technology team to running a business through technology
	- From asking is the system is working as expected to asking how is the business performing?

> "No rational entity would make bad decision. It's the outcomes that are bad, decisions are not bad."

### Phase 3
- Looks like they were planning the multi-echelon inventory planning since about 2022
- Forecasting with NN
	- feedforward NN -> CNN -> Attention based NN
		- feedforward required a lot of feature engineering 
			- ==what's the diff b/w ff and cnn?==
- Multi echelon inventory optimisation
	- Complex problem primarily around stocking and routing inventory in a constrained environment. 
		- Ran 4 labs, each about 3 months, all failed. before they hit a solution that worked. Interesting that they stuck with it for so long. 
- Discrete choice model for selection optimisation
	- the sheer complexity of the problem - substituability, basket abandonment problem, complimentary items - are mind boggling. 
	- use ML to learn substitutable product groups (SPGs)
- New system for Fulfilled By Amazon (FBA).
- Explaning outcomes 
	- Invested in graphical causal models to explain the outcomes of the system.
		- Observability, but through a different lens. Operational observability, I guess. 
