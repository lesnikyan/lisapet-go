package nodes

import (
	"errors"
	"fmt"

	"github.com/lesnikyan/lisapet-go/base"
	"github.com/lesnikyan/lisapet-go/objects"
)

type OperDot struct {
	left  base.Expression
	right base.Expression
	res   any // StructField, Method, imported thing
}

func (op *OperDot) SetLeft(xp base.Expression) {
	op.left = xp
}
func (op *OperDot) SetRight(xp base.Expression) {
	op.right = xp
}

func (op *OperDot) Get() base.Val {
	switch mb := op.res.(type) {
	case *objects.StrMember:
		// fmt.Printf(" <.> Get mb:(%T, %v) \n", mb, mb)
		return mb.Get()
	case *MFunc:
		return base.NewVal(op.res)
	case base.Val:
		return mb
	}
	return BadVal()
}

// obj: struct, grup, enum, module
func (op *OperDot) GetMember() base.Member {
	switch mb := op.res.(type) {
	case *objects.StrMember:
		// fmt.Printf(" <.> Get mb:(%T, %v) \n", mb, mb)
		return mb
	case *GrupMember:
		return mb
	case *objects.EnumMember:
		return mb
	case *objects.ModuleMember:
		return mb
	}
	return nil
}

func (op *OperDot) Set(val base.Val) error {
	switch mb := op.res.(type) {
	case *objects.StrMember:
		return mb.Set(val)
	}
	return nil
}

func (op *OperDot) Do(cx base.Context) error {
	op.res = nil
	err := op.left.Do(cx)
	if err != nil {
		return err
	}
	// get object
	left := GetExprVal(op.left, cx)

	// get member name
	mname := ""
	switch nexp := op.right.(type) {
	case *VarExpr:
		// struct field
		mname = nexp.GetName()
	}

	// fmt.Printf(" <.> Do n=`%s` obj(%T, %v) \n", mname, left, left)
	if mname == "" {
		return errors.New("OperDot: method with empty name ")
	}
	// access to objects member
	switch obj := left.(type) {
	case *objects.StructInst:
		mb := obj.GetMember(mname)
		if mb != nil {
			op.res = mb // field found
			// fmt.Printf(" <. oper> StInst.field n=`%s` (%T, %v) \n", mname, mb, mb)
			return nil
		} else {
			met, ok := obj.GetMethod(mname)
			if !ok {
				return fmt.Errorf("type `%s` doesn't have method `%s`", obj.Def.Name, mname)
			}
			// fmt.Printf(" <. oper> StInst.method n=`%s` (%T, %v) \n", mname, met, met)
			// if mth := obj.GetMethod(mname); mth != nil {
			switch mob := met.(type) {
			case *objects.Method:
				mob.SetInst(obj)
				stmem := &objects.StrMember{Obj: obj, Method: mob}
				op.res = stmem // method found
				return nil
			case *objects.OverFunc:
				mob.SetInst(obj)
				stmem := &objects.StrMember{Obj: obj, Method: mob}
				op.res = stmem // overloaded method found
				return nil
			}
			// if met != nil {
			// 	met.Inst = obj
			// 	op.res = met // method found
			// 	return nil
			// }
			return fmt.Errorf("type `%s` method `%s` has incorrect object %T", obj.Def.Name, mname, met)
		}
		// fmt.Printf("OperDot: member `%s` in struct not found \n", mname)
		// return fmt.Errorf("OperDot: member `%s` in struct not found", mname)

	case *objects.Null:
		return fmt.Errorf("null value doesn't have any properties (trying get `%s`) ", mname)
	case *objects.Enum:
		mem := obj.GetMember(mname)
		if mem == nil {
			return fmt.Errorf("enum `%s` doesn't have name `%s` ", obj.GetName(), mname)
		}
		op.res = mem
		return nil
	case *Grup:
		mem := obj.GetMember(mname)
		if mem == nil {
			return fmt.Errorf("grup `%s` doesn't have name `%s` ", obj.GetName(), mname)
		}

		// fmt.Printf("dot. Grup.(%s) val: %T, %v \n", mname, mem.Target, mem.Target)
		op.res = mem
		return nil
	case *objects.ModuleNode:
		// fmt.Printf("--- Module `%s` <.>\n", obj.Name)
		mem := obj.GetMember(mname)
		if mem == nil {
			return fmt.Errorf("module `%s` doesn't have element `%s` ", obj.GetName(), mname)
		}
		// tmem := mem
		// rmem := &objects.ModuleMember{Module: obj, Name: obj.GetName(), Target: tmem}
		op.res = mem
		return nil
	default:
		tInf := objects.TypeByVal(obj)
		if tInf.Id == base.TypeUndefined {
			return fmt.Errorf("DotOper: Undefined type of instance in access to member: %T", obj)
		}
		tp := cx.GetType(tInf.Name)

		// fmt.Printf("OperDot3: instType `%s` : %T \n", mname, tp)
		if tp == nil {
			return fmt.Errorf("Undefined type `%T` in access to member", obj)
		}
		fn, ok := tp.GetMethod(mname)
		if !ok {
			return fmt.Errorf("oper.Dot property `%s` of type `%s` not found", mname, tp.Name)
		}
		// fmt.Printf("OperDot5: mt: `%s` : %T \n", mname, fn)
		switch mt := fn.(type) {
		case *MFunc:
			mt.SetInst(obj)
			// return &objects.StrMember{Obj: st, Method: mt}
			op.res = mt
			return nil
		default:
			return fmt.Errorf("OperDot: unknown type of method `%T`", obj)
		}
		// fmt.Printf("OperDot: unknown type of object %T \n", obj)
		// return errors.New("OperDot: unknown type of object " + fmt.Sprintf("%T", obj))
	}
}
