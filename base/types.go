package base

// type ArgCallInfo struct {
// 	Name string
// 	Type *Type
// }

// func domain is interface of function or method domain
// that contains all obverloaded function by one name
// type FuncDom interface {
// 	GetFunc(args []ArgCallInfo) FuncVal
// 	// Funcs []FuncVal
// }

type MethMap map[string]FuncVal

type TypeDef interface {
	GetMethod(name string) (FuncVal, bool)
	GetMethods() []FuncVal
}

type Type struct {
	Id   TypeId
	Name string
	// methods []*FuncDom

	Methods   MethMap
	Construct FuncVal

	IsUserDef bool       // mostly for users struct
	Def       TypeDef    // pointer to type definition
	Mix       *MixedType // contains mixed types
}

func (tp *Type) GetName() string {
	return tp.Name
}

func (tp *Type) GetMethods() []FuncVal {
	mm := []FuncVal{}
	for _, fn := range tp.Methods {
		mm = append(mm, fn)
	}
	return mm
}

func (tp *Type) GetMethod(name string) (FuncVal, bool) {
	if tp.Def != nil {
		mt, ok := tp.Def.GetMethod(name)
		if !ok {
			return nil, false
		}
		return mt, true
	}
	if tp.Methods == nil {
		return nil, false
	}
	m, k := tp.Methods[name]
	// fmt.Printf(" T.GetMethod %s (%T.%v) %v \n", name, m, m, k)
	return m, k
}

func (tp *Type) AddMethod(funcv FuncVal) {
	if tp.Methods == nil {
		tp.Methods = MethMap{}
	}
	// fmt.Printf(" T.AddMethod %s (%T) \n", funcv.GetName(), funcv)
	tp.Methods[funcv.GetName()] = funcv
}

// ------------------------

type MixedType struct {
	Types []*Type
}

// ------------------------

type TypeInf interface {
	GetId() TypeId
	GetName() string
	IsCustom() bool // if user defined
}

type UserType interface {
	GetInf() TypeInf
	GetDefinition() any // definition of type (struct def, etc)
}

type TypeId = int

type Mur int // internal sevice type, is used for dev and test needs only

const (
	TypeAny TypeId = iota + 1001
	TypeNull
	TypeBool
	TypeInt
	TypeByte
	TypeFloat
	TypeString
	TypeList
	TypeTuple
	TypeDict
	TypeBytes
	TypeGlif
	TypeFunction
	TypeEnum
	TypeGrup
	TypeMaybe
	TypeRegexp
	TypeMur
	TypeMixed
	// Last defined type:
	TypeUndefined  TypeId = 2001
	TypeStructBase TypeId = 5000
)

var typeId = TypeStructBase

// TODO: resolve possible issues with multi-task access
func NextTypeId() TypeId {
	typeId += 1
	return typeId
}

func BaseType(name string, id TypeId) *Type {
	// tid := NextTypeId()
	return &Type{Id: id, Name: name}
}

func DefineUserType(name string, def TypeDef) *Type {
	tid := NextTypeId()
	return &Type{Id: tid, Name: name, IsUserDef: true, Def: def}
}

// func CompareType(a *Type, b *Type) bool {
// 	return a.Id == b.Id
// }

func DefaultVal(ti TypeId) any {
	switch ti {
	case TypeBool:
		return false
	case TypeInt:
		return int64(0)
	case TypeByte:
		return byte(0)
	case TypeFloat:
		return float64(0)
	case TypeString:
		return ""
	case TypeList:
		return nil // maybe []
	case TypeTuple:
		return nil
	case TypeDict:
		return nil
	case TypeBytes:
		return nil
	case TypeGlif:
		return 0
	case TypeFunction:
		return nil
	case TypeEnum:
		return nil
	case TypeGrup:
		return nil
	case TypeRegexp:
		return nil
	case TypeMur:
		return 0
	}
	return nil
}
