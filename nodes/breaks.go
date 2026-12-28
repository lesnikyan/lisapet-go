package nodes

import "github.com/lesnikyan/lisapet-go/base"

//=== BREAK

type BreakExp struct{}

func (br *BreakExp) Do(cx base.Context) error {
	// nothing to do
	return nil
}

func (br *BreakExp) Get() base.Val {
	return base.Val{Bad: true}
}

// ===== CONTINUE

type ContinueExp struct{}

func (br *ContinueExp) Do(cx base.Context) error {
	// nothing to do
	return nil
}

func (br *ContinueExp) Get() base.Val {
	return base.Val{Bad: true}
}

// ==== RETURN

type ReturnExp struct {
	Sub base.Expression
	res base.Val
}

func (rr *ReturnExp) Do(cx base.Context) error {
	rr.res = base.Val{Bad: true}
	if rr.Sub == nil {
		return nil
	}
	err := rr.Sub.Do(cx)
	if err != nil {
		return err
	}
	res := GetExprVal(rr.Sub, cx)
	rr.res.V = res
	rr.res.Bad = false
	return nil
}

func (rr *ReturnExp) Get() base.Val {
	return rr.res
}

func NewReturn(sub base.Expression) *ReturnExp {
	return &ReturnExp{Sub: sub}
}

type Todo struct {
	// do nothing
}

func (rr *Todo) Do(cx base.Context) error {
	return nil
}

func (rr *Todo) Get() base.Val {
	return base.Val{Bad: true}
}
