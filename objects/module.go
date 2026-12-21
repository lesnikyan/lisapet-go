package objects

import (
	"fmt"

	"github.com/lesnikyan/lisapet-go/base"
)

// -- working module object

type ModuleNode struct {
	Root base.Block
	Name string
	Path string
	cx   *Context

	imported []ModuleNode
}

func NewModule(name string, block base.Block, cx *Context) *ModuleNode {
	return &ModuleNode{Name: name, Root: block, cx: cx}
}

func (md *ModuleNode) GetName() string {
	return md.Name
}

func (md *ModuleNode) Context() base.Context {
	return md.cx
}

func (md *ModuleNode) IsParent() bool {
	return true
}

func (md *ModuleNode) Add(sub base.Expression) {
	md.Root.Add(sub)
}

func (md *ModuleNode) Get() *base.Val {
	panic("module can't produce result")
}

func (md *ModuleNode) Set(any) error {
	panic("ModuleNode.Set not implemented")
}

// func (md *ModuleNode) First() base.Expression {
// 	return md.Root.First()
// }

func (md *ModuleNode) GetMember(name string) *ModuleMember {
	elem := md.cx.GetLvlElem(name)
	// fmt.Printf("Module<%s>.GetElem (%s): %T, %v\n", md.Name, name, elem, elem)
	if elem == nil {
		return nil
	}
	// fmt.Printf("Module.GetElem res: %T, %v\n", elem.V, elem.V)
	tmem := elem.V
	return &ModuleMember{Module: md, Name: md.Name, Target: tmem}
}

// func (gg *Grup) GetMember(name string) *GrupMember {
// 	elem := gg.GetElem(name)
// 	if elem == nil {
// 		return nil
// 	}
// 	tmem := elem.V
// 	mem := &GrupMember{Grup: gg, Name: name, Target: tmem}
// 	return mem
// }

func (md *ModuleNode) Do(cx base.Context) error {

	return fmt.Errorf("module Do not implemented")
}

// ===

type ModuleMember struct {
	Module *ModuleNode
	Name   string
	Target any // var, func, struct def, enum,
}

func (gm *ModuleMember) GetName() string {
	return gm.Name
}

func (gm *ModuleMember) Get() *base.Val {
	if gm.Target == nil {
		return nil
	}
	return base.NewVal(gm.Target)
}

func (gm *ModuleMember) Set(val any) error {
	// ?
	// println("-- == Module.Set")
	switch tt := gm.Target.(type) {
	case *base.Var:
		// type ?
		tt.Val = val
	default:
		return fmt.Errorf("grup.member: can't set new value to %T", gm.Target)
	}
	return nil
}
