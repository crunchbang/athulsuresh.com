+++
id = "notes-from-micrograd"
title = "Notes from Micrograd"
author = ["Athul Suresh"]
date = "2026-12-24"
slug = "notes-from-micrograd"
url = "/notes/notes-from-micrograd/"
article_kind = "note"
draft = false
+++

I remain a staunch fan of Andrej Karpathy's teaching style.

{{< youtube VMj-3S1tku0 >}}


### Notes on Neural Networks and Backpropagation
- Neat trick: Create an arbitrary function and plot it to see what shape it is.
- Derivate of the function
	- for a function f(x) if we bump up the value of x, how does the function respond - does it go up or does it go down ie what's the slope?
	- slope of a function is rise / run, where rise is how much you move along the y axis (the output of the fn) against how much you moved along the x axis (the input).
- Model computation using a Value class where each resulting computation is linked to it's inputs.
	- This is sort of starting to look like a NN.
- Backpropagation
	- we'll start at the end of the expression and calculate gradient for each of the inputs.
	- For an expression like `(a*b + c)*f = L` here L is the loss function. We are interested in knowing the derivative of each of the leaf nodes w.r.t L so that we know how L changes when the leaf nodes change. Some of the leaf nodes are weights of the NN, while some are the inputs. We'll disregard the inputs, since the input is assumed to be fixed. The weights of the NN are what we're interested in.
	- The data is fixed, but the weights would be iterated on based on the gradient function.
	- Initially we assume the gradient is zero for each of the leaf nodes. 
		- why not random? Further along in the video, it is explained that gradients accumulate. So, having a random value would result in an incorrect gradient value.
	- Chain rule to calculate the gradient of inner nodes, given the gradients of the nodes in the next layer.
	- So far, backpropagation looks to be the back propagation of gradients from one layer to the prev layer, ie figuring out how each node is affected by the nodes in the prev layer.
	- "Backpropagation is the recursive application of the chain backwards through the computational graph"
- General intuition about gradient
	- Represents how much the output changes given a change in an input
	- It represents the derivative of the output w.r.t a particular input value.
	- gradient = 0, no change
	- gradient > 0, positive change 
	- gradient < 0, negative change
- Backpropagate through a neuron
	- multi-layer perceptron (?)
	- mathematical model of a biological neuron
	- input axon (xi) gets combined with a synapse (wi) multiplicatively (wi . xi)
	- Multiple input synapse combo flow into the cellbody
		- sigma(wi . xi) + b 
		- b is bias ie how trigger happy the neuron is. It can make it more / less trigger happy regardless of the input.
	- This is passed through an activation function (f) to produce the output axon. 
		- output = f(sigma(wi . xi) + b)
		- ex activation fns: tanh, sigmoid
		- tanh
			- the characteristic of the function is that is passes through 0 and squishes all values in the (-1, 1) range.
	- + as a distributor of gradient
- Doing the backward propagation in an automated manner
	- We're topologically sorting the nodes and then calling backward on it
		- Is there not a recursive way to get this done? 
			- We don't necessarily have to do a topological sort. A recursive dfs would visit nodes in the same order, recursively computing the backward values in the same manner.
				- This won't work. There's a bug. As we don't store state, we would end up visiting the same node again in graphs where there are multiple paths to a node. 
- In multivariable case, these gradients add up.
	- When training a new NN from scratch, the grad needs to be reset to 0, as they add up.
	- If not, we end up with incorrect gradient values. The backward pass accumulates the loss derivatives into this already wrong gradient value.

### Notes on numpy
- numpy.ndarray performs element wise computation. It is not the same as a list.
- np.arange(start, end, step-size)
- plt.plot(xs, ys) sounds like a good way to check my intuition regarding the shape of a function
