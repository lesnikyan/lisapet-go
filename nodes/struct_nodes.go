package nodes

import (
	"errors"
	"fmt"

	"github.com/lesnikyan/lisapet-go/base"
	"github.com/lesnikyan/lisapet-go/objects"
)

// struct StrName(Parent) a, b, c:int
type StructDefExpr struct {
	Name    string
	Fields  []base.Expression // var, var:type
	Subs    []base.Expression
	Parents []*VarExpr

	res *objects.StructDef
}

func (op *StructDefExpr) IsParent() bool {
	// don't used as Block by default
	return true
}

func (cs *StructDefExpr) Add(sub base.Expression) {
	if cs.Subs == nil {
		cs.Subs = []base.Expression{}
	}
	cs.Subs = append(cs.Subs, sub)
}

func (se *StructDefExpr) Get() *base.Val {
	if se.res == nil {
		return nil
	}
	return base.NewVal(se.res)
}

func (se *StructDefExpr) StrDefArgs(cx base.Context) ([]*objects.StructField, error) {
	anyT := cx.GetType("any")
	if anyT == nil {
		return nil, errors.New("struct def: any type not defined")
	}
	// fsource := make([]base.Expression, lfd+len(se.Subs))
	// copy(fsource[:lfd], se.Subs)
	lfd := len(se.Fields)
	fsource := make([]base.Expression, lfd)
	copy(fsource, se.Fields)
	fsource = append(fsource, se.Subs...)
	fields := make([]*objects.StructField, len(fsource))
	i := 0
	for _, ex := range fsource {
		var name string
		var ftype *base.Type
		switch fex := ex.(type) {
		case *VarExpr:
			// untyped field, type = any
			name = fex.name
			ftype = anyT
		case *OperColon:
			lexp, ok := fex.Left.(*VarExpr) // field
			if !ok {
				// strange case
				return nil, errors.New("struct def: bad syntax of field name in `field:type`")
			}
			name = lexp.name
			// rexp, ok := fex.Right.(*VarExpr) // type
			switch rexp := fex.Right.(type) {
			case *VarExpr:
				ft, err := rexp.AsType(cx)
				if err != nil {
					return nil, err
				}
				ftype = ft
			case *OperBin:
				mt, err := MixedSubs(rexp, cx)
				if err != nil {
					// fmt.Println("OperColon.R mixwed error", err, mt)
					return nil, err
				}
				ftype = &base.Type{Id: base.TypeMixed, Mix: mt}
			default:
				// strange case
				return nil, errors.New("struct def: bad syntax of type name in `field:type`")
			}
			// if !ok {
			// }
		case *Todo:
			continue
		default:
			return nil, fmt.Errorf("struct def: incorrect expression (%T) instead of field", fex)
		}
		var defv any
		// simple check, if Id in range of user-defined types
		if ftype.Id > base.TypeStructBase {
			defv = &objects.Null{}
		} else {
			defv = base.DefaultVal(ftype.Id)
		}
		fld := &objects.StructField{Name: name, Type: ftype, DefVal: defv}
		// fmt.Printf("SDefEx fld: %d) (%s, %v) \n", i, name, ftype)
		fields[i] = fld
		i++
	}
	return fields[0:i], nil
}

func (se *StructDefExpr) Do(cx base.Context) error {
	se.res = nil
	// convert Fields to []*StructField
	fields, err := se.StrDefArgs(cx)
	if err != nil {
		return err
	}
	var parents []*objects.StructDef
	if len(se.Parents) > 0 {
		// inheritance part
		parents = make([]*objects.StructDef, len(se.Parents))
		for i, parx := range se.Parents {
			// fmt.Printf("SDefEx parent: %d) (%T, %v) \n", i, parx, parx)
			pname := parx.GetName()
			ptype := cx.GetType(pname)
			if ptype == nil {
				return fmt.Errorf("struct def: can't find aprent type `%s`", pname)
			}
			if ptype.Def != nil {
				if sdef, ok := ptype.Def.(*objects.StructDef); ok {
					parents[i] = sdef
				}
			}
		}
	}
	sdef := objects.NewSructDef(se.Name, fields, parents)
	stype := base.DefineUserType(se.Name, sdef)
	defConstr := objects.NewDefConstr(sdef)
	stype.Construct = defConstr
	sdef.Type = stype
	cx.AddType(stype)
	// MakeStrConstr(cx, sdef)
	return nil
}

// func MakeStrConstr(cx base.Context, sdef *objects.StructDef) {
// 	fields := sdef.GetFields()
// 	fmt.Printf("MakeConstr: %s \n", sdef.Name)
// 	for i, fl := range fields {
// 		fmt.Printf(" - StrCons.sdef# @%s  %d field: %s, type: %s \n", sdef.Name, i, fl.Name, fl.Type.Name)
// 	}
// }

// StrName{a:2, b:5}
type StructConstr struct {
	// Name   string
	TypeExpr base.Expression
	Args     []*OperColon
	ArgMap   map[string]any
	Subs     []*OperColon

	res *objects.StructInst
}

func (cs *StructConstr) Add(sub base.Expression) {
	if cs.Subs == nil {
		cs.Subs = []*OperColon{}
	}
	if arg, ok := sub.(*OperColon); ok {
		cs.Subs = append(cs.Subs, arg)
	}
}

func (se *StructConstr) Get() *base.Val {
	if se.res == nil {
		return nil
	}
	return base.NewVal(se.res)
}

func (se *StructConstr) Do(cx base.Context) error {
	se.res = nil
	var tel *base.Type
	switch tex := se.TypeExpr.(type) {
	case *VarExpr:
		tel = cx.GetType(tex.GetName())
	case *OperDot:
		err := tex.Do(cx)
		if err != nil {
			return err
		}
		tval := GetExprVal(tex, nil)
		ttype, ok := tval.(*base.Type)
		if !ok {
			return errors.New("struct: type not found")
		}
		// fmt.Printf("StructConstr.Do1 %T, %v name=`%s` cxId: %d \n", tval, tval, ttype.Name, cx.(*objects.Context).Id)
		tel = ttype
	default:
		return errors.New("struct: type not found")
	}
	if tel == nil {
		return errors.New("struct: type not found")
	}
	if tel.Def == nil {
		return errors.New("struct: type dont have definition")
	}
	sdef, ok := tel.Def.(*objects.StructDef)
	if !ok {
		return errors.New("struct: type definition not a struct")
	}
	// fmt.Printf("StructConstr.Do name=`%s` fields: %v \n", sdef.Name, sdef.FNames)
	lfd := len(se.Args)
	fsource := make([]*OperColon, lfd)
	copy(fsource, se.Args)
	fsource = append(fsource, se.Subs...)
	args := make(map[string]any)
	for _, arg := range fsource {
		nexp, ok := arg.Left.(*VarExpr)
		if !ok {
			return fmt.Errorf("struct constr: bad field name expr: %T", arg.Left)
		}
		arn := nexp.GetName()
		err := arg.Right.Do(cx)
		if err != nil {
			return err
		}
		rv := GetExprVal(arg.Right, nil)
		if rv == nil {
			// no val
			return errors.New("struct: no val of expression in: `field: val`")
		}
		sf, ok := sdef.Fields[arn]
		if !ok {
			return fmt.Errorf("struct constr: incorrect field name `%s` in type `%s`", arn, sdef.Name)
		}
		tOk, val := objects.PrepareVal(sf.Type, rv)
		if !tOk {
			return fmt.Errorf("struct: incorrect type for field#1 `%s`", arn)
		}
		args[arn] = val
	}
	inst := sdef.NewInstance(args)
	inst.Type = tel
	se.res = inst

	return nil
}

func NewStructConstr(tex base.Expression, args []*OperColon) *StructConstr {
	return &StructConstr{TypeExpr: tex, Args: args}
}
