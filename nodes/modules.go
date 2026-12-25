package nodes

import (
	"errors"
	"fmt"
	"strings"

	"github.com/lesnikyan/lisapet-go/base"
	"github.com/lesnikyan/lisapet-go/objects"
)

// -- import expr

type Alias struct {
	Name  string
	Alias string
}

type ImportExpr struct {
	Path  []string
	Alias string
	Subs  []*Alias
}

func (im *ImportExpr) IsParent() bool {
	return false
}

func (im *ImportExpr) Add(sub base.Expression) {
	im.Add(sub)
}

func (im *ImportExpr) Get() *base.Val {
	panic("import can't produce result")
}

func LoadtModLoc(rcx base.Context, modName string) error {
	rdir := rcx.GetRootDir()
	mpath := ModPath(rdir, modName)
	// fmt.Printf("import mod path: `%s` \n", mpath)
	code, err := GetModContent(mpath)
	if err != nil {
		return err
	}
	TBuild := GetTreeBuilder()
	if TBuild == nil {
		return fmt.Errorf("import: module cant be loaded on-fly in this configuration, try preload option")
	}
	block, err := TBuild(code)
	if err != nil {
		return errors.Join(fmt.Errorf("module import: build tree err, mod name:`%s` ", modName), err)
	}
	modNode, err := LoadModBlock(modName, block, rcx)
	if err != nil {
		return errors.Join(fmt.Errorf("module import: load mod err, name:`%s` ", modName), err)
	}
	// fmt.Printf("import mod path #DEBUG 1\n")
	// fmt.Printf("import mod#99: `%s` mod: %T \n", mpath, modNode)
	return rcx.AddModule(modNode)
}

func (im *ImportExpr) Preload(rcx base.Context) error {
	modName := strings.Join(im.Path, "")
	err := LoadtModLoc(rcx, modName)
	if err != nil {
		return errors.Join(fmt.Errorf("module load error, name:`%s` ", modName), err)
	}
	return nil
}

func (im *ImportExpr) Do(cx base.Context) error {
	modName := strings.Join(im.Path, "")
	// fmt.Printf("IMPORT.DO #1 `%s`\n", modName)
	rcx := cx.GetRoot()
	modElem := rcx.GetModule(modName)
	if modElem == nil {
		// such module wasn't not loaded
		// try to load from file
		err := LoadtModLoc(rcx, modName)
		if err != nil {
			return errors.Join(fmt.Errorf("module load error, name:`%s` ", modName), err)
		}
		modElem = rcx.GetModule(modName)
		if modElem == nil {
			panic("on-fly import failed")
		}
		// return fmt.Errorf("module hasn't been loaded, name:`%s`", modName)
	}

	return im.Import(cx, modElem)
	// return fmt.Errorf("import Do not implemented")
}

func (im *ImportExpr) Import(cx base.Context, modElem *base.ContextElem) error {
	mod, ok := modElem.V.(*objects.ModuleNode)
	if !ok {
		return fmt.Errorf("found module not a module object")
	}
	locName := im.Path[len(im.Path)-1]
	if im.Alias != "" {
		locName = im.Alias
	}
	err := cx.ImportModule(mod, locName)
	if err != nil {
		return err
	}
	// if has sub names: impport mod > f1, f2, v3
	err = im.ImportNames(cx, mod)
	if err != nil {
		return err
	}
	return nil
}

func (im *ImportExpr) ImportNames(cx base.Context, mod *objects.ModuleNode) error {
	for _, sub := range im.Subs {
		// fmt.Printf(" Import sub: orig `%s`, alias `%s`\n", sub.Name, sub.Alias)
		if sub.Name == "*" {
			// return fmt.Errorf("import: `*`-star imprt cant be used in ")
			err := ImportAll(cx, mod.Context())
			if err != nil {
				return err
			}
			continue
		}
		celem := mod.Context().GetLvlElem(sub.Name)
		if celem == nil {
			// importing name not found
			return fmt.Errorf("import subnames: name `%s` not found in module `%s`", sub.Name, mod.GetName())
		}
		//
		err := ImportElem(cx, sub.Name, sub.Alias, celem.V)
		if err != nil {
			return err
		}
	}
	return nil
}

// func namedList[T base.Named](nn []T) []any {
// 	res := make([]any, len(nn))
// 	for i, n := range nn {
// 		res[i] = n
// 	}
// 	return res
// }

func ImportAll(curCx base.Context, modCx base.Context) error {
	cxx := modCx.(*objects.Context) // source Context
	vars := cxx.VarList()
	err := ImportSet(curCx, vars)
	if err != nil {
		return err
	}
	err = ImportSet(curCx, cxx.FuncList())
	if err != nil {
		return err
	}
	err = ImportSet(curCx, cxx.TypeList())
	if err != nil {
		return err
	}
	err = ImportSet(curCx, cxx.ConstList())
	if err != nil {
		return err
	}
	return nil
}

func ImportSet[T base.Named](cx base.Context, set map[string]T) error {
	for _, vr := range set {
		err := ImportElem(cx, vr.GetName(), "", vr)
		if err != nil {
			return err
		}
	}
	return nil
}

func ImportElem(cx base.Context, name string, alias string, elem any) error {
	sname := name
	if alias != "" {
		// use alias for bind imported name with context
		sname = alias
	}
	// GetExprVal()
	switch subel := elem.(type) {
	case *base.Var:
		cx.AddVarNamed(subel, sname)
	case *objects.Function:
		if subel.Lambda {
			panic("import lambda: strange case")
		}
		cx.ImportFunc(subel, sname)
	case *NFunc:
		cx.ImportFunc(subel, sname)
	case *MFunc:
		cx.ImportFunc(subel, sname)
	case *objects.Method:
		panic("import of methods not implemented")
	case *objects.OverFunc:
		cx.ImportFunc(subel, sname)
	case *base.Type:
		// type name?
		cx.AddTypeAlias(subel, sname)
	case *objects.Enum:
		cx.AddConst(sname, subel)
	case *Grup:
		cx.AddConst(sname, subel)
	}
	return nil
}
