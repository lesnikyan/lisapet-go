
## Overview.  
Go-lang implementation of `Lisapet` programming language.  
No-AI coding.  
Status: in dev. Previously was implemented on python (its slow :D )  
Lisapet-go is an library which can be used in go-code for run code snippets written on `lisapet` language without compiling go code.  
So its an interpreter you can use in your code. Code can be interpreted to executable object and store for time you want to run it. Once interpreted executable object (I named it executable tree) can be run any times.  
You can add your own built in functions for faster evaluation (some necessary of them I did, but not many).  
Lisapet has builtin types: int ( really int64), float (yes 64), string, bytes (like []byte), glif (like rune), byte, bool, null (like nil).  
And containers: list, tuple, dict (like map), maybe (some(val) | none),  
Type `struct` (like struct with elements of classes), function (`func`) (and lambdas: `\arg -> expr`), native regexp,  
enum (in dev), grup (like namespace or static class, in dev).  
It has some features from functional approach: lambdas, closures, carrying, composition.  
Functional features for collections: .map(), .fold(), .filter().  
Function overloading (in dev).  
Types (and structs) have a methods.  
Typical control elements: `if`, `for`, `while`. Comprehensive expressions as shortened syntax, generators.   
Pattern matching via control `match` (in dev).
Some extra features, see syntax:  
[Syntax overview in repo of python implementation](https://github.com/lesnikyan/lisapet/blob/dev/readme.md).  


raw dev log:  
  
0. I resigned myself to write it with Go...  
1. added parser  
2. added tree-splitter: it converts parsed line to tree of operators, vals, other elements  
3. added execution context - place for types, vars and other names  
4. added vars and assign operator: `x = 1`  
5. Added basic val types: int, bool, string  
6. implemented math operators and brackets: `+` , `-` , `*` , `/` ,  `**` pow, `^/` root  , exm: `a + ( b * 5) ** 2 - 2 ^/ 25`  
7. Added `if` statement; with sub-expression: `if x = 1; b < x` ; added `else` and `else if`  
8. implemented operators: `+=`, `-=`, `*=`, `/=`, `%`, `%=`, `&&`, `||`, `>`, `>=`, `<`, `<=`, `==`, `!=`  
9. added `for` statement, type a) **loop** over counter: `for i=0; i < 5; i += 1`  
10. added **list type**: `nn = [1,2,3,4]`  
next - by dates...  
  
- 2026.07.16 added **collection elemens** expression: `nn[index]`, implemented for lists  
- 2026.07.16 added **tuple type**: `tt = (1,2 "hello")`, fixed `nn[index]` for tuple  
- 2026.07.17 added **dict type**: `dd = {}`, `dd = {'a': 1, 'b': 2}`, fixed add-set elems: `dd['a'] = 10`, `x = dd['b']`   
- 2023.07.19 adedd `<-` operator. Implemented **iterative assignment** in `for` expression: `for v <- src`  
- 2026.07.20 Implemented **append operation** for `list` by `<-` operator: `nn <- val`  
- 2026.07.23 Implemented **number sequence** (num generator): `[start .. max]`,  `[start, second .. max]`, fixed for loop and assign  
- 2026.07.24 Implemented `while` loop. Fixed parsing of `.` char for float num and other cases like: `1..2` 
- 2026.07.26 Implemented simplest case of **function definition**, function call and function result, no args: `func foo()`, `r = func()`  
- 2026.07.26 Implemented **positional args** in functions: `func foo(a,b,c)`, `r = foo(1,2,3)`  
- 2026.07.27 Implemented command `return`, `return` with value. Fixed `if` `for` blocks for `return`.  
- 2026.07.29 Implemented ability to add builtin (preloaded) function. Function can be written with Go lang and preload to execution context.   
- -.-.30 Added **builtin functions**: `len`, `iter`, `split`, `join`, `replace`, `print`.  
- -.08.01 Implemented **named args** in function call: `r = foo(1, n=2, m='hello')`  
- -.-.03 Aded **type of variable**, by `:` operator >> `r: int = 123`  
- -.-.07 Implemented **typed arguments** (including default vals) and autocasting of compatible types: `x: int = true` => 1  
- -.-.08 Fixed some operators: math, comparison, bitwize.  
- -.-.09 Fix of `==`, `!=` for different types: `1 == '1'` => false  
- -.-.09 Implemented **multiassign**: `a,b,c = 1, v2, f3()`, `return 1,2,3`, `a, b, c = foo()`  
- -.-.- Implemented **multi assign** with unpacking of list / tuple to vars: `a,b,c = [1,2,3]`  
- -.-.10 Implemented **multiline** expressions in brackets: math expr; tuple, list, dict construtors; func call. Cleaned some dev output.  
- -.-.- Fix multiline with function definition  
- -.-.11 Implemented oper `+` for list, tuple, dict.  
- -.-.- Implement oper `+=` for list, dict. It adds elements from right to left arg.  
- -.-.12 Implement oper `-` for list, dict. It **deletes element** by index/key and returns deteting value: `listVal - [1]`  
- -.-.12 Implement **slice** of list/tuple, with both args: `nn[2: 5]`  
- -.-.12: slice with skipped arg: `nn[:5]`, `nn[3:]`, `nn[:]`  
- -.08.14 Added **structs type** as a main user-defined complex type `struct TName a:type, b: type`, struct constructor `v = TName{a: 1, b: 2}`. Get / Set field value.  
- -.-.15 Implemented **type check** and conversion a compatible values: in struct constructor, if setting value of field.   
    Fixed type check for struct instances. Fixed default value for structs as `null`.  
- -.-.16 Implemented **block-syntax** for constructors of collections: list, dict, tuple  
- -.-.17 Implemented block-syntax for struct constructor, struct definition  
- -.-.18 Implemented nested case of block-syntax of collections: dict, list, tuple  
- -.-.- nested block of struct constructors is Done.  
- -.-.21 Implemented **methods** of struct: `T1{a: 5}.foo(10)`  
- -.-.23 **Struct inheritance**: fields, methods. Prepared multi-inheritance  
    Compatibility  between parent and child struct types.  
- -.-.24  Implemented **multi-inheritance** of struct type: `struct TypeC(TypeA, TypeB) <fields> `   
    Checked deep (chain of inheritance more than 2) and wide (more than 2 parents at once) inheritance.  
- -.-.25 Implemented type **glif**: `g'S'`  
- -.-.26 Implemented type **bytes**:  `0x[f000 abcd]`  
- -.-.27 Implemented `get element` operation for `bytes`: `x0[1 2 3 4][2]`  
    Added hidden type **byte** for elements of `bytes` and future needs.  
    Bytes: Implemented slice, `+` operator, append by `<-` operator.  
    Fixed negative indexes of slice.  
- -.-.28 Implemented method how to add constructor of builtin types. Added constructor for string type: `s = string(1)`  
- 2026.8.31 Implemented collable constructs for builtin types: `typeName(args)`:  
    `bool`, `int`, `byte`, `float`, `glif`, `string`,  `list`, `tuple`, `dict`, `bytes`,  
    **maybe**: `some(val)`, `none`.  
- -.-31 Implemented **builtin methods**. Added method `string.split`  
- 2026.09.01 Added builtin methods of `string` type: `replace`, `join`, `trim`, `has`, `lines`, `bytes`, `glifs`  
- -.-.02 Added methods for `list`: `map`, `join`, `fold`, `flat`  
    Added methods for `tuple`: `map`, `join`  
- -.-.03 Added methods for `dict`: `map`, `keys`, `vals`, `kmap` (map for keys), `vmap`(map for values)  
- -.-.04 Added method `list.sort`: order compare of types: `bool`, numeric, `rune`, `string`  
    Added method `list.reverse`
    Added short syntax of **byte** with two leading zeros: `00xff`  
- -.-.06 Added methods for bytes type: `map`, `fold`, `nums`, `blocks`, `bits`, `reverse`  
- -.-.08 multiline strings: `''' '''`, `""" """`, ```` ``` ``` ````  
    Implemented ecscape sequences: ` ''' \n \t \' \" \` \\ ''' ` // except backticts strings  
- -.-.10 Implemented regular expressions as a builtin type **regexp**: `re'.+'ui`, ```re`expression`flags ```  
    Added builtin methods of `regexp`: `match`, `find`, `findSubs`, `replace`, `split`.  
- -.-.11 Add `regexp` as an argument to `string.split`, `string.replace`  
    Added `regexp` operators `=~` match, `?~` - find (works like findSubs)  
- -.-..13 Implement named arg in builtin func (tested with dev builtin funcs)  
    Added named args to: `dict` constructor as keys;   
    to `int` constructor: optional `base` arg for parsing string.  
    Added named args in builin methods. Tested with special type `mur`(int) :)  
    Added method filter for types: `list`, `tuple`, `dict`
    Fixed `string.lines`: trim endline `\n`
- --14 Added **multisource** loop-assign `for a, b, c <- aa, bb, cc`  
- --15 Added **List comprehension** expression: `[x ; x <- src; n=expr; condition; ... ]`
- --16 Added **dict comprehension**: `{key, val ; key, val <- keys, vals; n=expr; condition}`
- --18 Added **generator** experession wit sub-loops, sub-assign, condition: `(: elem; iter<-; assign=; condition?)`
    Added opers 'in' `?>`, 'not in' `!?>` for `list`, `tuple`, `dict`, `maybe` types: `5 ?> [1,2,3] => false`  
    Added classic **ternary operator**: `condition ? trueVal : falseVal`  
    Added Elvis-operator `a ?: b`: returns left if left not a: `false`, `null`, `none`, `0`, `0.0`, `0xx0`, `""`, `[]`, `(,)`, `{}`; otherwize returns right  

- --19 Added speed test. Sad sight )
```
		this test:
		Speed0 LP-code       parse and load: 0.000000 sec
		Speed1 by 1000000-iters loop,LP run: 0.185662 sec
		Speed2 by 1000000-iters go-loop run: 0.006323 sec
		Speed3 by 1000000-iters go-make run: 0.001123 sec
		the same on python console: -------  0.063960 sec
```
- --19 Added `@defined(var)` - check if var, func, type, etc was defined.  
- --20 Added **delete operator** `@!`. It deletes variables, element of list, dict.  
- --21 Added check **check-type operator** `::`, `null :: null` is `true`, parent struct type is `true`   
- --22 implemented **multitype** vars: `x : int|float|byte = 1`  
    Implemented mulityped args: `foo(x: int|float)`  
    Implemented multityped fields of struct: `struct Abc a: int|float, b: list|dict`  
- --23 Fix oper `::` for mixed types: `val :: int|byte|bool`  
    Implement **triple-dots** `[]...` as list|tuple arg for native constructor: `[1, 2, nn... , 10]`  
    triple dots of `maybe`: [some(1)...] >> [1]; [none...] >> []  
    triple dots with `dict`:  `{k:val, dd...}`  
- --24 Implemented variadic args `foo(nn...)`  
    Implemened arg with triple-dots in function call: Expanding `list`|`tuple`|`maybe` into arg set:  
        `foo(1,2, nums...) => foo(1, 2, nums[0], nums[1], ... )`  if list, tuple  
        `foo(1,2, some(14)...) => foo(1, 2, 14 )` val from `some`, no effect if `none`  
    Added `dict` expanding in function call, `dict` expands as set of named args:   func: `foo({key:val}...)` => `foo(key=val, ...)`  
- --26 Implemented inline block: `a = 1; b = 2; x = a + b`  
- --27 Implemented inline control: `if`, `for`, `while` `/:` . Now as exception in indent-based blocks. Works from start of line only.   
- --29 Implemented **lambda functions** : `arg -> res`  
    Implemented back-slash as a beginning lexem of `lambda`: `\x, y -> x + y`   
-  --30 Implemented **composition** of function:  
    1) Composition by builtin func: `composedFunc = compose(func1, func2)`  
    2) Composition by operator: `composedFunc = func1 * func2`  
- 2006.10.01 Implement apply function `$` operator: `foo $ arg`  
- --02 Implemented **carry** as a builit function `f = carry(funcABC); f(a)(b)(c)`  
    Carry limits:  
        1) Applicable to function with ordered args only (no named, default val or variadic args).  
        2) Need preload builtin function by new function: `BuiltFuncCounted(...)`.  
    Implemented `carry` operator `~>` : `foo ~> (a)(b)`   
- --03 Added builtin methods of `maybe` type: `isNone`, `isSome`, `map`, `fold`, `maybe`, `filter`  
    Added methods of string: upper, lower, lcut(length):#cut left indents in multiline string  
    Fixed `string.replace(arg)` with `dict` arg: `str.replace({'one':'two', re'[0-9]':'($1)'})`  
- --05 Implemented default callable constructor for struct type: `struct A a:int, b:bool ; A(12, true)`  
- --08 Implemented **match** statement as a main pattern matching functionality (multi-branch control node).  
    Added simplest paterns:  value pattern: simple val: numbers, bool, string, glif; any-value (otherwise) pattern `_`   
    Added match pattern (_MP) by type: `:: int`  
- --10 Added _MP by type with assigning variable: `name :: string`  
    Added _MP multi-type: `x :: (int | float)`, `y :: int | glif | string`  
- --14 Added `list` pattern to match cases: empty, with vals, vars: `[1, 'a', a, b]`.  
- --15 Added underscore as a sub element of list pattern: `['Bob', _, _ ]`   
- --17 Added optional element for list m-pattern: `[1, 2, ?, ?, 10, ?]`  
- --18 Added floating optional element star `*` : `[1, *, 5]`  
- --19 Added matching pattern `tuple` with all subcases that `list` pattern has.   
- --22 Added matching pattern `dict` - pairs `key : value: `{'abc' : v::int}`.  
- --23 Added `dict` subpattern star `*`: `{'a': v, *}`  
- --24 Added tests for optional subpattern of `dict`: `{'a':v, ?,?}`  
- --25 Added match patter regepx : `re'A[a-z]+' `   
- --28 Added matching pattern `struct` and unnamed (any) struct: `Type{field: val, }`,  `_{}`   
- --29 Added m-pattern `some`, tested `none`: `some(12)`, `none`  
- --30 Implemented inline block syntax for matching cases: `"pattern" /: expr`  
- --31 Added assing-subpattern via `@`: `name @ re'A.+'` ;; `[x @ A{}, y @ {*}]`  
        Fixed empty and commented lines after inline block like inline-case `/:` in `match` block.  
    Added combo-pattern `a | b` ; `(a::int) | (b::bool)`  
    Fixed parentheses withous commas inside: subpattern in brackets, empty tuple, etc.  
- 2026.11.01 Added matching pattern with additional **guard**   : `a::int :? a > 0`  
- Done container pattern (list, tuple, struct, dict, some) with subpatterns: list, tuple, dict, type, @, re'', A{},  
- --02 Added entity **enum**, def: `enum Name elem1, elem2, ..`, usage: `Name.elem2`  
- -- 03 Added matching pattern `enum`: `EnumName.element`  
- -- 12 Added **f-string** formatting (exspression include) by `~` operator "overloaded" for string lexem.  
        In this case it is not real overloading because parsing of the string is happened before execution of code block.  
        semantically ~"" strings it's a syntax sugar of concatenation strings from any sources: var, func call, sub-elems etc.  
        added pre-parsing in interpreter if (`~` Lt.Oper) before Lt.Text, store as ExtString{} object.  
        Done: parsing of string, parsing of included expression and format-pattern.  
        Done pattern elements:    
            zero-leading on numbers, size of including: `08`   
            shifting (and align) inside sized place: `<` `>` `^`.  
            data types: `s`, `f`, `d`.  
- --14 Done: f-string datatypes: `x`, `b`, `o`, `c`  
- --14 f-string: Tested and fixed `f`-pattern in f-strings: `{num: >+10.3f}`  
- --15 F-string: Added `e`- type for numeric value: `{num: +10.5e}`  
- --16 F-String: Added `%`-type pattern for numderic value: `{num : >+10.3%}`  
- --- Fixed trim spaces in format pattern: {num:[ ]+08d[ ]}  
    Added tests for multiline f-strings: `""" {val:format} ... """ `  
- --17 Added cost keyword:  `const x = 12`  
- --19 Added **string-comprehension**: `~[string|glif ; var <- iter ; cond]`  
    result of 1-st segment of comprehension expr should be one of: `string`, `glif`, `byte`, `int`  
    now it works like join elements of list comprehension result  
- --21 Added **byte-comprehension**: `0x[byte|int ; iter ; cond ]`  
    result of 1-st segment of comprehension expr sould be one of: `byte`, `int`, `glif`  
- --23 Added subspace of code blocks **grup** : `grup Names`   
    Implemented grup subelements: `var`, `const`, `enum`, `func`, `struct`, `method` as readable objects.  
- --24 Fixed and tested features of `grup`: set values of: var, struct fields, list and dict elements  
    Fixed negative index for `list - [index]` expression.  
- --25 Implemented `grup` in `grup` with several levels.  
- --30 Added CLI runner for console usage, now as `go run . filename`  
    Implemented options: `-c` inline code,  `-j` json-data, `-f` json-file  
- 2026.11.02 CLI: Implement `-r` Result option.   
    Test `-f` json-file option  
- -- Added func `prep(val)` as a string representation of standard types: int, float, string, byte, bool, glif, maybe, list, tuple, dict, struct.  
- --02 Added data-source.    
    `go run . -c "x = nn.fold([], \c, x -> (c <- x))" -r x  -s "nn = [n ; n <- [1 .. 10]; n % 2 == 0]"`
- --03 Implemented data source cases:  
        - single var `-s "name = 'Olivia' "`  
        - several vars by several assignment expr: `-s "a=1, b=2, c=3"`  
        - several vars by multiassign expr: `-s "a, b, c = 1,2,3"`  
        - vars by dict expressions: `-s "{'a':1, 'b':2, 'name':Omelia}"`  
- --04 Added multirun options `-l`, `--multirun`  
    Implemented datasources for multirun:  
    by list: `go run . -c "x = a * 100" -r x  -s "[{'a':1},{'a':2},{'a':3},{'a':4}]" -l`   
    by list comprehension: `go run . -c "x = a * 100" -r x  -s "[{'a':i}; i<-[1..3]]" -l`  
- -- Added custom string prefix for result output `--pref "=> " `, `--pref "" `   
- --05 CLI: other options:   
    - `-h` `--help`  
    - `-e` `--error`  
- --06 CLI: Added special syntax for multirun datased witth colon `:` operator.  
        -s `:` : `varname:[list | comprh] | (: generator)`  
        It is interpreted as 1 var name with many values  
        `go run . -c "x =  100 * a" -r x  -s "a: [1,2,3]" -l`   
        `go run . -c "x =  100 * a" -r x  -s "a: (: n ; n <- [2 .. 4])" -l`  
- --07 Implemented func overload by number of args   
- --08 Implemented func overload by arg types   
  
Notes: We have 5 cases of function definition and usage that can't be accrossing:  
    1) regular function with ordered args (typed or not): can be stored and passed as a value, used in composition or currying ; Or can be overloaded.  
    2) lambda - cannot be overloaded, can be used in all functional features  
    3) function with arg with default value (arg=N): can be used as a value, cannot be overloaded  
    4) function with variadic args (args...) : can be used as a value, cannot be overloaded and used for composition(?) or currying  
    5) overloaded function: can be assigned to another name (alias), cannot be part of functional  features like currying or composition.  

- --09 Implemented overloading of methods   
- --10 Implemented overloading by type when func with `any` arg (or several args) 
    will be used as a universal case if such case has been defined:  
    `func f(a:int) # for int only`; `func f(a) # for other types`; `n = f("Hello")`  
    Works only for functions with all `any` agrs.  
- --11 Implemented user-defined constructor of struct as a regular function.   
    Fixed dot operator: add check error of left.Do, add check null value of left.  
- --12 Implemented case: returning last expression result as a result of block if-else (both of them) if it is last sub of block/function.  
    Test `return` from: match-case.  
- --12 Mock builtin print for tests  
- --13 result of match block (if match is a last sub in block|function)  
- --15 Highlighting lisapet syntax. Added repo. Done basic things: https://github.com/lesnikyan/lisapet_syntax  


#### next TODO:  
- modules  
- import  
- CLI code runner with pre-imported files  
- Error handling: LP stack trace, syntax errors, runtime errors (zero div, undef vars, etc)   
- command of parallel execution **run** and **channels** `x <- ch`   
- complex numbers: (1.5i + 2) | complex(1.5, 2)

- simple colsole editor:  
    go run . -w (--write)
    new line by Enter   
    new line auto-indent (sub-indent after block-expression)
    colorize keywords.  
    store index of start lexem.  
    vertical moving of cursor  (redraw whole editing place)  
    hotkey commands: F5 run, F2 store to file, F12 exit. 


#### postponed:  
- regexp operators [ split: `/~`-  thinking]  ??   
- glif by x-code, u-code: `g'x41'`, `g'u03b3'` ??   
- f-string  // skip for now.   
    - type : g
    - = 
    - _ ,


#### TODO: test of errors:
- reassign const


TO think:  
- serialize context for next usage  
- serialize tree for next run  
- serialize running tree with pre-computed context, for next run from stopped point  
(own binary format (sounds bad), json, protobuf (maybe both))  
- `~""` not sure we need real `~` operator for apply it on any string value.  
extra options:  
console editor with highlighting  
js-editor with highlighting  
WASM runner of go-iterpreter for browser    
TODO: think about refactor from covered list comprehention to special code object 'string comprehension'



BUGS:  
- math plus: `r <- 200. + 3.2` // dot after 200 breaks expression.  
-  `::` after `(` in m-pattr: (::int,) ; some(::int)
    tmp solution: use space `( ::type)`
    thought sof solutions:
    1) in parser: append all operator chars into one block, after reach of end of operators - split from right.
        '(::' >> '(' '::', `:::` >> ':', '::' ;; ',...,' >> ',' '...' ',' ;; ',)|(::' >> ',' ')' '|' '(', '::'
        '=(:-' >> '=' '(:' '-'
    2) add intermid operator-sequences, then split on real operators:  
        '(::' >> '(' '::' /// `:::` >> ':', '::' 
    3) remove `(:`, make `(:` from sequence `(`, `:` 


Naming fun )))    
dev names:   
    FoxCat: functional-object executable contextual algorithmic tree  
    Ofelia: object-functional embedded language interpreter of algorithm  
    folxt: functional-object language of executable tree  
    foxet: functional-object executable tree  
    foxcot: functional-object executable and contextual tree  
    foxen: functional-object executable nodes  
    folixen: functional-object language interpreter of executable nodes  
    foxilt: functional-object extensible interpreter of lexical tree   
    ofelies: object-function embedded language interpreter of executable struct  
    fails: functional algorithmic interpreter language script  :)))  
    iet : interpreter of executable tree
    eiet : embeddable interpreter of executable tree
    eist : embeddable interpreter of syntax tree
    eiest : embeddable interpreter of executable syntax tree


