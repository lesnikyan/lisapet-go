package main

import (
	"fmt"
	"os"

	"github.com/lesnikyan/lisapet-go/base"
	"github.com/lesnikyan/lisapet-go/cases"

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
	err := CliRun(options)
	if err != nil {
		panic(fmt.Sprintf("get code error: %s", err.Error()))
	}
}

func CliRun(options *Options) error {
	code, err := GetCode(options)
	if err != nil {
		return fmt.Errorf("get code error: %s", err.Error())
	}
	if options.Multirun {

	} else {

	}
	var vardata map[string]any
	if options.DataSource != "" {
		// data from LP-code
		data, err := DataFromCode(options.DataSource)
		if err != nil {
			return fmt.Errorf("get json data#1 error: %s", err.Error())
		}
		vardata = data
	}
	if options.JsonSource != "" {
		data, err := DataFromJson(options.JsonSource)
		if err != nil {
			return fmt.Errorf("get datasource error: %s", err.Error())
		}
		vardata = data
	} else if options.JsonFile != "" {
		data, err := DataFromJsonFile(options.JsonFile)
		if err != nil {
			return fmt.Errorf("get json data#2 error: %s", err.Error())
		}
		vardata = data
	}

	// parse code
	clines := par.SplitCode(code)
	block, err := cases.TreeBlock(clines)
	if err != nil {
		return fmt.Errorf("parsing error: %s", err.Error())
	}
	// if not multirun, incoming data reads as a single set
	if !options.Multirun {
		ctx := obb.NewContext(nil)
		if vardata != nil {
			VarToContext(ctx, vardata)
		}
		rerr := SingleRun(block, ctx)
		if rerr != nil {
			return fmt.Errorf("run error: %s", rerr.Error())
		}
		PostExec(ctx, options)
	} else {
		// if multiran incoming data reads as a sequence of sets for many executions
		dd, ok := vardata["0"]
		if !ok {
			return fmt.Errorf("run error: no data for multirun")
		}
		dlist, ok := dd.([]any)
		if !ok {
			return fmt.Errorf("run error: wrong data for multirun %T \n", dd)
		}
		// dataset = dlist
		for _, data := range dlist {
			// DVal2Map
			dobj, ok := data.(*obb.DictVal)
			if !ok {
				return fmt.Errorf("run error#5: wrong data for multirun %T \n", data)
			}
			dataset, err := DVal2Map(dobj)
			if err != nil {
				return fmt.Errorf("run error#6: dict conversion error: %s", err.Error())
			}
			ctx := obb.NewContext(nil)
			VarToContext(ctx, dataset)
			rerr := SingleRun(block, ctx)
			if rerr != nil {
				return fmt.Errorf("run error: %s", rerr.Error())
			}
			PostExec(ctx, options)
		}
	}
	return nil
}

func PostExec(ctx base.Context, options *Options) error {
	if options.Result != "" {
		// show result
		rname := options.Result
		rv := ctx.GetVar(rname)
		if rv == nil {
			fmt.Printf("result error: cant find variable %s \n", rname)
			return fmt.Errorf("result error: cant find variable %s \n", rname)
		}
		pdata := []any{rv.Val}
		PrintData(">>", pdata)
	}
	return nil
}

func VarToContext(cx base.Context, data map[string]any) {
	for k, val := range data {
		vr := &base.Var{Val: val, Name: k}
		cx.AddVar(vr)
	}
}
