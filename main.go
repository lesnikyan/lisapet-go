package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/lesnikyan/lisapet-go/base"
	"github.com/lesnikyan/lisapet-go/cases"
	"github.com/lesnikyan/lisapet-go/nodes"

	obb "github.com/lesnikyan/lisapet-go/objects"
	par "github.com/lesnikyan/lisapet-go/parser"
)

var testCtx base.Context

func MainSetTestContext(cx base.Context) {
	testCtx = cx
}

func main() {
	args := os.Args
	DoMain(args)
}

func DoMain(args []string) {

	// parse options
	opts, keys := ParseArgs(args[1:])

	// var options *Options
	options := RunOptions(opts, keys)

	if options.Help {
		PrintHelp()
		return
	}
	if options.NoCode {
		HandleError("options error", fmt.Errorf("no codeline or file"))
		PrintHelp()
		return
	}

	// catch execution panic in common case
	if !options.ShowError {
		defer func() {
			if rec := recover(); rec != nil {
				// fmt.Printf("recovers: %T \n%v \n", rec, rec)
				if rcerr, ok := rec.(error); ok {
					// println("rc:", rcerr)
					HandleError("recovered", rcerr)
				} else {
					fmt.Printf("unknown error: %v \n", rec)
				}
			}
		}()
	}

	// exec code
	err := CliRun(options)
	if err != nil {
		HandleError("exec error", err)
	}
}

func HandleError(erpref string, err error) {
	fmt.Printf("Fatal! %s: %s \n", erpref, err.Error())
}

func CliRun(options *Options) error {
	runDir := mainGetDirPath()
	// fmt.Printf(" rdir#1: %s \n", runDir)
	if len(options.PathRoot) > 0 {
		runDir = RunPath(runDir, options.PathRoot)
	}
	options.RunDir = runDir
	// fmt.Printf(" rdir#2: %s \n", runDir)
	code, err := GetCode(options)
	if err != nil {
		return errors.Join(fmt.Errorf("get code error:"), err)
		// return fmt.Errorf("get code error: %s", err.Error())
	}
	var vardata map[string]any
	if options.DataSource != "" {
		// data from LP-code
		data, err := DataFromCode(options.DataSource)
		if err != nil {
			return fmt.Errorf("get source data#1 error: %s", err.Error())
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
	rootCx := testCtx
	if rootCx == nil {
		rootCx = obb.NewRootContext(nil)
		cases.PreloadContext(rootCx)
	}
	rootCx.SetRootDir(runDir)
	nodes.SetTreeBuilder(cases.BuildTree)
	// nodes.ModT01(runDir)

	// preload imports
	var modImports []*nodes.ImportExpr
	if options.Import != "" {
		impSet, err := ParseImport(options.Import)
		if err != nil {
			return fmt.Errorf("run import error: %s", err.Error())
		}
		if len(impSet) != 0 {
			err := PreloadModules(impSet, rootCx)
			if err != nil {
				return fmt.Errorf("run import error: %s", err.Error())
			}
		}
		modImports = impSet
	}

	// fmt.Printf("run module: %s >>\n", options.ModName)
	// if not multirun, incoming data reads as a single set
	if !options.Multirun {
		ctx := obb.NewModuleContext(options.ModName, rootCx)
		if vardata != nil {
			VarToContext(ctx, vardata)
		}
		if modImports != nil {
			ImportModules(modImports, ctx)
		}
		rerr := SingleRun(block, ctx)
		if rerr != nil {
			return fmt.Errorf("run error: %s", rerr.Error())
		}
		PostExec(ctx, options)
	} else {
		// if multiran incoming data reads as a sequence of sets for many executions
		// for k := range maps.Keys(vardata) {
		// 	println(k)
		// }
		// println("MD", strings.Join([]string(), " "))
		dd, ok := vardata["0"]
		if !ok {
			return fmt.Errorf("run error: no data for multirun")
		}
		dlist, ok := dd.([]any)
		if !ok {
			return fmt.Errorf("run error: wrong data for multirun %T \n", dd)
		}
		// dataset = dlist
		var dataset map[string]any
		for _, data := range dlist {
			switch dobj := data.(type) {
			case *obb.DictVal:
				// if !ok {
				// 	return fmt.Errorf("run error#5: wrong data for multirun %T \n", data)
				// }
				dataset, err = DVal2Map(dobj)
				if err != nil {
					return fmt.Errorf("run error#6: dict conversion error: %s", err.Error())
				}
			case map[string]any:
				dataset = dobj
			default:
				return fmt.Errorf("run error#5: wrong data for multirun %T \n", data)
			}
			ctx := obb.NewModuleContext(options.ModName, rootCx)
			if modImports != nil {
				ImportModules(modImports, ctx)
			}
			VarToContext(ctx, dataset)
			rerr := SingleRun(block, ctx)
			if rerr != nil {
				return fmt.Errorf("run error: %s", rerr.Error())
			}
			err = PostExec(ctx, options)
			if err != nil {
				return err
			}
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
			// fmt.Printf("result error: cant find variable %s \n", rname)
			return fmt.Errorf("result error: cant find variable %s \n", rname)
		}
		pdata := []any{rv.Val}
		pref := ">> "
		if options.Prefix != "\n" {
			pref = options.Prefix
		}
		PrintData(pref, pdata)
	}
	return nil
}

func VarToContext(cx base.Context, data map[string]any) {
	for k, val := range data {
		vr := &base.Var{Val: val, Name: k}
		cx.AddVar(vr)
	}
}

func mainGetDirPath() string {
	// mostly for tests
	// or run from project dir: `go run .`
	_, filename, _, _ := runtime.Caller(0)
	dir := filepath.Dir(filename)
	return filepath.Join(dir, "")
}
