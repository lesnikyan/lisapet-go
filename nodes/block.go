package nodes

import (
	"github.com/lesnikyan/lisapet-go/base"
)

type BlockExpr struct {
	subs     []base.Expression
	res      any
	parMark  bool
	aborted  bool      // after: return, break
	abortRes *base.Val // after return
	PopUp    *base.PopUp
}

func (bk *BlockExpr) IsParent() bool {
	return bk.parMark
}

func (bk *BlockExpr) GetPopUp() *base.PopUp {
	return bk.PopUp
}

func (bk *BlockExpr) Add(sub base.Expression) {
	if _, ok := sub.(*Todo); ok {
		// ignore // todo
		return
	}
	bk.subs = append(bk.subs, sub)
}

func (bk *BlockExpr) Get() *base.Val {
	return base.NewVal(bk.res)
}

func (bk *BlockExpr) First() base.Expression {
	if len(bk.subs) > 0 {
		return bk.subs[0]
	}
	return nil
}

func (bk *BlockExpr) Do(cx base.Context) error {
	// var res any = nil
	var last base.Expression
	bk.res = nil
	bk.PopUp = nil
	if len(bk.subs) == 0 {
		return nil
	}
	hasRes := true // most expressions has result
	var popUp base.NodeType = 0
	for _, exp := range bk.subs {
		// fmt.Printf("Bl.Do#0: %T, %v\n", exp, exp)
		bk.res = nil
		err := exp.Do(cx)
		if err != nil {
			// fmt.Printf("Bl.Do#err1: %T, %v, %v\n", exp, exp, err)
			return err
		}
		last = exp
		stop := false
		switch cur := exp.(type) {
		case *BreakExp:
			popUp = base.NodeBreak
			hasRes = false
			stop = true
		case *ContinueExp:
			popUp = base.NodeContinue
			hasRes = false
			stop = true
		case *ReturnExp:
			r := cur.Get()
			pup := base.NewPopUp(base.NodeReturn, r)
			bk.PopUp = pup
			return nil

		// other resulting expressions: func def, func call, operators, value, if-else, match, etc

		case *IfNode:
			// fmt.Printf("Block.Do IfNode \n")
			inPup := cur.GetPopUp()
			if inPup != nil {
				bk.PopUp = inPup
				return nil
			} else {
				r := cur.Get()
				if r != nil {
					bk.res = r.V
				}
				continue
			}
		case *MatchNode:
			// fmt.Printf("Block.Do MatchNode \n")
			inPup := cur.GetPopUp()
			if inPup != nil {
				bk.PopUp = inPup
				return nil
			} else {
				r := cur.Get()
				if r != nil {
					bk.res = r.V
				}
				continue
			}
		case *ForCondNode:
			// fmt.Printf("Block.Loop node \n")
			inPup := cur.GetPopUp()
			if inPup != nil {
				bk.PopUp = inPup
				return nil
			}
			hasRes = false
		case *ForSourceNode:
			// fmt.Printf("Block.Loop node \n")
			inPup := cur.GetPopUp()
			if inPup != nil {
				bk.PopUp = inPup
				return nil
			}
			hasRes = false
		case *BlockExpr:
			inPup := cur.GetPopUp()
			if inPup != nil {
				bk.PopUp = inPup
				return nil
			}
			hasRes = true
		case *ImportExpr:
			hasRes = false
			// fmt.Printf("Bl.Do# import: %T, %v\n", exp, exp)
		default:
			// fmt.Printf("Bl.Do# defl: %T, %v\n", exp, exp)
			hasRes = true
			// case *ValExpr:
			// 	hasRes = true
			// case *OperAssign, *OperBin:
			// 	hasRes = true
			// case *ListExpr, *TupleExpr, *DictExpr:
			// 	hasRes = true
			// case *SequenceComma, *SequenceSemicolon:
			// 	hasRes = true
		}
		if stop {
			break
		}
	}
	// if popup break: break, continue, return
	if popUp > 0 {
		var popRes *base.Val
		if hasRes {
			popRes = last.Get()
		}
		bk.PopUp = &base.PopUp{
			Parent: popUp,
			Res:    popRes,
		}
		return nil
	}
	// if block has result
	if !hasRes {
		return nil
	}
	// for i, eex := range bk.subs {
	// 	fmt.Printf(" >> %d, %T  \n", i, eex)
	// }
	last = bk.subs[len(bk.subs)-1]
	// fmt.Printf("Bl.Do#11 last: %T, %v\n", last, last)
	// fmt.Printf("Bl.Do#12: bk-res= %T, %v \n", bk.res, bk.res)

	switch rlast := last.(type) {
	case *FuncDef:
		// fmt.Printf("Bl.Do# last func def: %T, %v\n", rlast, rlast)
		r := GetExprVal(rlast, nil)
		if r != nil {
			bk.res = r
		}
	case *IfNode:
		// fmt.Printf("Bl.Do# last IF: %T, %v\n", rlast, rlast)
		ifbk := rlast.GetRes()
		if ifbk == nil {
			bk.res = NullV()
			return nil
		}
		ifres := GetExprVal(ifbk, nil)
		if ifres == nil {
			bk.res = NullV()
			return nil
		}
		bk.res = ifres

	case *ElseNode, ForExpr:
		// fmt.Printf("Bl.Do# last: %T, %v\n", rlast, rlast)
		return nil
	default:
		// fmt.Printf("Bl.Do# last default: %T, %v ; res= %T, %v \n", rlast, rlast, GetExprVal(rlast, nil), GetExprVal(rlast, nil))
		// fmt.Printf("Bl.Do# last default: bk-res= %T, %v \n", bk.res, bk.res)
		if rlast != nil && bk.res == nil {
			// r := last.Get()
			r := GetExprVal(rlast, nil)
			if r == nil {
				bk.res = base.NewVal(NullV())
			}
			bk.res = r
		}
	}
	return nil
}

func NewEmptyBlock() *BlockExpr {
	bk := &BlockExpr{}
	bk.subs = []base.Expression{}
	return bk
}

func NewBlock(subs []base.Expression) *BlockExpr {
	bk := &BlockExpr{}
	bk.subs = subs
	return bk
}
