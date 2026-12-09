package nodes

import (
	"errors"
	"fmt"

	"github.com/lesnikyan/lisapet-go/base"
	obj "github.com/lesnikyan/lisapet-go/objects"
)

type FuncBlock struct {
	Block   *BlockExpr
	argVals []any
	nmVals  map[string]any

	dfnArgs []base.Expression
	Args    []*obj.ArgExp
	defVals map[string]*base.Val

	overrd bool // is overloadable (mostly by args)
	resVal *base.Val
}

func (fn *FuncBlock) AddArg(arg *obj.ArgExp) {
	fn.Args = append(fn.Args, arg)
}

func (fn *FuncBlock) ArgCount() int {
	return len(fn.Args)
}

func (fn *FuncBlock) ArgTypes() []*base.Type {
	res := make([]*base.Type, len(fn.Args))
	for i, arg := range fn.Args {
		res[i] = arg.Type
	}
	return res
}

func (fn *FuncBlock) IsOverr() bool {
	return fn.overrd
}

// 1. positional args, 2. named args,
// 3. default arg vals, 4. variative count
// 5. ovreload by arg count, 6. overload by arg types

func (fn *FuncBlock) Get() *base.Val {
	return fn.resVal
}

func (fn *FuncBlock) GetPopUp() *base.PopUp {
	return fn.Block.GetPopUp()
}

func (fn *FuncBlock) InitArg(cx base.Context, ex base.Expression) (*obj.ArgExp, error) {
	// fmt.Printf(" Fu.InitArg#0  argExp=(%T, %v) \n", ex, ex)
	overrd := true
	anyType := cx.GetType("any")
	if anyType == nil {
		return nil, fmt.Errorf("basic type `any` hasn't defined")
	}
	switch arx := ex.(type) {
	case *VarExpr:
		rex := &obj.ArgExp{Name: arx.name, Type: anyType}
		return rex, nil

	case *OperAssign:
		// var part
		overrd = false
		var lvar *VarExpr
		var vtype *base.Type
		strict := false
		switch cvar := arx.Left.(type) {
		case *VarExpr:
			lvar = cvar
			vtype = anyType
		case *OperColon:
			// Typed Var with default val

			lExp, ok := cvar.Left.(*VarExpr)
			if !ok {
				return nil, errors.New("arg init: err2")
			}
			lvar = lExp

			err := cvar.Right.Do(cx)
			if err != nil {
				return nil, err
			}
			rvar, ok := cvar.Right.(*VarExpr)
			if !ok {
				// no type
				// fmt.Printf(" Fu.InitArg.err111  n=%s tp=(%T, %v) \n", lvar.name, cvar.Right, cvar.Right)
				return nil, errors.New("arg init: err111, not a word in right of types arg ")
			}
			tt := cx.GetType(rvar.name)
			if !ok {
				return nil, errors.New("assign-colon: right part is not type")
			}
			vtype = tt
			strict = true
		}

		name := lvar.name
		rex := &obj.ArgExp{Name: name, Type: vtype, StrictType: strict}

		// get default val
		err := arx.Right.Do(cx)
		if err != nil {
			return nil, err
		}
		v := arx.Right.Get()
		if v == nil {
			return nil, errors.New("arg init: no value from default-val expression")
		}
		fn.defVals[name] = v
		// return vx, nil
		return rex, nil

	case *OperColon:
		cvar := arx
		lvar, ok := cvar.Left.(*VarExpr)
		if !ok {
			return nil, errors.New("arg init: err22")
		}

		var tt *base.Type
		switch rexp := cvar.Right.(type) {
		case *VarExpr:
			ft, err := rexp.AsType(cx)
			if err != nil {
				return nil, err
			}
			tt = ft
		case *OperBin:
			mt, err := MixedSubs(rexp, cx)
			if err != nil {
				// fmt.Println("OperColon.R mixwed error", err, mt)
				return nil, err
			}
			tt = &base.Type{Id: base.TypeMixed, Mix: mt}
		default:
			return nil, fmt.Errorf("arg init colo: bad type expr: %T ", rexp)
		}

		vtype := tt
		name := lvar.name
		rex := &obj.ArgExp{Name: name, Type: vtype, StrictType: true}
		// fmt.Printf(" Fu.InitArg#5  n=%s tp=(%T, %v) \n", name, tt, tt)
		return rex, nil

	case *TripleDots:
		// triple-dots arg - nn...
		var name string
		// fmt.Printf(" Fu.InitArg#6 TripleDots...  n=%s tp=(%T, %v) \n", name, arx, arx)
		valsEx := arx.Left
		switch lexp := valsEx.(type) {
		case *VarExpr:
			name = lexp.GetName()
		default:
			return nil, fmt.Errorf("arg init triple-dots: bad left expr: %T ", lexp)
		}
		vtype := cx.GetRoot().GetType("list")
		if vtype == nil {
			return nil, fmt.Errorf("arg init triple-dots: type list undefined!")
		}
		overrd = false
		rex := &obj.ArgExp{Name: name, Type: vtype, Variadic: true}
		return rex, nil
	}
	if !overrd {
		fn.overrd = false
	}
	return nil, errors.New("arg init: incorrect end of init")
}

func (fn *FuncBlock) Init(cx base.Context) error {
	// fmt.Printf(" Fu.Init  deArgLen==%d  \n", len(fn.dfnArgs))
	fn.defVals = make(map[string]*base.Val)
	fn.overrd = true
	nArgs := make([]*obj.ArgExp, len(fn.dfnArgs))
	for i, ex := range fn.dfnArgs {
		argx, err := fn.InitArg(cx, ex)
		if err != nil {
			return errors.Join(err, errors.New("func init"))
		}
		nArgs[i] = argx
	}
	fn.Args = nArgs
	// if len(nArgs) == 0 {
	// }
	return nil
}

func (fn *FuncBlock) SetArgVals(vals []any, nvals map[string]any) {
	// fmt.Printf(" Fu.SetArgVals  ovs=%d, nvs:%d  \n", len(vals), len(nvals))
	fn.argVals = vals
	fn.nmVals = nvals
}

func (fn *FuncBlock) getVal(i int, name string) (any, error) {

	// var val any
	if i < len(fn.argVals) {
		// passed ordered arg
		// fmt.Printf(" Fu.try arg1 %d, %v  \n", i, name)
		return fn.argVals[i], nil
	}
	if fn.nmVals != nil {
		// passed named arg
		// fmt.Printf(" Fu.try arg2 %d, %v  \n", i, name)
		if nmval, ok := fn.nmVals[name]; ok {
			return nmval, nil
		}
	}
	// use default value
	defv, ok := fn.defVals[name]
	// fmt.Printf(" Fu.try arg3 %d, %v || %v %v \n", i, name, defv, ok)
	if ok {
		return defv.V, nil
	}

	return nil, errors.New("func prepare: no value for argument: " + name)
	// return nil, errors.New("fun: val not found")
}

// definition, arguments order:
// foo(<positional>, <variadic...>, <named=default_val>)
func (fn *FuncBlock) PrepareArgs(cx base.Context) error {
	// fmt.Printf(" Fu.PArg#0  %d  \n", len(fn.Args))
	finord := false // ordered val was finished
	overId := len(fn.argVals)
	for i, arg := range fn.Args {
		// fmt.Printf(" Fu.PArg#1 %d) (%T, %v)  \n", i, arg, arg.Name)
		if arg.Name == "_" {
			continue
		}
		// take var
		vName := arg.Name
		var vr *base.Var
		// if strings.Contains(arg.Name, "inst##") {
		if len(arg.Name) > 6 && arg.Name[:6] == "inst##" {
			vName = arg.Name[6:]
		}
		if arg.StrictType {
			// arg.VExp.NewVarTyped(cx, arg.Type)
			vr = &base.Var{Name: vName, Type: arg.Type, StrictType: true}
			cx.AddVar(vr)
		} else {
			// cx.GetType("any")
			// arg.VExp.NewVar(cx)
			vr = &base.Var{Name: vName}
			cx.AddVar(vr)
		}
		// fmt.Printf(" Fu.PArg#2 %d) (%T, %v)  \n", i, vr, vr)
		if vr == nil {
			return errors.New("func prepare: no arg var")
		}

		// Lart variadic arg
		if arg.Variadic && len(fn.argVals) > i {
			// lastId := len(fn.argVals) - 1
			velems := make([]any, len(fn.argVals)-i)
			// for j, vv := range fn.argVals[i:] {
			// 	velems[j] = vv
			// }
			copy(velems, fn.argVals[i:])
			val := obj.NewListVal(velems)
			aerr := obj.SetVarVal(vr, val)
			if aerr != nil {
				return errors.Join(errors.New("func prep variadic arg: assign arg error"), aerr)
			}
			finord = true
			continue
		}

		id := i
		if finord {
			// no ordered vals after variadic arg
			id = overId
		}

		// get value
		val, err := fn.getVal(id, arg.Name)
		if err != nil {
			return err
		}
		// fmt.Printf(" Fu.PArg#3 %d) (%T, %v)  \n", i, val, val)
		aerr := obj.SetVarVal(vr, val)
		if aerr != nil {
			// panic("func prep arg: assign arg error // " + aerr.Error())
			return errors.Join(errors.New("func prep arg: assign arg error"), aerr)
		}

		// fmt.Printf(" Fu.PArg#N %d) (%T, %v) = (%T, %v)  \n", i, vr, vr, val, val)
		// vr.Val = val
	}
	return nil
}

func (fn *FuncBlock) Do(inCx base.Context) error {
	// fn.res = nil
	fn.resVal = nil
	// fmt.Printf(" ---- Fu.Do#1 \n")

	// set args
	err := fn.PrepareArgs(inCx)
	if err != nil {
		return err
	}

	// Do Block
	err = fn.Block.Do(inCx)
	if err != nil {
		return err
	}
	// take result

	// 2. result if return
	pup := fn.Block.GetPopUp()
	if pup != nil {
		switch pup.Parent {
		case base.NodeReturn:
			// return val
			fn.resVal = pup.Res
			// fmt.Printf(" - Fu.Do#4 br(%T : %v) fr(%T : %v) \n", fn.resVal, fn.resVal, fn.res, fn.res)
		}
		return nil
	}

	// 1. simple case: result of last expression
	r := fn.Block.Get()
	fn.resVal = r

	return nil
}
