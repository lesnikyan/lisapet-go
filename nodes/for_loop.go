package nodes

import (
	"errors"

	"github.com/lesnikyan/lisapet-go/base"
)

type ForExpr interface {
	IsParent() bool
	Get() base.Val
	Do(cx base.Context) error
	Add(sub base.Expression)

	Init(cx base.Context) error
	// Post(cx base.Context) error
	Loop(cx base.Context) error
}

type LoopNode interface {
	IsParent() bool
	Do(cx base.Context) error
	Add(sub base.Expression)
	Loop(cx base.Context) error
}

type ForCondNode struct {
	InitEx base.Expression
	CondEx base.Expression
	PostEx base.Expression
	Block  *BlockExpr
	pup    base.PopUp

	SourceCollection any // list, dict, tuple, comprehension, generator, slice, etc
	SourceGen        any

	IsCond   bool // for ex; ex; ex
	IsSource bool // for a <- b
	stopped  bool

	res any
}

func (nd *ForCondNode) IsParent() bool {
	return true
}

func (nd *ForCondNode) Get() base.Val {
	return base.BadVal()
}

func (bk *ForCondNode) GetPopUp() base.PopUp {
	return bk.pup
}
func (nd *ForCondNode) Init(cx base.Context) error {
	err := nd.InitEx.Do(cx)
	return err
}

func (nd *ForCondNode) Check(cx base.Context) (bool, error) {
	err := nd.CondEx.Do(cx)
	if err != nil {
		return false, err
	}
	val := nd.CondEx.Get()
	if val.Bad {
		return false, errors.New("No val of for-loop condition")
	}
	return (val.V).(bool), nil
}

func ForStop(bk *BlockExpr) (bool, base.PopUp) {
	pup := bk.GetPopUp()
	if pup.No {
		return false, base.NoPopup()
	}
	// TODO: return
	switch pup.Parent {
	case base.NodeBreak:
		// fmt.Println("#For.Break")
		return true, base.NoPopup()
	case base.NodeContinue:
		// fmt.Println("#For.Continue")
		return false, base.NoPopup()
	case base.NodeReturn:
		// fmt.Println("#For.Return")
		return true, pup
	}
	return false, base.NoPopup()
}

func (nd *ForCondNode) Loop(cx base.Context) error {
	nd.pup = base.NoPopup()
	for {
		// check condition
		ok, err := nd.Check(cx)
		if err != nil {
			return err
		}
		if !ok {
			break // correct finish
		}
		// Do block
		subCx := cx.SubContext()
		err = nd.Block.Do(subCx)
		if err != nil {
			return err
		}
		stop, popUp := ForStop(nd.Block)
		if stop {
			if !popUp.No {
				switch popUp.Parent {
				case base.NodeReturn:
					nd.pup = popUp
				}
			}
			break
		}
		// Do post
		err = nd.PostEx.Do(cx)
		if err != nil {
			return err
		}
	}
	return nil
}

func (nd *ForCondNode) Do(cx base.Context) error {
	// fmt.Println("# FOR")

	inCx := cx.SubContext()
	// cx.GetElem("?1")
	// inCx.GetElem("?1")
	// Init
	nd.Init(inCx)

	// Loop
	err := nd.Loop(inCx)
	return err
}

func (nd *ForCondNode) Add(sub base.Expression) {
	nd.Block.Add(sub)
}

func NewForCondSubs(subs []base.Expression) *ForCondNode {
	if len(subs) != 3 {
		// bad case. check and resolve: (for ; true ; )
		panic("`for`-llop with condition should have 2 sub expressins")
	}
	init := subs[0]
	cond := subs[1]
	post := subs[2]
	return &ForCondNode{InitEx: init, CondEx: cond, PostEx: post, Block: NewEmptyBlock()}
}

func NewForCond(subEx *SequenceSemicolon) *ForCondNode {
	return NewForCondSubs(subEx.Subs)
	// if len(subEx.Subs) != 3 {
	// 	// bad case. check and resolve: (for ; true ; )
	// }
	// init := subEx.Subs[0]
	// cond := subEx.Subs[1]
	// post := subEx.Subs[2]
	// return &ForCondNode{InitEx: init, CondEx: cond, PostEx: post, Block: NewEmptyBlock()}
}

func NewWhile(cond base.Expression) *ForCondNode {
	return &ForCondNode{InitEx: &EmptyExpr{}, CondEx: cond, PostEx: &EmptyExpr{}, Block: NewEmptyBlock()}
}

// ***************************************************

type ForSourceNode struct {
	// InitEx base.Expression
	// CondEx base.Expression
	// PostEx base.Expression
	IterExpr *LeftArrow
	Block    *BlockExpr
	pup      base.PopUp

	// SourceCollection any // list, dict, tuple, comprehension, generator, slice, etc
	// iter             SourceIter
	assign *IterAssign

	res any
}

func (nd *ForSourceNode) IsParent() bool {
	return true
}

func (nd *ForSourceNode) Get() base.Val {
	return BadVal()
}

func (bk *ForSourceNode) GetPopUp() base.PopUp {
	return bk.pup
}

func (nd *ForSourceNode) Init(cx base.Context) error {
	err := nd.IterExpr.Do(cx)
	if err != nil {
		return err
	}
	nd.assign = nd.IterExpr.GetIterAssign()
	nd.assign.Init()
	return nil
}

func (nd *ForSourceNode) Loop(cx base.Context) error {
	nd.pup = base.NoPopup()
	for {
		if nd.assign.Finished() {
			break // correct finich
		}
		err := nd.assign.Next()
		if err != nil {
			switch err.(type) {
			case *GenFinish:
				// found end of generator
				// println("Err1 GenFin")
				return nil
			}
			return err
		}
		subCx := cx.SubContext()
		err = nd.Block.Do(subCx)

		if err != nil {
			// println("Err2 ", err.Error())
			return err
		}
		stop, popUp := ForStop(nd.Block)
		if stop {
			if !popUp.No {
				switch popUp.Parent {
				case base.NodeReturn:
					nd.pup = popUp
				}
			}
			break
		}
	}
	return nil
}

func (nd *ForSourceNode) Do(cx base.Context) error {
	// fmt.Println("# FOR")

	inCx := cx.SubContext()

	// cx.GetElem("?2")
	// inCx.GetElem("?2")
	// Init
	err := nd.Init(inCx)
	if err != nil {
		return err
	}
	// Loop
	err = nd.Loop(inCx)
	if err != nil {
		return err
	}
	return nil
}

func (nd *ForSourceNode) Add(sub base.Expression) {
	nd.Block.Add(sub)
}

func NewForSource(subEx *LeftArrow) *ForSourceNode {
	subEx.IsIter = true
	return &ForSourceNode{Block: NewEmptyBlock(), IterExpr: subEx}
}

type WhileNode struct {
	CondEx base.Expression
	Block  *BlockExpr
}
