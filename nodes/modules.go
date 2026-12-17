package nodes

import (
	"fmt"

	"github.com/lesnikyan/lisapet-go/base"
)

// -- import expr

type ImportExpr struct {
	Subs []base.Expression
}

func (im *ImportExpr) IsParent() bool {
	return true
}

func (im *ImportExpr) Add(sub base.Expression) {
	im.Add(sub)
}

func (im *ImportExpr) Get() *base.Val {
	panic("import can't produce result")
}

func (im *ImportExpr) Do(cx base.Context) error {

	return fmt.Errorf("import Do not implemented")
}

// type Module struct {
// 	block base.Block
// 	ctx   *Context
// }

// func NewModule(ctx *Context) *Module {
// 	return &Module{ctx: ctx}
// }

// func (md *Module) Do(cx *Context) error {
// 	return nil
// }
// func (md *Module) Get() *base.Val {
// 	return nil
// }

// func (md *Module) Add(sub base.Expression) {
// 	md.block.Add(sub)
// }
