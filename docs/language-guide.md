# Crucible language guide

This guide covers the Crucible language as the interpreter in this repository runs it. Every program on this page is run by `TestGuide` in `crucible_test.go`, which compares it with the `; =>` line at its end, so what you read here works.

The larger design (Goal Contracts, the Knowledge Base, macros, the synthesis loop) is in [The Keystone Architecture](keystone-architecture.md). What of it is built is in [What is built](status.md).

## A first program

```lisp
(module demo)
(run (add 1 2))
; => 3
```

A program is one `module` line followed by statements. Everything is written as a list in parentheses with the operation first. A comment starts with `;` and runs to the end of the line. Commas count as spaces.

## Running a program

From the command line:

```
go run ./cmd/crucible examples/hello.cru
go run ./cmd/crucible -trace examples/factorial.cru
echo '(module demo) (run (add 1 2))' | go run ./cmd/crucible -
```

`-trace` prints every call and its result, indented by depth, to standard error. The other flags:

| Flag | Does |
|---|---|
| `-check` | Lists every mistake in the program, one to a line, without running it. |
| `-format` | Prints the program in the standard layout, comments kept, without running it. |
| `-steps n`, `-cells n` | Stops the run when it passes a limit (see *Limits on a run*). |
| `-builtins` | Lists every function a program starts with, with what it takes and gives. |
| `-worker` | Answers requests on standard input, for a host program. See *A worker for another program*. |

From Go:

```go
out, err := crucible.Run(ctx, "demo.cru", source)   // the printed result

in := crucible.New(crucible.WithTrace(os.Stderr))   // keeps definitions between modules
v, err := in.Run(ctx, "demo.cru", source)           // a value.Value
```

A mistake in a program comes back as an error that names the file, line and column, such as `ledger.cru:3:13: nope is not defined`. Names and types that nothing defines are reported before any of the program runs.

### Every mistake at once

`Run` stops at the first mistake. An editor wants them all:

```go
for _, p := range crucible.Check("demo.cru", source) {
    fmt.Println(p.Line, p.Col, p.Message)
}
```

`Check` runs nothing. It reports each statement that is not written correctly and each name and type that nothing defines, in the order they stand in the text. A text that cannot be read at all, such as one with a string never closed, gives that one problem.

### Limits on a run

A program that someone else wrote, or a model, is run with a budget:

```go
in := crucible.New(crucible.WithBudget(crucible.Budget{Steps: 100000, Cells: 1000000}))
v, err := in.Run(ctx, "candidate.cru", source)
used := in.Used()   // the steps and cells the run took
```

A **step** is one call of a function, a built-in, a flow, a type or an action; `map`, `filter` and `reduce` take one for each item. A **cell** is one item of a list, one entry of a map, one member of a record, or 64 bytes of a string, counted when the run makes it and never given back. So the same program uses the same steps and cells on every run, whatever the machine is doing.

A run that passes a limit stops with an error that says which and where: `candidate.cru:4:12: the run passed its limit of 100000 steps`. Neither `trace-run` nor `check` turns that error into a result, so code under test cannot outlast its budget by wrapping itself. A context that is cancelled stops a run the same way. Calls nested more than 5,000 deep are an ordinary error with or without a budget.

### Text that keeps its comments

`form.Read` gives the forms and forgets the rest. A tool that changes a file a person wrote uses `form.ReadFile`, which also knows where each form and each comment stands:

```go
f, _ := form.ReadFile("demo.cru", source)
call := f.At(12, 8)                              // the innermost form at line 12, column 8
f2, _ := f.Replace(call, "(mul w h)")            // a new File; only that form's text differs
f3, _ := f2.InsertAfter(f2.Form(1), "(def rate:float64 0.05)")
text := f3.String()
```

`Replace`, `InsertAfter`, `InsertBefore` and `Remove` each give a new `File` and leave every comment, blank line and choice of layout elsewhere as it was. `Form(2, 0)` finds a form by its place (the first form inside the third top-level one), which stays good from one `File` to the next where a pointer does not, and `Path` gives a form's place.

`form.Format(name, source)` is the standard layout: a form that fits in 100 columns on one line, a longer one broken after its head with each argument two spaces in, the names of a `let` and the keys of a map one to a line, blank lines kept (one at most), every comment kept. Only spaces and line breaks change, and formatting twice changes nothing more.

### A program of several modules

A program may be several modules, each its own text. Every module can use what any other defines, whatever their order, and a name may be defined only once in the whole program.

```go
in := crucible.New(crucible.WithBudget(crucible.Budget{Steps: 1_000_000}))
p := in.Read([]crucible.Source{
    {Name: "shapes.cru", Text: shapes},
    {Name: "util.cru", Text: util},
})
for _, problem := range p.Problems {       // every mistake, nothing run
    fmt.Println(problem)                   // util.cru:2:1: same is already defined in shapes.cru, line 4
}
v, err := in.RunProgram(ctx, p, "(area 2 3)")
```

`Read` checks all of them and runs nothing. `p.Definitions` lists what the program defines, with the file and line of each. `RunProgram` runs the modules in the order given as one run with one budget. Its last argument is one more expression, evaluated after everything else, whose value comes back: that is how a host calls a function of the program. Leave it empty for the value of the last `run`.

The modules run in order, so a definition whose value is worked out when it is defined, such as `(def total:int64 (sum prices))`, can call only what its own module or an earlier one defines. A function's body is not run until it is called, so functions may call each other freely.

### A worker for another program

A host that runs code it does not trust should not run it in its own process. `crucible -worker` answers requests on standard input, one line of JSON each, with one line of JSON each on standard output, until the input ends. The host can then limit the process and end it.

```
crucible -worker -memory 268435456 -timeout 10s
```

The first line it writes is `{"crucible":1}`, the version of this protocol. Then, for each request:

| `op` | The request also holds | The answer holds |
|---|---|---|
| `run` | `sources` (each `{name, text}`), and if wanted `call`, `steps`, `cells`, `trace` | `problems` and no run, or `ran` with `value` or `error`, and `steps`, `cells`, `trace` |
| `check` | `sources` | `problems` and `definitions` |
| `format` | `sources` | `formatted`, each source in the standard layout |
| `builtins` | nothing | `builtins`, each with its summary, signature and parameters |

```
{"id":"1","op":"run","sources":[{"name":"m.cru","text":"(module m) (def inc:function (fn int64 [x:int64] (add x 1)))"}],"call":"(inc 41)","steps":100000}
{"id":"1","definitions":[{"name":"inc","type":"function","file":"m.cru","line":1,"col":12}],"ran":true,"value":"42","steps":2}
```

Every request gets a new interpreter, so none sees what another defined. `id` comes back as it was sent. `trace` is the most bytes of trace wanted; what is beyond is dropped and `truncated` is set. An `error` has `file`, `line`, `col` and `message`, and `halted` beside it says the run was stopped at a limit of its budget or its time rather than by a mistake of its own. A line that is not a request is answered with `refused`.

`-memory` ends the process, with exit code 3, when its heap passes that many bytes, and `-timeout` stops a request that takes longer and ends the process if it does not stop. A host starts a new worker after that. The Go package behind it is `worker`, whose `Serve` and `Do` a host written in Go may call instead.

## Statements

There are three, and they appear only at the top level.

| Statement | Does |
|---|---|
| `(def name:type value)` | Names a value for the whole module. |
| `(run expression)` | Evaluates an expression. The program's result is the value of its last `run`. |
| `(subscribe source handler options)` | Read and checked, but cannot run yet. See [What is built](status.md). |

The module line is `(module path)` or `(module path alias)`. The path may have dots. Modules do not import each other yet, so the path is a label for now.

## Values

| Value | Written | Type |
|---|---|---|
| Whole number | `42`, `-5` | `int64` |
| Decimal | `2.5`, `-0.5` | `float64` |
| String | `"hello"`, with `\"`, `\\`, `\n`, `\t` | `string` |
| True or false | `true`, `false` | `bool` |
| Key | `:name` | `keyword` |
| List | `[1 2 3]` | `list` |
| Map | `{ :name "Tony" :age 50 }` | `map` |
| Record | `(Point 1 2)`, of a type you declare | the type's name |
| Function, flow, type, contract | made by `fn`, `flow`, `type`, `contract` | `function`, `flow`, `type`, `contract` |
| Code | given by `get-definition` | `form` |
| Nothing | an `if` with no else whose condition was false | prints as `nil` |

A name is made of letters, digits and `_ + - * / < > = ! ?`, and does not start with a digit. A dot reads inside a value: `point.x`, `result.total`, `m.a.b`.

Values never change. Anything that looks like a change gives back a new value.

## Types

A name can carry a type after a colon: `n:int64`. Every name is given one: a definition, a name bound by `let`, a parameter, a member, an input and an output. A name with no type is refused before the program starts, and the type is enforced when the value arrives. `any` is the type to write where every value is welcome.

```lisp
(module demo)
(run (let [a:string 2] a))
; => error: a is declared string, and was given 2 (int64)
```

The types are `int64`, `int32` (a whole number that fits in 32 bits), `float64`, `string`, `bool`, `list`, `list[type]`, `map`, `keyword`, `function`, `flow`, `type`, `contract`, `form`, `any`, and every type you declare. A whole number is accepted where `float64` is declared and becomes a decimal. Nothing else is converted.

## Built-in functions

| Function | Operator | Does |
|---|---|---|
| `add`, `sub`, `mul` | `+`, `-`, `*` | Arithmetic on two numbers. Two whole numbers give a whole number; a decimal on either side gives a decimal. |
| `div` | `/` | Divides. Two whole numbers give a whole number, rounded toward zero. |
| `mod` | | The remainder of dividing two whole numbers. |
| `sqrt` | | Square root, always a decimal. |
| `gt`, `lt`, `ge`, `le` | `>`, `<`, `>=`, `<=` | Compares two numbers or two strings. |
| `eq`, `ne` | `=`, `!=` | Whether two values are the same. Lists, maps and records compare by content. |
| `not` | | Turns `true` into `false` and back. |
| `int`, `float` | | Makes a whole number or a decimal from a number or a string. `int` drops the fraction. |
| `error` | | Stops the program with a message. |

An operator and its word are the same function. A result that does not fit in 64 bits, a division by zero and the square root of a negative number are errors.

```lisp
(module demo)
(run (+ 1 (* 2 (- 9 (/ 8 2)))))
; => 11
```

`and` and `or` take any number of conditions and stop at the first one that settles the answer.

```lisp
(module demo)
(run (or (gt 2 1) (error "never reached")))
; => true
```

A definition may take a built-in's name, and then the module uses its own.

## Naming things: `let`

`let` names values for the length of one expression. A later binding can use an earlier one.

```lisp
(module demo)
(run (let [a:int64 (add 1 1)
           b:int64 (mul a 3)]
       (sub b a)))
; => 4
```

## Choosing: `if`

```lisp
(module demo)
(run (if (gt (add 1 2) 2) "big" "small"))
; => big
```

The condition must be `true` or `false`. The else branch is optional; without it a false condition gives `nil`.

## Definitions: `def`

```lisp
(module demo)
(def rate:float64 0.5)
(def base:int64 (add 40 2))
(run (mul base rate))
; => 21.000000
```

Definitions are made in order, once each. A name can be defined once. A definition may take a built-in's name, and from then on the name means the definition.

## Functions: `fn`

`(fn returnType [parameters] body)`. The return type comes first and every parameter has a type. A return type with a type inside it is written as it is everywhere else: `(fn list [int64] [l:list[int64]] (sort l))`.

```lisp
(module demo)
(def fact:function
  (fn int64 [n:int64]
    (if (<= n 1)
      1
      (* n (fact (- n 1))))))
(run (fact 10))
; => 3628800
```

A function may call one defined further down the file. A function is a value: it can be passed, returned, and it keeps the names that were around it when it was made.

```lisp
(module demo)
(def adder:function (fn function [n:int64] (fn int64 [m:int64] (add n m))))
(run (let [add5:function (adder 5)] (add5 2)))
; => 7
```

Calls nested more than 5,000 deep are stopped with an error, so a function that calls itself without end cannot crash the interpreter.

## Chaining: `pipe`

`pipe` passes a value through functions in turn. Each step takes one argument.

```lisp
(module demo)
(def double:function (fn int64 [n:int64] (mul n 2)))
(run (pipe 5 double double sqrt))
; => 4.472136
```

## Flows

A flow is a named computation with declared inputs and outputs. It is the unit Crucible is meant to build programs from.

```lisp
(module demo)
(def hyp:flow (flow {
  :inputs  [a:int64 b:int64]
  :graph   (sqrt (add (mul a a) (mul b b)))
  :outputs [:c:float64 (:graph)] }))
(run hyp { :a 3 :b 4 })
; => { :c 5.000000 }
```

- `:inputs` lists the names and types the flow takes.
- `:graph` is the expression that does the work. It can use the inputs.
- `:outputs` lists named results, in the order they are returned. `(:graph)` is the value the graph produced. An output can be any expression over the inputs and the graph.

A flow is run with a map of its inputs and gives back a map of its outputs. An input the flow does not declare is ignored. A flow can also be called inside an expression, and its outputs read with a dot:

```lisp
(module demo)
(def stats:flow (flow {
  :inputs  [a:float64 b:float64]
  :graph   (add a b)
  :outputs [:sum:float64 (:graph) :mean:float64 (div (:graph) 2)] }))
(run (let [s:map (stats { :a 3 :b 4 })] s.mean))
; => 3.500000
```

## Types and actions

`type` declares a record: named members, and optionally actions.

```lisp
(module demo)
(def Point:type (type [x:int32 y:int32]))
(run (let [p:Point (Point 3 4)] (add p.x p.y)))
; => 7
```

Calling the type makes a record from its members in order. A record prints as the call that makes it.

An action is an operation on a record. Inside it, `.name` reads a member of the record it runs on, and `(set .name value)` gives back a copy of the record with that member replaced. This is the `Account` type from chapter 12 of the paper:

```lisp
(module bank)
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

(run (let [opened:Account  (Account "a1" "Tony" 100)
           debited:Account (opened.post-debit 30)
           closing:Account (debited.post-credit 5.5)]
       [opened.balance closing.balance]))
; => [100.000000 75.500000]
```

An action is called through the record, `(account.post-debit 30)`. The record it ran on is untouched, which is what lets a history of states be kept.

```lisp
(module bank)
(def Account:type
  (type [id:string balance:float64]
    (action post-debit [amount:float64]
      (if (>= .balance amount)
        (set .balance (- .balance amount))
        (error "Insufficient funds.")))))
(run (let [a:Account (Account "a1" 10)] (a.post-debit 30)))
; => error: Insufficient funds.
```

## Lists, maps and strings

Nothing here changes what it is given. Each function gives back a new value.

| On lists | Does |
|---|---|
| `first`, `last`, `rest` | The first item, the last, and the list without its first. |
| `nth` | The item at a position, counted from 0. |
| `append` | The list with items added at its end. |
| `concat` | Several lists as one (or several strings as one). |
| `reverse`, `sort` | `sort` orders numbers or strings, smallest first. |
| `range` | The whole numbers from the first up to, not including, the second. |
| `len`, `empty?`, `contains?` | |
| `map` | `(map f list)`: `f` of each item. |
| `filter` | `(filter f list)`: the items for which `f` gives `true`. |
| `reduce` | `(reduce f start list)`: `f` of the running result and each item. |
| `apply` | `(apply f list)`: `f` called with the items as its arguments. |

```lisp
(module demo)
(def square:function (fn int64 [n:int64] (mul n n)))
(def odd?:function (fn bool [n:int64] (eq (mod n 2) 1)))
(run (reduce add 0 (map square (filter odd? (range 1 6)))))
; => 35
```

| On maps | Does |
|---|---|
| `get` | `(get m :key)`, or `(get m :key fallback)` for when the key is missing. Also reads a member of a record. |
| `assoc`, `dissoc` | The map with keys added or replaced, or with one removed. |
| `keys`, `vals`, `has?` | |

```lisp
(module demo)
(run (let [m:map { :name "Tony" }
           n:map (assoc m :city "Dallas")]
       [m (keys n) (get n :age 0)]))
; => [{ :name "Tony" } [:name :city] 0]
```

| On strings | Does |
|---|---|
| `str` | Writes its arguments one after another as a string. |
| `concat`, `len`, `contains?` | |
| `split`, `join` | `(split "a,b" ",")` and `(join list ", ")`. |
| `upper`, `lower`, `trim`, `replace` | |
| `starts-with?`, `ends-with?` | |

```lisp
(module demo)
(run (str "total: " (join (map upper (split "a,b,c" ",")) "+")))
; => total: A+B+C
```

## Code as data

A program is read into lists, vectors, maps and atoms before anything else happens to it, and a running program can hold that same data as a value. This is the footing for the Introspection API and the macros in the design.

`quote` gives a piece of code without evaluating it. `get-definition` gives the code of a definition, and `list-definitions` the names a program has defined.

```lisp
(module demo)
(def area:flow (flow { :inputs [w:int64 h:int64] :graph (mul w h) :outputs [:area:int64 (:graph)] }))
(run (get-definition "area"))
; => (def area:flow (flow { :inputs [w:int64 h:int64] :graph (mul w h) :outputs [:area:int64 (:graph)] }))
```

Code that is a list is taken apart with the list functions: `first`, `rest`, `nth`, `len`, `append`, `concat`, `reverse`, `map`, `filter`. What comes out is code where it is a name or a list, and a plain value where it is a number, a string or a key.

| Function | Does |
|---|---|
| `kind` | What a piece of code is: `"list"`, `"vector"`, `"map"`, `"symbol"`, `"keyword"`, `"int"`, `"float"`, `"string"`, `"bool"`. |
| `name`, `declared-type` | The text of a name, and the type written after its colon. |
| `symbol` | Makes a name: `(symbol "n" "int64")` is `n:int64`. |
| `code`, `code-vector` | Builds a list or a vector of code from values: `(code (quote add) 1 2)` is `(add 1 2)`. |
| `type-of` | The name of any value's type. |
| `eval` | The value of a piece of code as an expression. |

This program reads a function's definition, builds a variant of it that adds instead of multiplying, and runs the variant:

```lisp
(module demo)
(def area:function (fn int64 [w:int64 h:int64] (mul w h)))
(run (let [definition:form (get-definition "area")
           function:form   (nth definition 2)
           body:form       (nth function 3)
           variant:form    (code (quote fn) (nth function 1) (nth function 2)
                                 (concat (code (quote add)) (rest body)))]
       [variant ((eval variant) 3 4)]))
; => [(fn int64 [w:int64 h:int64] (add w h)) 7]
```

`eval` sees the program's definitions and none of the names around the call, and it cannot define anything. The original `area` is untouched. Changing a definition is meant to go through a transaction, which is not built yet.

### What a function takes and gives: `describe`

Every function a program starts with says what it does. `(describe f)` gives that as a map, for a built-in, a function or flow of the program, a type or a contract. A string names a definition or a built-in.

```lisp
(module demo)
(def area:function (fn int64 [w:int64 h:int64] (mul w h)))
(run [(get (describe nth) :signature)
      (get (describe nth) :summary)
      (get (describe area) :signature)])
; => ["(nth list:list index:int64) -> any" "The item at index, counting from 0." "(area w:int64 h:int64) -> int64"]
```

The map has `:name`, `:aliases` (`+` for `add`), `:summary`, `:params` (each with `:name`, `:type` and `:optional`), `:more` (whether the last parameter repeats), `:result` and `:signature`. From Go, `crucible.Builtins()` lists the same descriptions for every built-in, sorted by name: it is what an editor completes from and what a model is shown.

## Traces as data: `trace-run`

`(trace-run expression)` evaluates an expression and gives back a map of what happened: `:ok`, `:result`, `:error`, and `:steps`, one step for each call in the order they finished. A step has `:call`, `:args`, `:depth`, `:ok`, `:result` and `:error`.

A failure inside `trace-run` does not stop the program. It is reported in the map, so a program can run something that may fail and then look for where it failed, with the ordinary list functions:

```lisp
(module demo)
(def share:function (fn int64 [total:int64 people:int64] (div total people)))
(run (let [t:map       (trace-run (add (share 10 2) (share 10 0)))
           failed:list (filter (fn bool [step:map] (not step.ok)) t.steps)]
       [t.ok (map (fn list [step:map] [step.call step.args]) failed)]))
; => [false [["div" [10 0]] ["share" [10 0]]]]
```

The innermost failing step comes first: `div` was given `10` and `0`, by `share`.

## Goal Contracts

A contract is the definition of "done" for one piece of work, written before any solution exists. It follows the five sections of the paper's Table 2. This is the paper's `sort-list` contract:

```lisp
(module demo)
(def sorted:contract (contract {
  :inputs      [input:list[int64]]
  :output      output:list[int64]
  :examples    [{ :input [3 1 2] :output [1 2 3] }
                { :input []      :output [] }]
  :constraints [(eq (len output) (len input))]
  :properties  [(eq output (sort input))]
  :objective   (minimize calls) }))

(def candidate:function (fn list [int64] [l:list[int64]] (sort l)))
(run (check sorted candidate))
; => { :ok true :examples 2 :generated 25 :skipped 0 :failed 0 :calls 4 :failures [] }
```

| Section | Holds |
|---|---|
| `:inputs`, `:output` | The signature: the names and types a solution takes, and the name and type of what it gives. Required. |
| `:examples` | Maps of inputs and the expected output. Checked when the contract is made, so an example that does not fit the signature is refused. |
| `:constraints` | Conditions over the inputs and the output that must be `true` on every example. |
| `:properties` | Conditions that must be `true` for any input. They are tested on the examples and on 25 made-up inputs, the same ones on every run. |
| `:objective` | `(minimize calls)`: among candidates that pass, prefer the one that makes the fewest calls. |

`(check contract candidate)` runs a candidate, which is a function or a flow, and reports. Each failed case comes with its inputs, its output, why it failed, and the trace of the run:

```lisp
(module demo)
(def sorted:contract (contract {
  :inputs      [input:list[int64]]
  :output      output:list[int64]
  :examples    [{ :input [3 1 2] :output [1 2 3] }]
  :constraints [(eq (len output) (len input))]
  :properties  [(eq output (sort input))] }))

(def lazy:function (fn list [int64] [l:list[int64]] (rest l)))
(run (let [report:map (check sorted lazy)
           worst:map  (first report.failures)]
       [report.ok worst.case worst.output worst.why]))
; => [false "example 1" [1 2] ["expected [1 2 3], got [1 2]" "(eq (len output) (len input)) is false" "(eq output (sort input)) is false"]]
```

Made-up inputs catch a candidate that only knows the examples. Inputs can be made up for `int64`, `int32`, `float64`, `bool`, `string`, `keyword`, `map` (a few of the keys `:a` to `:d`, each with a whole number or a string), a declared type (each member by its own type), and lists of any of those. A contract with an input of another type, such as `any` or `function`, is checked on its examples alone, and `:generated` in the report says how many were used. The made-up inputs are the same on every run.

`(choose contract candidates)` checks a list of candidates and gives the place of the one that passes with the lowest cost:

```lisp
(module demo)
(def sorted:contract (contract {
  :inputs     [input:list[int64]]
  :output     output:list[int64]
  :examples   [{ :input [3 1 2] :output [1 2 3] }]
  :properties [(eq output (sort input))]
  :objective  (minimize calls) }))

(def wrong:function      (fn list [int64] [l:list[int64]] l))
(def roundabout:function (fn list [int64] [l:list[int64]] (sort (reverse (reverse l)))))
(def direct:function     (fn list [int64] [l:list[int64]] (sort l)))
(run (let [choice:map (choose sorted [wrong roundabout direct])]
       [choice.ok choice.index choice.calls]))
; => [true 2 2]
```

A contract can say what it accepts. `:requires` holds conditions over the inputs alone. An example that breaks one is a mistake in the contract, reported where it is defined, and a made-up input that breaks one is thrown away and made again, so the candidate is never blamed for an input the contract rules out:

```lisp
(module demo)
(def root:contract (contract {
  :inputs     [n:float64]
  :output     r:float64
  :requires   [(ge n 0.0)]
  :examples   [{ :n 4.0 :r 2.0 }]
  :properties [(lt (sub (mul r r) n) 0.001)
               (gt (sub (mul r r) n) -0.001)] }))
(run (check root sqrt))
; => { :ok true :examples 1 :generated 25 :skipped 0 :failed 0 :calls 1 :failures [] }
```

An input is made again up to twenty times. `:skipped` counts the ones that still met no requirement: when it is not 0, the properties were tried on fewer inputs than the 25 wanted, and the requirements are worth a look.

A contract, a check and a trace are the verify half of the loop the paper describes: something proposes a candidate, `check` says whether it is done, and a failure's trace says where to look. The proposing half, Muse, is not built.

## More examples

The `examples/` folder has complete programs. Each starts with the result it prints, and a test runs them all.
