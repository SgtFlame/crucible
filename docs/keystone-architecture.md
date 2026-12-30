# The Keystone Architecture: Muse, Crucible and verifiable reasoning

Tony Richards · December 30, 2026

*Integrating neural ideation (Muse) and symbolic synthesis (Crucible) for verifiable abstract reasoning*

## Abstract

A neural network can propose a solution in a heartbeat, but it cannot promise the solution is right. A symbolic system can prove a program correct, but it cannot guess where to begin. **Keystone** is a neuro-symbolic architecture that locks the two together so that each does only what it is good at.

Keystone joins two sub-systems. **Muse** is a neural ideation engine: it reads an ambiguous goal, understands what is being asked, and proposes a high-level plan. **Crucible** is a symbolic synthesis engine: it takes that plan and reasons formally, verifies, and generates provably correct programs. Nothing Muse imagines counts until Crucible has tested it.

The central innovation is the **Goal Contract**, which adapts Design by Contract from software engineering to serve as the formal interface between the two. A Goal Contract turns one of Muse’s intuitive steps into a specification that can be verified. This tames the combinatorial explosion of the program search space, and it guarantees that the verified steps of a long solution still fit together.

The system also learns. Every program it synthesizes is stored in a searchable *experience library*, so that the next problem starts from what the last one taught. This paper explains why Keystone is designed as it is and what it is designed to accomplish, examines it against reasoning tasks that defeat existing AI paradigms, and states plainly what remains unsolved. Keystone is a significant advance toward verifiable, structured reasoning. General intelligence will still require reflective self-correction and a system that grows its own conceptual vocabulary.

## Introduction

Artificial intelligence today lives with a paradox. Deep learning models outperform people at recognizing images, transcribing speech and translating language. The same models turn fragile the moment a task calls for fluid intelligence: abstract reasoning, common sense, or a rule applied somewhere it has never been seen.

This is the *intelligence gap*, the distance between recognizing a pattern and understanding it. Current systems excel at the first and largely miss the second. The gap is the main obstacle to AI that is general and reliable, whether it drives a car or helps make a scientific discovery.

### Keystone: a hybrid approach

Keystone closes the gap by formally joining two modes of reasoning. Its premise is that robust AI needs both the intuitive pattern-matching of neural networks, the “right brain”, and the rigorous step-by-step logic of symbolic systems, the “left brain”. Neither is enough alone, and bolting one onto the other is not enough either.

The architecture has two primary sub-systems:

- **Muse, the neural ideation engine.** The right brain. Muse handles semantic understanding and creative problem-solving. It takes high-level, often ambiguous goals and produces plausible strategies for solving them.
- **Crucible, the symbolic synthesis engine.** The left brain. Crucible is a formal reasoning and program synthesis environment. It takes Muse’s structured plans and carries them out, handling verification, debugging, and the generation of provably correct, auditable programs.

The names say what each part does. A muse inspires and proves nothing. A crucible is where a material is tested by fire, and only what survives comes out. A keystone is the stone at the top of an arch that locks its two sides together, and here that role belongs to the Goal Contract, the structured “corpus callosum” through which the two brains communicate.

Keystone began as an answer to a practical problem in software engineering: generating clean, verifiable source code from high-level specifications. As its ability to generalize and learn matured, it became clear that the same architecture applies to broader questions in artificial general intelligence. Benchmarks such as the Abstraction and Reasoning Corpus (ARC) are not the system’s purpose. They are its training ground, a supply of novel problems that test and stretch its ability to reason in new domains.

### What this paper covers

This paper introduces Keystone formally: its theoretical footing, its components and how they work together. The emphasis is on *why* the system is designed as it is and *what* it is designed to do. It argues for verifiable, structured reasoning and does not report benchmark scores.

- **Part I, Foundation and context.** The parallel histories of neuro-symbolic AI and program synthesis, and the problems that have held both back, among them symbol grounding and combinatorial explosion.
- **Part II, The architecture in detail.** The Crucible symbolic engine, the role of Muse, and the Goal Contract that joins them.
- **Part III, Learning, reasoning and application.** The meta-cognitive loop, the experience library, the system’s approach to hard reasoning benchmarks, and a worked case study.
- **Part IV, Conclusion and future directions.** The Keystone thesis, its strengths, a candid account of its limits, and the research that follows from them.

## Part I: Foundational paradigms in reasoning systems

Keystone joins two older ideas. Neuro-symbolic AI supplies its architectural philosophy, the marriage of logic and learning. Program synthesis supplies its engine, the means of generating explicit, procedural knowledge. To judge Keystone fairly, one has to know what each has achieved and where each has stalled.

### Chapter 1: The neuro-symbolic imperative

AI research has long been split by a deep divide over what intelligence is made of. Neuro-symbolic AI is a deliberate attempt to heal that divide with a model of intelligence that mirrors the dual-process nature of human thought.

#### 1.1 The dialectic of AI: from GOFAI to connectionism and back

The first era of AI, from the 1950s to the 1980s, belonged to symbolic AI, often called “Good Old-Fashioned AI” (GOFAI). Its hypothesis was that intelligence is the manipulation of formal symbols by explicit rules. Systems such as SHRDLU and MYCIN showed that complex behavior could emerge from rule-based processes, and they laid the groundwork for expert systems and early natural language understanding. This is what Daniel Kahneman called **System 2** thinking: slow, deliberate, step by step, logical [2].

GOFAI proved brittle. It struggled with the ambiguity and noise of the real world, and it needed enormous human effort to encode by hand the knowledge that general reasoning requires.

That failure brought the second paradigm, connectionism. Inspired by the structure of the brain, deep neural networks learn their representations directly from data. They excel at Kahneman’s **System 1** thinking: fast, intuitive, reflexive pattern recognition [2]. The success of deep learning in computer vision and speech recognition shows how powerful this is [4].

Connectionism has limits of its own. Deep models are hungry for data, opaque as black boxes, and weak at compositional reasoning and systematic generalization. Researchers including Leslie Valiant, Gary Marcus and Henry Kautz have argued that rich cognitive models demand both symbolic reasoning and efficient machine learning [4]. Neuro-symbolic AI (NeSy) is the result: hybrid architectures with the perceptual power of neural networks and the logical rigor of symbolic systems.

#### 1.2 Taxonomies of integration: who is in charge?

Neural and symbolic components can be combined in many ways. The most influential map is the taxonomy Henry Kautz proposed in his Robert S. Engelmore Memorial Lecture at AAAI-2020, which sorts architectures by how the two interact [7].

The history of these architectures turns on one question: which component is in control? Early systems were simple pipelines. As the field matured, a real tension appeared. Should the core be a logical, verifiable process that uses neural intuition as a tool, or a creative neural process that uses symbolic logic as a tool? Table 1 summarizes Kautz’s categories through that lens.

| Category | Description | Archetypal example | Direction of control |
| --- | --- | --- | --- |
| **Symbolic Neuro Symbolic** | Symbolic inputs such as text tokens are converted to vectors, processed by a large neural network, and converted back to symbolic outputs. | GPT-3, BERT [4] | Neural-dominant |
| **Symbolic[Neural]** | A high-level symbolic algorithm calls a neural network as a specialized subroutine to guide its process. | AlphaGo, where tree search calls a neural net to evaluate board states [4] | Symbolic-dominant |
| **Neural \| Symbolic** | A neural network acts as a perception front end, converting raw data such as pixels into a symbolic representation for a separate reasoning engine. | Neural-Concept Learner [4] | Pipelined |
| **Neural: Symbolic → Neural** | A symbolic system generates or labels a large dataset, which is then used to train a deep learning model. | A symbolic math system generating training data for a neural calculator [4] | Offline (symbolic teaches neural) |
| **Neural[Symbolic]** | A neural model, acting as the primary agent, calls an external symbolic tool or reasoning engine as part of its process. | ChatGPT using a plugin to query WolframAlpha for a precise calculation [4] | Neural-dominant |
| **Neural\_Symbolic** (symbolic as a subscript) | First-order logic is encoded directly into the structure of a neural network, often as a form of regularization. | Logic Tensor Networks [8] | Tightly coupled |

*Table 1: Henry Kautz’s taxonomy of neuro-symbolic integration, adapted from his 2020 AAAI lecture [8].*

The table reveals a “control inversion” in modern AI. AlphaGo (Symbolic[Neural]) puts a verifiable symbolic algorithm in charge. The most recent large-scale models (Neural[Symbolic]) put the generative network in charge and treat symbolic tools as peripherals. Which of the two holds control decides how far a system can be trusted and verified, and it is the choice Keystone makes most deliberately.

#### 1.3 The promises and perils of neuro-symbolic AI

The case for integration is strong. Proponents argue that hybrid systems deliver what neither paradigm can alone: better reasoning and generalization from fewer examples, interpretability through an explicit reasoning process, flexibility in data requirements, and sturdier error handling [5]. With structured knowledge such as a knowledge graph, a NeSy system can cross-check a neural network’s output and reduce the hallucinations that plague large language models.

The road to those promises is hard, practically and philosophically. The deepest obstacle is the symbol grounding problem.

##### 1.3.1 The symbol grounding problem

Stevan Harnad posed the problem in 1990. How can the symbols a formal system manipulates carry meaning that belongs to the system itself, and is not borrowed from a human observer who interprets them?

Harnad’s analogy is learning Chinese from a Chinese-to-Chinese dictionary alone. You could learn every rule for turning one set of squiggles into another and never learn what a single squiggle *means*, what it refers to in the world. The search for meaning becomes an endless, ungrounded cycle of symbols defined by symbols.

For real understanding, symbols must be grounded in non-symbolic, sensorimotor experience. Harnad proposed that this takes a hybrid system that ties a symbol such as the word “horse” to two kinds of non-symbolic representation:

1. **Iconic representations**: analog sensory projections of the object, such as the visual image of a horse.
2. **Categorical representations**: learned invariant features that pick out new members of the category, so that many different images are all recognized as horses.

Neuro-symbolic AI is a direct attempt to build that hybrid, with the neural network supplying the iconic and categorical representations that ground the reasoner’s symbols. No current NeSy system has fully solved the problem. Symbols are often grounded only in a network’s outputs, and how the network’s own internal representations are grounded in the richness of the real world remains deep and open.

##### 1.3.2 Practical and theoretical hurdles

Beyond symbol grounding, NeSy research faces obstacles that have limited its adoption. Recent surveys and critiques point to high data and resource requirements, the difficulty of bridging continuous vector spaces and discrete logical structures, and gains in explainability that are often less evident than imagined [11].

#### 1.4 The unexplored frontier: meta-cognition

The most significant limit of the neuro-symbolic field is its narrow focus. Research concentrates on learning, inference and knowledge representation, and often overlooks a higher-order capability that true intelligence needs: meta-cognition [11].

Meta-cognition is a system’s capacity to monitor, evaluate and adjust its own reasoning and learning. It covers self-awareness, reflective reasoning and adaptive self-regulation. It is what lets an intelligent agent notice that its approach is failing, find the gaps in its own knowledge, and change strategy.

It also carries a cost, the *metacognition paradox*: self-monitoring can interfere with the very decisions being monitored. A system must split its computation between doing its task and reflecting on how it is doing, which can lower output quality or slow convergence.

Neglecting meta-cognition caps autonomy, adaptability and reliability. It blocks robust error correction and erodes trust in dynamic, open-world settings. The field so far has built ever more sophisticated tools for reasoning. It has not yet built the self-aware craftsman who knows how and when to use those tools, recognizes when one is inadequate, and invents a new one when needed.

The frontier, then, is an architecture with a reflective, self-correcting loop. That is the standard against which Keystone’s ambition and novelty should be measured.

### Chapter 2: The generative core: paradigms in program synthesis

If neuro-symbolic integration is Keystone’s philosophy, program synthesis is its engine. Program synthesis is the task of automatically constructing an executable program that satisfies a high-level specification. It is how Crucible turns an abstract goal into a concrete, verifiable sequence of actions.

The field has moved steadily away from rigid, fully specified systems toward flexible, data-driven and increasingly autonomous ways of generating code.

#### 2.1 The evolution of automated programming

The dream of automated programming is nearly as old as computing. Alonzo Church described the problem formally in 1957, as synthesizing a circuit from a mathematical specification. Through the 1960s and 70s, researchers pursued it under the name “automatic programming”.

Synthesis is easy to confuse with two neighbors. **Compilation** transforms a high-level program into a low-level one by predefined, deterministic rules. Synthesis almost always involves a *search* through a space of possible programs for one that meets the specification [12].

**Machine learning** typically searches for a function inside a tightly prescribed class of models, such as neural networks or decision trees, and approximates from noisy data. Synthesis works with more general programs, including recursion and iteration, and has traditionally aimed for programs that match a formal specification exactly.

#### 2.2 Major architectures in modern program synthesis

Over the past two decades, several paradigms have made synthesis practical, especially for domain-specific tasks.

**Syntax-Guided Synthesis (SyGuS).** Proposed in a seminal 2013 paper by Alur et al., SyGuS has become a standard framework in the field [13]. Its insight is to separate *what* the program should do from *how* it may be built. A SyGuS problem has two parts: a logical specification, which is the semantics, and a context-free grammar that defines the programs allowed, which is the search space [15]. The grammar shrinks an otherwise astronomical search to something constraint solvers can handle.

**Inductive synthesis.** The most intuitive form generates a program from input-output examples. Programming by Example (PBE) has had real commercial success, for instance in the FlashFill feature of Microsoft Excel. Programming by Demonstration (PBD) adds a trace of the intermediate steps, which is a stronger learning signal. ARC, with its demonstration pairs, is fundamentally a PBE problem.

**Counter-Example-Guided Inductive Synthesis (CEGIS).** CEGIS sets up a feedback loop between a generator and a verifier. Solar-Lezama et al. described the core ideas in 2006, and the name came later [16]. It works as follows [18]:

1. The *generator* proposes a candidate program consistent with the current examples.
2. The *verifier* tries to prove the program correct for all possible inputs. If it cannot, it finds a *counter-example*: a specific input on which the candidate gives the wrong output.
3. The counter-example joins the set of examples, and the loop repeats until the verifier can find no more.

This lets a synthesizer generalize from a handful of examples while the verifier explores the input space and hunts for edge cases [16]. The same shape, one side proposing and the other trying to break the proposal, runs through the whole of Keystone.

#### 2.3 The power of code as data: homoiconicity and metaprogramming

Beneath these paradigms lies a deeper principle. A language is *homoiconic* if its primary representation for code is also a primitive data structure of the language. The short version is “code is data”.

Lisp is the canonical example. Its code is written as lists (S-expressions), and manipulating lists is what the language does best [21]. A Lisp program can therefore build, analyze and transform other Lisp programs as easily as any other list. The code `(1 2 3)` is an S-expression that creates the list of 1, 2 and 3: the object’s printed form is identical to the code that creates it.

The principle was central to John McCarthy’s original 1960 paper on Lisp, which included a “meta-circular evaluator”, a Lisp interpreter written in Lisp [22]. This is far more than a curiosity. It is what makes *metaprogramming*, writing programs that write or manipulate programs, natural. In a homoiconic language, adding new syntax or building a system that changes its own behavior at runtime becomes dramatically simpler.

The parallel with modern AI is direct. An agent that plans, reasons and adapts is a meta-program: it writes and rewrites its own queries, chooses its tools, and changes its behavior on feedback. Being able to treat its own reasoning, its code, as data it can manipulate is what makes self-reflection and adaptation possible.

#### 2.4 The neuro-symbolic synthesis frontier: learning to program

Combinatorial explosion, the sheer size of the space of possible programs, has always been the main obstacle to synthesis. Neural networks offer a powerful answer, and with it the field of neuro-symbolic program synthesis.

**Neural-guided search.** The common approach uses a neural network as a heuristic guide through the search space. Trained on existing programs or problem-solution pairs, the model predicts the most promising step at each point. It can act as a policy in a reinforcement learning setup, or simply give probabilities for the next syntactic element, and either way it prunes the search tree.

**Library learning and DreamCoder.** A larger leap is *learning the language itself*. The history of synthesis shows a clear path toward cognitive autonomy, from systems that use a language to systems that grow their own. DreamCoder, by Kevin Ellis, Joshua Tenenbaum and colleagues (Ellis et al., 2021), is the landmark. It starts with a few primitive functions and a set of problems, then bootstraps itself through a “wake-sleep” cycle:

1. **Wake.** It uses its current library and a neural search policy to solve as many problems as it can.
2. **Abstraction sleep.** It analyzes the programs it synthesized and finds repeated sub-programs using E-graph matching. It refactors each into a new named function and adds it to the library. This is automated concept discovery, or “conceptual chunking”.
3. **Dream sleep.** It trains its search policy on the expanded library, using the real problems and also “dreams”, programs generated from its own library.

In this way DreamCoder builds a deep, hierarchical library, composing simple primitives into ever more abstract functions. It has rediscovered fundamental concepts in recursive programming, vector algebra and even classical physics.

This gives a second standard for judging any reasoning architecture. It is not enough to ask whether a system can synthesize programs in the language it was given. One must ask where it sits on the path from using a fixed set of concepts to growing its own, because that is the heart of its capacity for long-term learning.

## Part II: The Keystone architecture in detail

With the foundations in place, this part takes the architecture apart. It places Keystone in the taxonomy of Part I, describes how it is built, and examines its most novel component, the Goal Contract that forms the neuro-symbolic interface.

### Chapter 3: Architectural dissection

Keystone separates concerns on purpose. Ideation goes to the neural module and synthesis to the symbolic one, so that each works where it is strongest.

#### 3.1 High-level blueprint

Keystone is best understood as a workflow that turns a high-level, ambiguous goal into a verifiable, executable program. Information and control flow through three stages.

1. **Muse, the neural ideation engine.** The process starts with Muse, the System 1 or “right brain” component. It receives the goal, stated in natural language or through examples such as the demonstration pairs of an ARC task. Its role is perceptual and strategic: it analyzes the problem, identifies the concepts and transformations involved, and formulates a high-level, declarative plan. The plan is not code. It is a structured data object, a dependency graph of sub-goals that outlines a plausible path to a solution.
2. **The Goal Contract interface.** Muse’s plan is formalized as a series of Goal Contracts. Each contract is a precise, verifiable specification for one step of the plan. This is the neuro-symbolic bridge: it translates Muse’s intuitive, semantic ideas into the formal, logical language the symbolic engine requires.
3. **Crucible, the symbolic synthesis engine.** Crucible is the System 2 or “left brain” component, and its role is purely symbolic and deductive. For each contract, its synthesis engine searches for or generates a program in its Domain-Specific Language (DSL) that provably satisfies the contract’s conditions. When a valid program is found, Crucible’s executor runs it and updates the world state. This repeats for each contract until the final goal is reached.

In short: Muse perceives and plans, the Goal Contract specifies, and Crucible synthesizes and executes.

```mermaid
flowchart LR
    G["Goal<br/>in plain words or by example"] --> M["Muse<br/>neural ideation:<br/>understands the goal, proposes a plan"]
    M --> C["Goal Contract<br/>a spec for each step:<br/>signature, examples, constraints, objective"]
    C --> K["Crucible<br/>symbolic synthesis:<br/>finds a program that provably meets it"]
    K --> P["Verified program<br/>readable and auditable"]
    P -- stored --> L["Experience library<br/>every solved problem, searchable by meaning"]
    L -- retrieved first for the next goal --> G
```

*Every idea from Muse reaches Crucible through a Goal Contract.*

Goal · In plain words · or by example\
Muse · Neural ideation. · Understands the goal, · proposes a plan.\
Goal Contract · A spec for each step: · signature, examples, · constraints, objective\
Crucible · Symbolic synthesis. · Finds a program that · provably meets it.\
Verified program · Readable and auditable\
Experience library · Every solved problem, searchable by meaning\
stored\
retrieved first for\
the next goal

The Goal Contract is the keystone: nothing passes from the neural side to the symbolic side except through it. Each verified program is stored in the experience library, and the next goal begins by searching that library.

#### 3.2 Where Keystone sits in the neuro-symbolic landscape

In Kautz’s taxonomy, Keystone is a sophisticated example of the **Symbolic[Neural]** paradigm [4]. The high-level control flow belongs to a symbolic process, the Crucible engine methodically executing a formal plan. One critical subroutine, generating the plan itself, is delegated entirely to the Muse neural network.

Crucible is the symbolic framework that “calls” Muse for the strategic blueprint, the Goal Contracts. This is a deliberate philosophical stance that puts verifiability and structure first. It inverts the more common Neural[Symbolic] pattern of LLM plugins, in which a neural model calls a symbolic tool for one calculation.

In Keystone the symbolic system keeps executive control. It uses the neural network for the fuzzy, creative work of high-level planning, and reserves for itself the rigorous, verifiable work of generating and executing code. That choice is what makes the system’s results something one can trust and explain.

#### 3.3 The Crucible synthesis engine: a DSL-powered core

The heart of Keystone’s reasoning is the Crucible synthesis engine. Two things define its power and its limits: its Domain-Specific Language and its search strategy.

**The Domain-Specific Language.** The Crucible DSL is the set of atomic operations from which every solution is built. A well-designed DSL captures common transformations and gives the search a strong inductive bias, which makes it far more efficient. The DSL’s expressiveness also bounds the problems Keystone can solve. Crucible’s homoiconic, code-as-data design matters here: the AI can construct, analyze and compose DSL expressions as first-class data structures.

**The search strategy.** Given a Goal Contract and the DSL, the engine must find a valid program. This is a classic Syntax-Guided Synthesis problem, with the DSL as the grammar and the contract as the logical specification [13]. To keep it tractable, Crucible uses a **neurally-guided search**. A policy network inside Crucible can be trained to predict the most useful DSL primitive for the current state and sub-goal. That turns a blind combinatorial search into an intelligent, heuristic-driven exploration.

### Chapter 4: The Goal Contract: Design by Contract for AI

The hybrid structure applies established principles well. Keystone’s most significant innovation is something else: the Goal Contract. It takes a formal method from software engineering and uses it to give AI reasoning structure, verifiability and scale. It is the system’s answer to combinatorial explosion, and its guarantee that a long, multi-step plan is correct.

#### 4.1 From software engineering to AI planning

Design by Contract (DbC) is a methodology developed by Bertrand Meyer. It treats a system as components whose interactions are governed by formal “contracts” that state mutual obligations and benefits [25]. Meyer described it in articles from 1986 and at length in his book *Object-Oriented Software Construction*, as a systematic way to build reliable software [25]. Its core is three kinds of assertion [26]:

- **Preconditions:** what the caller *must* guarantee *before* invoking a method. These are the client’s obligations.
- **Postconditions:** what the method *must* guarantee *after* it finishes. These are the client’s benefits and the supplier’s obligations.
- **Invariants:** what a component must keep true throughout its life, so that it stays internally consistent.

Making these obligations explicit yields software that is more robust, better documented and easier to debug, with a formal framework for reasoning about correctness [28].

#### 4.2 The anatomy of a Goal Contract

Keystone turns the DbC philosophy into a rich, machine-readable specification. When Muse decomposes a task, each sub-goal is wrapped in a formal Goal Contract data structure. The contract defines success from several angles, so Crucible can look for a solution that is correct and also robust and efficient. A Goal Contract has up to five sections, shown in Table 2.

| Section | Purpose | Example for a `sort-list` function |
| --- | --- | --- |
| **Signature** | Defines the input and output interface: parameter names and types. | `(sort-list [input:List<Int>] -> List<Int>)` |
| **Examples** | Concrete input-output pairs that define behavior. A basic test suite. | `(input: [3 1 2], output: [1 2 3])` |
| **Constraints** | Rules as boolean expressions that must evaluate to true. Explicit postconditions. | `(== (length output) (length input))` |
| **Properties** | General invariants that must hold for all valid inputs. Used to generate test cases. | `(is-permutation-of? output input)` |
| **Objective** | A metric to optimize, which turns the search into an optimization problem. | `(minimize runtime_steps)` |

*Table 2: The anatomy of a Keystone Goal Contract, with an illustrative example for each of its five sections.*

This gives Crucible’s synthesis engine everything it needs. The signature scaffolds the program. The examples, constraints and properties together form a comprehensive test suite for judging candidates. The objective steers the search toward the best solutions among the correct ones.

#### 4.3 Contracts for combinatorial control and compositional correctness

The contract framework is Keystone’s main strategic advantage against complexity. It works as a *trust decomposer*. The challenge of AI safety stops being the interpretation of an opaque model and becomes the verification of small, transparent components against formal specifications.

- **Taming combinatorial explosion.** Breaking a large problem into sub-problems, each with a tight contract, prunes the search space dramatically. Crucible never faces the impossible task of finding one monolithic program. It gets a series of small, tractable synthesis tasks, each with a clear definition of “done”.
- **Ensuring compositional correctness.** Contracts guarantee that individual solutions compose safely. If the program for sub-goal A is verified against its contract, and its output state satisfies the preconditions of the contract for sub-goal B, the two can be chained with a high degree of confidence.
- **Enabling hierarchical and optimized reasoning.** The framework supports hierarchical planning naturally. The objective function also lets the system go beyond correctness and search for solutions that are faster, more concise, or better on other non-functional requirements. Real-world problem-solving needs that.

This is a significant architectural shift. Trustworthy AI is usually framed as interpreting the opaque behavior of a massive neural network. The Goal Contract reframes it as two local, tractable questions:

1. Does this small symbolic program from Crucible meet its formal, explicit contract?
2. Do the contracts from Muse compose logically?

This is divide and conquer applied to the meta-problem of *verifying the solution*, one level above the problem itself. A single “black box” problem becomes a series of “glass box” problems with formally defined, verifiable interfaces. That is a principled and scalable path to AI that is reliable and understandable.

### Chapter 5: Crucible’s foundational design: everything is data

One design philosophy makes everything above possible: in Crucible, every component of the system is a first-class, inspectable data structure. This gives a unified, homoiconic environment, which is the precondition for the system’s meta-cognitive and self-modifying ambitions. The design is rooted in the Lisp tradition of meta-circular evaluation, pioneered by John McCarthy, in which a language’s interpreter can be written in the language itself [21].

- **Plans as data.** The strategies Muse generates are not passing suggestions. They are materialized as formal `PlanDefinition` data structures. Crucible can analyze a plan, reason about its validity, store it in a knowledge base for reuse, and use it as a formal scaffold for synthesis.
- **Code as data.** Crucible’s own code is a primary data structure. An expression such as `(fn ...)` evaluates to an Abstract Syntax Tree (AST) node, not an opaque function. The synthesis engine works by composing these trees, so the AI can write, analyze, refactor and debug its own programs with the same tools it uses on any other data.
- **Knowledge and reasoning as data.** The system’s beliefs are an explicit graph of facts. Its inference logic is not hardcoded. It is defined by versioned `RuleSets`. The AI can create a RuleSet or branch an existing one to try a new line of reasoning, and so alter its own “thought processes” safely through declarative transactions.
- **Execution traces as data.** Debugging becomes a deterministic data analysis problem. A `(trace-run ...)` command produces an `ExecutionTrace`, a structured log of every computational step. The trace can be ingested and queried like any other data, so the AI can find the root cause of its own behavior.
- **Semantic concepts as data.** Crucible’s answer to symbol grounding is to bind a human-readable description, a canonical token and a semantic vector embedding into one unified concept, asserted as a set of facts in the knowledge base. A symbol and its meaning are then linked permanently and queryably, and code can be discovered by name or by semantic similarity.
- **Service and stream contracts as data.** The contracts for how services communicate, such as the topics they publish to and the data schemas they use, are themselves data. The runtime can therefore automate service discovery and enforce data contracts across a distributed network.
- **Network topology as data.** The physical layout of the network, with its clusters, gateways and edge nodes, is a queryable logical graph in the Knowledge Base. The system is location-aware, and the AI can optimize the network and enforce security policy.
- **Releases and environments as data.** The whole software development lifecycle is managed as data. A `Release` is a versioned manifest that bundles code, rules and migrations. An `Environment` is a layered scope in the knowledge base, activated by a simple pointer to a specific release.

### Chapter 6: From modularity to a distributed global system

Because everything is data, Crucible can be modular, reactive and distributed, which is what complex real-world applications require.

#### 6.1 Local modularity: interfaces, services and event streams

Crucible starts with modularity and reactivity at the local level. It enforces loose coupling through a formal contract system of interfaces, which are abstract contracts, and services, which are concrete implementations. This allows powerful dependency injection, which matters for testing and for AI-driven experimentation.

Reactivity rests on an event-sourcing model in which stateful types act as implicit event streams. Other components subscribe to those streams, forming a declarative dataflow graph that reacts automatically when state changes.

#### 6.2 Global integration: declarative service discovery

To scale from one process to a distributed network, Crucible hides network complexity. Its Knowledge Base serves as a dynamic service discovery registry. A consumer does not connect to a physical network address. It asks for a logical stream by name, for example `:file-events`.

The runtime queries the Knowledge Base for that stream’s physical topic and data schema, then manages the connection, data validation and deserialization. Consumers are decoupled from producers, so the system’s topology can change without changing any consumer’s code. This works because the communication patterns of internal and external services, the topics they publish to and subscribe from, are declarative metadata in their service definitions.

#### 6.3 Scalability and parallelism

Crucible offers high-level abstractions for scaling event processing. A developer can mark a processing flow as `:stateless`, a formal guarantee that each execution is independent. The runtime then subscribes multiple instances of the flow to a shared queue on the underlying message bus. The event stream is load-balanced across every available worker, giving massive horizontal scale without the developer writing any distributed systems logic.

For large batch jobs, a declarative `dist-map-reduce` construct lets the system orchestrate a fault-tolerant, distributed MapReduce job across the whole network.

#### 6.4 Infrastructure and deployments as declarative data

Crucible extends the declarative model to the entire physical and logical state of the system.

- **Infrastructure as data.** The desired state of the distributed system, including its network topology, service placements and security policies, is a formal data structure. A specialized **Crucible Network Operator** runs a reconciliation loop. It continuously compares the desired state with the actual state and executes plans to remove any difference.
- **Deployments as data.** The software development lifecycle is managed through declarative data structures. Environments such as production and staging are hierarchical scopes in the Knowledge Base. A Release is an immutable, versioned manifest bundling all the code, rules and migrations for a feature. Promoting a release is an atomic transaction that updates a single pointer fact in the target environment’s scope. Deployments are therefore safe, auditable, and controllable by the same symbolic reasoning tools Crucible uses for everything else.

### Chapter 7: The Introspection API: a bridge to self-awareness

To synthesize code, refactor it and analyze itself, the Crucible AI must be able to reach its own definitions and environment at runtime. The **Introspection API** is a set of built-in functions that provides this. It is a read-only bridge from a running program to the static definitions that make up the system’s “source code”.

The API is the code-as-data principle made practical. It is strictly read-only, so every modification must go through the explicit, auditable transaction workflow. Its functions return AST nodes, not opaque compiled objects, so the AI can analyze and manipulate its own structure as data.

Key functions:

- `(lookup-concept ...)` performs a semantic search, from a natural language string or a vector embedding, to find relevant symbol objects. It is the main entry point for discovery.
- `(get-symbol ...)` performs a direct, fast lookup of one symbol by its unique canonical token.
- `(get-definition ...)` takes a symbol object and returns the AST of its definition. It is the core function for retrieving the “source code” of a function or value.
- `(list-codesets)` and `(list-definitions ...)` let the AI discover which CodeSets are active and what they define.
- `(get-type ...)` and `(is-subtype? ...)` give access to the type system, for reasoning about data structures and compatibility.

Together these close a meta-circular loop for self-modification. To refactor a function, for example, the AI runs a flow that:

1. **Discovers.** It uses `lookup-concept` to find the canonical symbol of the function to refactor.
2. **Reads.** It uses `get-definition` to retrieve the function’s AST as a data structure.
3. **Transforms.** It uses ordinary data manipulation functions to build a new, refactored AST.
4. **Proposes.** It wraps the new AST in a transaction that, when run, will safely replace the old definition in the right CodeSet.

The output of this flow is not a side effect. It is a `TransactionDefinition` data object. A higher-level agent, whether another AI process or a human administrator, can inspect the plan and run it if it is correct. The human stays in the loop, and the AI still gains sophisticated means of self-improvement.

## Part III: Learning, reasoning and application

Part II described Keystone at rest. This part describes it in motion: how the system learns from experience, extends its own language, and applies its hybrid reasoning to hard problems.

### Chapter 8: Autonomous language extension via metaprogramming

A system with a fixed set of primitive operations, a fixed DSL, is fundamentally limited. True intelligence requires the ability to evolve a language as well as use it. An intelligent agent must notice recurring patterns in its own solutions, recognize them as useful concepts, and compress them into new and more powerful abstractions. This is the problem of conceptual growth, a core challenge for artificial general intelligence.

DreamCoder addresses it with a separate “abstraction sleep” phase. Crucible reaches the same goal by a more integrated and philosophically consistent route: **first-class compiler macros**, a direct descendant of the metaprogramming pioneered in Lisp [21].

#### 8.1 Macros as first-class citizens

In Crucible the language is a dynamic, extensible system. The AI adds new syntax by defining and registering **macros**. A Crucible macro is a special flow that runs during compilation. It takes code as an AST and returns a new, expanded AST.

This is very different from modifying the core parser. The parser stays small and stable. The language’s evolution is managed inside the same transactional, verifiable framework as all other logic in the system.

#### 8.2 The meta-cognitive loop in action

Inventing a concept is an integrated part of Crucible’s reasoning cycle.

1. **Pattern recognition (symbolic analysis).** The AI uses the Introspection API to analyze the ASTs of earlier solutions in its knowledge base. It runs flows that find common, recurring sub-graphs, which are candidates for abstraction. It might notice, for example, that `(first (sort-by some-collection some-property "desc"))` is used again and again to find a maximum element.
2. **Macro synthesis (code generation).** It then synthesizes a macro that gives the pattern a more abstract syntax. It runs its code synthesizer with the goal of creating a macro named `argmax`. The result is a `MacroDefinition`, a data structure that defines a code-to-code transformation.
3. **Macro registration (knowledge assertion).** It runs a transaction that registers the macro in the Knowledge Base, linking the new keyword `argmax` to the `MacroDefinition` that implements its expansion.

#### 8.3 Compilation with macros

Once registered, a macro is available to the Crucible compiler, which runs a dedicated macro expansion pass before type-checking and final compilation.

1. **Initial parsing.** The AI can now write the more expressive form: `(argmax (find-objects grid) "size")`.
2. **Macro expansion.** The compiler meets the `argmax` expression, queries the Knowledge Base, and finds a registered macro. It invokes the macro’s transformation logic with the unevaluated ASTs of `(find-objects grid)` and `"size"`. The macro returns the expanded AST: `(first (sort-by (find-objects grid) "size" "desc"))`.
3. **Replacement.** The compiler replaces the original `(argmax ...)` node with the expanded node.
4. **Final compilation.** Compilation continues on the expanded AST, which now holds only core language primitives. The compiler never needs to know what `argmax` “means”. It only needs to know how to expand it.

#### 8.4 What autonomous language extension makes possible

- **Autonomous DSL specialization.** The AI can create specialized sub-languages on the fly. Facing a new domain, it can learn a set of macros that make solutions in that domain far more efficient to express and easier to read.
- **Novel control flow.** The AI is not limited to built-in control structures. It can invent new ones as needed, such as a `(retry-with-backoff ...)` macro that expands into a complex recursive function with error handling.
- **A more elegant learning model.** Crucible has no separate “learning phase”. Learning is part of reasoning. Deciding to analyze past code and synthesize a macro is just another flow the AI can choose to run. Cognition becomes unified and continuous, with learning and problem-solving deeply intertwined.

By treating language extension as a first-class, programmatic activity, Crucible gives an AI the means to solve problems and also to improve the very language it thinks in.

### Chapter 9: The reasoning core: the Knowledge Base and inference engine

If the reactive flow is Crucible’s nervous system, the Knowledge Base (KB) is its mind. It is a dynamic, multi-scoped repository of facts and rules. With it the system maintains beliefs, reasons about its world, and, most importantly, modifies its own logic over time.

A traditional database stores data. The KB stores *beliefs*: propositions the system holds to be true, which can be updated, reasoned about, and even be wrong. The design draws heavily on **Datalog**, a declarative logic programming language that has seen a resurgence in modern knowledge-based systems [29].

#### 9.1 The architecture of belief

The KB is built for reasoning that is safe, auditable and dynamic.

- **The fact as atom.** The basic unit of knowledge is the `(subject predicate object)` triple, or fact. This structure, common in Datalog, represents a Horn clause with an empty body. Together the facts form a graph of beliefs that suits complex relational reasoning [31].
- **Declarative state mutation.** Every change to the KB is described inside a `(transaction ...)` block. This creates a `TransactionDefinition`, a declarative, inspectable blueprint of the intended changes. The transaction executes atomically, and only when explicitly passed to the `(run ...)` command, so the KB always moves from one consistent state to another.
- **Hierarchical scopes of knowledge.** For safe experimentation, the KB is divided into hierarchical scopes such as Global, Namespaced, Temporary and Local. A query searches from the most specific scope outward. A developer or an AI agent can therefore overlay facts in a local “what-if” scenario without touching the system’s global beliefs.

#### 9.2 Reactive reasoning

The KB is a live, reactive engine. Knowledge is retrieved with a Datalog-style query engine. The 1989 survey “What You Always Wanted to Know About Datalog” remains the foundational overview of the language’s syntax, semantics and optimization methods [31].

A standard `(query ...)` performs a one-time lookup. A `(watch-query ...)` creates a reactive subscription: it returns the current set of solutions at once, then emits a new, complete set whenever a change to the KB affects the outcome. This is analogous to semi-naive evaluation in Datalog, which avoids redundant computation by considering only the changes in each iteration [32].

Other parts of the system can thus subscribe to the results of a logical inference, which creates a feedback loop between reasoning and action. A dashboard, for example, could subscribe to a query for `overheating-sensors` and update in real time as the system’s beliefs change.

#### 9.3 Self-modification via first-class rules

The KB’s most powerful feature is that it can modify its own reasoning logic. Inference rules are first-class entities that can be asserted and retracted just like facts. The capability is inspired by extensions to Datalog that allow more dynamic and non-monotonic reasoning [34]. To keep this power safe, rules are organized into named, versioned `RuleSets`.

Changing the active RuleSets is a significant state change and must happen within a transaction. The AI can:

1. branch an existing RuleSet to make an experimental copy,
2. add or modify rules in the copy,
3. test the new logic in a temporary scope, and
4. if the new logic proves superior, run a final transaction that atomically swaps the new RuleSet for the old one in production.

This is what a self-evolving intelligence needs: guardrails within which a system can safely reason about, test and deploy improvements to its own “thought processes”.

### Chapter 10: The meta-circular engine: an autonomous problem-solving loop

Keystone’s ultimate goal is a system that can program itself. That takes a meta-circular architecture in which planning, coding and debugging are themselves first-class operations in the Crucible language. This engine drives the autonomous problem-solving loop, and its output is human-readable, verifiable, auditable Crucible code. It is the modern realization of the meta-circular evaluator first demonstrated in Lisp [35].

#### 10.1 Planning as strategy formulation

When the Crucible AI meets a Goal Contract it cannot solve at once, its first act is to generate a plan, not code. A plan is a declarative data structure that breaks a complex problem into a directed acyclic graph of smaller sub-goals.

Planning first lets the AI reason about the overall shape of the solution, spot work that can run in parallel, and manage data dependencies before it writes a line of implementation. Plans can be stored in the Knowledge Base, so the AI improves its planning over time by finding plans that worked for similar problems.

#### 10.2 Code generation as safe experimentation

To solve its sub-goals the AI must write Crucible code, and it must do so without corrupting stable, working programs. All code therefore lives in versioned containers called `CodeSets`. The AI branches a production CodeSet to get a safe experimental environment.

The runtime resolves symbols by searching a stack of active CodeSets, so the experimental version temporarily overrides the production one. Changes can be precise and surgical, and a rollback is as simple as deactivating the experimental CodeSet. Because CodeSets and RuleSets share one transactional system, the AI can form a single, holistic hypothesis that changes its behavior and its reasoning together.

#### 10.3 Debugging as data analysis

To improve, the AI must understand why its code fails. Crucible provides a special execution mode, `(trace-run ...)`, which treats debugging as a data query problem. The command returns a detailed `ExecutionTrace`, a rich, structured log of every computational step.

The AI then uses ordinary `(query ...)` commands on the trace to find the point of failure, locate performance bottlenecks and follow data flows. Debugging stops being interactive and imperative and becomes deterministic data analysis.

#### 10.4 The unified workflow

These pieces combine into one workflow that is the AI’s “thought process”:

1. **Analyze the goal.** Given a Goal Contract, the AI first runs a semantic search of its existing capabilities.
2. **Formulate a plan.** If no solution exists, it generates a plan that breaks the problem into sub-goals.
3. **Branch.** For a sub-goal, it creates an experimental environment by branching the relevant CodeSets and RuleSets in a single transaction.
4. **Hypothesize and code.** The Muse neural engine, acting as an “intuition engine”, guides the Crucible synthesizer to a candidate function it believes will solve the sub-goal.
5. **Test and trace.** It runs the new function against the sub-goal’s contract with `(trace-run ...)`.
6. **Debug and iterate.** If the test fails, the AI queries the execution trace for the root cause, formulates a fix, generates a new version and tests again.
7. **Deploy.** Once the code passes every test, the AI merges its changes by running a transaction that deactivates the experimental CodeSet and replaces the original definition in production.
8. **Repeat.** It moves to the next step of its plan and repeats the cycle until the whole goal is achieved.

Planning, coding and debugging are all programmatic operations on inspectable data structures. That is what lifts Keystone from a programming environment to a true platform for artificial intelligence.

### Chapter 11: Strategy for the Abstraction and Reasoning Corpus (ARC)

To test its capacity for autonomous problem-solving, Keystone was given one high-level goal: “Develop a robust strategy to solve puzzles from the Abstraction and Reasoning Corpus (ARC).” This chapter describes the strategy that Keystone itself designed and implemented in response.

The result demonstrates the meta-circular engine, because the system applied its planning and synthesis to the problem of its own application. The strategy keeps a clean separation of concerns: neural networks for perception, the Crucible symbolic engine for reasoning and learning.

#### 11.1 Autonomous design of the perception-to-reasoning pipeline

Keystone’s first step was to recognize that it needed a perception engine, and to plan how to create one. It designed this workflow on its own:

1. **Data acquisition and schema design.** Keystone gathered the training examples from the ARC website. It then designed a structured JSON schema that represents grids as objects with properties, and also captures relational concepts such as groups and global properties such as symmetry. The schema defined the target for the perception engine.
2. **Training data generation.** Using its template engine and a general-purpose LLM, Keystone generated a large, multi-modal training dataset. For each ARC grid, it prompted the LLM for a description that conformed to the schema.
3. **Dataset augmentation.** Recognizing that the first dataset was limited, Keystone generated novel ARC-like puzzles with matching JSON descriptions, for a more diverse and robust training set.
4. **Model training.** Keystone orchestrated the training of a specialized, efficient neural network, the Perception Engine, on the generated dataset.
5. **Fact generation bridge.** With the trained perception engine available as a tool, the last piece is a Crucible flow that takes a raw grid, calls the perception engine, and asserts the resulting structured data as facts in a temporary Knowledge Base scope.

The whole process turns a raw visual puzzle into a symbolic, logical problem, which is the kind the Crucible reasoning engine is equipped to solve.

#### 11.2 The symbolic cognitive loop

With the problem represented as facts, the Crucible AI starts to reason, helped by retrieval from its experience library.

1. **Structural analysis (feature engineering).** The AI enriches the KB with built-in analysis functions that derive higher-level facts about object ordering, relative position, containment and contact. The graph it reasons over becomes much richer.
2. **Difference analysis.** The AI queries the enriched KB for the “semantic diff” between the input and output grids. This surfaces abstract transformations such as “the first object in the scan order changed from blue to red”.
3. **Hypothesis, plan and synthesize.** The difference becomes a symbolic hypothesis, structured as a formal Crucible `(plan ...)`. The AI works through the plan, generating Crucible code for each sub-goal.
4. **Verification.** The complete generated flow is run against every training pair in the puzzle’s Goal Contract. If the output matches for all examples, the program is correct. If verification fails, the AI analyzes the `trace-run` output to debug its code or revise its hypothesis.

For ambiguous cases, or to raise confidence, the system can use Reinforcement Learning from Human Feedback (RLHF). It presents its proposed solution and reasoning to a human expert for validation. The feedback enters the KB as a high-confidence fact and guides later decisions.

#### 11.3 The Experience Library: learning and generalization

Solving a puzzle is not the end of the job. The AI must learn from the success, and it does so by storing an “experience” in a long-term, searchable library. This is a direct application of **Retrieval-Augmented Generation (RAG)**, first formalized by Lewis et al. in 2020 [37]. RAG improves a model by grounding it in an external knowledge base [39]. Here that knowledge base is the AI’s own library of past solutions.

The Experience Library converts specific, episodic memories into general, semantic knowledge. One solved puzzle is an episodic memory of one event. Abstracting the solution and creating a semantic embedding extracts the gist of that episode. RAG then puts the knowledge to work, so the system can reason by analogy, a hallmark of higher intelligence.

1. **Abstract the problem (indexing).** The AI takes the hypothesis it generated, such as “change the color of the first object”, and writes a generalized symbolic description of the problem it solved, such as `(action:change-property :color (selector:by-property :scan-order 0))`.
2. **Create a semantic embedding.** The abstract description is fed to an embedding model, which turns the symbolic structure into a high-dimensional vector that represents the *semantic meaning* of the problem.
3. **Store the experience.** The AI runs a transaction on its permanent Knowledge Base that creates facts linking the successful solution code to its abstract description and its embedding. This fills the non-parametric memory of the RAG system [40].
4. **Retrieval-augmented problem solving.** The library changes the cognitive loop. When a new puzzle arrives, the AI’s **first step** is now retrieval. It generates an embedding for the new problem and runs a cosine similarity search over all stored solution embeddings. On a strong match it retrieves the existing solution and its context, which then augment the prompt for the Crucible synthesis engine. The new problem may be solved in a fraction of the time, or the full planning and synthesis loop may start from a high-quality hint [41].

### Chapter 12: Application case study: event-sourced accounting

Abstract architecture is easier to judge in a concrete system. This chapter presents one: an event-sourced accounting system designed and implemented by the Keystone AI. It shows how CQRS, event sourcing and declarative projections look in real Crucible code.

#### 12.1 The CQRS pattern in Crucible

The system is built on **CQRS (Command Query Responsibility Segregation)**, an architectural pattern first described thoroughly by Greg Young [43]. CQRS separates the model for writing data from the model for reading it, so each can be optimized independently [46]. It is especially powerful with event sourcing, where the write model is an append-only log of events and the read model is a projection of those events optimized for queries [43]. In Crucible:

- The **write model**, the “command” side, is defined by a type and its actions. Its only job is to validate commands and produce a log of events.
- The **read model**, the “query” side, is defined by a projection. Its only job is to consume that log and build a data store optimized for fast queries.

The separation enables advanced features, such as building several different read models from one stream of events, and efficient time-travel queries.

#### 12.2 The write model: the Account type and AccountingService

The core business entity is the `Account` type, which acts as a gatekeeper that protects its own integrity. A companion service formally declares the event stream it publishes.

```
;; Defines the data contract for events that this type can produce.
(def AccountCreated:type (type [id:string name:string initial-balance:float64 timestamp:timestamp]))
(def DebitPosted:type (type [id:string amount:float64 timestamp:timestamp]))
(def CreditPosted:type (type [id:string amount:float64 timestamp:timestamp]))

;; Defines the Account entity itself.
(def Account:type
  (type [id:string name:string balance:float64]
    (action post-debit [amount:float64]
      (if (and (> amount 0) (>= .balance amount))
        (set .balance (- .balance amount))
        (error "Invalid debit amount or insufficient funds.")))
    (action post-credit [amount:float64]
      (if (> amount 0)
        (set .balance (+ .balance amount))
        (error "Invalid credit amount.")))))
```

When an action runs on an `Account` instance, a service publishes the resulting event to a declared topic. The runtime registers the publication in the Knowledge Base, which makes the stream discoverable.

#### 12.3 The read models: projections for different queries

With the write model defined, the AI can create several independent read models by defining projections. Each projection discovers and connects to the logical event stream, then builds a data store optimized for one query pattern, such as a “current balance” table or a historical “transaction ledger”.

This shows a key benefit of CQRS. The system can meet new query requirements later simply by adding projections, without ever modifying the core business logic of the write model [46].

#### 12.4 Time-travel queries

Event sourcing combined with projections makes historical queries efficient. To answer a query for the state at a point in the past, for example `AS OF "2025-06-30T23:59:59Z"`, the Crucible runtime does not replay every event from the beginning of time.

It finds the latest persisted checkpoint of the projection created *before* the requested timestamp, restores it, and replays only the small delta of events between the checkpoint and the target time. Auditability and historical analysis become a practical, first-class feature of the architecture.

### Chapter 13: System observability and autonomous operation

A truly autonomous system must watch its own health and performance. Crucible treats observability as one more application of its core patterns, which opens the way to reasoning-driven monitoring and automated operations.

#### 13.1 The global metrics stream

The foundation is a persistent, system-wide event stream dedicated to performance and health metrics. Every component of the distributed Crucible runtime is instrumented to publish to it. The stream captures operational data such as message bus latency, database query performance and resource utilization.

#### 13.2 Performance as a first-class citizen

A dedicated projection consumes the raw metric events. Its sole purpose is to transform them and assert them as facts in the Knowledge Base. A raw event such as `{:node "db-1", :metric "disk_free_gb", :value 52}` becomes a queryable fact: `(fact "db-1" "has-disk-free-gb" 52)`.

That step makes the health of the system part of the AI’s own world model. It can now reason about its own operational state.

#### 13.3 Reasoning-driven alerting and historical analysis

With performance data available as facts, the system can go beyond simple threshold alerts. A RuleSet can detect complex, undesirable patterns and infer alert facts. A separate flow can `watch-query` for those inferred alerts and take an escalation action, such as notifying an administrator.

Because the metrics stream is persistent, the AI can also analyze its own history. It can correlate performance problems with other events, and even train models to predict future failures.

### Chapter 14: Code generation and transpilation

The Crucible AI is good at generating its own code because Crucible is homoiconic. A key use case, though, is to act as a transpiler that generates code in other, text-based languages such as Go, Python or SQL. Crucible handles this with a first-class, declarative system for generating structured text: the `(template ...)` special form.

#### 14.1 The augmented text template system

A template is a declarative blueprint that mixes literal text with embedded Crucible logic. It evaluates to a `TemplateDefinition` value, which can be executed later to render a final string. A template is statically typed. It declares its inputs, so the compiler can verify that it is called with the right data structures.

#### 14.2 A Crucible-to-Go transpiler

The system is well suited to transpilation. A Crucible flow can take a Crucible function’s AST as input and use a template to render the equivalent Go code.

```
;; This flow is a simple Go transpiler for a Crucible function.
(def transpile-fn-to-go:flow
  (flow {
    ;; It takes the AST node for the function as input.
    :inputs [fn-ast:form]
    :graph (
      let [go-fn-template:function (template [f:form]
            "
            // Auto-generated by Crucible AI
            func {{ f.name }}({{ for arg in f.args }}{{ arg.name }} {{ transpile-type arg.type }}, {{ end }}) {{ transpile-type f.return-type }} {
              // Function body
              return {{ transpile-body f.body }}
            }
            ")
      ]
      ;; Run the template with the input AST to generate the code string.
      (run go-fn-template { :f fn-ast })
    )
    :outputs [:go-code-string:string (:graph)]
  }))
```

The logic inside the `{{ ... }}` delimiters is standard Crucible. It can call other functions, such as `transpile-type` or `transpile-body`, to handle the transpilation recursively.

The approach is declarative, type-safe and fully integrated. The AI can synthesize, analyze and improve these `TemplateDefinition` objects like any other piece of code, so it learns to write better transpilers over time.

## Part IV: Conclusion and future directions

### Chapter 15: Summary of the Keystone thesis

The central thesis of the Keystone project is that robust, general AI requires a principled synthesis of System 1 cognition, fast and intuitive, with System 2 cognition, slow and deliberate. The synthesis cannot be an ad-hoc arrangement in which a neural network is “bolted on” to a symbolic system. Such designs tend to inherit the weaknesses of both paradigms without truly gaining the strengths of either. The integration must run through a formal, verifiable interface that lets each component work in its best mode.

That interface is the **Goal Contract**. By adapting Design by Contract from software engineering, it translates Muse’s high-level, semantic plans into precise, machine-readable specifications. The discipline pays twice. It tames the combinatorial explosion of program synthesis by breaking large problems into small, verifiable steps. And it ensures that complex, multi-step solutions are correct in composition.

The contract enforces a strict separation of concerns. Muse is responsible for the *what*, the strategic goal. Crucible is responsible for the *how*, the verified implementation.

Beneath this lies Crucible’s core philosophy that **everything is data**. This is a foundational principle, and it is what enables real meta-cognition. Because plans, code, rules, execution traces and even the system’s own operational metrics are first-class, inspectable data structures, Keystone can run a **meta-circular engine**: a continuous, autonomous loop in which the AI plans, codes, tests, debugs, and learns from its successes and failures.

The system does more than execute. It observes its own execution and reasons about it. Its self-devised strategy for ARC, in which it planned the creation of its own perception engine from scratch, shows that it can design the very processes and tools it needs to solve a problem. This ability to turn its reasoning inward is what raises Keystone from a programming environment to a nascent form of self-aware intelligence.

### Chapter 16: Current strengths and limitations

In its current form, Keystone has three strengths that make it a significant advance in the pursuit of reliable AI.

- **Verifiability and safety.** The Goal Contract and the transactional nature of every state change give a strong foundation for trustworthy, auditable AI. With an opaque model, trust rests on statistical performance. With Keystone, trust in a solution rests on formal verification against an explicit contract. The output is transparent, human-readable code, not a set of weights. Debugging, security audits and mission-critical applications all depend on that.
- **Structured reasoning.** The system excels at problems that need hierarchical decomposition and explicit, step-by-step logic. It suits software engineering, logistics, scientific modeling and complex data analysis, where breaking down a problem and explaining the reasoning behind a solution are paramount.
- **Adaptability and learning.** Through its Experience Library and autonomous language extension with macros, the system learns from experience and improves its own conceptual vocabulary. Retrieval-augmented solving makes it more efficient with every problem, since it need not reason from first principles each time. Solving, learning and faster solving form a virtuous cycle.

Keystone also has limits, and they mark the frontier of ongoing research.

- **Dependency on Muse.** The whole process depends heavily on the quality of the initial plan from the Muse ideation engine. Crucible cannot salvage a poor or illogical plan, however powerful its synthesis. Muse could produce plans that are locally coherent and globally flawed, and lead the system down an unproductive path. The current architecture has no robust feedback mechanism by which Crucible can critique and correct Muse’s strategic errors.
- **The conceptual frontier.** The system learns new macros by composing existing functions. Generating truly novel, foundational concepts, the primitives of its DSL, remains a significant challenge. It is the difference between learning a new word defined in old words and inventing a concept the existing vocabulary cannot express. This hurdle echoes the difficulties of systems like DreamCoder, and it is a key barrier to human-like conceptual creativity.
- **The self-correction paradox.** The system can debug its own code. Its ability to debug its own *reasoning*, to recognize a flawed plan or a faulty belief in its Knowledge Base, is still nascent. True self-correction at the strategic level requires a system to question its own premises. How does a system use its own logic to decide that its logic is flawed? The challenges include detecting cognitive biases, resolving conflicting information, and managing the computational cost of constant self-evaluation.

### Chapter 17: Future directions

Keystone is a foundation for future research, not an end point. Four avenues are being explored to address its limits and extend its reach.

1. **Deepening the meta-cognitive loop.** The first priority is a feedback channel from Crucible back to Muse, so the AI can trace its *planning process* as well as its code. The goal is a system that can ask: “Why did I formulate this plan?”, “What assumptions did I make?” and “Was there an alternative strategy I failed to consider?” One promising approach is to have Crucible analyze patterns of failure in its synthesis attempts. If it repeatedly fails to fulfill one type of Goal Contract from Muse, it can infer that the contract may be flawed or impossible, and use that inference to update Muse’s planning model. The system would then learn from its strategic mistakes, not only its implementation bugs.
2. **Autonomous conceptual growth.** We aim to move beyond macro-based language extension to a system that proposes, synthesizes and verifies new primitive operations for its core DSL. The AI would analyze its own generated code for patterns that are computationally expensive or overly complex, and hypothesize that a new low-level primitive would make them efficient. It would then write a Goal Contract for that primitive and try to implement it in an even lower-level language such as C++ or Rust, bootstrapping its cognitive toolkit from the ground up. Success here would be a significant step toward a truly self-evolving intelligence.
3. **Multi-agent collaboration.** Today’s architecture centers on a single AI agent. A future direction is to extend the Crucible environment to multiple collaborating Keystone agents, a “society of minds”. The Goal Contract is well suited to be the formal interface between agents, as it already is between Muse and Crucible. Agents could subcontract tasks to one another verifiably, creating a marketplace of specialized AI agents. An “analyst” agent could decompose a business problem, subcontract the database query to a data specialist and the UI generation to a frontend specialist, and verify all their work against formal contracts.
4. **Application to new domains.** ARC and software engineering have driven development so far. We plan to apply Keystone to other domains that need both perception and rigorous logic. In scientific discovery, the system could analyze experimental data (perception), generate a hypothesis (planning), design a new experiment to test it (synthesis), and even generate the control code for the laboratory equipment. In complex systems modeling, it could analyze real network traffic, infer the underlying rules of the system, and generate a verifiable simulation.

Keystone is a significant step toward verifiable, structured and adaptive reasoning systems. It builds a formal, contract-based bridge between the neural and symbolic worlds, and it rests its reasoning engine on the principle of treating its own components as data. Together these offer a principled and scalable path forward.

The journey to artificial general intelligence is long. We believe architectures like Keystone, which integrate intuition with logic and are designed for transparency and self-reflection, are essential to making that journey safely and well.

## Works cited

Numbers in square brackets in the text refer to this list. All sources were accessed July 23, 2025.

1. [Symbolic artificial intelligence - Wikipedia](https://en.wikipedia.org/wiki/Symbolic_artificial_intelligence)
2. [Daniel Kahneman, Thinking, Fast and Slow - PhilPapers](https://philpapers.org/rec/KAHTFA-2)
3. [Thinking, fast and slow - BibSonomy](https://www.bibsonomy.org/bibtex/2f322864169411fd5914f3fa5488e288c/schmidt2)
4. [Neuro-symbolic AI - Wikipedia](https://en.wikipedia.org/wiki/Neuro-symbolic_AI)
5. [Neurosymbolic AI - arXiv](https://arxiv.org/pdf/2012.05876)
6. [Is Neuro-Symbolic AI Meeting its Promises in Natural Language Processing? A Structured Review](https://www.semantic-web-journal.net/system/files/swj3228.pdf)
7. [The Third AI Summer, Henry Kautz, AAAI 2020 Robert S. Engelmore Memorial Award Lecture - YouTube](https://www.youtube.com/watch?v=_cQITY0SPiw)
8. [The 6 Types of Neuro-Symbolic Systems - Harsha Kokel](https://harshakokel.com/posts/neurosymbolic-systems/)
9. [The third AI summer: AAAI Robert S. Engelmore Memorial Lecture - Computer Science](https://www.cs.virginia.edu/~rmw7my/papers/AI%20Magazine%20-%202022%20-%20Kautz%20-%20The%20third%20AI%20summer%20%20AAAI%20Robert%20S%20%20Engelmore%20Memorial%20Lecture.pdf)
10. [Neuro Symbolic Taxonomies](https://labs.engineering.asu.edu/labv2/wp-content/uploads/sites/82/2022/09/NSRtaxonomies.pdf)
11. [Neuro(Symbolic) architecture illustrated by a mouse-maze domain - ResearchGate](https://www.researchgate.net/figure/NeuroSymbolic-architecture-illustrated-by-a-mouse-maze-domain-The-System-1-agent-sees_fig15_360479310)
12. [Syntax-Guided Synthesis - UPenn CIS](https://www.cis.upenn.edu/~alur/Talks/marktoberdorf14.pdf)
13. [Syntax-Guided Synthesis - CIS UPenn - University of Pennsylvania](https://www.cis.upenn.edu/~alur/SyGuS13.pdf)
14. [Syntax-guided synthesis - ResearchGate](https://www.researchgate.net/publication/261037468_Syntax-guided_synthesis)
15. [Syntax-Guided Synthesis - DSpace@MIT](https://dspace.mit.edu/bitstream/handle/1721.1/137905.2/SyGuS_JournalVersion.pdf)
16. [Lecture 10: Introduction to functional synthesis - People](https://people.csail.mit.edu/asolar/SynthesisCourse/Lecture10.htm)
17. [Combinatorial sketching for finite programs - BibBase](https://bibbase.org/network/publication/solarlezama-tancau-bodk-seshia-saraswat-combinatorialsketchingforfiniteprograms-2006)
18. [Counterexample Guided Inductive Synthesis Modulo Theories - UFMG](https://homepages.dcc.ufmg.br/~hbarbosa/papers/cegist-journal.pdf)
19. [Assignment: Counterexample-Guided Inductive Synthesis - cs.wisc.edu](https://pages.cs.wisc.edu/~qhu28/homework/assignment_cegis.html)
20. [Counterexample Guided Inductive Synthesis Modulo Theories? - Daniel Kroening](https://www.kroening.com/papers/cav2018-synthesis.pdf)
21. [S-expressions: Meta-circular](https://igor.io/2013/04/03/sexpr-meta-eval)
22. [John McCarthy. Recursive functions of symbolic expressions and their computation by machine, part I. Communications of the Association for Computing Machinery, vol. 3 (1960), pp. 184–195 - The Journal of Symbolic Logic, Cambridge Core](https://www.cambridge.org/core/journals/journal-of-symbolic-logic/article/john-mccarthy-recursive-functions-of-symbolic-expressions-and-their-computation-by-machine-part-i-communications-of-the-association-for-computing-machinery-vol-3-1960-pp-184195/F811E38B73F96EF68C6CADA2593634FC)
23. [Recursive functions of symbolic expressions and their computation by machine, Part I](https://simondobson.org/2024/03/07/recursive-functions-of-symbolic-expressions-and-their-computation-by-machine-part-i/)
24. [Recursive Functions of Symbolic Expressions and Their Computation by Machine, Part I - Formal Reasoning Group - Stanford University](https://www-formal.stanford.edu/jmc/recursive.pdf)
25. [Design by contract - Wikipedia](https://en.wikipedia.org/wiki/Design_by_contract)
26. [Design by Contract: Part One - LeadingAgile Field Notes](https://www.leadingagile.com/2018/05/design-by-contract-part-one/)
27. [Building bug-free O-O software: An introduction to Design by Contract](https://archive.eiffel.com/doc/manuals/technology/contract/)
28. [Design by Contract: The Lessons of Ariane - ResearchGate](https://www.researchgate.net/publication/220475937_Design_by_Contract_The_Lessons_of_Ariane)
29. [Datalog - Lark](https://www.larksuite.com/en_us/topics/ai-glossary/datalog)
30. [The Vadalog System: Datalog-based Reasoning for Knowledge Graphs (arXiv 1807.08709)](https://arxiv.org/abs/1807.08709)
31. [What you Always Wanted to Know About Datalog (And Never Dared to Ask) - ResearchGate](https://www.researchgate.net/publication/3296132_What_you_Always_Wanted_to_Know_About_Datalog_And_Never_Dared_to_Ask)
32. [Datalog - CS294-260](https://inst.eecs.berkeley.edu/~cs294-260/sp24/2024-02-05-datalog)
33. [Seminaive Materialisation in DatalogMTL (arXiv 2208.07100)](https://arxiv.org/abs/2208.07100)
34. [Greedy Algorithms in Datalog - UCLA Computer Science Department](https://www.cs.ucla.edu/~zaniolo/papers/tplp01.pdf)
35. [Meta-circular evaluator - Wikipedia](https://en.wikipedia.org/wiki/Meta-circular_evaluator)
36. [4.1 The Metacircular Evaluator](https://sarabander.github.io/sicp/html/4_002e1.xhtml)
37. [Retrieval-Augmented Generation for Knowledge-Intensive NLP Tasks (arXiv 2005.11401)](https://arxiv.org/abs/2005.11401)
38. [Retrieval-Augmented Generation for Knowledge-Intensive NLP Tasks - Meta AI](https://ai.meta.com/research/publications/retrieval-augmented-generation-for-knowledge-intensive-nlp-tasks/)
39. [What is retrieval-augmented generation (RAG)? - IBM Research](https://research.ibm.com/blog/retrieval-augmented-generation-RAG)
40. [Retrieval-augmented generation - Wikipedia](https://en.wikipedia.org/wiki/Retrieval-augmented_generation)
41. [Retrieval-Augmented Generation: A Comprehensive Survey of Architectures, Enhancements, and Robustness Frontiers - arXiv](https://arxiv.org/html/2506.00054v1)
42. [Understanding RAG: 6 Steps of Retrieval Augmented Generation (RAG) - Acorn Labs](https://www.acorn.io/resources/learning-center/retrieval-augmented-generation/)
43. [System Design: Command and Query Responsibility Segregation (CQRS)](https://dev.to/karanpratapsingh/system-design-command-and-query-responsibility-segregation-cqrs-1kl1)
44. [CQRS - Martin Fowler](https://martinfowler.com/bliki/CQRS.html)
45. [Command Query Responsibility Segregation - Wikipedia](https://en.wikipedia.org/wiki/Command_Query_Responsibility_Segregation)
46. [CQRS Architecture: How It Works - Mandalchandan, Medium](https://medium.com/@90mandalchandan/cqrs-architecture-how-it-works-5f18a36886ea)
47. [Event Sourcing and CQRS - Event Store Blog - Kurrent.io](https://www.kurrent.io/blog/event-sourcing-and-cqrs)

### Further reading

- Chollet, F. (2019). On the Measure of Intelligence. arXiv preprint arXiv:1911.01547.
- Cox, M. T. (2005). Metacognition in computation: A selected research review. *Artificial Intelligence*, 169(2), 104-141.
- Ellis, K., et al. (2021). DreamCoder: Bootstrapping creative and robust program synthesis. *Proceedings of the ACM on Programming Languages*, 5(POPL), 1-33.
- Graham, P. (1993). *On Lisp: Advanced Techniques for Common Lisp*. Prentice Hall.
- Harnad, S. (1990). The Symbol Grounding Problem. *Physica D: Nonlinear Phenomena*, 42(1-3), 335-346.
- Meyer, B. (1992). Applying “design by contract”. *Computer*, 25(10), 40-51.
- Steele, G. L. (1990). *Common Lisp the Language*, 2nd Edition. Digital Press.
