package builtins

// docs describes every built-in, by its first name, in the short form
// value.ParseDoc reads. A built-in without a line here fails the tests.
var docs = map[string]string{
	// numbers
	"add":   "a:number b:number -> number | Adds two numbers.",
	"sub":   "a:number b:number -> number | Subtracts b from a.",
	"mul":   "a:number b:number -> number | Multiplies two numbers.",
	"div":   "a:number b:number -> number | Divides a by b. Two whole numbers give a whole number, rounded toward zero.",
	"mod":   "a:int64 b:int64 -> int64 | The remainder of a divided by b.",
	"sqrt":  "n:number -> float64 | The square root of a number that is not negative.",
	"gt":    "a:any b:any -> bool | Whether a is greater than b. Numbers compare with numbers and strings with strings.",
	"lt":    "a:any b:any -> bool | Whether a is less than b. Numbers compare with numbers and strings with strings.",
	"ge":    "a:any b:any -> bool | Whether a is greater than or equal to b.",
	"le":    "a:any b:any -> bool | Whether a is less than or equal to b.",
	"eq":    "a:any b:any -> bool | Whether two values are the same. Lists, maps and records are compared by what they hold.",
	"ne":    "a:any b:any -> bool | Whether two values differ.",
	"not":   "b:bool -> bool | True for false, and false for true.",
	"int":   "n:number -> int64 | A number as a whole number, dropping what follows the decimal point.",
	"float": "n:number -> float64 | A number as a decimal.",
	"error": "message:string -> any | Stops the program with a message.",

	// collections
	"len":       "of:any -> int64 | How many items a list has, entries a map has, characters a string has or forms a piece of code has.",
	"empty?":    "of:any -> bool | Whether a list, a map, a string or a piece of code holds nothing.",
	"first":     "list:list -> any | The first item of a list or of a piece of code.",
	"rest":      "list:list -> list | Everything after the first item.",
	"last":      "list:list -> any | The last item.",
	"nth":       "list:list index:int64 -> any | The item at index, counting from 0.",
	"append":    "list:list item:any ... -> list | A new list with the items added at the end.",
	"concat":    "part:any ... -> any | Strings joined into a string, or lists joined into a list.",
	"reverse":   "list:list -> list | A new list in the opposite order.",
	"sort":      "list:list -> list | A new list in rising order. The items are all numbers or all strings.",
	"range":     "from:int64 to:int64 -> list | The whole numbers from from up to, not including, to.",
	"contains?": "in:any item:any -> bool | Whether a list holds an item, or a string holds another string.",
	"get":       "map:map key:any [fallback:any] -> any | The value under a key, or the fallback when the key is not there.",
	"assoc":     "map:map key:any value:any ... -> map | A new map with the keys set to the values.",
	"dissoc":    "map:map key:any ... -> map | A new map without the keys.",
	"keys":      "map:map -> list | The keys of a map, as keywords, in the order they were set.",
	"vals":      "map:map -> list | The values of a map, in the order they were set.",
	"has?":      "map:map key:any -> bool | Whether a map has a key.",

	// strings
	"str":          "part:any ... -> string | The parts printed one after another as one string.",
	"split":        "text:string separator:string -> list | The pieces of a string between each separator.",
	"join":         "list:list separator:string -> string | The items of a list as one string with the separator between them.",
	"replace":      "text:string old:string new:string -> string | A string with every old replaced by new.",
	"trim":         "text:string -> string | A string without the spaces and line breaks at its ends.",
	"upper":        "text:string -> string | A string in capital letters.",
	"lower":        "text:string -> string | A string in small letters.",
	"starts-with?": "text:string start:string -> bool | Whether a string begins with another.",
	"ends-with?":   "text:string end:string -> bool | Whether a string ends with another.",

	// code as data
	"kind":          "code:form -> string | What a piece of code is: list, vector, map, symbol, keyword, int, float, string or bool.",
	"type-of":       "value:any -> string | The type of a value, as a string.",
	"symbol":        "name:string [type:string] -> form | A name as code, with a type when one is given.",
	"name":          "code:form -> string | The text of a symbol or a keyword, without its type.",
	"declared-type": "code:form -> string | The type written after a symbol's colon, or an empty string.",
	"code":          "item:any ... -> form | A call built from its parts: (code (quote add) 1 2) is the code (add 1 2).",
	"code-vector":   "item:any ... -> form | A vector of code built from its parts, such as a parameter list.",
}
