package base

type Var struct {
	Val        any
	Name       string
	Type       *Type
	StrictType bool
	Const      bool
}

func (vr *Var) GetName() string {
	return vr.Name
}

type Named interface {
	GetName() string
}

type Val struct {
	Bad bool
	V   any
}

func BadVal() Val {
	return Val{Bad: true}
}

func NewVal(v any) Val {
	return Val{V: v}
}

type Member interface {
	GetName() string
	Get() Val
	Set(any) error
}

// L : R
type Pair [2]any

type Context interface {
	AddVar(vr *Var)
	AddVarNamed(vr *Var, name string)
	GetVar(name string) *Var
	VarList() map[string]*Var
	AddFunc(fn FuncVal) error
	AddFuncAlias(fn FuncVal, alias string, isImport bool) error
	ImportFunc(fn FuncVal, alias string) error
	AddType(tp *Type)
	AddTypeAlias(tp *Type, alias string)
	GetType(name string) *Type
	GetTypeById(id TypeId) *Type
	GetElem(name string) ContextElem
	GetLvlElem(name string) ContextElem
	DeleteElem(name string) error
	SubContext() Context
	GetRoot() Context
	AddConst(name string, elem ConstName) error
	ImportModule(module Module, alias string) error
	AddModule(mod Module) error
	GetModule(name string) ContextElem
	SetRootDir(path string)
	GetRootDir() string
}

type ContextElem struct {
	No bool
	V  any
}

type Expression interface {
	Do(Context) error
	Get() Val
	/*
		Get() in cases:
		- value
		- definition object
		- target object (for change)
	*/
}

type SuperExpr interface {
	Add(sub Expression)
}

type Block interface {
	Do(Context) error
	Get() Val
	Add(sub Expression)
	IsParent() bool
	// First() Expression
}

type FuncVal interface {
	Do(Context) error
	Get() Val
	GetName() string
	SetArgVals(vals []any, mvals map[string]any)
	ArgCount() int
	// ArgTypes() []*Type
	Overloadable() bool
	// IsParent() bool
}

type ObjMethod interface {
	SetInst(inst any)
	GetInst() any
}

type OverTable interface {
	AddFunc(fn FuncVal) error
	GetFunc(argt []*Type) (FuncVal, bool)
}

// super-expression, expression that can have sub-expression
type SupExpr interface {
	Add(sub Expression)
}

type OperExpr interface {
	Do(Context) error
	Get() Val
	SetLeft(Expression)
	SetRight(Expression)
}

type SequenceExpr interface {
	Get() Val
	Do(ctx Context) error
	Add(elem Expression)
	SetSubs([]Expression)
}

type ConstName interface {
	HasElem(name string) bool
	GetElem(name string) Val
	GetName() string
}

type Module interface {
	GetName() string
	Context() Context
	Add(sub Expression)
}
