package base

// popup

type NodeType int

const (
	NoNode    = 0
	NodeBreak = iota + 101
	NodeContinue
	NodeReturn
	NodeFuncDef
	NodeStructDef
	NodeIf
	NodeElse
	NodeMatch
)

type PopUp struct {
	Parent NodeType
	Res    Val
	No     bool
}

func NewPopUp(nt NodeType, res Val) PopUp {
	return PopUp{Parent: nt, Res: res}
}

func NoPopup() PopUp {
	return PopUp{Parent: NoNode, No: true}
}
