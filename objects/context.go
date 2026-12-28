package objects

import (
	"fmt"

	"github.com/lesnikyan/lisapet-go/base"
)

func NewCxElem(v any) base.ContextElem {
	return base.ContextElem{V: v}
}

func NoElem() base.ContextElem {
	return base.ContextElem{No: true}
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
	rootDir  string                    // root of modules

	typeNames map[string]*base.Type
	typeIds   map[base.TypeId]*base.Type
}

func (cx *Context) GetRoot() base.Context {
	xx := cx
	for {
		// fmt.Printf(" cx:  get root: %T, %v .parent: %T \n", xx, xx, xx.parent)
		if xx.parent == nil {
			return xx
		}
		xx = xx.parent
	}
}

func (cx *Context) SubContext() base.Context {
	return NewContext(cx)
}

func (cx *Context) VarList() map[string]*base.Var {
	return cx.vars
}

func (cx *Context) FuncList() map[string]base.FuncVal {
	return cx.funcs
}

func (cx *Context) TypeList() map[string]*base.Type {
	return cx.types
}

func (cx *Context) ConstList() map[string]base.ConstName {
	return cx.conts
}

// add: enum, grup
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

func (cx *Context) AddTypeAlias(tp *base.Type, alias string) {
	cx.types[alias] = tp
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

func (cx *Context) AddVarNamed(vr *base.Var, name string) {
	// fmt.Printf(" >> Cx(%d).AddVar(%s: %v) \n", cx.Id, name, vr.Val)
	// fmt.Printf("o.Ctx.AddVar1 %T, %v ; const: %v, val: %v \n", vr, vr.Name, vr.Const, vr.Val)
	if _, ok := cx.vars[name]; ok {
		panic("ctx: attempt to add an existing var " + name)
	}
	cx.vars[name] = vr
	// fmt.Printf("o.Ctx.AddVar2 %T, %v \n", cx.vars, cx.vars)

}

func (cx *Context) AddVar(vr *base.Var) {
	cx.AddVarNamed(vr, vr.Name)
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

func (cx *Context) AddFuncAlias(fn base.FuncVal, alias string, isImport bool) error {
	// fmt.Printf("cx.AddFuncAlias `%s` : `%s` \n", fn.GetName(), alias)
	fname := alias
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
		if !isImport {
			// not importing case
			err := cx.OverloadFunc(fval, fn)
			if err != nil {
				return err
			}
			return nil
		}
		return fmt.Errorf("same imported function name already exists")
	} else {
		felem = fn
	}
	cx.funcs[fname] = felem
	return nil
}
func (cx *Context) ImportFunc(fn base.FuncVal, alias string) error {
	return cx.AddFuncAlias(fn, alias, true)
}

func (cx *Context) AddFunc(fn base.FuncVal) error {
	// fmt.Printf("cx.AddFunc %s \n", fn.GetName())
	return cx.AddFuncAlias(fn, fn.GetName(), false)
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
func (curCx *Context) GetLvlElem(name string) base.ContextElem {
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
	return NoElem()
}

func (cx *Context) GetElem(name string) base.ContextElem {
	curCx := cx
	c := 0
	// ppx := 0
	// if cx.parent != nil {
	// 	ppx = cx.parent.Id
	// }
	// fmt.Printf("@@ cx.GetElem ==%d (%d)==   `%s`\n", cx.Id, ppx, name)
	for curCx != nil {
		// fmt.Printf(" -- -- cx.GetEl#0 >> Id: %d, name: `%s`  vars: %s\n", curCx.Id, name, strings.Join(slices.Collect(maps.Keys(curCx.vars)), " | "))

		// fmt.Printf("cx.GetEl#1 vars(%T, %v ) funcs(%T, %v )\n", cx.vars, len(cx.vars), cx.funcs, len(cx.funcs))
		// aa, ak := curCx.vars[name]
		// tt, tk := curCx.types[name]
		// bb, bk := curCx.funcs[name]
		// fmt.Printf("GetElem: func: name=%s, obj: %T, %v ; ok= %v \n", name, bb, bb, bk)
		// fmt.Printf("cx.GetEl#2 <%s> vars(%v, %v ) typs(%v, %v )  funcs(%v, %v )\n", name, aa, ak, tt, tk, bb, bk)
		// aa, ak := curCx.vars[name]
		// fmt.Printf("GetElem: var: name=%s, obj: %T, %v ; ok= %v \n", name, aa, aa, ak)
		// fmt.Printf("GetElem: func name=%s, obj: %T, %v ; ok= %v \n", name, bb, bb, bk)
		// mm, mk := curCx.imported[name]
		// fmt.Printf("cx(%d).GetElem: module:(%d) name=%s, obj: %T, %v ; ok= %v \n", curCx.Id, c, name, mm, mm, mk)
		c++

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
		if curCx.imported != nil {
			md, ok := curCx.imported[name]
			if ok {
				return NewCxElem(md)
			}
		}

		curCx = curCx.parent
	}
	return NoElem()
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

// add importing module
func (cx *Context) ImportModule(module base.Module, alias string) error {
	// fmt.Printf("cx(%d) import module `%s`\n", cx.Id, module.GetName())
	mod, ok := module.(*ModuleNode)
	if !ok {
		return fmt.Errorf("context error: trying to import not a module")
	}
	importPath := mod.Name
	skey := importPath
	if alias != "" {
		skey = alias
	}
	cx.imported[skey] = mod
	return nil
}

func (cx *Context) AddModule(mod base.Module) error {
	// fmt.Printf("cx(%d) add module `%s`\n", cx.Id, mod.GetName())
	if cx.modules == nil {
		return fmt.Errorf("add module: not a root context")
	}
	name := mod.GetName()

	// fmt.Printf("Add module `%s`\n", name)
	if _, ok := cx.modules[name]; ok {
		return fmt.Errorf("add module: module `%s` already loaded", name)
	}
	modn, ok := mod.(*ModuleNode)
	if !ok {
		return fmt.Errorf("context error: trying to import not a module")
	}
	cx.modules[name] = modn
	// fmt.Printf("added module `%s`mod-num: %d\n", name, len(cx.modules))
	return nil
}

func (cx *Context) GetModule(name string) base.ContextElem {
	// should be root context
	// fmt.Printf("cx(%d) get module `%s` mod-num: %d\n", cx.Id, name, len(cx.modules))
	if len(cx.modules) == 0 {
		return NoElem()
	}
	if mod, ok := cx.modules[name]; ok {
		return NewCxElem(mod)
	}
	return NoElem()
}

func (cx *Context) SetRootDir(path string) {
	cx.rootDir = path
}

func (cx *Context) GetRootDir() string {
	return cx.rootDir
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

func NewRootContext(parent base.Context) *Context {
	cx := NewContext(parent)
	cx.modules = map[string]*ModuleNode{}
	return cx
}
