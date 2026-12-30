
## Overview.  
Go-lang implementation of `Lisapet` programming language.  
No-AI coding.  
Status: in dev. Previously was implemented on python (its slow :D )  
Lisapet-go is an library which can be used in go-code for run code snippets written on `lisapet` language without compiling go code.  
So its an interpreter you can use in your code. Code can be interpreted to executable object and store for time you want to run it. Once interpreted executable object (I named it executable tree) can be run any times.  
You can add your own built in functions for faster execution (some necessary of them I did, but not many).  
Lisapet has builtin types: `int` (really `int64`), `float` (yes `float64`), `string`, `bytes` (like `[]byte`), `glif` (like `rune`), `byte`, `bool`, `null` (like `nil`).  
And containers: `list`, `tuple`, `dict` (like `map`), `maybe` (`some(val)` | `none`),  
Type `struct` (like `struct` with elements of classes), function (`func`) (and `lambda`s: `\arg -> expr`), native `regexp`,  
`enum` (in dev), `grup` (like namespace or static class).  
It has some features from functional approach: lambdas, closures, carrying, composition.  
Functional features for collections / containers: `.map()`, `.fold()`, `.filter()`, etc.  
Function overloading, named args, variadic args.  
Types (and structs) have a methods.  
Typical control elements: `if/else`, `for`, `while`. Comprehensive expressions as shortened syntax, generators.   
Pattern matching via control `match`.  
Some extra features, like comprehensions expressions, see syntax:  
[Syntax overview in repo of python implementation](https://github.com/lesnikyan/lisapet/blob/dev/readme.md).  

#### CLI usage.  
```ini
h=[ ; ignore it :)

## local file
go run . faliname.et

## inline code

go run . -c "x = nn.fold([], (c, x) -> (c <- x)) " -r x  -s "nn = [n ; n <- [1 .. 10]; n % 2 == 0]"


## using input data for multiple run
go run . -c "x = a * 100" -r x  -s "[{'a':1},{'a':2},{'a':3},{'a':4}]" -l
go run . -c "x = a * 100" -r x  -s "[{'a':i}; i<-[1..3]]" -l
go run . -c "x =  100 * a" -r x  -s "a: [1,2,3]" -l

## help
go run . -h
Usage:
    go run . filename.et [options]
or
    go run . -c "code line ..." [options]
Options:
    -c | --codeline : code string to exec: -c "num = 10 + 100"
    -r | --result : show result, value is a name of variable with result: -r num
    --pref : line prefis for result output, default is ">> " : --pref "=> "
    -l | --multirun : run the code several times (depends of data source)
Datasource: source of data for executing code. List for multirun, Set of variables for single run.
    -s | --datasource : code that generates data:
      -s "a=1, b=1000" ## several vars for single run
      -s "a, b, c = 1,2,3" ## another way to assign
      -s "[{'a':1},{'a':2},{'a':3},{'a':4}]" ## list of dicts, key is var name, for multirun
      -s "[{'a':i}; i<-[1..3]]" -l ## the same, by comprehension
      -s "a: [1,2,3]" ## one var name with several values, for multirun"
    -j | --json-source : data in json format -j "{'a':1, 'b':1000}"
    -f | --json-file : data from json file -f "data.json"
Filesystem options.
    -p | --pathroot : root dir, matters for import
    -i | --import : import options (in dev)
Info.
    -e | --error : show native golang runtime error
        with stacktrace caused by panic, mostly for debug
    -h | --help : this help
```

#### Usage in code.  
- See `main.go` and lot of unit tests in `/cases` dir.  

#### Updates.  
**Previous updates** here -> [RAW_LOG.md](RAW_LOG.md)  

**Last updates:**  
- --28 Changed usage of small structs (Val, PopUp, Null) from pointer to value  
- --29 Resolved extra brackets in control structures: 
    `for(;;)`, `for(n<-nn)`, `if(cond)`, `if(expr; cond)`  
- --- Resolved case with indent in multiline comment in beginning of code, it could break indents of next lines.     
- --30 Fix math unary-like  action(+-) after float without decimap part: `r <- 200. + 3.2`    



#### next TODO:  
- test -p with absolute path  
- resolve case if file path have more dots: ./a/b.et ; ../../a/b.et  
- command of parallel execution **run** and **channels** `channelA <- 123` ;  `x <- channelB`   
- Error handling: LP stack trace, syntax errors, runtime errors (zero div, undef vars, etc)   
- complex numbers: (2.0 + 1.5i) | complex(2, 1.5)
- Long arithmetics (longer than int64) like `1111111111222222222233333333334444444444555555555 / 1.0002`  

- simple colsole editor:  
    go run . -w (--write)
    new line by Enter   
    new line auto-indent (sub-indent after block-expression)
    colorize keywords.  
    store index of start lexem.  
    vertical moving of cursor  (redraw whole editing place)  
    hotkey commands: F5 run, F2 store to file, F12 exit. 


#### BUGS:  
-  `::` after `(` in m-pattr: (::int,) ; some(::int)   
    tmp solution: use space `( ::type)`  
    thought sof solutions:  
    1) in parser: append all operator chars into one block, after reach of end of operators - split from right.  
        '(::' >> '(' '::', `:::` >> ':', '::' ;; ',...,' >> ',' '...' ',' ;; ',)|(::' >> ',' ')' '|' '(', '::'
        '=(:-' >> '=' '(:' '-'  
    2) add intermid operator-sequences, then split on real operators:  
        '(::' >> '(' '::' /// `:::` >> ':', '::'  
    3) remove `(:`, make `(:` from sequence `(`, `:`  
- highlighting in commented lines still are defined as an LP syntax, should not  
- HL of method definition: instance variable colored as func name, function rule should be corrected.  



### Questions:  
- change multiline comments from `#@  @#` to `### ###` ?  
- do we need `todo` for block out of controls: definitions, block constructs, etc  
    TODO? any text after it will be ignored like a comment:  `todo [...any text ...]`  
- regexp operators [ split: `/~`-  thinking]  ??   
- glif by x-code, u-code: `g'x41'`, `g'u03b3'` ??   


#### postponed:  
- check left-crop of code lines (BaseIndent in parser).  
- f-string  // skip for now.   
    - TODO resolve escaped {{}}
    - type : g
    - = 
    - _ ,


#### TODO: test of errors:
- reassign const  
- redeclaration of struct, enum, grup  
- redeclaration of builtin func, type  


TO think:  
- serialize context for next usage  
- serialize tree for next run  
- serialize running tree with pre-computed context, for next run from stopped point  
(own binary format (sounds bad), json, protobuf (maybe both))  
extra options:  
console editor with highlighting  
js-editor with highlighting  
WASM runner of go-iterpreter for browser    
new project: Samokat
    shortened LP with its own VM
    less syntax base.
    VM-like engine instead of executable tree
    or hibrid with VM and tree of instruction / context
    solution: make LP-tree, convert tree to byte-codes, execute in VM  
  
DONE, now just a syntax sugar: `~""` not sure we need real `~` operator for apply it on any string value.  
DONE: think about refactor from covered list comprehention to special code object 'string comprehension'  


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


