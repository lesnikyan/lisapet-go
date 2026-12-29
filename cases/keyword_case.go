package cases

import (
	"errors"
	"fmt"
	"regexp"
	"slices"

	"github.com/lesnikyan/lisapet-go/base"
	"github.com/lesnikyan/lisapet-go/lang"
	Lt "github.com/lesnikyan/lisapet-go/lang/lt"
	"github.com/lesnikyan/lisapet-go/nodes"
)

const (
	kIf       = "if"
	kFor      = "for"
	kWhile    = "while"
	kMatch    = "match"
	kFunc     = "func"
	kElse     = "else"
	kEnum     = "enum"
	kGrup     = "grup"
	kStruct   = "struct"
	kImport   = "import"
	kReturn   = "return"
	kBreak    = "break"
	kContinue = "continue"
	kConst    = "const"
	kTodo     = "todo"
	kRun      = "run"
)

// func CaseIf(tree *LineTree) (base.Expression, error) {
// 	return nil, nil
// }

var _importFldsOpers = []string{",", "*"}
var _aliasNameRule = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

// import mod.name
// import mod.name mod_alias
// import mod.name > foo, bar
// import mod.name > *
// import mod.name > foo foo_alias, bar bar_alias
func CaseImport(elems []*lang.Elem, ltree *LineTree) (*SplitState, error) {
	// import has different syntax than other code, so tree splitter not applicable here
	elen := len(elems)
	nid := 1 // next index
	for i := 0; i < elen; i++ {
		el := elems[i]
		if el.Type == Lt.Space {
			continue
		} else if el.Type == Lt.Word {
			if el.Text != "import" {
				return nil, fmt.Errorf("bad lexem of name of import: type:%s, text: `%s` ", Lt.TName(el.Type), el.Text)
			}
			nid = i + 1
			// println(" ---- import#loop1: break", nid, el.Text)
			break
		}
	}

	path := []string{}
	modAlias := ""
	endPath := false
	// i := nid
L:
	for i := nid; i < elen; i++ {
		el := elems[i]
		if el.Type == Lt.Space {
			if len(path) == 0 {
				continue
			} else {
				// start alias
				endPath = true
				continue
			}
		}
		switch el.Type {
		case Lt.Oper:
			if el.Text == ">" {
				nid = i + 1
				// println(" ---- import#loop2: break", nid, el.Text)
				break L
			}
			if el.Text != "." {
				return nil, fmt.Errorf("import case: incorrect `%s` in import expression", el.Text)
			}
			// dot oper, skip
			path = append(path, el.Text)
		case Lt.Word:
			if endPath {
				if modAlias != "" {
					return nil, fmt.Errorf("import case: too many words in module alias")
				}
				if !_aliasNameRule.MatchString(el.Text) {
					return nil, fmt.Errorf("import case: bad alias name `%s`", el.Text)
				}
				modAlias = el.Text
				nid = i + 1
				// println(" ---- import#loop2: break", nid, el.Text)
				break
			}
			nid = i
			path = append(path, el.Text)
		}
		// i++
	}
	// nid is last path elem
	nid++
	subs := [][2]string{}
	sid := 0
	sub := [2]string{"", ""}
	// i = nid
	for i := nid; i < elen; i++ {
		el := elems[i]
		switch el.Type {
		case Lt.Space:
			continue
		case Lt.Oper:
			// "," "*" is valid
			if !slices.Contains(_importFldsOpers, el.Text) {
				return nil, fmt.Errorf("import case: incorrect `%s` in import: sub elems", el.Text)
			}
			if el.Text == "*" {
				// import all
				if sid != 0 {
					return nil, fmt.Errorf("import case: bad subs order with `*` pattern")
				}
				sub[0] = el.Text
			}
			subs = append(subs, sub)
			sid = 0
			sub = [2]string{"", ""}
		case Lt.Word:
			if sid > 1 {
				return nil, fmt.Errorf("import case: too many elems in subs part")
			}
			sub[sid] = el.Text
			sid++
		}
		// i++
	}
	if sid > 0 {
		subs = append(subs, sub)
	}
	// substr := make([]string, len(subs))
	// for i, s := range subs {
	// 	substr[i] = strings.Join(s[:], " ")
	// }
	// fmt.Printf("path: `%s` ; alias: `%s` \n", strings.Join(path, ""), modAlias)
	// fmt.Printf("subs: %s \n", strings.Join(substr, ","))
	subNames := make([]*nodes.Alias, len(subs))
	if len(subs) > 0 {
		for i, sub := range subs {
			subNames[i] = &nodes.Alias{Name: sub[0], Alias: sub[1]}
		}

	}
	expr := &nodes.ImportExpr{Path: path, Alias: modAlias, Subs: subNames}

	return &SplitState{Expr: expr, Done: true}, nil
}

func CaseEnumDef(elems []*lang.Elem, ltree *LineTree) (*SplitState, error) {
	elems = SkipSpaces(elems)
	eln := elems[1]
	if eln.Type != Lt.Word {
		return nil, fmt.Errorf("bad lexem of name of enum: %s: %s ", Lt.TName(eln.Type), eln.Text)
	}
	name := eln.Text
	ltree.ExprContext = base.TypeEnum
	subs := []base.Expression{} // if block enum subs can be empty
	enTree, err := Line2tree(elems[2:], ltree)
	if err != nil {
		return nil, err
	}
	subNode := enTree.Tree
	// PrintONode(subNode, 0)
	if subNode.rightNode != nil || len(subNode.rightElems) > 0 {
		subExp, ok := OperSub(subNode.rightNode, subNode.rightElems)
		// fmt.Printf(" enum subExp: %T , ok=%v\n", subExp, ok)
		if !ok {
			return nil, fmt.Errorf("enum: subs elems error")
		}
		switch sx := subExp.(type) {
		case *nodes.SequenceComma:
			// if more then 1 elem
			subs = sx.Subs
		case *nodes.VarExpr, *nodes.OperAssign:
			// Var, Assign
			subs = []base.Expression{sx}
		}
	}

	expr := nodes.NewEnumDef(name, subs)
	return &SplitState{Expr: expr, Done: true}, nil
}

func CaseFunc(elems []*lang.Elem, kwRoot *LineTree) (*SplitState, error) {
	elems = SkipSpaces(elems)
	var prefTree *LineTree
	var err1 error
	// detect method: if has `:` before `()`
	// fmt.Printf("CaseFunc#1: %s \n", FPrintElems(elems))
	sigIndex := 0 // start of signature (from name)
	if kwRoot.BracketsCount == 0 {
		sigIndex = 1 // start of signature (from name)
		if len(elems) > 6 {
			// possible mehod def: `func inst:Type Name()`
			if elems[2].Type == Lt.Oper && elems[2].Text == opColon {
				prefTree, err1 = Line2tree(elems[1:4], nil)
				if err1 != nil {
					return nil, errors.New("func def: incorrect prefix of method")
				}
				sigIndex = 4
				// TODO: add prefTree to kwRoot
			}
		}
	}
	// Name
	name := "f###"
	// Args
	sigTree, err2 := Line2tree(elems[sigIndex:], kwRoot)
	// PrintONode(prefTree.Tree.rightNode, 0)
	// PrintONode(sigTree.Tree, 0)
	if err2 != nil {
		return nil, errors.New("func def: incorrect signature")
	}
	// sigTree.Tree.rightNode : Brakets {funcName, args}
	// sigTree.Tree.rightNode.leftElems[0].Text : funcName
	if prefTree != nil {
		// looks it can be method
		prefNode := &OperNode{oper: "#method", prior: 100}
		// pref := refTree.Tree.rightNode
		prefNode.leftNode = prefTree.Tree.rightNode
		prefNode.rightElems = sigTree.Tree.rightNode.leftElems
		sigTree.Tree.rightNode.leftNode = prefNode
		// PrintONode(sigTree.Tree, 0)
	}

	if !sigTree.Finished {
		return &SplitState{Done: false, LTree: sigTree}, nil
	}
	fNode := sigTree.Tree.rightNode
	if !fNode.IsBrackets {
		// no brackets, so - error
		// fmt.Printf("CaseFunc#5: %T %v \n", fNode, fNode)
		return nil, errors.New("func def without brackets")
	}
	// PrintONode(sigTree.Tree, 0)
	// PrintONode(fNode, 0)
	var args []base.Expression
	// inBrNode := fNode.rightNode
	if fNode.rightNode != nil || len(fNode.rightElems) > 0 {
		argExp, sok := OperSub(fNode.rightNode, fNode.rightElems)
		if !sok {
			return nil, errors.New("func def: error in parsing args")
		}
		switch subs := argExp.(type) {
		case *nodes.SequenceComma:
			if len(subs.Subs) > 0 {
				// fmt.Println("FuncCase#01", len(subs.Subs))
				args = make([]base.Expression, len(subs.Subs))
				for i, sub := range subs.Subs {
					switch aex := sub.(type) {
					case *nodes.VarExpr, *nodes.OperAssign, *nodes.OperColon, *nodes.TripleDots:
						args[i] = aex
					}
				}
			}
		case *nodes.VarExpr, *nodes.OperAssign, *nodes.OperColon, *nodes.TripleDots:
			args = []base.Expression{subs}
		}
	} else {
		// empty args
	}
	// expected sigTree: Brackets -> CommaSepSequence
	var inst *nodes.OperColon
	if fNode.leftNode != nil {
		// here - method found
		prefs := fNode.leftNode
		prefExp, iok := OperSub(prefs.leftNode, prefs.leftElems)
		if !iok {
			// bad syntax
		} else if instExp, ok := prefExp.(*nodes.OperColon); ok {
			inst = instExp
		}
		if len(fNode.leftElems) == 1 {
			name = prefs.rightElems[0].Text
		}
	} else if len(fNode.leftElems) == 1 {
		// should be name
		name = fNode.leftElems[0].Text
	}
	// fmt.Println("FuncCase# name ", name)

	var resDef base.Expression
	funcDef := nodes.NewFuncDef(name, args)
	if inst != nil {
		// method def
		resDef = nodes.NewMethodDef(funcDef, inst)
	} else {
		resDef = funcDef
	}
	return &SplitState{Expr: resDef, Done: true}, nil
}

// struct StrName(Parent) a, b, c:int
// struct StrName c:int
func CaseStructDef(elems []*lang.Elem, kwRoot *LineTree) (*SplitState, error) {
	// fmt.Printf("Case#Struct#0: '%v' : (%v) \n", elems[0].Text, Lt.TName(elems[0].Type))
	elems = SkipSpaces(elems)
	name := "s#"
	fIndex := 2 // field start index
	// normally struct definition placed in 1 line, or uses block-syntax
	var parents base.Expression
	var pNode *OperNode
	if kwRoot.BracketsCount == 0 {
		if elems[1].Type != Lt.Word {
			return nil, errors.New("keyword struct: bad name in definition")
		}
		name = elems[1].Text
		// if brackets after name - split parent part and fields part
		if len(elems) > 2 {
			if elems[2].Type == Lt.Oper {
				if elems[2].Text != "(" {
					// bad syntax
					return nil, errors.New("Bad syntax of struct case: not brackets oper after name")
				}
				// make Parent sub
				openD := 2 // parents open bracket
				closeD := -1
				for i := openD; i < len(elems); i++ {
					if elems[i].Type == Lt.Oper && elems[i].Text == ")" {
						// found closed
						closeD = i
						break
					}
				}
				if closeD == -1 {
					// closed not found
					// strDef := &nodes.StructDefExpr{Name: name}
					return &SplitState{LTree: &LineTree{}, Done: false}, nil
				}
				if closeD-openD == 2 {
					// 1 parent
					if elems[openD+1].Type != Lt.Word {
						return nil, errors.New("Bad syntax of struct case: incorrect parent name")
					}
					// parents = nodes.NewVarExpr(elems[openD+1].Text)
					pNode = &OperNode{rightElems: elems[openD+1 : openD+2]}
				} else if closeD-openD == 1 {
					// no parent, empty brackets
				} else {
					pTree, err := Line2tree(elems[openD+1:closeD], nil)
					if err != nil {
						return nil, errors.New("Bad syntax of struct case: bad tree of parents")
					}
					pNode = pTree.Tree
				}
				// fmt.Printf("KWS#0 opD: %d clD: %d \n", openD, closeD)
				fIndex = closeD + 1
				// fIndex = elem after brackets
			}
		} else {
			strDef := &nodes.StructDefExpr{Name: name, Fields: []base.Expression{}}
			return &SplitState{Expr: strDef, Done: true}, nil
		}
	}

	// PrintONode(pNode, 0)
	// expecting comma-separated sequence
	var args []base.Expression
	// fmt.Printf("KWS#1 fInd: %d eln: %d \n", fIndex, len(elems))
	if len(elems) > fIndex {
		nTree, err := Line2tree(elems[fIndex:], kwRoot)
		if err != nil {
			// do smth
			return nil, err
		}

		if !nTree.Finished {
			return &SplitState{Done: false, LTree: nTree}, nil
		}

		// PrintONode(nTree.Tree, 0)
		subNode := nTree.Tree
		// PrintONode(subNode, 0)
		subExp, ok := OperSub(subNode.rightNode, subNode.rightElems)
		// fmt.Printf("Case#Struct#1: (%T, %v): %v \n", subExp, subExp, ok)
		if !ok {
			return nil, errors.New("struct: bad subs")
		}
		switch argExp := subExp.(type) {
		case *nodes.SequenceComma:
			// several fields
			args = make([]base.Expression, len(argExp.Subs))
			for i, arg := range argExp.Subs {
				args[i] = arg
			}
		case *nodes.VarExpr:
			// 1 field no type
			args = []base.Expression{argExp}
		case *nodes.OperColon:
			// 1 typed field
			args = []base.Expression{argExp}
		}

	}
	if pNode != nil {
		pps, ok := OperSub(pNode.rightNode, pNode.rightElems)
		if !ok {
			return nil, errors.New("Bad syntax of struct case: error in parsing parents list")
		}
		parents = pps
	}
	// fmt.Printf("KW Str#4 Parents: (%T, %v)\n", parents, parents)
	var parentx []*nodes.VarExpr
	if parents != nil {
		switch pex := parents.(type) {
		case *nodes.VarExpr:
			parentx = []*nodes.VarExpr{pex}
		case *nodes.SequenceComma:
			ppx := make([]*nodes.VarExpr, len(pex.Subs))
			// fmt.Printf("KW Str#5 CommaSep: (%T, %v) SubLen: %d \n", pex, pex, pex.Subs)
			for i, nx := range pex.Subs {
				switch varx := nx.(type) {
				case *nodes.VarExpr:
					ppx[i] = varx
				default:
					fmt.Printf("Warn: Strange parent of struct def: (%T, %v) \n", nx, nx)
				}
			}
			parentx = ppx
		}
	}
	strDef := &nodes.StructDefExpr{Name: name, Fields: args, Parents: parentx}
	return &SplitState{Expr: strDef, Done: true}, nil
}

var mockErr = errors.New("case mock error")

func KWordExp(elems []*lang.Elem, prevTree *LineTree) (*SplitState, error) {
	var subElems []*lang.Elem
	// elems = SkipSpaces(elems)
	if len(elems) > 1 {
		subElems = elems[1:]
	}
	var kwRoot *LineTree
	if prevTree != nil {
		kwRoot = prevTree
	} else {
		rootNode := &OperNode{oper: "KW", leftElems: []*lang.Elem{elems[0]}, prior: 111}
		kwRoot = &LineTree{Tree: rootNode, Parents: []*OperNode{rootNode}}
	}
	var kwText string
	if prevTree != nil && len(prevTree.Tree.leftElems) > 0 {
		kwText = prevTree.Tree.leftElems[0].Text
	} else {
		kwText = elems[0].Text
	}
	switch kwText {
	case kIf:
		ifTree, err := Line2tree(subElems, kwRoot)
		if err != nil {
			// do smth
			return nil, err
		}
		if !ifTree.Finished {
			// unclosed expression, need continue on next line...
			return &SplitState{Done: false, LTree: ifTree}, nil
		}
		// exp, err2 := CaseIf(ifRes)
		subNode := ifTree.Tree
		// PrintONode(subNode, 0)
		subExp, ok := OperSub(subNode.rightNode, subNode.rightElems)
		if !ok {
			return nil, mockErr
		}
		exp := nodes.NewIf(subExp)
		return &SplitState{Expr: exp, Done: true}, nil
	case kElse:
		//
		exp := nodes.NewElseNode()
		if len(SkipSpaces(elems)) == 1 {
			return &SplitState{Expr: exp, Done: true}, nil
		}
		// if has inner `if`
		subExp, err := KWordExp(subElems[1:], prevTree)
		if err != nil {
			// do smth
		}
		sub, ok := subExp.Expr.(*nodes.IfNode)
		if !ok {
			// do smth
		}
		exp.SetSlide(sub)
		return &SplitState{Expr: exp, Done: true}, nil

	case kFor:
		forTree, err := Line2tree(subElems[1:], kwRoot)
		if err != nil {
			// do smth
			return nil, err
		}
		if !forTree.Finished {
			// unclosed expression, need continue on next line...
			return &SplitState{Done: false, LTree: forTree}, nil
		}
		subNode := forTree.Tree
		// PrintONode(subNode, 0)
		subExp, ok := OperSub(subNode.rightNode, subNode.rightElems)
		// fmt.Printf("Case#For1,1: (%T, %v): %v \n", subExp, subExp, ok)
		if !ok {
			return nil, mockErr
		}
		var exp nodes.ForExpr
		for {
			subBr, ok := subExp.(*nodes.Brackets)
			if !ok {
				break
			}
			subExp = subBr.Sub
		}
		switch subFor := subExp.(type) {
		case *nodes.SequenceSemicolon:
			exp = nodes.NewForCond(subFor)
		case *nodes.BlockExpr:
			exp = nodes.NewForCondSubs(subFor.Subs)
		case *nodes.LeftArrow:
			exp = nodes.NewForSource(subFor)
		default:
			err = fmt.Errorf("`for` loop error: bad sub expression `%T`", subExp)
			return nil, err
		}
		return &SplitState{Expr: exp, Done: true}, err
	case kWhile:
		forTree, err := Line2tree(subElems[1:], kwRoot)
		if err != nil {
			// do smth
		}
		if !forTree.Finished {
			// unclosed expression, need continue on next line...
			return &SplitState{Done: false, LTree: forTree}, nil
		}
		subNode := forTree.Tree
		// PrintONode(subNode, 0)
		subExp, ok := OperSub(subNode.rightNode, subNode.rightElems)
		// fmt.Printf("Case#While#1: (%T, %v): %v \n", subExp, subExp, ok)
		if !ok {
			return nil, mockErr
		}
		exp := nodes.NewWhile(subExp)
		return &SplitState{Expr: exp, Done: true}, nil

	case kFunc:
		return CaseFunc(elems, kwRoot)
	case kBreak:
		exp := &nodes.BreakExp{}
		return &SplitState{Expr: exp, Done: true}, nil
	case kContinue:
		exp := &nodes.ContinueExp{}
		return &SplitState{Expr: exp, Done: true}, nil
	case kReturn:
		subElems = SkipSpaces(subElems)
		if len(subElems) == 0 {
			exp := nodes.NewReturn(nil)
			return &SplitState{Expr: exp, Done: true}, nil
		}
		subTree, err := Line2tree(subElems, kwRoot)
		if err != nil {
			// do smth
		}
		if !subTree.Finished {
			// unclosed expression, need continue on next line...
			return &SplitState{Done: false, LTree: subTree}, nil
		}
		subNode := subTree.Tree
		// PrintONode(subNode, 0)
		subExp, ok := OperSub(subNode.rightNode, subNode.rightElems)
		if !ok {
			return nil, errors.New("Return: bad sub")
		}
		exp := nodes.NewReturn(subExp)
		return &SplitState{Expr: exp, Done: true}, nil
	case kMatch:
		mtTree, err := Line2tree(subElems[1:], kwRoot)
		if err != nil {
			// do smth
			return nil, err
		}
		if !mtTree.Finished {
			// unclosed expression, need continue on next line...
			return &SplitState{Done: false, LTree: mtTree}, nil
		}
		subNode := mtTree.Tree
		// PrintONode(subNode, 0)
		subExp, ok := OperSub(subNode.rightNode, subNode.rightElems)
		// fmt.Printf("Case#MAtch1,1: (%T, %v): %v \n", subExp, subExp, ok)
		if !ok {
			return nil, mockErr
		}
		exp := &nodes.MatchNode{ArgExp: subExp}
		return &SplitState{Expr: exp, Done: true}, nil
	case kEnum:
		// enum expects 1-line expression in any cases
		// long enum - block only
		return CaseEnumDef(elems, kwRoot)
	case kStruct:
		// struct StrName(Parent) a, b, c:int
		return CaseStructDef(elems, kwRoot)
	case kConst:
		exTree, err := Line2tree(subElems, kwRoot)
		if err != nil {
			// do smth
			return nil, err
		}
		if !exTree.Finished {
			// unclosed expression, need continue on next line...
			return &SplitState{Done: false, LTree: exTree}, nil
		}
		subNode := exTree.Tree
		// PrintONode(subNode, 0)
		subExp, ok := OperSub(subNode.rightNode, subNode.rightElems)
		if !ok {
			return nil, mockErr
		}
		assign, ok := subExp.(*nodes.OperAssign)
		if !ok {
			return nil, fmt.Errorf("const keyword can be applyed to assign expression only, but have %T", subExp)
		}
		// exp := nodes.NewIf(subExp)
		exp := &nodes.ConstNode{Assign: assign}
		return &SplitState{Expr: exp, Done: true}, nil
	case kGrup:
		// &GrupDef
		elems = SkipSpaces(elems)
		eln := elems[1]
		if eln.Type != Lt.Word {
			return nil, fmt.Errorf("bad lexem of name of enum: %s: %s ", Lt.TName(eln.Type), eln.Text)
		}
		name := eln.Text

		exp := nodes.NewGrupDef(name)
		return &SplitState{Expr: exp, Done: true}, nil
	case kImport:
		return CaseImport(elems, kwRoot)
	case kTodo:
		// keyword doing nothing
		return &SplitState{Expr: &nodes.Todo{}, Done: true}, nil
	case kRun:

	}
	return nil, errors.New("keyword not found")
}
