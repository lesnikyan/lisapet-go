package objects

import (
	"errors"
	"fmt"
	"slices"

	"github.com/lesnikyan/lisapet-go/base"
)

type StructField struct {
	Name string
	Type *base.Type

	DefVal any // 0, null, false, ""
	Val    any
}

// struct definition object
type StructDef struct {
	Name    string
	FNames  []string
	Fields  map[string]*StructField
	Type    *base.Type
	Parents []*StructDef
	// fieldMap map[string]*StructDef

	// Methods []*Method
	Methods map[string]base.FuncVal
	// MtNames []string
}

// Note: if we redefine method in child  type, it closes all parents overloads

func (sd *StructDef) AddMethod(fn base.FuncVal) error {
	mt, ok := fn.(*Method)
	if !ok {
		// not a method
		return fmt.Errorf("not a method instance is tried to be added in struct def")
	}

	old, ok := sd.Methods[fn.GetName()]
	if !ok {
		// firch such method
		sd.Methods[fn.GetName()] = mt
		return nil
	}

	overSet, err := Overload(old, mt)
	if err != nil {
		return errors.Join(fmt.Errorf("error: add method `%s`", fn.GetName()), err)
	}
	sd.Methods[fn.GetName()] = overSet
	// panic("Add Mthod,  Over " + old.GetName())
	return nil

}

func (sd *StructDef) HasMethod(name string) bool {
	// TODO: recursive search here and in parents
	// if _, ok := sd.methMap[name]; ok {
	// 	return true
	// }
	return false
}

func (sd *StructDef) HasParent(ptype base.TypeId) bool {
	for _, p := range sd.Parents {
		if p.Type.Id == ptype {
			return true
		}
		if p.HasParent(ptype) {
			return true
		}
	}
	return false
}

// func (sd *StructDef) GetMethod(name string) *Method {

func (sd *StructDef) GetMethod(name string) (base.FuncVal, bool) {
	mt, ok := sd.Methods[name]
	if !ok {
		return nil, false
	}
	switch fob := mt.(type) {
	case *OverFunc:
		// fob.GetFunc()
		// panic("GetMethod. Over inst")
		return fob, true
	case *Method:
		return fob, true
	}
	return nil, false
}

func (sd *StructDef) NewInstance(args map[string]any) *StructInst {
	for name, f := range sd.Fields {
		_, ok := args[name]
		if !ok {
			args[name] = f.DefVal
		}
	}
	return &StructInst{Def: sd, Vals: args}
}

func (sd *StructDef) GetMethods() []base.FuncVal {
	pmt := make([]base.FuncVal, 0)
	for _, prt := range sd.Parents {
		mm := prt.GetMethods()
		pmt = append(pmt, mm...)
	}
	for _, fn := range sd.Methods {
		pmt = append(pmt, fn)
	}
	return pmt
}

func (sd *StructDef) GetFields() []*StructField {
	pmt := make([]*StructField, 0)

	for _, name := range sd.FNames {
		f := sd.Fields[name]
		// fmt.Printf("StDef GetF3. %s f: %s \n", sd.Name, f.Name)
		pmt = append(pmt, f)
	}
	// fmt.Printf("StDef GetF. pps: %d \n", len(sd.Parents))
	// for _, prt := range sd.Parents {
	// 	fmt.Printf("StDef GetPf4. t: %s \n", prt.Name)
	// 	mm := prt.GetFields()
	// 	pmt = append(pmt, mm...)
	// }
	// println("-- $1 ", sd.Name)
	return pmt
}

func (sd *StructDef) GetParentFields() []*StructField {
	pmt := make([]*StructField, 0)

	// for _, f := range sd.Fields {
	// 	fmt.Printf("StDef GetF3. %s f: %s \n", sd.Name, f.Name)
	// 	pmt = append(pmt, f)
	// }
	// fmt.Printf("StDef GetF. pps: %d \n", len(sd.Parents))
	for _, prt := range sd.Parents {
		// fmt.Printf("StDef GetPPf5. t: %s \n", prt.Name)
		mm := prt.GetFields()
		pmt = append(pmt, mm...)
	}
	// println("-- $1 ", sd.Name)
	return pmt
}

func (sd *StructDef) InitChild() {
	// fmt.Printf("StDef.InitCh1 t: %s \n", sd.Name)
	// fields
	ff := sd.GetParentFields()
	fnn := make([]string, len(ff))
	ti := 0
	for _, fd := range ff {
		// fmt.Printf("StDef.InitCh2 f: %v \n", fd)
		if _, ok := sd.Fields[fd.Name]; ok {
			continue
		}
		sd.Fields[fd.Name] = fd
		fnn[ti] = fd.Name
		ti++
	}
	fnn = fnn[:ti]
	fnn = append(fnn, sd.FNames...)
	sd.FNames = fnn

	// methods
	mm := sd.GetMethods()
	for _, fn := range mm {
		if met, ok := fn.(*Method); ok {
			sd.Methods[met.GetName()] = met
		}
	}
}

func NewSructDef(name string, fields []*StructField, parents []*StructDef) *StructDef {
	// DefineUserType(name, def)
	fm := make(map[string]*StructField, len(fields))
	fnames := make([]string, len(fields))
	methMap := make(map[string]base.FuncVal)
	for i, fld := range fields {
		fm[fld.Name] = fld
		fnames[i] = fld.Name
	}
	stype := &StructDef{Name: name, Fields: fm, FNames: fnames, Parents: parents, Methods: methMap}
	stype.InitChild()
	// for i, fld := range fields {
	// 	stype.Fields[fld.Name] = fld
	// 	stype.FNames[i] = fld.Name
	// }
	return stype
}

///

type StructInst struct {
	Def  *StructDef
	Type *base.Type

	Vals map[string]any
}

func (st *StructInst) Get(name string) *base.Val {
	// fmt.Printf(" st.Get n=`%s` (%T, %v) \n", name, st.Def, st.Def)
	if !slices.Contains(st.Def.FNames, name) {
		panic("No such field in struct")
	}
	val, ok := st.Vals[name]
	if !ok {
		dval := st.Def.Fields[name].DefVal
		return base.NewVal(dval)
	}
	return base.NewVal(val)
}

func (st *StructInst) Set(name string, val any) error {
	sf, ok := st.Def.Fields[name]
	if !ok {
		return fmt.Errorf("struct: incorrect field name `%s`", name)
	}
	tOk, val := PrepareVal(sf.Type, val)
	if !tOk {
		return fmt.Errorf("struct: incorrect type for field#2 `%s`", name)
	}
	st.Vals[name] = val
	return nil
}

func (st *StructInst) GetMember(name string) *StrMember {
	if slices.Contains(st.Def.FNames, name) {
		return &StrMember{Obj: st, Field: name}
	}
	// fn, ok := st.GetMethod(name)
	// // fmt.Printf(" StrInst (%T, %v) GetMember n`%s` (%T, %v) \n", st.Type, st.Type, name, fn, ok)
	// if ok {
	// 	if met, mok := fn.(*Method); mok {
	// 		return &StrMember{Obj: st, Method: met}
	// 	}
	// }
	return nil
}

// GetMethod(name string) FuncVal
// GetMethods() []FuncVal

// func (st *StructInst) GetMethod(name string) *Method {
// func (st *StructInst) GetMethod(name string) base.FuncVal {
func (st *StructInst) GetMethod(name string) (base.ObjMethod, bool) {
	fn, ok := st.Def.GetMethod(name)
	if !ok {
		return nil, false
	}
	// if mt, ok2 := fn.(*Method); ok2 {
	// 	return mt
	// }
	switch fob := fn.(type) {
	case *Method:
		return fob, true
	case *OverFunc:
		return fob, true
	}
	return nil, false
}

// child: fieldMap <- parent.fields methodMap <- parent.methods

// ===============================

type Method struct {
	Func     base.FuncVal // *Function, *NFunc
	Type     *base.Type
	InstName string
	InstArg  *ArgExp
	Inst     any // base val or StructInst
}

func (fn *Method) Overloadable() bool {
	return fn.Func.Overloadable()
}

func (mt *Method) SetInstVar(cx base.Context) error {
	vr := &base.Var{Name: mt.InstName, Type: mt.Type, StrictType: true}
	cx.AddVar(vr)
	return nil
}

func (mt *Method) SetInst(inst any) {
	mt.Inst = inst
}
func (mt *Method) GetInst() any {
	return mt.Inst
}

func (mt *Method) Do(cx base.Context) error {
	return mt.Func.Do(cx)
}

func (mt *Method) InstVarN(name string) string {
	return fmt.Sprintf("inst##%s", name)
}

func (mt *Method) SetArgVals(vals []any, mvals map[string]any) {
	mvals[mt.InstVarN(mt.InstName)] = mt.Inst
	mt.Func.SetArgVals(vals, mvals)
}

func (mt *Method) GetName() string {
	return mt.Func.GetName()
}

func (mt *Method) Get() *base.Val {
	return mt.Func.Get()
}

func (mt *Method) ArgCount() int {
	return mt.Func.ArgCount() - 1 // except instance arg
}

func NewMethod(fn base.FuncVal, ntype *base.Type, iname string) *Method {
	// instArg :=
	mt := &Method{Func: fn, InstName: iname, Type: ntype}
	switch fnn := fn.(type) {
	case *Function:
		instArg := &ArgExp{Name: mt.InstVarN(iname), Type: ntype, StrictType: true}
		fnn.Block.AddArg(instArg)

		// case *NFunc:
	}

	return mt
	// return &Method{Func: fn, Type: ntype}
}

type StrMember struct {
	Obj    *StructInst
	Field  string
	Method base.ObjMethod
}

func (mb *StrMember) GetName() string {
	return mb.Field
}

func (mb *StrMember) Get() *base.Val {
	if mb.Field != "" {
		return mb.Obj.Get(mb.Field)
	}
	if mb.Method != nil {
		return base.NewVal(mb.Method)
	}
	return nil
}

func (mb *StrMember) Set(val any) error {
	if mb.Field != "" {
		return mb.Obj.Set(mb.Field, val)
	}
	return nil
}

// ====

// func StrConstr(sdef *objects.StructDef, args []any) (*objects.StructInst, error) {
// 	fields := sdef.GetFields()
// 	if len(args) > len(fields) {
// 		return nil, fmt.Errorf("struct: too many arguments for type %s", sdef.Name)
// 	}
// 	avv := map[string]any{}
// 	for i, val := range args {
// 		avv[fields[i].Name] = val
// 	}
// 	inst := sdef.NewInstance(avv)
// 	// inst := &objects.StructInst{}
// 	return inst, nil
// }

// magic function, default callable constructor
type DefConstr struct {
	Name string
	sdef *StructDef
	args []any // passed args

	resV *base.Val
}

func (fn *DefConstr) Overloadable() bool {
	// TODO: implement overloaded of callable consrt
	// panic("Overload of struct constructor has not implemented")
	return true
}

func (fn *DefConstr) Do(cx base.Context) error {
	fn.resV = nil
	sdef := fn.sdef
	fields := sdef.GetFields()
	args := fn.args
	if len(args) > len(fields) {
		return fmt.Errorf("struct def constr: too many arguments for type %s", sdef.Name)
	}
	avv := map[string]any{}
	for i, val := range args {
		sf := fields[i]
		tOk, pval := PrepareVal(sf.Type, val)
		if !tOk {
			return fmt.Errorf("def constr: incorrect type for field#3 `%s`", val)
		}
		avv[sf.Name] = pval
	}
	inst := sdef.NewInstance(avv)
	fn.resV = base.NewVal(inst)
	return nil
}

func (fn *DefConstr) ArgCount() int {
	return len(fn.sdef.FNames)
}

func (fn *DefConstr) IsServ() bool {
	return false
}

func (fn *DefConstr) Get() *base.Val {
	if fn.resV == nil {
		return nil
	}
	return fn.resV
}

func (fn *DefConstr) GetName() string {
	return fn.Name
}

func (fn *DefConstr) SetArgVals(vals []any, nmvals map[string]any) {
	fn.args = vals
}

func NewDefConstr(def *StructDef) *DefConstr {
	return &DefConstr{sdef: def}
}
