package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/lesnikyan/lisapet-go/base"
	"github.com/lesnikyan/lisapet-go/cases"
	"github.com/lesnikyan/lisapet-go/nodes"
	obb "github.com/lesnikyan/lisapet-go/objects"
	par "github.com/lesnikyan/lisapet-go/parser"
	// "github.com/lesnikyan/lisapet-go/base"
	// "github.com/lesnikyan/lisapet-go/nodes"
)

/*
-a // key-letter command
-b bbb // key with value
--cc-cc // word-command
--dd-dd ddd // wprd-command with value
-gg-ggg=value // ??
*/

func GetCode(op *Options) (string, error) {
	if op.CodeLine {
		return op.Code, nil
	}
	file := op.File
	// fmt.Printf("file#1: `%s`\n", file)
	// fix file path
	if len(op.RunDir) > 0 {
		file = filepath.Join(op.RunDir, file)
	}
	// fmt.Printf("file#2: `%s`\n", file)
	_, err := os.Stat(file)
	// fmt.Printf("file path err: %T \n %v \n", err, err)
	if errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("file `%s` is unreachable", file)
	} else if err != nil {
		return "", errors.Join(fmt.Errorf("stat error of file `%s` ", file), err)
	}
	scont, err := FileContent(file)
	if err != nil {
		return "", errors.Join(fmt.Errorf("file read err: file (%s)", file), err)
		// return "", err
	}
	// println("code#5: ", scont)
	return scont, nil
}

func FileContent(file string) (string, error) {
	cf, err := os.Open(file)
	fstat, srr := cf.Stat()
	if srr != nil {
		return "", errors.Join(fmt.Errorf("file content err: file (%s) stat", file), srr)
	}
	// println(fstat)
	fsize := fstat.Size()
	if err != nil {
		return "", fmt.Errorf("can't open file %s", file)
	}
	defer func() {
		if err := cf.Close(); err != nil {
			fmt.Printf("cli: close file error: %s \n", err.Error())
		}
	}()

	rb := bufio.NewReader(cf)
	buf := make([]byte, 1024)
	bcont := make([]byte, fsize)
	c := 0
	for {
		n, rrr := rb.Read(buf)
		if rrr != nil && rrr != io.EOF {
			return "", rrr
		}
		if n == 0 {
			// end of reading
			break
		}
		st := c * n
		copy(bcont[st:st+n], buf[0:n])
		c++
	}
	return string(bcont), nil
}

// -x // 1-letter key
var _key1 = regexp.MustCompile(`^-[a-zA-Z]$`)

// --com ; --com-mand // word-command
var _command = regexp.MustCompile(`^--[a-zA-Z\-_]+`)

type Options struct {
	File       string // "filename.et"
	ModName    string
	CodeLine   bool   // -c "some code"
	Code       string // -c "some code"
	Result     string // show result from varname -r ; --result
	Multirun   bool   // -l --multirun
	DataSource string // -s ; --datasource
	JsonFile   string // -f --json-file
	JsonSource string // -j ; --json-source
	PathRoot   string // -p ; --pathroot
	Import     string // -i --import
	ShowError  bool   // -e ; --show-error
	Prefix     string // --pref ">>>"
	Help       bool   // -h --help
	NoCode     bool
	RunDir     string
}

var cliWriter io.Writer

func PrintHelp() {
	hlp := []string{
		"Usage:",
		"    go run . filename.et [options]",
		"or",
		`    go run . -c "code line ..." [options] `,
		"Options:",
		`    -c | --codeline : code string to exec: -c "num = 10 + 100"`,
		`    -r | --result : show result, value is a name of variable with result: -r num `,
		`    --pref : line prefis for result output, default is ">> " : --pref "=> " `,
		`    -l | --multirun : run the code several times (depends of data source)`,
		`Datasource: source of data for executing code. List for multirun, Set of variables for single run.`,
		`    -s | --datasource : code that generates data:  `,
		`      -s "a=1, b=1000" ## several vars for single run `,
		`      -s "a, b, c = 1,2,3" ## another way to assign `,
		`      -s "[{'a':1},{'a':2},{'a':3},{'a':4}]" ## list of dicts, key is var name, for multirun `,
		`      -s "[{'a':i}; i<-[1..3]]" -l ## same, by comprehension `,
		`      -s "a: [1,2,3]" ## one var name with several values, for multirun" `,
		`    -j | --json-source : data in json format -j "{'a':1, 'b':1000}" `,
		`    -f | --json-file : data from json file -f "data.json" `,
		`Filesystem options.`,
		`    -p | --pathroot : root dir, matters for import`,
		`    -i | --import : import options`,
		`Info.`,
		`    -e | --error : show native golang runtime error `,
		`        with stacktrace caused by panic, mostly for debug `,
		`    -h | --help : this help`,
		``,
	}
	for _, line := range hlp {
		PrintLine(line)
	}
}

var pathDelim = regexp.MustCompile(`[/\\]`)

func RunOptions(opts map[string]string, order []string) *Options {
	op := &Options{Prefix: "\n"}
	if code, ok := opts["c"]; ok {
		op.CodeLine = true
		op.Code = code
	} else if code, ok := opts["codeline"]; ok {
		op.CodeLine = true
		op.Code = code
	}

	if res, ok := readOption(opts, "r", "result"); ok {
		op.Result = res
	}

	if _, ok := readOption(opts, "l", "multirun"); ok {
		op.Multirun = true
	}
	if ds, ok := readOption(opts, "s", "datasource"); ok {
		op.DataSource = ds
	}
	if jf, ok := readOption(opts, "f", "json-file"); ok {
		op.JsonFile = jf
	}
	if js, ok := readOption(opts, "j", "json-source"); ok {
		op.JsonSource = js
	}
	if js, ok := readOption(opts, "p", "pathroot"); ok {
		op.PathRoot = js
	}
	if iline, ok := readOption(opts, "i", "import"); ok {
		// -i "tdata.st1 > Point2, f1"
		// -i "module1; module2..."
		op.Import = iline
	}
	if _, ok := readOption(opts, "e", "show-error"); ok {
		op.ShowError = true
	}
	if _, ok := readOption(opts, "h", "help"); ok {
		op.Help = true
	}
	if pref, ok := readOption(opts, "", "pref"); ok {
		op.Prefix = pref
	}

	if !op.CodeLine {
		// no code line, use 1-st value as a source file
		if file, ok := opts["0"]; ok {
			op.File = file
			f := file
			extParts := strings.Split(f, ".") // split by extension dot: dir/file.et
			mPath := extParts[0]
			mName := mPath
			if len(extParts) > 1 {
				// TODO: resolve case if file path have more dots: ./a/b.et ; ../../a/b.et
				mParts := pathDelim.Split(mPath, 255)
				mName = strings.Join(mParts, ".")
			}
			op.ModName = mName
		} else {
			op.NoCode = true
			// return nil, fmt.Errorf("cli options: no code or file")
		}
	} else {
		// if code line
		op.ModName = "code-line"
	}

	return op
}

func readOption(opts map[string]string, key string, alias string) (string, bool) {
	if key != "" {
		if val, ok := opts[key]; ok {
			return val, true
		}
	} else if val, ok := opts[alias]; ok {
		return val, true
	}
	return "", false
}

func ParseArgs(args []string) (map[string]string, []string) {
	opts := make(map[string]string)
	keys := make([]string, len(args))
	var key string
	vnum := 0
	// var val string
	knum := 0
	add := func(val string) {
		opts[key] = val
		keys[knum] = key
		knum++
		key = ""
		// val = ""
	}
	for _, part := range args {
		plen := len(part)
		tkey := ""
		tval := ""
		if plen == 2 && _key1.MatchString(part) {
			// -x key
			tkey = string([]rune(part)[1:])
		} else if plen > 3 && _command.MatchString(part) {
			// -nn-nnn key
			tkey = string([]rune(part)[2:])
			if strings.Contains(tkey, "=") {
				tt := strings.SplitN(tkey, "=", 2)
				tkey = tt[0]
				tval = tt[1]
			}
		} else {
			// must be value
			tval = part
		}

		if tkey != "" {
			// command
			if key != "" {
				// fin prev command
				add("")
			}
			key = tkey
			if tval != "" {
				// --key=val
				add(tval)
			}
		} else {
			// value
			if key == "" {
				// key not defined previously
				// positional value
				posKey := fmt.Sprintf("%d", vnum)
				key = posKey
			}
			add(tval)
		}
	}
	if key != "" {
		// last command
		add("")
	}
	keyList := keys[0:knum]
	return opts, keyList
}

// e[ample:
// go run . -c "x = nn.fold(0, \c, x -> c + x)" -r x  -s "nn = [n ; n <- [1 .. 100]; n % 2 == 0]"
func DataFromCode(code string) (map[string]any, error) {
	clines := par.SplitCode(code)
	block, err := cases.TreeBlock(clines)
	if err != nil {
		// println("parsing error:", err.Error())
		return nil, err
	}
	cx := obb.NewContext(nil)
	cases.PreloadContext(cx)
	err = SingleRun(block, cx)
	if err != nil {
		return nil, err
	}
	rd := block.Get()
	if rd.Bad {
		return nil, fmt.Errorf("No data from datasource code")
	}
	// rv := rd.V
	// fmt.Printf("#2: %T \n", block.First())
	data, err := DSVals(block.First(), cx)
	if err != nil {
		return nil, err
	}
	return data, nil
}

/*
*
- for single run
assignment cases:
# single var
name = 'Olivia'
# few vars
a=1; b=2; c=3
# or
a, b, c = 1, 2, 3
# vars from dict expr
{'a':1, 'b':2, 'name':Omelia}

- for multirun
# list expression
[{'a':1, 'b':33}, {'a':2: 'b':55}]
# list comprehension
[{'a':i, 'b': b; i <- [1 .. 10]; b = (2+i)*11}]
# one var set: varname : [list | comprh | gen]
a:[1,2,3]
a:[1 .. 5]
*/
func DSVals(expr base.Expression, cx base.Context) (map[string]any, error) {
	switch rvv := expr.(type) {
	case *nodes.ListComprh, *nodes.ListExpr:
		// table for multirun, list of sets
		// should be list of dicts: [{varName: value, ...}, ,,,]
		lval := nodes.GetExprVal(rvv, nil)
		// fmt.Printf("#3 %T \n", lval)
		nn, ok := lval.(*obb.ListVal)
		if !ok {
			return nil, fmt.Errorf("cli dataset: not a list from list expr: %T ", nn)
		}

		// key "0" means list of dicts inside
		return map[string]any{"0": nn.Elems}, nil
	case *nodes.OperColon:
		// one var list
		left := rvv.Left
		lexp, ok := left.(*nodes.VarExpr)
		if !ok {
			return nil, fmt.Errorf("cli dataset: not a var on left of `:` : %T ", left)
		}
		// lvar := lexp.GetVar()
		vname := lexp.GetName()
		err := rvv.Right.Do(cx)
		if err != nil {
			return nil, err
		}
		rval := nodes.GetExprVal(rvv.Right, nil)
		// var valSet []any
		switch rseq := rval.(type) {
		case *obb.ListVal:
			vv := make([]any, len(rseq.Elems))
			for i, n := range rseq.Elems {
				vv[i] = map[string]any{vname: n}
			}
			return map[string]any{"0": vv}, nil
		case *nodes.SeqGenerator:
			// fmt.Printf("Generator %T, %v \n", rseq, rseq)
			gen := rseq
			gen.Init()
			vv := []any{}
			for {
				if gen.Finished() {
					break
				}
				nvals, err := gen.Next()
				if err != nil {
					return nil, err
				}
				// fmt.Printf("D#1 %s %v: %T %v\n", vname, nvals[0], nvals[1], nvals[1])
				vv = append(vv, map[string]any{vname: nvals[1]})
			}
			return map[string]any{"0": vv}, nil
		}

	case *nodes.DictExpr, *nodes.DictComprh:
		// set in dict, like json source
		exval := nodes.GetExprVal(rvv, nil)
		dval, ok := exval.(*obb.DictVal)
		if !ok {
			return nil, fmt.Errorf("cli dataset: not a dict from dict expr: %T", exval)
		}
		data, err := DVal2Map(dval)
		if err != nil {
			return nil, err
		}
		return data, nil
	case *nodes.OperAssign:
		// one var
		res := AssignedVars(cx)
		return res, nil
	case *nodes.SequenceComma:
		// set of vars, not sure
	case *nodes.SequenceSemicolon, *nodes.BlockExpr:
		// set of vars
		res := AssignedVars(cx)
		return res, nil
	}
	return nil, fmt.Errorf("cli dataset: incorrect expression, should be set of assignment or table (list of dicts). %T given", expr)
}

func AssignedVars(cx base.Context) map[string]any {
	vars := cx.VarList()
	res := make(map[string]any)
	for name, vr := range vars {
		res[name] = vr.Val
	}
	return res
}

// converts dict object into map will used in core run
func DVal2Map(src *obb.DictVal) (map[string]any, error) {
	res := make(map[string]any)
	for k, v := range src.Vmap {
		// fmt.Printf("DV2M#1 %T %T \n", k, v)
		ks, ok := k.(string)
		if !ok {
			return nil, fmt.Errorf("dict varset error: key not a string")
		}
		res[ks] = v
	}
	return res, nil
}

func DataFromJsonFile(jfile string) (map[string]any, error) {
	jsrc, err := FileContent(jfile)
	// println("#1", jsrc)
	if err != nil {
		return nil, err
	}
	return DataFromJson(jsrc)
}

func DataFromJson(jsrc string) (map[string]any, error) {
	var data map[string]any
	jsrc = strings.TrimLeft(jsrc, "\t \r\n")
	if jsrc[0] == '[' {
		// if list inside
		jsrc = fmt.Sprintf("{\"0\":%s}", jsrc)
	}
	// println("JJ:", jsrc)
	err := json.Unmarshal([]byte(jsrc), &data)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func SingleRun(block *nodes.BlockExpr, ctx base.Context) error {
	// cases.PreloadContext(ctx)
	terr := block.Do(ctx)
	if terr != nil {
		return terr
	}
	return nil
}

func PrintData(pref string, args []any) (any, error) {
	var wr io.Writer = os.Stdout
	// testing part
	if cliWriter != nil {
		// println("test writed")
		wr = cliWriter
	}
	pp := nodes.PreparePrint(args)
	if pref != "" {
		// print(pref)
		fmt.Fprint(wr, pref)
	}
	// println("PD1")
	fmt.Fprintln(wr, pp...)
	return nil, nil
}

func PrintLine(s string) (any, error) {
	var wr io.Writer = os.Stdout
	// testing part
	if cliWriter != nil {
		// println("test writed")
		wr = cliWriter
	}
	// pp := nodes.PreparePrint(args)
	// if pref != "" {
	// 	// print(pref)
	// 	fmt.Fprint(wr, pref)
	// }
	// println("PD1")
	fmt.Fprintln(wr, s)
	return nil, nil
}

var absPath = regexp.MustCompile(`^(?:[A-Z]\:\\)|(/).*`)

// var relativePath = rgexp.MustCompile(`^[^/].*`)

func RunPath(runDir, optPath string) string {
	// relative path
	if !absPath.MatchString(optPath) {
		// println("no absolute", optPath)
		rp := strings.TrimRight(runDir, "\\/")
		op := strings.Trim(optPath, "\\/")
		return filepath.Join(rp, op)
	}
	// absolute path
	return strings.TrimRight(optPath, "\\/")
}

func ParseImport(line string) ([]*nodes.ImportExpr, error) {
	// split several modules
	modSet := strings.Split(line, ";")
	crop := 0
	res := make([]*nodes.ImportExpr, len(modSet))
	i := 0
	for _, part := range modSet {
		part = strings.TrimRight(part, " \t")
		part = "import " + part
		if len(part) == 0 {
			crop++
			continue
		}
		px := &par.SplitContext{}
		elems := par.SplitLine([]rune(part), px)
		lnt := &cases.LineTree{}
		state, err := cases.CaseImport(elems, lnt)
		if err != nil {
			return nil, err
		}
		if !state.Done {
			return nil, fmt.Errorf("cli import: parse undone: `%s`", part)
		}
		modExpr := state.Expr.(*nodes.ImportExpr)
		res[i] = modExpr
		i++
	}
	return res[0 : len(res)-crop], nil
}

func PreloadModules(set []*nodes.ImportExpr, rcx base.Context) error {
	for _, mod := range set {
		err := mod.Preload(rcx)
		if err != nil {
			return err
		}
	}
	return nil
}

func ImportModules(set []*nodes.ImportExpr, mcx base.Context) error {
	for _, mod := range set {
		err := mod.Do(mcx)
		if err != nil {
			return err
		}
	}
	return nil
}
