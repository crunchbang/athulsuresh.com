+++
id = "notes-from-cme295-lecture-1-transformers"
title = "Notes from CME295 Lecture 1 - Transformers"
author = ["Athul Suresh"]
date = "2026-12-17"
slug = "notes-from-cme295-lecture-1-transformers"
url = "/notes/notes-from-cme295-lecture-1-transformers/"
article_kind = "note"
draft = false
+++

_This lecture dives into the deep end of Transformers. There's a lot of assumed context around linear algebra and neural networks (which I lack). But, it was still an engaging lecture because it tries to build an intuition for tokenisation and token embeddings by discussing simpler methods, and older research before jumping into what's described in the seminal paper._

{{< youtube 114i2Kz-LZA >}}


### History
- 2010s were the era of purpose built models optimised for specific use-cases.
- [2017 Attention Is All You Need](https://arxiv.org/abs/1706.03762) - Presents a generalisable model that's scalable w.r.t compute and data.

### Tokenization
- Chopping up on data into indivisible units.
- Vocabulary represents the set of all tokens. 
- Sequence length is the number of tokens in a given piece of text. Tokenization algo affects the vocabulary and consequently sequence length. 
- Word level tokenization is the simplest but presents the downside that there is no guarantee that similar words (bear/bears) are represented in a way that shows their similarity, it might cause issues if the training data is missing tokens that are seen at inference time, and vocabulary explosion.
- The other extreme is character level tokenization, which handles the issues above, including dealing with typos and casing issues, in addition to having a fixed sized vocabulary. The downside is that the vocabulary would be much larger, and model perf is a function of vocabulary , resulting in slower computation. It also complicates the embedding ie not interpretable.
	- ==How does model performance vary with vocabulary?==
	- ==How does character level tokenization complicate the embedding? Is it because we lose semantic information since the tokens are single character==
- Subword level tokenization: use learned patterns from data to tokenize it so that we make use of word root (bear vs bears), while keeping the vocabulary size manageable. Con is that it depends on the quality of the training data available.
	- Interesting observation: I thought sub word tokenization was at random. But it's based on language features learned from a data set ie such that word roots are taken into consideration (bear vs bears). It's not static.
	- Tokenizer needs training as well.
		- ==Does the tokenizer need training? Or we take the hidden layers from an already trained tokenizer?==
	- Byte Pair Encoding tokenizer is the popular solution. 
		- ==Need to check out how BPE works at a high level==
- Special token
	- [UNK] unknown ie out of vocabulary 
	- [BOS] beginning of sequence 
	- [EOS] end of sequence
		- [BOS] is fed into the model to tell it to start generation. The model outputs [EOS] once it's done generating.
	- [PAD] to pad sequences. Used when we want all sequences to be of the same length for efficiency reasons.

### Token Representation
- Naive (one-hot) representation where each token is represented by a vector with one of the elements active. ex: soft = [1, 0, 0]. The con is that this makes all the tokens orthogonal ie dot product of these vectors would be zero. This is not recommended as it disregards relationships between the tokens. 
- Ideal representation would be one where the tokens are represented in a way that encodes the relationship between them. Ex: cat being close to animal than bird in vector space. 
- word2vec
	- What I understood is that the network was trained for a particular objective - predicting a token give the surrounding tokens (Continuous Bag Of Words, CBoW) / predicting the surrounding tokens given a token (Skip-gram) - but the hidden layer encoded the tokens such that relationship between tokens were represented really well. 
	- ==I didn't fully grasp the limitation of this approach.==
		- It does not encode context: ie going to the bank vs river bank => but the network is trained for a primary objective that uses nearby words. Why does that not deal with this issue? 
			- Given the original training objective, the network does adjust the vector for bank so that both it encodes both meaning. Realistically, it ends up being a weighted average of all the meanings of that text given the distribution of the input text.
		- Order of the words does not matter: Child hugged the teddy bear vs teddy bear hugged the child => Again, given the primary objective of the NN, would this not be correctly encoded? 
			- No. Because in this scheme, just the words are passed in, and the operation (ex: sum in cbow) is position independent.


### RNN / LSTM
- Recurrent Neural Networks tried to encode information about the sequence seen so far as a hidden state ==(?)==
	- Downside is that the hidden state does not perfectly encode information that appeared well in the past. 
	- Also, since the hidden state encodes info about past token, the training has to happen sequentially (?) and is hence slow.
- Long Short-Term Memory (LSTM) tried to fix this by having mechanisms that tried to carry this old state for longer.

### History of attention
- Language translation tasks had real issues with the above approaches due to the long-term dependency problem.
- Core Idea: Allow the model to maintain direct connections to tokens seen earlier to overcome the issues with long-term dependencies.

### Transformers
- Self Attention
	- In order to generate the vector representation of a token, we will use all the tokens in the sequence ie the representation will be a function of all the other tokens.
- Query, Key, Value
	- Query represents the token who's representation (?) we're trying to compute. 
	- key represents all of the other tokens. The process involves finding the similarity between Q and each of the keys (dot product?).
	- Value is the similarity value for each of these operations. In essence it's a vector that represents the similarity of Q to each ki. 
		- ==Is this the vector representation of the token?==
	- The above can be represented as softmax(QKt/root of dk)V 
	- ==The use of Q,K,V is not clear to me.==
		- My intuition is that this is a way to create a token embedding that takes all the other tokens into account. 
		- The bridge between this intuition and the final softmax matrix multiplication formula is unclear for me. 
 - Encoder - computes meaningful embeddings
 - Decoder - uses these embeddings to generate next token
 - Walkthrough of each component
	 - input: text is tokenized; each token has a learned embedding 
		 - ==what does learned embedding mean in this context?==
	 - positional encoding: add positional information into the inputs. 
		 - It can be learned or hardcoded. (? pro/con of each)
	 - Encoder
		 - encoder-encoder attention / self-attention
			 - computes embedding of each token as a function of all other tokens
			 - creates projection matrices
				 - ==I need to brush up on Linear Algebra to understand the uses of projection matrices==
					 - How does the embedding matrix get projected to Q/K with wq / wk. Is projection matrix an easy way to do bulk operations given that the input is in a matrix?
			 - ==wtf is happening here. What does the feedforward nn do? Why do we need it?==
	- Decoder
		- input: learned embedding of output token (??)
		- decoder-decoder attention / self-attention
			- computes embedding of each token that it generates as a function of itself and all of the tokens that were generated so far.
		- encoder-decoder attention
			- expressing each token as a function of all the tokens in the input text (??)
		- (??) decoder output
			- linear projection (??)
	- encoder and decoder block as a feedforward and normalization layer
	- Optimisations / Tricks
		- Residual connections
			- Idea from ResNet
			- Allows the model to pass features along, bypassing layers (?)
				- y = f(x) + x
		- Layer Normalization (??)
		- Masking (??)
		- Multi-head attention (??)
		- (??) Dropout 
			- Randomly drop neural net connection with small probability
			- Allows the network to generalise better
		- (??) Label Smoothing


### Question:
- What is softmax? What is it used for?
- How do you find similarity between two vectors? 
	- dot product? Are there other similarity functions?
- Lots of new terms
	- Need to brush up on NNs
	- Cross entropy loss
	- vanishing gradient problem
- Embedding as a way for the model to learn relationship between tokens? SVM does something similar right? 