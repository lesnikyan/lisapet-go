package objects

import (
	"fmt"

	"github.com/lesnikyan/lisapet-go/base"
)

func NewCxElem(v any) *base.ContextElem {
	return &base.ContextElem{V: v}
}

var _cxGuid = 100

type Context struct {
	Id       int
	parent   *Context
	vars     map[string]*base.Var
	funcs    map[string]base.FuncVal
	types    map[string]*base.Type
	conts    map[string]base.ConstName // enum, grup
	modules  map[string]*ModuleNode    // for root context only
	imported map[string]*ModuleNode    // for module context only

	typeNames map[string]*base.Type
	typeIds   map[base.TypeId]*base.Type
}

func (cx *Context) GetRoot() base.Context {
	xx := cx
	for {
		if xx.parent == nil {
			return xx
		}
	}
}

func (cx *Context) SubContext() base.Context {
	return NewContext(cx)
}

func (cx *Context) VarList() map[string]*base.Var {
	return cx.vars
}

// add: enum, grup, ?-const
func (cx *Context) AddConst(name string, elem base.ConstName) error {
	// fmt.Printf(" >> Cx(%d).AddConst(%s) \n", cx.Id, name)
	_, ok := cx.conts[name]
	if ok {
		return fmt.Errorf("context add: such const name already exist: %s", name)
	}
	cx.conts[name] = elem
	return nil
}

func (cx *Context) AddType(tp *base.Type) {
	cx.types[tp.Name] = tp
	cx.typeIds[tp.Id] = tp
}

func (cx *Context) GetTypeById(id base.TypeId) *base.Type {
	curCx := cx
	for curCx != nil {
		tp, ok := curCx.typeIds[id]
		if ok {
			return tp
		}
		curCx = curCx.parent
	}
	return nil
}

func (cx *Context) GetType(name string) *base.Type {
	curCx := cx
	for curCx != nil {
		tp, ok := curCx.types[name]
		if ok {
			return tp
		}
		curCx = curCx.parent
	}
	// fmt.Printf("o.Ctx.GetVar no such var: %v \n", name)
	return nil
}

func (cx *Context) AddVar(vr *base.Var) {
	// fmt.Printf(" >> Cx(%d).AddVar(%s) \n", cx.Id, vr.Name)
	// fmt.Printf("o.Ctx.AddVar1 %T, %v ; const: %v, val: %v \n", vr, vr.Name, vr.Const, vr.Val)
	if _, ok := cx.vars[vr.Name]; ok {
		panic("ctx: attempt to add an existing var " + vr.Name)
	}
	cx.vars[vr.Name] = vr
	// fmt.Printf("o.Ctx.AddVar2 %T, %v \n", cx.vars, cx.vars)
}

func (cx *Context) GetVar(name string) *base.Var {
	curCx := cx
	for curCx != nil {
		vr, ok := curCx.vars[name]
		if ok {
			return vr
		}
		curCx = curCx.parent
	}
	// fmt.Printf("o.Ctx.GetVar no such var: %v \n", name)
	return nil
}

func (cx *Context) OverloadFunc(exist base.FuncVal, newf base.FuncVal) error {
	overf, err := Overload(exist, newf)
	if err != nil {
		return err
	}
	fname := exist.GetName()
	cx.funcs[fname] = overf
	return nil
}

func (cx *Context) OverloadConstr(stype *base.Type, newf base.FuncVal) error {
	exist := stype.Construct
	switch exist.(type) {
	case *DefConstr:
		stype.Construct = newf
		return nil
	}
	overf, err := Overload(exist, newf)
	if err != nil {
		return err
	}
	stype.Construct = overf
	return nil
}

func (cx *Context) AddFunc(fn base.FuncVal) error {
	// fmt.Printf("cx.AddFunc %s \n", fn.GetName())
	fname := fn.GetName()
	var felem base.FuncVal
	tval, ok := cx.types[fname]
	if ok {
		// if callable constructor
		if tval.Construct == nil {
			// no construct
			tval.Construct = fn
			return nil
		}
		err := cx.OverloadConstr(tval, fn)
		if err != nil {
			return err
		}
		return nil
	}
	fval, ok := cx.funcs[fname]
	if ok {
		// func already added
		err := cx.OverloadFunc(fval, fn)
		if err != nil {
			return err
		}
		return nil
	} else {
		felem = fn
	}
	cx.funcs[fname] = felem
	return nil
}

func (cx *Context) GetFunc(name string) base.FuncVal {
	curCx := cx
	for curCx != nil {
		vr, ok := curCx.funcs[name]
		if ok {
			return vr
		}
		curCx = curCx.parent
	}
	return nil
}

// 1-level internal search
func (curCx *Context) GetLvlElem(name string) *base.ContextElem {
	var ok bool
	vr, ok := curCx.vars[name]
	if ok {
		// fmt.Printf(" == cx LvLElem %T, %T \n", vr, vr.Val)
		return NewCxElem(vr)
	}
	cnt, ok := curCx.conts[name]
	if ok {
		return NewCxElem(cnt)
	}
	tp, ok := curCx.types[name]
	if ok {
		return NewCxElem(tp)
	}
	fn, ok := curCx.funcs[name]
	if ok {
		return NewCxElem(fn)
	}
	return nil
}

func (cx *Context) GetElem(name string) *base.ContextElem {
	curCx := cx
	for curCx != nil {
		// fmt.Printf("cx.GetEl#1 vars(%T, %v ) funcs(%T, %v )\n", cx.vars, len(cx.vars), cx.funcs, len(cx.funcs))
		// aa, ak := curCx.vars[name]
		// tt, tk := curCx.types[name]
		// bb, bk := curCx.funcs[name]
		// fmt.Printf("GetElem: func: name=%s, obj: %T, %v ; ok= %v \n", name, bb, bb, bk)
		// fmt.Printf("cx.GetEl#2 <%s> vars(%v, %v ) typs(%v, %v )  funcs(%v, %v )\n", name, aa, ak, tt, tk, bb, bk)
		// aa, ak := curCx.vars[name]
		// fmt.Printf("GetElem: var: name=%s, obj: %T, %v ; ok= %v \n", name, aa, aa, ak)
		// mm, mk := curCx.imported[name]
		// fmt.Printf("GetElem: module: name=%s, obj: %T, %v ; ok= %v \n", name, mm, mm, mk)

		// local
		var ok bool
		vr, ok := curCx.vars[name]
		if ok {
			return NewCxElem(vr)
		}
		cnt, ok := curCx.conts[name]
		if ok {
			return NewCxElem(cnt)
		}
		tp, ok := curCx.types[name]
		if ok {
			return NewCxElem(tp)
		}
		fn, ok := curCx.funcs[name]
		if ok {
			return NewCxElem(fn)
		}

		// imported
		if cx.imported != nil {
			if md, ok := cx.imported[name]; ok {
				return NewCxElem(md)
			}
		}

		curCx = curCx.parent
	}
	return nil
}

func (cx *Context) DeleteElem(name string) error {
	curCx := cx
	for curCx != nil {
		// fmt.Printf("cx.GetEl#1 vars(%T, %v ) funcs(%T, %v )\n", cx.vars, len(cx.vars), cx.funcs, len(cx.funcs))
		// aa, ak := curCx.vars[name]
		// tt, tk := curCx.types[name]
		// bb, bk := curCx.funcs[name]

		// fmt.Printf("cx.GetEl#2 <%s> vars(%v, %v ) typs(%v, %v )  funcs(%v, %v )\n", name, aa, ak, tt, tk, bb, bk)

		if _, ok := curCx.vars[name]; ok {
			delete(curCx.vars, name)
			return nil
		}

		if _, ok := curCx.types[name]; ok {

			delete(curCx.types, name)
			return nil
		}

		if _, ok := curCx.funcs[name]; ok {
			delete(curCx.funcs, name)
			return nil
		}
		curCx = curCx.parent
	}
	return fmt.Errorf("Name `%s` not found in context", name)
}

func NewContext(parent base.Context) *Context {
	octx, ok := parent.(*Context)
	if !ok {
		// return nil
		octx = nil
	}
	guid := _cxGuid
	_cxGuid++
	varMap := map[string]*base.Var{}
	funMap := map[string]base.FuncVal{}
	typeMap := map[string]*base.Type{}
	conts := map[string]base.ConstName{}
	typeIds := map[base.TypeId]*base.Type{}
	c := Context{parent: octx, vars: varMap, funcs: funMap, types: typeMap, conts: conts, typeIds: typeIds, Id: guid}
	return &c
}

func NewModuleContext(name string, parent base.Context) *Context {
	cx := NewContext(parent)
	cx.imported = map[string]*ModuleNode{}
	return cx
}

// add importing module
func (cx *Context) ImportModule(module *ModuleNode) {
	importPath := module.Name
	cx.imported[importPath] = module
}

func NewRootContext(parent base.Context) *Context {
	cx := NewContext(parent)
	cx.modules = map[string]*ModuleNode{}
	return cx
}
