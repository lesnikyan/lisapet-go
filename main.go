package main

import (
	"fmt"
	"os"

	"github.com/lesnikyan/lisapet-go/base"
	"github.com/lesnikyan/lisapet-go/cases"
	"github.com/lesnikyan/lisapet-go/nodes"

	// "github.com/lesnikyan/lisapet-go/base"
	// "github.com/lesnikyan/lisapet-go/nodes"
	obb "github.com/lesnikyan/lisapet-go/objects"
	par "github.com/lesnikyan/lisapet-go/parser"
)

func main() {
	// parse options
	args := os.Args
	// println(strings.Join(args, "; "))
	// appPath := args[0]
	opts, keys := ParseArgs(args[1:])
	// for _, k := range keys {
	// 	v := opts[k]
	// 	fmt.Printf("arg: %s : `%s` \n", k, v)
	// }
	options := RunOptions(opts, keys)
	code, err := GetCode(options)
	if err != nil {
		panic(fmt.Sprintf("get code error: %s", err.Error()))
	}

	var vardata map[string]any
	if options.DataSource != "" {
		// TODO: data from LP-code
	}
	if options.JsonSource != "" {
		data, err := DataFromJson(options.JsonSource)
		if err != nil {
			panic(fmt.Sprintf("get json data#1 error: %s", err.Error()))
		}
		vardata = data
	} else if options.JsonFile != "" {
		data, err := DataFromJsonFile(options.JsonFile)
		if err != nil {
			panic(fmt.Sprintf("get json data#2 error: %s", err.Error()))
		}
		vardata = data
	}

	// parse code
	clines := par.SplitCode(code)
	block, err := cases.TreeBlock(clines)
	if err != nil {
		println("parsing error:", err.Error())
	}
	ctx := obb.NewContext(nil)
	cases.PreloadContext(ctx)
	// TODO: set data to context
	if vardata != nil {
		VarToContext(ctx, vardata)
	}
	terr := block.Do(ctx)
	if terr != nil {
		println("run error:", terr.Error())
	}
	if options.Result != "" {
		// show result
		rname := options.Result
		rv := ctx.GetVar(rname)
		if rv == nil {
			fmt.Printf("result error: cant find variable %s \n", rname)
			return
		}
		pdata := []any{">>", rv.Val}
		nodes.PrintData(pdata)
		// print(">>", rv.Val)
	}
}

func CliRun() error {

	return nil
}

func VarToContext(cx base.Context, data map[string]any) {
	for k, val := range data {
		vr := &base.Var{Val: val, Name: k}
		cx.AddVar(vr)
	}
}
