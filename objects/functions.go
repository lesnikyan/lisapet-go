package objects

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/lesnikyan/lisapet-go/base"
)

type ArgExp struct {
	Name string
	// VExp       *VarExpr
	Varp       *base.Var
	Type       *base.Type
	StrictType bool
	Variadic   bool

	res any
}

func (ax *ArgExp) Get(cx base.Context) *base.Val {
	// return ax.VExp.Get()
	return nil
}

type Function struct {
	Name string

	// defArgs map[string]*base.Var
	defVals map[string]*base.Val
	argVals []any
	nmVals  map[string]any
	dfnArgs []base.Expression
	// Args    []*ArgExp
	mtInst *ArgExp // obj instance for method

	// Block  *BlockExpr
	Block  FSubBlock
	defCtx base.Context

	res    any
	resVal *base.Val
}

func (fn *Function) SetArgVals(vals []any, nvals map[string]any) {
	// fmt.Printf(" Fu.SetArgVals  ovs=%d, nvs:%d  \n", len(vals), len(nvals))
	fn.Block.SetArgVals(vals, nvals)
}

func (fn *Function) ArgCount() int {
	return fn.Block.ArgCount()
}

func (fn *Function) Do(cx base.Context) error {
	fn.res = nil
	fn.resVal = nil

	// fmt.Printf(" ---- ob.Fu.Do#1 <%s> \n", fn.Name)

	// inner context
	inCx := fn.defCtx.SubContext()
	err := fn.Block.Do(inCx)
	if err != nil {
		// fmt.Printf(" ---- ob.Fu.Do#3 Error: %v \n", err)
		return err
	}
	res := fn.Block.Get()
	// fmt.Printf(" ---- ob.Fu (%s).Do#4 (%T, %v) \n", fn.GetName(), res, res)
	fn.resVal = res
	return nil
}

func (fn *Function) Get() *base.Val {
	// return base.NewVal(fn.res)
	return fn.resVal
}

func (fn *Function) GetName() string {
	return fn.Name
}

func (fn *Function) Overloadable() bool {
	return fn.Block.IsOverr()
}

func NewFunction(name string, block FSubBlock, ctx base.Context) *Function {
	return &Function{Name: name, Block: block, defCtx: ctx}
}

// / =======================
type FSubBlock interface {
	SetArgVals(vals []any, nvals map[string]any)
	AddArg(arg *ArgExp)
	PrepareArgs(cx base.Context) error
	Do(cx base.Context) error
	Get() *base.Val
	GetPopUp() *base.PopUp
	ArgCount() int
	ArgTypes() []*base.Type
	IsOverr() bool
}

func FuncArgsKey(fn base.FuncVal) string {
	// num := fn.ArgCount()
	var tts []*base.Type
	switch fin := fn.(type) {
	case *Function:
		bk := fin.Block
		tts = bk.ArgTypes()
	default:
		panic(fmt.Sprintf(" func object %T, hasn't overloaded yet", fn))
	}
	return ArgsKey(tts)
}

// key by arg type list
func ArgsKey(argt []*base.Type) string {
	num := len(argt)
	tids := make([]string, len(argt))
	for i, t := range argt {
		tids[i] = strconv.FormatInt(int64(t.Id), 32)
	}
	return fmt.Sprintf("%d#%s", num, strings.Join(tids, "."))
}

func ArgNumeKey(num int) string {
	return fmt.Sprintf("%d", num)
}

/*
arg type cases:
function(any, any) // by arg num
function(any, any=defval) // can't overload
function(any...) // can't overload
function(int, int, string) // by arg types

key: `{num}#{typeId}.{typeId}.{typeId}`
*/

type OverFunc struct {
	Name  string
	Funcs map[string]base.FuncVal
}

func (fn *OverFunc) Overloadable() bool {
	// OverFunc if not object for overload, just container
	return false
}

func NewOverFunc(name string) *OverFunc {
	fmap := make(map[string]base.FuncVal)
	return &OverFunc{Name: name, Funcs: fmap}
}

func (ov *OverFunc) AddFunc(fn base.FuncVal) error {
	nkey := ArgNumeKey(fn.ArgCount())

	// fmt.Printf("ADD: N-key: %s \n", nkey)
	if nfun, ok := ov.Funcs[nkey]; ok {
		// found func with the same number of args
		if nfun != nil {
			// didn't overloaded yet
			prevKey := FuncArgsKey(nfun)
			ov.Funcs[prevKey] = nfun
			// delete(ov.Funcs, nkey)
			// remember overloaded n-key
			ov.Funcs[nkey] = nil // nil is mark that such arg number was overloaded
		}
		// new func
		key := FuncArgsKey(fn)
		if _, ok := ov.Funcs[key]; ok {
			return fmt.Errorf("same func alreade overloaded name: %s key: %s", ov.Name, key)
		}
		ov.Funcs[key] = fn
		return nil
	}
	// if new key by arg count
	ov.Funcs[nkey] = fn
	return nil
}

func (ov *OverFunc) GetFunc(argt []*base.Type) (base.FuncVal, bool) {
	// by arg count
	nkey := ArgNumeKey(len(argt))
	// fmt.Printf("N-key: %s \n", nkey)
	if nfun, ok := ov.Funcs[nkey]; ok {
		if nfun != nil {
			return nfun, ok
		}
	}

	// by typed key
	key := ArgsKey(argt)
	fn, ok := ov.Funcs[key]

	if !ok {
		// no such case, try search more universal?
		// overloading is type-dependent approach,
		// do we need additional and slower search?
		// TODO: to think
		// think about searching tree or table of compared arg order

		fmt.Printf("T-key: %s not found \n", key)
		return nil, false
	}
	// fmt.Printf("T-key: %s %s ok=%v\n", key, fn.GetName(), ok)
	return fn, ok
}

func (ov *OverFunc) Do(base.Context) error {
	return fmt.Errorf("trying to call object of overloading")
}

func (ov *OverFunc) Get() *base.Val {
	return nil
}

func (ov *OverFunc) GetName() string {
	return ov.Name
}

func (ov *OverFunc) SetArgVals(vals []any, mvals map[string]any) {
}

func (ov *OverFunc) ArgCount() int {
	return -1
}
