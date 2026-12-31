package cases

import (
	"fmt"
	"strings"
	"testing"

	"github.com/lesnikyan/lisapet-go/base"
	"github.com/lesnikyan/lisapet-go/nodes"
	obb "github.com/lesnikyan/lisapet-go/objects"
	par "github.com/lesnikyan/lisapet-go/parser"
	"github.com/stretchr/testify/assert"
)

func PreloadContext(cx base.Context) {
	// fmt.Printf("== preload cx: %d\n", cx.(*obb.Context).Id)
	nodes.PreloadTypes(cx)
	nodes.PreloadConstr(cx)
	nodes.PreloadFuncs(cx)
	nodes.BuiltMethods(cx)
	nodes.PreloadServFuncs(cx)
}

// convert []T to []any
func Anynn[T any](vals []T) []any {
	r := make([]any, len(vals))
	for i, n := range vals {
		var x any = n
		switch v := x.(type) {
		case obb.Glif:
			x = rune(v)
		case int:
			x = int64(v)
		case []int64:
			x = Anynn(v)
		}
		r[i] = x
	}
	return r
}

func Anis(vals ...any) []any {
	return Anynn(vals)
}

// for tuples

type Tup struct {
	elems []any
}

func tanynn[T any](vals []T) *Tup {
	vv := Anynn(vals)
	return &Tup{elems: vv}
}

func Tanis(vals ...any) *Tup {
	return &Tup{Anynn(vals)}
}

func Gf(s string) obb.Glif {
	return obb.Glif([]rune(s)[0])
}

type dk = map[any]any

func tval(val any) any {
	var ak any = val
	switch tk := val.(type) {
	case int:
		ak = int64(tk)
	case float32:
		ak = float64(tk)
	case dk:
		ak = adk(tk)
	}
	return ak
}

func adk(src dk) dk {
	res := make(dk)
	for k, v := range src {
		var ak any = tval(k)
		var av any = tval(v)
		res[ak] = av
	}
	return res
}

type TRx struct {
	Ptt string
}

func Rx(s string) *TRx {
	return &TRx{Ptt: s}
}

// prepare test result
func pres(src any) any {
	// fmt.Printf("pres#1: (%T, %v) \n", src, src)
	switch val := src.(type) {
	case int:
		return int64(val)
	case int64, string, bool, float64:
		return val
	case obb.Glif:
		return rune(val)
	case base.Mur:
		return mr(val)
	case *obb.Regexp:
		return Rx(val.Src)
	case *obb.Maybe:
		if val.IsNone() {
			return val
		}
		vv := pres(val.Val)
		return Tmay(vv)
	case *obb.ListVal:
		r := make([]any, len(val.Elems))
		for i, vv := range val.Elems {
			r[i] = pres(vv)
		}
		return r
	case *obb.TupleVal:
		r := make([]any, len(val.Elems))
		for i, vv := range val.Elems {
			r[i] = pres(vv)
		}
		return &Tup{elems: r}
	case *obb.DictVal:
		r := make(map[any]any)
		for k, v := range val.Vmap {
			r[pres(k)] = pres(v)
		}
		return r
	case *obb.StructInst:
		// r := make(map[string]any)
		r := make(dk)
		for k, v := range val.Vals {
			r[k] = pres(v)
		}
		tst := Stf(val.Def.Name, r)
		return tst
		// default:
		// 	fmt.Println("pres: no case")
	}
	return src
}

func Tnull() obb.Null {
	return obb.Null{}
}

func TrunkString(s string) string {
	sRns := []rune(s)
	n := 100
	if len(sRns) < 100 {
		n = len(sRns)
	}
	cr := sRns[:n]
	return string(cr)
}

type TStruct struct {
	Name string // type name
	Vals map[string]any
}

// test object of Struct and fields
func Stf(name string, vals dk) *TStruct {
	dd := adk(vals)
	svals := map[string]any{}
	for k, v := range dd {
		if name, ok := k.(string); ok {
			svals[name] = v
		}
	}
	return &TStruct{Name: name, Vals: svals}
}

func Tmay(v any) *obb.Maybe {
	if v == nil {
		return obb.None()
	}
	return obb.Some(pres(v))
}

type TTst2 = struct {
	Src   string // code
	Vname string // var
	Res   any    // exp
}

type TTst = struct {
	src   string // code
	vname string // var
	res   any    // exp
}

type TStr string

func (s TStr) repl(a string, b string) string {
	return strings.ReplaceAll(string(s), a, b)
}

type mr base.Mur

func MockedPrint(cx base.Context, args []any) (any, error) {
	pp := nodes.PreparePrint(args)
	printLine := fmt.Sprintln(pp...)
	vname := "#print-result"
	xroot := cx.GetRoot()
	vr := xroot.GetVar(vname)
	// fmt.Printf("mock-print: cx(%d) var: `%s` \n", cx.(*obb.Context).Id, vname)
	if vr == nil {
		vr = &base.Var{Name: vname, Val: ""}
		xroot.AddVar(vr)
	}
	prev, ok := vr.Val.(string)
	if !ok {
		return nil, fmt.Errorf("mock-print: var `%s` should be string but %T ", vname, vr.Val)
	}

	vr.Val = prev + printLine
	return nil, nil
}

func MockFunc(cx base.Context, name string, fun func(base.Context, []any) (any, error)) {
	elem := cx.GetElem("print")
	if elem.No {
		panic(fmt.Sprintf("mock builtins: cannot find `%s` function ", name))
	}
	printFunc, ok := elem.V.(*nodes.NFunc)
	if !ok {
		panic(fmt.Sprintf("mock builtins: builtin func `%s` is not *NFunc, but %T", name, fun))
	}
	printFunc.SetFunc(fun)
}

func MockBuiltins(cx base.Context) {
	MockFunc(cx, "print", MockedPrint)
}

func TestPreload(cx base.Context) {
	PreloadContext(cx)
	MockBuiltins(cx)
}

func LoadTestCode(code string) (*nodes.BlockExpr, error) {
	clines := par.SplitCode(code)
	block, err := TreeBlock(clines)
	if err != nil {
		return nil, err
	}
	// TestPreload(ctx)
	return block, nil
}

func GetTestResult(t *testing.T, ctx base.Context, vname string) any {
	// fmt.Printf("get-res: cx(%d) var: `%s`\n ", ctx.(*obb.Context).Id, vname)
	vr := ctx.GetVar(vname)
	var val any
	if vr == nil {
		vel := ctx.GetElem(vname)
		if vel.No {
			assert.Failf(t, "No expected Var or elem", "var name: `%s`", vname)
			return nil
		}
		val = vel.V
		// fmt.Printf(" TT#0: %T %v\n", val, val)
	} else {
		val = vr.Val
	}
	return val
}

func RunTCodeVarExp(t *testing.T, i int, tt TTst) {
	t.Run(fmt.Sprintf("Test, %d) %s >>", i, TrunkString(tt.src)), func(t2 *testing.T) {
		rcx := obb.NewRootContext(nil)
		TestPreload(rcx)
		ctx := obb.NewContext(rcx)
		block, err := LoadTestCode(tt.src[1:])
		assert.Nil(t, err)
		// t.Log("--- --- --- Do ...")
		terr := block.Do(ctx)
		if terr != nil {
			assert.Fail(t2, terr.Error())
			return
		}
		// var val any
		// vr := ctx.GetVar(tt.vname)
		// // t.Log("tt#vr", vr)
		// if vr == nil {
		// 	vel := ctx.GetElem(tt.vname)
		// 	if vel.No {
		// 		assert.Fail(t2, "No expected Var or elem")
		// 		return
		// 	}
		// 	val = vel.V
		// 	// fmt.Printf(" TT#0: %T %v\n", val, val)
		// } else {
		// 	val = vr.Val
		// }
		val := GetTestResult(t, ctx, tt.vname)
		// fmt.Printf("tt#Var#1  vr(%T, %v)  val(%T, %v) \n", vr, vr, val, val)
		switch vobj := val.(type) {
		case *obb.Function:
			// fmt.Printf("tt#ListVal#1  (%T, %v)  (%T, %v) len: %d \n", tt.res, tt.res, vobj, vobj, len(vobj.Elems))
			assert.Equal(t2, tt.res, vobj.GetName())
		case *obb.ListVal:
			// fmt.Printf("tt#ListVal#1  (%T, %v)  (%T, %v) len: %d \n", tt.res, tt.res, vobj, vobj, len(vobj.Elems))
			tres := pres(vobj)
			res, ok := tres.([]any)
			assert.True(t2, ok)
			// fmt.Printf("tt#ListVal#2  (%T, %v)   len: %d \n", res, res, len(res))
			assert.Equal(t2, tt.res, res)
		case *obb.TupleVal:
			// fmt.Printf("tt#TupleVal#1  (%T, %v)  (%T, %v) len: %d \n", tt.res, tt.res, vobj, vobj, len(vobj.Elems))
			tup, ok := tt.res.(*Tup)
			if !ok {
				assert.Fail(t2, fmt.Sprintf("Tuple has gotten but test exp: : %T", tt.res))
			}
			tres := pres(vobj)
			res, ok := tres.(*Tup)
			assert.Equal(t2, tup, res)
		case *obb.DictVal:
			// fmt.Printf("tt#DictVal#1  (%T, %v)  (%T, %v) len: %d \n", tt.res, tt.res, vobj, vobj, len(vobj.Vmap))
			tm, tok := tt.res.(map[any]any)
			assert.True(t2, tok)
			res := pres(vobj)
			assert.Equal(t2, tm, res)
		case int64:
			// fmt.Printf("tt#int  (%T, %v)  (%T, %v) \n", vr, vr, vobj, vobj)
			assert.Equal(t2, tt.res, vobj)
		case byte:
			// fmt.Printf("tt#int  (%T, %v)  (%T, %v) \n", vr, vr, vobj, vobj)
			assert.Equal(t2, tt.res, vobj)
		case float64:
			// fmt.Printf("tt#float  (%T, %v)  (%T, %v) \n", vr, vr, vobj, vobj)
			assert.Equal(t2, tt.res, vobj)
		case bool:
			// fmt.Printf("tt#bool  (%T, %v)  (%T, %v) \n", vr, vr, vobj, vobj)
			assert.Equal(t2, tt.res, vobj)
		case string:
			// fmt.Printf("tt#string  (%T, %v)  (%T, %v) \n", vr, vr, vobj, vobj)
			assert.Equal(t2, tt.res, vobj)
		case obb.Glif:
			// fmt.Printf("tt#Glif  (%T, %v)  (%T, %v) \n", vr, vr, vobj, vobj)
			// pp := string(rune(vobj))
			assert.Equal(t2, tt.res, rune(vobj))
		case obb.Null:
			// fmt.Printf("tt#Null:  (%T, %v)  <Null> result \n", vr, vr)
			assert.Equal(t2, tt.res, vobj)
		case *obb.StructInst:
			// fmt.Printf("tt#StructInst  (%T, %v)  (%T, %v) \n", vr, vr, vobj, vobj)
			// tt.res.(*obb.StructInst)
			ts, tok := tt.res.(*TStruct)
			assert.True(t2, tok)
			assert.Equal(t2, ts.Name, vobj.Def.Name)
			tstr := pres(vobj)
			assert.Equal(t2, ts, tstr)
		case base.Mur:
			// fmt.Printf("tt#Mur  (%T, %v)  (%T, %v) \n", vr, vr, vobj, vobj)
			assert.Equal(t2, tt.res, pres(vobj))
		case obb.Bytes:
			// fmt.Printf("tt#Bytes  (%T, %v)  (%T, %v) \n", vr, vr, vobj, vobj)
			assert.Equal(t2, tt.res, vobj)
		case *obb.Regexp:
			// fmt.Printf("tt#*Regexp  (%T, %v)  (%T, %v) \n", vr, vr, vobj, vobj)
			res := pres(vobj)
			assert.Equal(t2, tt.res, res)
		case *obb.Maybe:
			// fmt.Printf("tt#Bytes  (%T, %v)  (%T, %v) \n", vr, vr, vobj, vobj)
			// assert.Equal(t2, tt.res, vobj)
			res := pres(vobj)
			assert.Equal(t2, tt.res, res)
		default:
			vr := ctx.GetVar(tt.vname)
			fmt.Printf("tt#default:  (%T, %v)  (%T, %v) \n", vr, vr, vobj, vobj)
			assert.Fail(t2, "unknown test result")
		}
		// fmt.Println("tt3>", vr, vr.Name, vr.Val)
	})
}

func RunTCodeWContext(t *testing.T, i int, tt *TTst, ctx *obb.Context) {
	t.Run(fmt.Sprintf("Test.Cx, %d) %s >>", i, TrunkString(tt.src)), func(t2 *testing.T) {
		// rcx := obb.NewRootContext(nil)
		// ctx := obb.NewContext(rcx)
		block, err := LoadTestCode(tt.src[1:])
		// TestPreload(ctx.GetRoot())
		assert.Nil(t, err)
		// t.Log("--- --- --- Do ...")
		terr := block.Do(ctx)
		if terr != nil {
			assert.Fail(t2, terr.Error())
			return
		}
		var val any
		vr := ctx.GetVar(tt.vname)
		// t.Log("tt#vr", vr)
		if vr == nil {
			vel := ctx.GetElem(tt.vname)
			if vel.No {
				assert.Fail(t2, "No expected Var or elem")
				return
			}
			val = vel.V
			// fmt.Printf(" TT#0: %T %v\n", val, val)
		} else {
			val = vr.Val
		}
		// fmt.Printf("tt#Var#1  vr(%T, %v)  val(%T, %v) \n", vr, vr, val, val)
		switch vobj := val.(type) {
		case *obb.Function:
			// fmt.Printf("tt#ListVal#1  (%T, %v)  (%T, %v) len: %d \n", tt.res, tt.res, vobj, vobj, len(vobj.Elems))
			assert.Equal(t2, tt.res, vobj.GetName())
		case *obb.ListVal:
			// fmt.Printf("tt#ListVal#1  (%T, %v)  (%T, %v) len: %d \n", tt.res, tt.res, vobj, vobj, len(vobj.Elems))
			tres := pres(vobj)
			res, ok := tres.([]any)
			assert.True(t2, ok)
			// fmt.Printf("tt#ListVal#2  (%T, %v)   len: %d \n", res, res, len(res))
			assert.Equal(t2, tt.res, res)
		case *obb.TupleVal:
			// fmt.Printf("tt#TupleVal#1  (%T, %v)  (%T, %v) len: %d \n", tt.res, tt.res, vobj, vobj, len(vobj.Elems))
			tup, ok := tt.res.(*Tup)
			if !ok {
				assert.Fail(t2, fmt.Sprintf("Tuple has gotten but test exp: : %T", tt.res))
			}
			tres := pres(vobj)
			res, ok := tres.(*Tup)
			assert.Equal(t2, tup, res)
		case *obb.DictVal:
			// fmt.Printf("tt#DictVal#1  (%T, %v)  (%T, %v) len: %d \n", tt.res, tt.res, vobj, vobj, len(vobj.Vmap))
			tm, tok := tt.res.(map[any]any)
			assert.True(t2, tok)
			res := pres(vobj)
			assert.Equal(t2, tm, res)
		case int64:
			// fmt.Printf("tt#int  (%T, %v)  (%T, %v) \n", vr, vr, vobj, vobj)
			assert.Equal(t2, tt.res, vobj)
		case byte:
			// fmt.Printf("tt#int  (%T, %v)  (%T, %v) \n", vr, vr, vobj, vobj)
			assert.Equal(t2, tt.res, vobj)
		case float64:
			// fmt.Printf("tt#float  (%T, %v)  (%T, %v) \n", vr, vr, vobj, vobj)
			assert.Equal(t2, tt.res, vobj)
		case bool:
			// fmt.Printf("tt#bool  (%T, %v)  (%T, %v) \n", vr, vr, vobj, vobj)
			assert.Equal(t2, tt.res, vobj)
		case string:
			// fmt.Printf("tt#string  (%T, %v)  (%T, %v) \n", vr, vr, vobj, vobj)
			assert.Equal(t2, tt.res, vobj)
		case obb.Glif:
			// fmt.Printf("tt#Glif  (%T, %v)  (%T, %v) \n", vr, vr, vobj, vobj)
			// pp := string(rune(vobj))
			assert.Equal(t2, tt.res, rune(vobj))
		case obb.Null:
			// fmt.Printf("tt#Null:  (%T, %v)  <Null> result \n", vr, vr)
			assert.Equal(t2, tt.res, vobj)
		case *obb.StructInst:
			// fmt.Printf("tt#StructInst  (%T, %v)  (%T, %v) \n", vr, vr, vobj, vobj)
			// tt.res.(*obb.StructInst)
			ts, tok := tt.res.(*TStruct)
			assert.True(t2, tok)
			assert.Equal(t2, ts.Name, vobj.Def.Name)
			tstr := pres(vobj)
			assert.Equal(t2, ts, tstr)
		case base.Mur:
			// fmt.Printf("tt#Mur  (%T, %v)  (%T, %v) \n", vr, vr, vobj, vobj)
			assert.Equal(t2, tt.res, pres(vobj))
		case obb.Bytes:
			// fmt.Printf("tt#Bytes  (%T, %v)  (%T, %v) \n", vr, vr, vobj, vobj)
			assert.Equal(t2, tt.res, vobj)
		case *obb.Regexp:
			// fmt.Printf("tt#*Regexp  (%T, %v)  (%T, %v) \n", vr, vr, vobj, vobj)
			res := pres(vobj)
			assert.Equal(t2, tt.res, res)
		case *obb.Maybe:
			// fmt.Printf("tt#Bytes  (%T, %v)  (%T, %v) \n", vr, vr, vobj, vobj)
			// assert.Equal(t2, tt.res, vobj)
			res := pres(vobj)
			assert.Equal(t2, tt.res, res)
		default:
			fmt.Printf("tt#default:  (%T, %v)  (%T, %v) \n", vr, vr, vobj, vobj)
			assert.Fail(t2, "unknown test result")
		}
		// fmt.Println("tt3>", vr, vr.Name, vr.Val)
	})
}
