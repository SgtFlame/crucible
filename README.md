# Crucible

Crucible is the System 2 half of the Keystone architecture: a small Lisp-like language in which programs are data, built so that a program proposed by a model (Muse) can be checked, run, traced and repaired before anything trusts it. [The paper](docs/keystone-architecture.md) has the whole design. This repository is its interpreter, written in Go with no dependencies.

```lisp
(module demo)

(def hyp:flow (flow {
  :inputs  [a:int64 b:int64]
  :graph   (sqrt (add (mul a a) (mul b b)))
  :outputs [:c:float64 (:graph)] }))

(run hyp { :a 3 :b 4 })      ; => { :c 5.000000 }
```

## Try it

```
go run ./cmd/crucible examples/account.cru
go run ./cmd/crucible -trace examples/factorial.cru
go test ./...
```

From Go, `crucible.Run(ctx, name, source)` returns the printed result, and `crucible.New()` gives an interpreter that keeps definitions between modules. For a program that is embedded in another: `crucible.WithBudget` limits a run, `crucible.Check` lists every mistake of a text without running it, `crucible.Builtins` describes every built-in function, and `form.ReadFile` and `form.Format` change and lay out source without losing its comments.

## Documentation

- [Language guide](docs/language-guide.md): the language as it runs today. A test runs every program in it.
- [What is built](docs/status.md): what works, what is started, what is only designed, and the choices made while rebuilding that are worth confirming.
- [The Keystone Architecture](docs/keystone-architecture.md): the paper. Why the system is designed as it is, and what it is designed to do.
- `examples/`: complete programs, each starting with the result it prints.

## Layout

Each package uses only the ones above it.

| Package | Holds |
|---|---|
| `form` | Source as data: the reader that turns text into lists, vectors, maps and atoms with their positions, and the printer that turns them back. `File` keeps comments and layout and changes one form at a time; `Format` is the standard layout. |
| `ast` | The meaning of forms: a module of statements and expressions, and the errors for a `let`, `flow` or `type` that is not shaped right. |
| `value` | What a program computes with: numbers, strings, lists, maps, records, code. |
| `builtins` | The functions every program starts with. A built-in is a plain Go function over values. |
| `interp` | The check that runs before a program (undefined names and types), the evaluator, flows, types and actions, type enforcement, tracing, the budget of a run, contracts. |
| `crucible` (the root) | `Run`, `Interpreter`, `Check` and `Builtins`, the entry points. |
| `cmd/crucible` | The command that runs, checks and formats a file. |

To add a built-in function, write it in `builtins/`, list it in `All`, and describe it in `builtins/docs.go`: a test fails for one with no description. To add a special form, give it a node in `ast/ast.go`, read it in `ast/analyze.go`, check it in `interp/check.go` and evaluate it in `interp/interp.go`.

## Tests

- `conformance_test.go` describes the language from outside: programs that must run with their results, programs that must be refused, and the known gaps. It was written against the first interpreter before the code was rearranged, and goes only through `crucible.Run`.
- `crucible_test.go` runs every program in the language guide and in `examples/`.
- Each package has its own tests, and `form`, `ast` and the root have fuzz tests (`go test -fuzz FuzzRun .`) that look for any input that makes the interpreter panic.

## Names

| Name | What it is |
|---|---|
| Keystone | the architecture that joins the two engines |
| Muse | the neural ideation engine (System 1) |
| Crucible | the symbolic synthesis engine and its language (System 2) |

## License

Copyright 2026 Tony Richards. Crucible, its documentation included, is licensed under the [Apache License, Version 2.0](LICENSE).
