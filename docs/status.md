# What is built

Crucible is described in full in [The Keystone Architecture](keystone-architecture.md). This page says how much of that description the code in this repository does today, in three groups: what works, what is started, and what is only designed.

## Works today

Each of these is in the [language guide](language-guide.md) with a program that a test runs.

- Reading source into data (lists, vectors, maps, atoms) with the file, line and column of every piece, and printing that data back as source.
- Checking a module before it runs: a name or a type that nothing defines, a name defined twice, `set` outside an action.
- Whole numbers, decimals, strings, `true` and `false`, lists, maps.
- Arithmetic, comparison and equality, as words (`add`, `lt`) and as operators (`+`, `<`), with overflow and division by zero reported.
- `let`, `if` with or without an else, `and`, `or`.
- `def` of any value.
- Functions: typed parameters and results, recursion, calling a function defined later, functions as values that keep the names around them.
- `pipe`.
- Flows: typed inputs and outputs, run with a map or called inside an expression.
- Types: records with typed members, read with a dot, and actions that give back a changed copy.
- Declared types enforced wherever one is written.
- Functions over lists (`map`, `filter`, `reduce`, `sort` and more), maps (`get`, `assoc`, `keys`) and strings (`split`, `join`, `str`).
- Code as data: `quote`, `get-definition`, `list-definitions`, taking code apart with the list functions, building it with `code` and `symbol`, and running it with `eval`.
- `trace-run`, which returns every call an expression made, with its arguments and result or error, as data.
- Goal Contracts: a signature, examples, constraints, properties tested on made-up inputs, and an objective; `check` reports on a candidate with the trace of each failure, and `choose` picks the cheapest candidate that passes.
- Errors that name the file, line and column, and never a crash: a broken program gets an error, and calls nested too deep are stopped.
- A trace of every call and its result (`-trace`, or `crucible.WithTrace`).
- A command, `cmd/crucible`, that runs a file, lists every mistake in one (`-check`), formats one (`-format`) and lists the built-in functions (`-builtins`).
- A program of several modules that use each other's definitions (`Interpreter.Read` and `RunProgram`), checked as a whole and run with one budget.
- A worker (`crucible -worker`, package `worker`) that runs, checks and formats programs for a host over a pipe, in a process that ends itself at a limit of memory or time.
- A budget for a run: a limit of steps and of memory, the same on every run, that code under test cannot catch (`crucible.WithBudget`).
- Every mistake of a text at once, without running it (`crucible.Check`).
- Every built-in function describing itself, to Go (`crucible.Builtins`) and to a program (`describe`).
- Source read without losing comments or layout, changed one form at a time (`form.ReadFile`), and a formatter (`form.Format`).
- What a contract requires of its inputs (`:requires`), and made-up inputs for maps, keywords and declared types.

## Started, not finished

| What | Today |
|---|---|
| `subscribe` | Read and checked. Running it is an error, because there is no source of events yet. `TestKnownGaps` holds it and fails when it starts to work. |
| Modules | The path and alias are read. The modules of one program see all of each other's definitions; there is no `import` that takes only some, and no two modules may define the same name, so the path is still a label. |
| Introspection | A program can read, take apart, build and evaluate code. Of the paper's API, `get-definition` and `list-definitions` are there. `lookup-concept` (search by meaning), `get-symbol`, `list-codesets` and `is-subtype?` are not, and nothing can replace a definition, which the design does through transactions. |
| `trace-run` | Returns calls, arguments, results and errors. It does not yet record timing, or the values bound by `let`, and there is no `query` over a trace beyond the list functions. |
| Goal Contracts | Built as above. Missing: objectives other than `calls`, made-up inputs for inputs declared `any`, shrinking a failing input to a small one, and contracts that compose (one's output meeting the next one's inputs). |
| `int32` | Checked for range where declared. The value itself is held as 64 bits. |
| Types | A type's members are checked. `timestamp` and other types the paper uses are not there. |

### Choices made while rebuilding

The original documentation is lost, so where the old code and the paper did not settle something, a choice was made. Tony confirmed these on 2026-12-30, and changed one: a name with no type was accepted, and is now refused.

- **Types are required.** Every definition, `let` name, parameter, member, flow input and output, and contract input and output is written with its type, and a function with its return type: `(fn int64 [n:int64] (add n 1))`. A name with no type is refused before the program starts. `any` is written where every value is welcome. The paper's samples that left types off were an oversight.
- **An action is called through the record**: `(account.post-debit 30)`. The paper declares actions but never shows one being called.
- **Records never change.** `set` inside an action gives back a new record, and the caller decides what to do with it. This is what lets every version be kept: each record an action returns can be appended to a stream (NATS JetStream) or a versioned store as the next version, with the earlier ones still there to read, compare and go back to. That store is not built yet; it is the direction.
- **Two whole numbers divide to a whole number** (`(div 7 2)` is `3`). Write `2.0` for a decimal result.
- **A whole number is accepted where `float64` is declared.** Nothing else is converted.
- **A function's definition is annotated `:function`**, as in `(def inc:function (fn ...))`.
- **How a contract is written.** The paper gives the five sections and one line of each; the map of `:inputs`, `:output`, `:examples`, `:constraints`, `:properties` and `:objective` is modelled on `flow`. An example is a map of the inputs and the expected output by name.
- **Constraints are checked on the examples; properties on the examples and on made-up inputs.** The paper says properties are "used to generate test cases".
- **The made-up inputs are the same on every run**, so a check gives the same report twice.
- **The only objective is `(minimize calls)`**, the paper's `runtime_steps`.
- **`eval` sees definitions only**, not the names around the call, and cannot define anything. The paper keeps introspection read-only and sends changes through transactions.
- **`trace-run` catches a failure** and reports it in its result, so the program can analyze it.
- **A definition may take a built-in's name.** Otherwise every built-in added later could break a program that already used the name.
- **A flow ignores inputs it does not declare.** The first interpreter did, and a test written before the rebuild kept it.
- **A later binding in the same `let` may reuse a name.** Also kept from the first interpreter.

## Designed, not built

These are in the paper and have no code here yet.

| Part of the design | Chapter of the paper |
|---|---|
| Contracts that compose, and Muse writing them when it breaks a task down | 4 |
| Plans, traces and concepts as data | 5 |
| Interfaces, services, event streams and service discovery across machines | 6 |
| The rest of the Introspection API: search by meaning, CodeSets, subtypes | 7 |
| Macros that the system writes for itself | 8 |
| The Knowledge Base: facts, rules, transactions, reactive reasoning | 9 |
| RuleSets and CodeSets as branches that a search can try and discard | 9, 10 |
| The problem-solving loop: plan, branch, generate, test and trace, repair | 10 |
| Muse, the neural side that proposes plans and candidates | 3, 10 |
| The Experience Library of solved problems | 11 |
| Events, projections and time-travel queries around the Account type (the type and its actions run today) | 12 |
| Metrics and reasoning-driven alerts | 13 |
| Templates and the transpiler to Go | 14 |

## A sensible order to build in

This is a suggestion, not a plan anyone has agreed to.

1. CodeSets as branches: define a candidate in a scratch set, check it against a contract, keep or discard it. This is the step that lets a checked candidate replace a definition.
2. Contracts that compose.
3. The repair loop in Crucible itself: given a contract and a way to propose candidates, propose, check, hand the failure's trace back, repeat. With a stand-in proposer this can be built and tested before Muse exists.
4. The Knowledge Base.
5. Muse as the proposer.
