package crucible

import (
	"context"
	"testing"
)

// These tests describe the language from outside: a program goes in, a
// printed result or an error comes out. They know nothing about the packages
// behind Run, so they hold across any rearrangement of the interpreter.
//
// The examples of docs/language-guide.md are all here. When one changes,
// change the guide with it.

const flowSq = `(def sq:flow (flow { :inputs [n:int64] :graph (mul n n) :outputs [:result:int64 (:graph)] }))`

var runs = []struct{ name, src, want string }{
	// Modules, comments and layout.
	{"call a built-in", `(module demo) (run (add 1 2))`, "3"},
	{"module path and alias", `(module com.example.demo d) (run (mul 3 4))`, "12"},
	{"dotted module path", `(module a.b) (run (add 1 2))`, "3"},
	{"comment and nesting", "(module demo) ; a comment\n(run (add (mul 2 3) (sub 9 4)))", "11"},
	{"trailing comment", `(module demo) (run (add 1 2)) ; trailing`, "3"},
	{"a call over several lines", "(module demo)\n; only a comment\n(run (add\n  1\n  2))", "3"},
	{"a module with nothing to run", `(module demo)`, "nil"},
	{"last run wins", `(module demo) (run (add 1 2)) (run (mul 2 5))`, "10"},

	// Arithmetic and comparison.
	{"sub below zero", `(module demo) (run (sub 3 5))`, "-2"},
	{"mul by zero", `(module demo) (run (mul 0 5))`, "0"},
	{"past 32 bits", `(module demo) (run (add 2147483647 1))`, "2147483648"},
	{"sqrt gives a decimal", `(module demo) (run (sqrt 16))`, "4.000000"},
	{"sqrt of a non-square", `(module demo) (run (sqrt 2))`, "1.414214"},
	{"sqrt of zero", `(module demo) (run (sqrt 0))`, "0.000000"},
	{"greater", `(module demo) (run (gt 5 3))`, "true"},
	{"not greater when equal", `(module demo) (run (gt 2 2))`, "false"},

	// let.
	{"let", `(module demo) (run (let [a:int64 2 b:int64 3] (mul a b)))`, "6"},
	{"let sees earlier bindings", `(module demo) (run (let [a:int64 (add 1 1) b:int64 (mul a 3)] (sub b a)))`, "4"},
	{"nested let", `(module demo) (run (let [a:int64 2] (let [b:int64 (add a 1)] (mul a b))))`, "6"},
	{"inner let shadows outer", `(module demo) (run (let [a:int64 1] (let [a:int64 2] a)))`, "2"},
	{"later binding replaces earlier", `(module demo) (run (let [a:int64 1 a:int64 2] a))`, "2"},
	{"let with no bindings", `(module demo) (run (let [] (add 1 2)))`, "3"},
	{"string through let", `(module demo) (run (let [s:string "hello"] s))`, "hello"},
	{"string with a space", `(module demo) (run (let [s:string "a b"] s))`, "a b"},

	// if.
	{"if", `(module demo) (run (if (gt 3 2) "yes" "no"))`, "yes"},
	{"if with calls", `(module demo) (run (if (gt (add 1 2) 2) (mul 2 2) (mul 3 3)))`, "4"},
	{"nested if", `(module demo) (run (if (gt 2 1) (if (gt 1 2) 1 2) 3))`, "2"},
	{"if inside let", `(module demo) (run (let [a:int64 2] (if (gt a 1) (add a 1) (sub a 1))))`, "3"},
	{"let inside if", `(module demo) (run (if (gt 1 2) 1 (let [z:int64 9] z)))`, "9"},

	// def.
	{"def from a call", `(module demo) (def x:int64 (add 1 2)) (run (add x 5))`, "8"},
	{"def read through let", `(module demo) (def x:int64 (add 1 2)) (run (let [y:int64 x] (add y 5)))`, "8"},

	// Flows.
	{"flow", `(module demo) ` + flowSq + ` (run sq { :n 7 })`, "{ :result 49 }"},
	{"flow run twice", `(module demo) ` + flowSq + ` (run sq { :n 3 }) (run sq { :n 4 })`, "{ :result 16 }"},
	{"flow ignores an extra input", `(module demo) ` + flowSq + ` (run sq { :n 3 :m 4 })`, "{ :result 9 }"},
	{"flow with two inputs and a let", `(module demo)
(def hyp:flow (flow {
  :inputs [a:int64 b:int64]
  :graph (let [aa:int64 (mul a a) bb:int64 (mul b b)] (sqrt (add aa bb)))
  :outputs [:c:float64 (:graph)] }))
(run hyp { :a 3 :b 4 })`, "{ :c 5.000000 }"},
	{"flow with two outputs", `(module demo)
(def area:flow (flow { :inputs [w:int64 h:int64] :graph (mul w h) :outputs [:area:int64 (:graph) :again:int64 (:graph)] }))
(run area { :w 3 :h 4 })`, "{ :area 12 :again 12 }"},
	{"flow output from its own expression", `(module demo)
(def f:flow (flow { :inputs [n:int64] :graph (mul n n) :outputs [:a:int64 (:graph) :b:int64 (add n 1)] }))
(run f { :n 3 })`, "{ :a 9 :b 4 }"},
	{"flow output straight from an input", `(module demo)
(def f:flow (flow { :inputs [n:int64] :graph (mul n n) :outputs [:a:int64 n] }))
(run f { :n 3 })`, "{ :a 3 }"},
	{"flow graph reads a def", `(module demo) (def k:int64 (add 1 1))
(def f:flow (flow { :inputs [n:int64] :graph (mul n k) :outputs [:result:int64 (:graph)] }))
(run f { :n 3 })`, "{ :result 6 }"},

	// Types.
	{"type declaration", `(module demo) (def Point:type (type [x:int32 y:int32])) (run (add 1 1))`, "2"},
	{"make a value of a type and read a member", `(module demo) (def Point:type (type [x:int32 y:int32]))
(run (let [p:Point (Point 1 2)] p.x))`, "1"},
	{"read the other member", `(module demo) (def Point:type (type [x:int32 y:int32]))
(run (let [p:Point (Point 1 2)] (add p.x p.y)))`, "3"},

	// Introspection.
	{"get-definition", `(module demo) (def x:int64 10) (run (get-definition "x"))`, "(def x:int64 10)"},

	// What the first interpreter could not do. Each of these was in gaps or
	// wrong before the interpreter was rearranged.
	{"def holding a plain number", `(module demo) (def x:int64 10) (run (add x 5))`, "15"},
	{"call a defined function", `(module demo) (def inc:function (fn int64 [n:int64] (add n 1))) (run (inc 41))`, "42"},
	{"if with no else, condition false", `(module demo) (run (if (gt 1 2) "yes"))`, "nil"},
	{"if with no else, condition true", `(module demo) (run (if (gt 2 1) "yes"))`, "yes"},
	{"pipe", `(module demo) (def inc:function (fn int64 [n:int64] (add n 1))) (run (pipe 1 inc inc))`, "3"},
	{"pipe through a function written in place", `(module demo) (run (pipe 3 (fn any [n:int64] (mul n n)) sqrt))`, "3.000000"},
	{"pipe with no steps", `(module demo) (run (pipe 7))`, "7"},
	{"operators", `(module demo) (run (+ 1 (* 2 (- 9 (/ 8 2)))))`, "11"},
	{"less-than", `(module demo) (run (if (lt 3 2) 1 2))`, "2"},
	{"comparison operators", `(module demo) (run [(< 1 2) (> 1 2) (<= 2 2) (>= 1 2) (= 2 2) (!= 2 2)])`, "[true false true false true false]"},
	{"divide", `(module demo) (run (div 6 3))`, "2"},
	{"whole numbers divide to a whole number", `(module demo) (run (div 7 2))`, "3"},
	{"a decimal divides to a decimal", `(module demo) (run (div 7 2.0))`, "3.500000"},
	{"remainder", `(module demo) (run (mod 7 2))`, "1"},
	{"negative literal", `(module demo) (run (sub 1 -5))`, "6"},
	{"decimal literal", `(module demo) (run (sqrt 2.25))`, "1.500000"},
	{"true and false", `(module demo) (run (let [b:bool true] b))`, "true"},
	{"not", `(module demo) (run (not (gt 1 2)))`, "true"},
	{"and stops at the first false", `(module demo) (run (and (gt 1 2) (error "not reached")))`, "false"},
	{"or stops at the first true", `(module demo) (run (or (gt 2 1) (error "not reached")))`, "true"},
	{"whole and decimal numbers mix", `(module demo) (run (add (sqrt 9) 1))`, "4.000000"},
	{"strings compare", `(module demo) (run (gt "b" "a"))`, "true"},
	{"strings are equal by content", `(module demo) (run (eq "a" "a"))`, "true"},
	{"concat and len", `(module demo) (run (len (concat "ab" "cd")))`, "4"},
	{"flow argument from a call", `(module demo) ` + flowSq + ` (run sq { :n (add 2 3) })`, "{ :result 25 }"},
	{"flow argument from a def", `(module demo) (def k:int64 (add 1 1)) ` + flowSq + ` (run sq { :n k })`, "{ :result 4 }"},
	{"flow called like a function", `(module demo) ` + flowSq + ` (run (let [r:map (sq { :n 6 })] r.result))`, "36"},
	{"run a bare value", `(module demo) (run "hello")`, "hello"},
	{"get-definition of a flow", `(module demo) ` + flowSq + ` (run (get-definition "sq"))`, flowSq},
	{"a def alone gives the program no result", `(module demo) (def x:int64 (add 1 2))`, "nil"},
	{"a whole number where a decimal is declared", `(module demo) (run (let [x:float64 2] x))`, "2.000000"},
	{"any accepts every value", `(module demo) (run (let [x:any 2 y:any "two"] [(add x 1) y]))`, `[3 "two"]`},

	{"a definition may take a built-in's name", `(module demo) (def first:function (fn any [l:list[int64]] "mine")) (run (first [1 2]))`, "mine"},

	// Lists, maps and strings.
	{"first, rest, last, nth", `(module demo) (run (let [l:list [10 20 30]] [(first l) (rest l) (last l) (nth l 1)]))`, "[10 [20 30] 30 20]"},
	{"append gives a new list", `(module demo) (run (let [a:list [1] b:list (append a 2 3)] [a b]))`, "[[1] [1 2 3]]"},
	{"concat lists", `(module demo) (run (concat [1] [2 3] []))`, "[1 2 3]"},
	{"reverse and sort", `(module demo) (run [(reverse [1 2 3]) (sort [3 1 2]) (sort ["b" "a"])])`, `[[3 2 1] [1 2 3] ["a" "b"]]`},
	{"range", `(module demo) (run (range 0 5))`, "[0 1 2 3 4]"},
	{"contains? and empty?", `(module demo) (run [(contains? [1 2] 2) (contains? "abc" "bc") (empty? []) (empty? "a")])`, "[true true true false]"},
	{"map, filter, reduce", `(module demo) (run (reduce add 0 (map (fn any [n:int64] (mul n n)) (filter (fn any [n:int64] (gt n 1)) (range 0 5)))))`, "29"},
	{"a key is a value", `(module demo) (run [:a :b])`, "[:a :b]"},
	{"get from a map", `(module demo) (run (let [m:map { :a 1 }] [(get m :a) (get m "a") (get m :b 0)]))`, "[1 1 0]"},
	{"get from a record", `(module demo) (def P:type (type [x:int32])) (run (get (P 5) :x))`, "5"},
	{"assoc and dissoc give new maps", `(module demo) (run (let [m:map { :a 1 } n:map (assoc m :b 2 :a 9)] [m n (dissoc n :a)]))`, "[{ :a 1 } { :a 9 :b 2 } { :b 2 }]"},
	{"keys, vals, has?", `(module demo) (run (let [m:map { :a 1 :b 2 }] [(keys m) (vals m) (has? m :a) (has? m :z)]))`, "[[:a :b] [1 2] true false]"},
	{"str", `(module demo) (run (str "n=" 5 " ok=" true " at " 2.5))`, "n=5 ok=true at 2.500000"},
	{"split and join", `(module demo) (run (join (reverse (split "a,b,c" ",")) "-"))`, "c-b-a"},
	{"upper, lower, trim", `(module demo) (run [(upper "aB") (lower "aB") (trim "  x ")])`, `["AB" "ab" "x"]`},
	{"starts-with?, ends-with?, replace", `(module demo) (run [(starts-with? "crucible" "cru") (ends-with? "crucible" "x") (replace "a-b-c" "-" "+")])`, `[true false "a+b+c"]`},
	{"int and float", `(module demo) (run [(int 2.9) (int "42") (float 2) (float "1.5")])`, "[2 42 2.000000 1.500000]"},

	// Code as data.
	{"quote", `(module demo) (run (quote (add 1 x)))`, "(add 1 x)"},
	{"take code apart", `(module demo) (run (let [c:form (quote (add 1 2))] [(first c) (rest c) (len c) (kind c)]))`, `[add (1 2) 3 "list"]`},
	{"build code and run it", `(module demo) (run (eval (code (quote mul) 6 7)))`, "42"},
	{"rewrite a definition and run the result", `(module demo)
(def area:function (fn int64 [w:int64 h:int64] (mul w h)))
(run (let [d:form (get-definition "area")
           f:form    (nth d 2)
           body:form (nth f 3)
           sum:form  (code (quote fn) (nth f 1) (nth f 2) (concat (code (quote add)) (rest body)))]
       [sum ((eval sum) 3 4)]))`, "[(fn int64 [w:int64 h:int64] (add w h)) 7]"},
	{"names in code", `(module demo) (run (let [s:form (nth (quote (fn int64 [n:int64] n)) 2)] [(name (first s)) (declared-type (first s)) (symbol "total" "int64")]))`, `["n" "int64" total:int64]`},
	{"type-of", `(module demo) (run (map type-of [1 2.5 "s" true :k [1] { :a 1 } add (quote x)]))`, `["int64" "float64" "string" "bool" "keyword" "list" "map" "function" "form"]`},
	{"list-definitions", `(module demo) (def b:int64 1) (def a:int64 2) (run (list-definitions))`, `["a" "b"]`},

	// trace-run.
	{"trace-run reports a result", `(module demo) (run (let [t:map (trace-run (add 1 (mul 2 3)))] [t.ok t.result (map (fn any [s:map] s.call) t.steps)]))`, `[true 7 ["mul" "add"]]`},
	{"trace-run reports a failure and the program goes on", `(module demo) (run (let [t:map (trace-run (sqrt -1))] [t.ok t.result (add 1 1)]))`, "[false nil 2]"},
	{"find the failing step of a trace", `(module demo)
(def risky:function (fn any [n:int64] (div 10 (sub n 2))))
(run (let [t:map (trace-run (add (risky 3) (risky 2)))
           failed:list (filter (fn any [s:map] (not s.ok)) t.steps)]
       (map (fn any [s:map] [s.call s.args]) failed)))`, `[["div" [10 0]] ["risky" [2]]]`},

	// Goal Contracts.
	{"a candidate that meets its contract", sortContract + `(run (get (check sorted (fn any [l:list[int64]] (sort l))) :ok))`, "true"},
	{"a candidate that does not, and why", sortContract + `(run (get (first (get (check sorted (fn any [l:list[int64]] l)) :failures)) :why))`,
		`["expected [1 2 3], got [3 1 2]" "(eq output (sort input)) is false"]`},
	{"the passing candidate with the fewest calls", sortContract + `(run (get (choose sorted [(fn any [l:list[int64]] l) (fn any [l:list[int64]] (sort (reverse l))) sort]) :index))`, "2"},

	// Functions.
	{"a function calls itself", `(module demo)
(def fact:function (fn int64 [n:int64] (if (<= n 1) 1 (* n (fact (- n 1))))))
(run (fact 10))`, "3628800"},
	{"a function calls one defined after it", `(module demo)
(def a:function (fn any [n:int64] (b n)))
(def b:function (fn any [n:int64] (add n 1)))
(run (a 1))`, "2"},
	{"a function keeps the names around it", `(module demo)
(def adder:function (fn any [n:int64] (fn any [m:int64] (add n m))))
(run (let [add5:function (adder 5)] (add5 2)))`, "7"},
	{"a function does not see its caller's names", `(module demo)
(def x:int64 1)
(def f:function (fn any [] x))
(run (let [x:int64 2] (f)))`, "1"},
	{"a function passed as a value", `(module demo)
(def twice:function (fn any [f:function v:int64] (f (f v))))
(run (twice (fn any [n:int64] (mul n 3)) 2))`, "18"},

	// Maps and lists.
	{"map literal", `(module demo) (run { :a 1 :b "two" })`, `{ :a 1 :b "two" }`},
	{"empty map", `(module demo) (run {})`, "{}"},
	{"read a key", `(module demo) (run (let [m:map { :a 1 :b { :c 5 } }] m.b.c))`, "5"},
	{"list literal", `(module demo) (run [1 (add 1 1) "x"])`, `[1 2 "x"]`},
	{"list of one type", `(module demo) (run (let [xs:list[float64] [1 2]] xs))`, "[1.000000 2.000000]"},
	{"len of a list", `(module demo) (run (len [1 2 3]))`, "3"},

	// Types and actions.
	{"a record prints as the call that makes it", `(module demo) (def Point:type (type [x:int32 y:int32])) (run (Point 1 2))`, "(Point 1 2)"},
	{"records are equal by content", `(module demo) (def Point:type (type [x:int32 y:int32])) (run (eq (Point 1 2) (Point 1 2)))`, "true"},
	{"an action gives back a changed copy", account + `
(run (let [a:Account (Account "a1" "Tony" 100)
           b:Account (a.post-debit 30)]
       [a.balance b.balance]))`, "[100.000000 70.000000]"},
	{"actions in a row", account + `
(run (let [a:Account (Account "a1" "Tony" 100)
           b:any (a.post-debit 30)
           c:any (b.post-credit 5.5)]
       c))`, `(Account "a1" "Tony" 75.500000)`},
}

// sortContract is the sort-list contract of the paper's Table 2.
const sortContract = `(module demo)
(def sorted:contract (contract {
  :inputs      [input:list[int64]]
  :output      output:list[int64]
  :examples    [{ :input [3 1 2] :output [1 2 3] }]
  :constraints [(eq (len output) (len input))]
  :properties  [(eq output (sort input))]
  :objective   (minimize calls) }))
`

// account is the Account type from chapter 12 of the paper, as written there.
const account = `(module bank)
(def Account:type
  (type [id:string name:string balance:float64]
    (action post-debit [amount:float64]
      (if (and (> amount 0) (>= .balance amount))
        (set .balance (- .balance amount))
        (error "Invalid debit amount or insufficient funds.")))
    (action post-credit [amount:float64]
      (if (> amount 0)
        (set .balance (+ .balance amount))
        (error "Invalid credit amount.")))))`

// fails holds programs that must be refused, whatever the message says.
var fails = []struct{ name, src string }{
	{"no module line", `(run (add 1 2))`},
	{"unclosed parenthesis", `(module demo) (run (add 1 2)`},
	{"a character outside the language", `(module demo) (run (@ 1))`},
	{"unknown function", `(module demo) (run (nope 1))`},
	{"unknown name", `(module demo) (run (let [a:int64 1] (add a b)))`},
	{"too few arguments", `(module demo) (run (add 1))`},
	{"too many arguments", `(module demo) (run (add 1 2 3))`},
	{"the same name defined twice", `(module demo) (def x:int64 (add 1 2)) (def x:int64 (add 1 3)) (run (add x 1))`},
	{"arithmetic on strings", `(module demo) (run (add "a" "b"))`},
	{"flow input missing", `(module demo) ` + flowSq + ` (run sq { })`},
	{"flow input of the wrong type", `(module demo) ` + flowSq + ` (run sq { :n "x" })`},
	{"get-definition of an unknown name", `(module demo) (run (get-definition "nope"))`},
	{"a value of the wrong type in let", `(module demo) (run (let [a:string 2] (add a 1)))`},
	{"a decimal where a whole number is declared", `(module demo) (run (let [a:int64 2.5] a))`},
	{"a number too big for int32", `(module demo) (run (let [a:int32 2147483648] a))`},
	{"a type nothing declares", `(module demo) (run (let [a:strng "x"] a))`},
	{"an argument of the wrong type", `(module demo) (def inc:function (fn int64 [n:int64] (add n 1))) (run (inc "x"))`},
	{"a result of the wrong type", `(module demo) (def f:function (fn string [n:int64] (add n 1))) (run (f 1))`},
	{"a def of the wrong type", `(module demo) (def x:string 10)`},
	{"a flow output of the wrong type", `(module demo) (def f:flow (flow { :inputs [n:int64] :graph (sqrt n) :outputs [:r:int64 (:graph)] })) (run f { :n 4 })`},
	{"too few arguments to a function", `(module demo) (def inc:function (fn any [n:int64] (add n 1))) (run (inc))`},
	{"too few members for a type", `(module demo) (def Point:type (type [x:int32 y:int32])) (run (Point 1))`},
	{"a member that does not exist", `(module demo) (def Point:type (type [x:int32 y:int32])) (run (let [p:Point (Point 1 2)] p.z))`},
	{"a key that does not exist", `(module demo) (run (let [m:map { :a 1 }] m.b))`},
	{"calling a number", `(module demo) (run (let [x:int64 1] (x 2)))`},
	{"a condition that is not true or false", `(module demo) (run (if 1 2 3))`},
	{"division by zero", `(module demo) (run (div 1 0))`},
	{"square root of a negative", `(module demo) (run (sqrt -1))`},
	{"whole-number overflow", `(module demo) (run (mul 9223372036854775807 2))`},
	{"error stops the program", `(module demo) (run (error "stop"))`},
	{"an action refuses", account + ` (run (let [a:Account (Account "a1" "Tony" 10)] (a.post-debit 30)))`},
	{"a function that never stops calling itself", `(module demo) (def loop:function (fn any [n:int64] (loop n))) (run (loop 1))`},
	{"set outside an action", `(module demo) (run (set .x 1))`},
	{"a type with no name", `(module demo) (run (type [x:int32]))`},
	{"def inside an expression", `(module demo) (run (let [a:int64 1] (def b:int64 2)))`},
	{"a second module line", `(module demo) (module other)`},
	{"an unknown statement", `(module demo) (add 1 2)`},
	{"a definition with no type", `(module demo) (def x 1)`},
	{"a let name with no type", `(module demo) (run (let [x 2] x))`},
	{"a parameter with no type", `(module demo) (def inc:function (fn int64 [n] (add n 1)))`},
	{"a function with no return type", `(module demo) (def inc:function (fn [n:int64] (add n 1)))`},
	{"a flow input with no type", `(module demo) (def f:flow (flow { :inputs [n] :graph n :outputs [:r:int64 n] }))`},
	{"a flow output with no type", `(module demo) (def f:flow (flow { :inputs [n:int64] :graph n :outputs [:r n] }))`},
	{"a member with no type", `(module demo) (def P:type (type [x y:int32]))`},
	{"an action's parameter with no type", `(module demo) (def P:type (type [x:int32] (action move [by] (set .x by))))`},
	{"a contract input with no type", `(module demo) (def c:contract (contract { :inputs [n] :output r:int64 }))`},
	{"a contract output with no type", `(module demo) (def c:contract (contract { :inputs [n:int64] :output r }))`},
	{"let bindings not in pairs", `(module demo) (run (let [a] a))`},
	{"a flow with no outputs", `(module demo) (def f:flow (flow { :inputs [] :graph 1 }))`},
	{"a map key twice", `(module demo) (run { :a 1 :a 2 })`},
	{"a stray closing parenthesis", `(module demo) (run (add 1 2)))`},
	{"a string never closed", `(module demo) (run "abc)`},
	{"an empty program", ``},
	{"a contract whose example does not fit it", `(module demo) (def c:contract (contract { :inputs [n:int64] :output r:int64 :examples [{ :n "x" :r 1 }] }))`},
	{"a contract with no output", `(module demo) (def c:contract (contract { :inputs [n:int64] }))`},
	{"checking something that is not a function", sortContract + `(run (check sorted 5))`},
	{"first of an empty list", `(module demo) (run (first []))`},
	{"nth outside the list", `(module demo) (run (nth [1 2] 2))`},
	{"a missing key with no fallback", `(module demo) (run (get { :a 1 } :b))`},
	{"sorting numbers with strings", `(module demo) (run (sort [1 "a"]))`},
	{"a range too long to hold", `(module demo) (run (range 0 9000000000))`},
	{"eval of code that names nothing", `(module demo) (run (eval (quote (nope 1))))`},
	{"eval cannot define", `(module demo) (run (eval (quote (def x 1))))`},
	{"eval does not see local names", `(module demo) (run (let [y:int64 1] (eval (quote y))))`},
}

// gaps holds what docs/status.md lists as not working yet. When a fix makes
// one of these run, this test fails on purpose: move the program to runs with
// its result, add it to the language guide, and take it off the status page.
var gaps = []struct{ name, src string }{
	{"subscribe", `(module demo) (subscribe events (fn any [e:any] (add 1 2)) { :topic "x" })`},
}

func TestRuns(t *testing.T) {
	for _, c := range runs {
		t.Run(c.name, func(t *testing.T) {
			got, err := Run(context.Background(), "test", c.src)
			if err != nil {
				t.Fatalf("%v\n%s", err, c.src)
			}
			if got != c.want {
				t.Fatalf("got %q, want %q\n%s", got, c.want, c.src)
			}
		})
	}
}

func TestFails(t *testing.T) {
	for _, c := range fails {
		t.Run(c.name, func(t *testing.T) {
			if got, err := Run(context.Background(), "test", c.src); err == nil {
				t.Fatalf("ran and gave %q, want an error\n%s", got, c.src)
			}
		})
	}
}

func TestKnownGaps(t *testing.T) {
	for _, c := range gaps {
		t.Run(c.name, func(t *testing.T) {
			if got, err := Run(context.Background(), "test", c.src); err == nil {
				t.Fatalf("now runs and gives %q: move it to runs and to the guide\n%s", got, c.src)
			}
		})
	}
}
