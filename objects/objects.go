package objects

import (
	"fmt"

	"github.com/lesnikyan/lisapet-go/base"
)

type Val interface {
	GetVal() any
}

func BadVal() base.Val {
	return base.Val{Bad: true}
}

/**
* unpack variables, etc
 */
func GetVal(v any) any {
	// fmt.Printf("GetVal#0: %T, %v\n", v, v)
	switch vv := v.(type) {
	case *base.Var:
		return vv.Val
	case base.Val:
		// fmt.Printf("GetVal#Val: %T, %v\n", vv.V, vv.V)
		return vv.V
	default:
		return vv
	}
}

func SetVarVal(target *base.Var, rval any) error {
	if target.StrictType {
		typeOk, cval := PrepareVal(target.Type, rval)
		if !typeOk {
			// bad val
			// fmt.Printf("SetValTo#4 val conv error: L-var %v, L-vtype: %s, R-val: %T \n", target, target.Type.Name, rval)
			return fmt.Errorf("oper assign: incorrect type of value in right operand ")
		}
		rval = cval
	}
	// fmt.Printf(" SetVarVal %v %v \n", target.Val, rval)
	target.Val = rval
	return nil
}
