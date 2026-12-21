package nodes

import (
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/lesnikyan/lisapet-go/base"
	"github.com/lesnikyan/lisapet-go/objects"
)

// ==== String

func stringSplit(cx base.Context, inst any, args []any) (any, error) {
	s, ok := inst.(string)
	if !ok {
		return nil, fmt.Errorf("Bad instance of string in string.split: %T", inst)
	}
	if len(args) < 1 {
		return nil, fmt.Errorf("No args of in string.split")
	}
	var sep string
	switch sepv := args[0].(type) {
	case string:
		sep = sepv
	case objects.Glif:
		sep = string([]rune{rune(sepv)})
	case *objects.Regexp:
		ss := sepv.Split(s)
		return objects.NewListVal(vals2anis(ss)), nil
	default:
		return nil, fmt.Errorf("Bad separator in string.split: %T", args[0])
	}
	ee := strings.Split(s, sep)
	res := objects.NewListVal(vals2anis(ee))
	return res, nil
}

type GS interface {
	string | objects.Glif
}

// func strReplaceMulti[K GS, T GS](s string, a K, b T) string {
// 	var rep string
// 	switch bb := any(b).(type) {
// 	case string:
// 		rep = bb
// 	case objects.Glif:
// 		rep = string([]rune{bb})
// 	}
// 	var old string
// 	switch aa := any(a).(type) {
// 	case string:
// 		old = aa
// 	case objects.Glif:
// 		old = string([]rune{aa})
// 	}
// 	return strings.ReplaceAll(s, old, rep)
// }

func ReplaceMulti(s string, srch any, repl any) (string, error) {
	var rep string
	// if not dict
	if repl != nil {
		switch a1 := repl.(type) {
		case string:
			rep = a1
		case objects.Glif:
			rep = string([]rune{rune(a1)})
		default:
			return "", fmt.Errorf("string.replace: replacement mast be string")
		}
	}
	// searching elem
	// var err error
	switch old := srch.(type) {
	case string:
		res := strings.ReplaceAll(s, old, rep)
		return res, nil
	case objects.Glif:
		res := strings.ReplaceAll(s, string([]rune{rune(old)}), rep)
		return res, nil
	case *objects.DictVal:
		// key - search, val - replacement
		t := s
		for k, v := range old.Vmap {
			tr, err := ReplaceMulti(t, k, v)
			if err != nil {
				return "", errors.Join(fmt.Errorf("string.replace: with dict arg"), err)
			}
			t = tr
		}
		return t, nil
	case *objects.Regexp:
		res := old.Replace(s, rep)
		return res, nil
	default:
		return "", fmt.Errorf("string.replace: pattern mast be string or glif")
	}
}

func stringReplace(cx base.Context, inst any, args []any) (any, error) {
	// args[0,1]: string|glif|Regexp, string|glif
	// args[0]: dict
	s, ok := inst.(string)
	if !ok {
		return nil, fmt.Errorf("Bad instance of string in string.replace: %T", inst)
	}
	if len(args) < 1 {
		return nil, fmt.Errorf("No args of in string.replace")
	}

	var rep any
	if len(args) > 1 {
		rep = args[1]
	}
	res, err := ReplaceMulti(s, args[0], rep)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("string.replace: with dict arg"), err)
	}
	return res, nil
}

// vals: ListVal | TupleVal
func JoinElems(src any, sep string) (any, error) {
	var vals []any
	switch a0 := src.(type) {
	case *objects.ListVal:
		vals = a0.Elems
	case *objects.TupleVal:
		vals = a0.Elems
	}
	ss := make([]string, len(vals))
	for i, v := range vals {
		// fmt.Printf(".join#001:  %T : %v \n", v, v)
		switch n := v.(type) {
		case string:
			ss[i] = n
		case objects.Glif:
			ss[i] = string([]rune{rune(n)})
		default:
			return nil, fmt.Errorf(".join: element should be a string or glif, %T received", v)
		}
	}
	return strings.Join(ss, sep), nil
}

func stringJoin(cx base.Context, inst any, args []any) (any, error) {
	// args: list, tuple
	s, ok := inst.(string)
	if !ok {
		return nil, fmt.Errorf("Bad instance of string in string.join: %T", inst)
	}
	if len(args) < 1 {
		return nil, fmt.Errorf("sequence.join: need 2 args")
	}
	res, err := JoinElems(args[0], s)
	if err != nil {
		return nil, errors.Join(errors.New("string.join err"), err)
	}
	return res, nil
}

func stringBytes(cx base.Context, inst any, args []any) (any, error) {
	s, ok := inst.(string)
	if !ok {
		return nil, fmt.Errorf("Bad instance of string in string.bytes: %T", inst)
	}
	bb := objects.Bytes(s)
	return bb, nil
}

func stringGlifs(cx base.Context, inst any, args []any) (any, error) {
	s, ok := inst.(string)
	if !ok {
		return nil, fmt.Errorf("Bad instance of string in string.glifs: %T", inst)
	}
	rr := []objects.Glif(s)
	gg := make([]any, len(rr))
	for i, r := range rr {
		gg[i] = objects.Glif(r)
	}
	return objects.NewListVal(gg), nil
}

func stringHas(cx base.Context, inst any, args []any) (any, error) {
	// args[0]: string | glif
	s, ok := inst.(string)
	if !ok {
		return nil, fmt.Errorf("Bad instance of string in string.has: %T", inst)
	}
	if len(args) < 1 {
		return nil, fmt.Errorf("sequence.join: need 1 arg")
	}
	// fmt.Printf("string(`%s`).has('%v': %T ) \n", s, args[0], args[0])
	switch sub := args[0].(type) {
	case string:
		res := strings.Contains(s, sub)
		return res, nil
	case objects.Glif:
		res := strings.ContainsRune(s, rune(sub))
		return res, nil
	default:
		return nil, fmt.Errorf("Bad instance of string in string.has: %T", inst)
	}
}

func stringLines(cx base.Context, inst any, args []any) (any, error) {
	s, ok := inst.(string)
	if !ok {
		return nil, fmt.Errorf("Bad instance of string in string.lines: %T", inst)
	}
	vv := []any{}
	for n := range strings.Lines(s) {
		n = strings.TrimRight(n, "\n")
		vv = append(vv, n)
	}
	return objects.NewListVal(vv), nil
}

func stringTrim(cx base.Context, inst any, args []any) (any, error) {
	// args: string
	s, ok := inst.(string)
	if !ok {
		return nil, fmt.Errorf("Bad instance of string in string.trim: %T", inst)
	}
	if len(args) < 1 {
		return nil, fmt.Errorf("sequence.trim: need 1 arg")
	}

	var cuts string
	switch cc := args[0].(type) {
	case string:
		cuts = cc
	case objects.Glif:
		cuts = string([]rune{rune(cc)})
	default:
		return nil, fmt.Errorf("Bad arg of string.trim: %T", inst)
	}
	return strings.Trim(s, cuts), nil
}

func SeqJoin[T *objects.ListVal | *objects.TupleVal](inst T, args []any) (any, error) {
	if len(args) < 1 {
		return nil, fmt.Errorf("list.join: need 1 arg")
	}
	var sep string
	switch a0 := args[0].(type) {
	case string:
		sep = a0
	case objects.Glif:
		sep = string([]rune{rune(a0)})
	default:
		return nil, fmt.Errorf("Bad arg in list.join: %T", a0)
	}
	// fmt.Printf("arg in list.join: %T, %T:`%v` \n", inst, sep, sep)
	res, err := JoinElems(inst, sep)
	if err != nil {
		return nil, errors.Join(errors.New("list.join err"), err)
	}
	return res, nil
}

// ==== List

func listJoin(cx base.Context, inst any, args []any) (any, error) {
	src, ok := inst.(*objects.ListVal)
	if !ok {
		return nil, fmt.Errorf("Bad instance of list in list.join: %T", inst)
	}
	return SeqJoin(src, args)
}

func objFunc(farg any) (base.FuncVal, error) {
	// fmt.Printf("objFunc: agr %T, %v \n", farg, farg)
	switch fval := farg.(type) {
	case base.FuncVal:
		return fval, nil
	case *base.Type:
		// fmt.Println("Type as func!")
		if fval.Def != nil {
			panic("Custom type constructs not implemented yet!")
		}
		cons := fval.Construct
		if cons == nil {
			return nil, fmt.Errorf("list.map: agr `type` don't have callable construct")
		}
		return cons, nil
	default:
		return nil, fmt.Errorf("list.map: not a function arg %T", fval)
	}
}

func SeqMap(cx base.Context, src []any, farg any) ([]any, error) {
	fn, err := objFunc(farg)
	if err != nil {
		return nil, err
	}
	rr := make([]any, len(src))
	fargs := []any{nil}
	nargs := map[string]any{}
	for i, n := range src {
		// if n, ok := n.(base.Pair)
		fargs[0] = n
		fn.SetArgVals(fargs, nargs)
		err := fn.Do(cx)
		if err != nil {
			return nil, errors.Join(errors.New("error .map "), err)
		}
		fr := fn.Get()
		var nr any
		if fr == nil {
			nr = NullV()
		} else {
			nr = fr.V
		}
		rr[i] = nr
	}
	return rr, nil
}

func listMap(cx base.Context, inst any, args []any) (any, error) {
	src, ok := inst.(*objects.ListVal)
	if !ok {
		return nil, fmt.Errorf("Bad instance of list in list.join: %T", inst)
	}
	if len(args) < 1 {
		return nil, fmt.Errorf("list.map: need 1 arg")
	}
	rr, err := SeqMap(cx, src.Elems, args[0])
	if err != nil {
		return nil, errors.Join(errors.New("error list.map res:"), err)
	}
	return objects.NewListVal(rr), nil
}

// list -> single val
func listFold(cx base.Context, inst any, args []any) (any, error) {
	src, ok := inst.(*objects.ListVal)
	if !ok {
		return nil, fmt.Errorf("Bad instance of list in list.fold: %T", inst)
	}
	if len(args) < 2 {
		return nil, fmt.Errorf("list.fold: need 2 args: start val, func(a, b)")
	}
	start := args[0]
	var foldf base.FuncVal

	switch fval := args[1].(type) {
	case base.FuncVal:
		foldf = fval
	default:
		return nil, fmt.Errorf("list.fold: not a function arg %T", fval)
	}

	fargs := []any{nil, nil}
	nargs := map[string]any{}
	prev := start // prev and final
	for _, n := range src.Elems {
		fargs[0] = prev
		fargs[1] = n
		foldf.SetArgVals(fargs, nargs)
		err := foldf.Do(cx)
		if err != nil {
			return nil, errors.Join(errors.New("error in list.fold "), err)
		}
		fr := foldf.Get()
		var nr any
		if fr == nil {
			nr = NullV()
		} else {
			nr = fr.V
		}
		prev = nr
	}
	return prev, nil
}

// [[1,2],[3,4]] >> [1,2,3,4]
func listFlat(cx base.Context, inst any, args []any) (any, error) {
	src, ok := inst.(*objects.ListVal)
	if !ok {
		return nil, fmt.Errorf("Bad instance of list in list.flat: %T", inst)
	}
	rr := []any{}

	for _, n := range src.Elems {
		nn, ok := n.(*objects.ListVal)
		if !ok {
			// return nil, fmt.Errorf("Bad elem in list.flat: %T", n)
			rr = append(rr, n)
			continue
		}
		rr = append(rr, nn.Elems...)
	}
	return objects.NewListVal(rr), nil
}

func listSort(cx base.Context, inst any, args []any) (any, error) {
	src, ok := inst.(*objects.ListVal)
	if !ok {
		return nil, fmt.Errorf("Bad instance of list in list.sort: %T", inst)
	}
	vals := src.Elems
	rr := make([]any, len(vals))
	for i, v := range vals {
		switch n := v.(type) {
		case bool, byte, int64, float64, rune, objects.Glif, string:
			rr[i] = n
		default:
			return nil, fmt.Errorf("Not ordered type of elem in list.sort: %T", n)
		}
	}
	slices.SortFunc(rr, CmpOrd)
	return objects.NewListVal(rr), nil
}

func listReverse(cx base.Context, inst any, args []any) (any, error) {
	src, ok := inst.(*objects.ListVal)
	if !ok {
		return nil, fmt.Errorf("Bad instance of list in list.reverse: %T", inst)
	}
	vals := src.Elems
	slen := len(vals)
	maxl := slen - 1
	rr := make([]any, slen)
	for i, v := range vals {
		rr[maxl-i] = v
	}
	return objects.NewListVal(rr), nil
}

func SeqFilter(cx base.Context, src []any, farg any) ([]any, error) {
	fn, err := objFunc(farg)
	if err != nil {
		return nil, err
	}
	rr := make([]any, len(src))
	fargs := []any{nil}
	// nargs := map[string]any{}
	oknum := 0
	for _, n := range src {
		fargs[0] = n
		fn.SetArgVals(fargs, nil)
		err := fn.Do(cx)
		if err != nil {
			return nil, errors.Join(errors.New("error .map "), err)
		}
		fr := fn.Get()
		if fr == nil {
			return nil, errors.Join(errors.New("error: no result from func in .filter"), err)
		}
		nr, ok := fr.V.(bool)
		if !ok {
			return nil, fmt.Errorf("error: result of func in .filter mast be bool, %T, %v received ", fr.V, fr.V)
		}
		if nr {
			rr[oknum] = n
			oknum++
		}
	}
	return rr[0:oknum], nil
}

func listFilter(cx base.Context, inst any, args []any) (any, error) {
	src, ok := inst.(*objects.ListVal)
	if !ok {
		return nil, fmt.Errorf("Bad instance of list in list.filter: %T", inst)
	}
	if len(args) < 1 {
		return nil, fmt.Errorf("list.filter: need 1 arg")
	}
	rr, err := SeqFilter(cx, src.Elems, args[0])
	if err != nil {
		return nil, errors.Join(errors.New("error list.filter res:"), err)
	}
	return objects.NewListVal(rr), nil
}

// ==== Tuple

func tupleJoin(cx base.Context, inst any, args []any) (any, error) {
	src, ok := inst.(*objects.TupleVal)
	if !ok {
		return nil, fmt.Errorf("Bad instance of list in list.join: %T", inst)
	}
	return SeqJoin(src, args)
}

func tupleMap(cx base.Context, inst any, args []any) (any, error) {
	src, ok := inst.(*objects.TupleVal)
	if !ok {
		return nil, fmt.Errorf("Bad instance of list in tuple.join: %T", inst)
	}
	if len(args) < 1 {
		return nil, fmt.Errorf("tuple.map: need 1 arg")
	}
	rr, err := SeqMap(cx, src.Elems, args[0])
	if err != nil {
		return nil, errors.Join(errors.New("error tuple.map res:"), err)
	}
	return objects.NewTupleVal(rr), nil
}

func tupleFilter(cx base.Context, inst any, args []any) (any, error) {
	src, ok := inst.(*objects.TupleVal)
	if !ok {
		return nil, fmt.Errorf("Bad instance of list in list.filter: %T", inst)
	}
	if len(args) < 1 {
		return nil, fmt.Errorf("list.filter: need 1 arg")
	}
	rr, err := SeqFilter(cx, src.Elems, args[0])
	if err != nil {
		return nil, errors.Join(errors.New("error list.filter res:"), err)
	}
	return objects.NewTupleVal(rr), nil
}

// ==== Dict

// map keys and vals map(func(k, v) >> rk,rv)
func dictMap(cx base.Context, inst any, args []any) (any, error) {
	src, ok := inst.(*objects.DictVal)
	if !ok {
		return nil, fmt.Errorf("Bad instance of list in dict.map: %T", inst)
	}
	if len(args) < 1 {
		return nil, fmt.Errorf("dict.map: need 1 arg")
	}
	fn, err := objFunc(args[0])
	if err != nil {
		return nil, err
	}
	// fmt.Printf("dmap#fn: %T, %v\n", fn, fn)
	rr := make(map[any]any, len(src.Vmap))
	fargs := make([]any, 2)
	nargs := map[string]any{}
	for k, v := range src.Vmap {
		// if n, ok := n.(base.Pair)
		fargs[0] = k
		fargs[1] = v
		fn.SetArgVals(fargs, nargs)
		err := fn.Do(cx)
		if err != nil {
			return nil, errors.Join(errors.New("error .map "), err)
		}
		fr := fn.Get()
		if fr != nil {
			// fmt.Printf("dmap#fres: %T, %v\n", fr.V, fr.V)
			vals, ok := fr.V.([]any)
			if !ok {
				return nil, errors.Join(errors.New("error dict.map 11"))
			}
			if len(vals) != 2 {
				return nil, errors.Join(errors.New("error dict.map 12"))
			}
			rk, rv := vals[0], vals[1]
			rr[rk] = rv
		}
	}
	return objects.NewDictVal(rr), nil
}
func dictFilter(cx base.Context, inst any, args []any) (any, error) {
	src, ok := inst.(*objects.DictVal)
	if !ok {
		return nil, fmt.Errorf("Bad instance of list in dict.filter: %T", inst)
	}
	if len(args) < 1 {
		return nil, fmt.Errorf("dict.filter: need 1 arg")
	}
	fn, err := objFunc(args[0])
	if err != nil {
		return nil, err
	}
	rr := make(map[any]any)
	fargs := make([]any, 2)
	for k, v := range src.Vmap {
		fargs[0] = k
		fargs[1] = v
		fn.SetArgVals(fargs, nil)
		err := fn.Do(cx)
		if err != nil {
			return nil, errors.Join(errors.New("error dict.filter "), err)
		}
		fr := fn.Get()
		if fr == nil {
			return nil, errors.Join(errors.New("error: no result from func in dict.filter"), err)
		}
		nr, ok := fr.V.(bool)
		if !ok {
			return nil, errors.Join(errors.New("error: result of func in dict.filter mast be bool, %T received "), err)
		}
		if nr {
			rr[k] = v
		}
	}
	return objects.NewDictVal(rr), nil
}

// map of keys
func dictKMap(cx base.Context, inst any, args []any) (any, error) {
	src, ok := inst.(*objects.DictVal)
	if !ok {
		return nil, fmt.Errorf("Bad instance in dict.kmap: %T", inst)
	}
	if len(args) < 1 {
		return nil, fmt.Errorf("dict.kmap: need 1 arg")
	}

	fn, err := objFunc(args[0])
	if err != nil {
		return nil, err
	}
	// fmt.Printf("dkmap#fn: %T, %v\n", fn, fn)
	rr := make(map[any]any, len(src.Vmap))
	fargs := make([]any, 1)
	nargs := map[string]any{}
	for k, v := range src.Vmap {
		// if n, ok := n.(base.Pair)
		fargs[0] = k
		fn.SetArgVals(fargs, nargs)
		err := fn.Do(cx)
		if err != nil {
			return nil, errors.Join(errors.New("error .kmap "), err)
		}
		fr := fn.Get()
		if fr != nil {
			// fmt.Printf("dkmap#fres: %T, %v\n", fr.V, fr.V)
			rr[fr.V] = v
		}
	}
	return objects.NewDictVal(rr), nil
}

// map of vals
func dictVMap(cx base.Context, inst any, args []any) (any, error) {
	src, ok := inst.(*objects.DictVal)
	if !ok {
		return nil, fmt.Errorf("Bad instance in dict.vmap: %T", inst)
	}
	if len(args) < 1 {
		return nil, fmt.Errorf("dict.vmap: need 1 arg")
	}
	fn, err := objFunc(args[0])
	if err != nil {
		return nil, err
	}
	// fmt.Printf("vmap#fn: %T, %v\n", fn, fn)
	rr := make(map[any]any, len(src.Vmap))
	fargs := make([]any, 1)
	nargs := map[string]any{}
	for k, v := range src.Vmap {
		// if n, ok := n.(base.Pair)
		fargs[0] = v
		fn.SetArgVals(fargs, nargs)
		err := fn.Do(cx)
		if err != nil {
			return nil, errors.Join(errors.New("error .vmap "), err)
		}
		fr := fn.Get()
		if fr != nil {
			// fmt.Printf("vmap#fres: %T, %v\n", fr.V, fr.V)
			rr[k] = fr.V
		}
	}
	return objects.NewDictVal(rr), nil
}

func dictKeys(cx base.Context, inst any, args []any) (any, error) {
	src, ok := inst.(*objects.DictVal)
	if !ok {
		return nil, fmt.Errorf("Bad instance in dict.keys: %T", inst)
	}
	nn := make([]any, len(src.Vmap))
	i := 0
	for k, _ := range src.Vmap {
		nn[i] = k
		i++
	}
	return objects.NewListVal(nn), nil

}

func dictVals(cx base.Context, inst any, args []any) (any, error) {
	src, ok := inst.(*objects.DictVal)
	if !ok {
		return nil, fmt.Errorf("Bad instance in dict.vals: %T", inst)
	}
	nn := make([]any, len(src.Vmap))
	i := 0
	for _, v := range src.Vmap {
		nn[i] = v
		i++
	}
	return objects.NewListVal(nn), nil
}

// ==== Bytes

// bits: 0x[f1] >> [1,1,1,1,1,1,1,1, 0,0,0,0,0,0,0,1]
func bytesBits(cx base.Context, inst any, args []any) (any, error) {
	src, ok := inst.(objects.Bytes)
	if !ok {
		return nil, fmt.Errorf("Bad instance in bytes.bits: %T", inst)
	}
	rr := make([]any, len(src)*8)
	for i, bt := range src {
		for j := 0; j < 8; j++ {
			rr[i*8+j] = int64((bt >> (7 - j)) & 1)
		}
	}
	return objects.NewListVal(rr), nil
}

// blocks
func bytesBlocks(cx base.Context, inst any, args []any) (any, error) {
	src, ok := inst.(objects.Bytes)
	if !ok {
		return nil, fmt.Errorf("Bad instance in bytes.blocks: %T", inst)
	}
	if len(args) < 1 {
		return nil, fmt.Errorf("method bytes.blocks needs 1 int arg")
	}
	var bsize int
	switch sz := args[0].(type) {
	case int64:
		bsize = int(sz)
	case byte:
		bsize = int(sz)
	default:
		return nil, fmt.Errorf("Bad argument in bytes.blocks: needs int, received: %T", sz)
	}
	slen := len(src)
	// fmt.Printf("bytes.blocks: slen=%d\n", slen)
	rem := slen % bsize
	rlen := slen / bsize
	if rem > 0 {
		rlen += 1
	}
	rr := make([]any, rlen)
	start := 0
	si := 0
	if rem > 0 {
		r1 := make(objects.Bytes, bsize)
		shift := bsize - rem

		// fmt.Printf("bytes.blocks: rem=%d, sh=%d\n", rem, shift)
		for i := 0; i < rem; i++ {
			r1[shift+i] = src[i]
		}
		rr[0] = r1
		start = rem
		si = 1
	}
	// fin := slen + rem
	for i := start; i < slen; i += bsize {
		rn := make(objects.Bytes, bsize)
		for j := 0; j < bsize; j++ {
			// fmt.Printf("bytes.blocks: i=%d, j=%d\n", i, j)
			rn[j] = src[i+j]
		}
		rr[si] = rn
		si++
	}
	return objects.NewListVal(rr), nil
}

// map
func bytesMap(cx base.Context, inst any, args []any) (any, error) {
	src, ok := inst.(objects.Bytes)
	if !ok {
		return nil, fmt.Errorf("Bad instance in bytes.map: %T", inst)
	}
	if len(args) < 1 {
		return nil, fmt.Errorf("method bytes.map needs 1 int arg")
	}

	fn, err := objFunc(args[0])
	if err != nil {
		return nil, err
	}
	// rr := make([]any, len(src))
	rr := make(objects.Bytes, len(src))
	fargs := []any{nil}
	nargs := map[string]any{}
	for i, n := range src {
		fargs[0] = n
		fn.SetArgVals(fargs, nargs)
		err := fn.Do(cx)
		if err != nil {
			return nil, errors.Join(errors.New("error bytes.map "), err)
		}
		fr := fn.Get()
		var nr any
		if fr == nil {
			nr = NullV()
		} else {
			nr = fr.V
		}
		rb, ok := nr.(byte)
		if !ok {
			return nil, fmt.Errorf("Bad result of func in in bytes.map: must be a byte, %T received", nr)
		}
		rr[i] = rb
	}
	return rr, nil
}

// reverse
func bytesReverse(cx base.Context, inst any, args []any) (any, error) {
	src, ok := inst.(objects.Bytes)
	// fmt.Printf("reverse#1 src %T : %v, \n", inst, inst)
	if !ok {
		return nil, fmt.Errorf("Bad instance in bytes.reverse: %T", inst)
	}
	rr := make(objects.Bytes, len(src))
	maxi := len(src) - 1
	for i, n := range src {
		rr[maxi-i] = n
	}
	return rr, nil
}

// fold
func bytesFold(cx base.Context, inst any, args []any) (any, error) {
	src, ok := inst.(objects.Bytes)
	if !ok {
		return nil, fmt.Errorf("Bad instance in bytes.fold: %T", inst)
	}
	if len(args) < 2 {
		return nil, fmt.Errorf("method bytes.fold needs 2 args: startVal, func")
	}

	start := args[0]
	var foldf base.FuncVal

	switch fval := args[1].(type) {
	case base.FuncVal:
		foldf = fval
	default:
		return nil, fmt.Errorf("bytes.fold: not a function arg %T", fval)
	}

	fargs := []any{nil, nil}
	nargs := map[string]any{}
	prev := start // prev and final
	for _, n := range src {
		fargs[0] = prev
		fargs[1] = n
		foldf.SetArgVals(fargs, nargs)
		err := foldf.Do(cx)
		if err != nil {
			return nil, errors.Join(errors.New("error in bytes.fold "), err)
		}
		fr := foldf.Get()
		var nr any
		if fr == nil {
			nr = NullV()
		} else {
			nr = fr.V
		}
		prev = nr
	}
	return prev, nil

}

// nums

var validNumSizes = []int{1, 2, 4, 8}

func bytesNums(cx base.Context, inst any, args []any) (any, error) {
	src, ok := inst.(objects.Bytes)
	// fmt.Printf("#1 src %T : %v, \n", inst, inst)
	if !ok {
		return nil, fmt.Errorf("Bad instance in bytes.nums: %T", inst)
	}
	ns, ok := args[0].(int64)
	if !ok {
		return nil, fmt.Errorf("bytes.nums needs int arg, but %T received", ns)
	}
	nsize := int(ns)
	if !slices.Contains(validNumSizes, nsize) {
		return nil, fmt.Errorf("bytes.nums needs size: 1 | 2 | 4 | 8 bytes, but %d received", ns)
	}
	slen := len(src)
	ncount := slen / nsize
	rem := slen % nsize
	// shift := 0
	if rem > 0 {
		// fix size
		// shift = rem
		return nil, fmt.Errorf("bytes.nums bytes length multiple size of num block, received bytes len=%d num size=%d", slen, nsize)
	}
	rr := make([]any, ncount)
	if rem > 0 {
		// make 1st num
	}
	var tn int64
	// fmt.Printf("slen %d , nsize %d, ncount %d, \n", slen, nsize, ncount)
	for i := 0; i < ncount; i++ {
		si := i * nsize
		// fmt.Printf(" i %d, si %d \n", i, si)
		switch nsize {
		case 1:
			tn = int64(int8(src[si]))
		case 2:
			tn = int64(binary.BigEndian.Uint16(src[si : si+nsize]))
		case 4:
			tn = int64(binary.BigEndian.Uint32(src[si : si+nsize]))
		case 8:
			tn = int64(binary.BigEndian.Uint64(src[si : si+nsize]))
			// not sure that it make sence
			// default:
			// 	// no negative num in results if size not in 16, 32, 64
			// 	// all parts will parse as int64, after leading zeros
			// 	code := make([]byte, 8)
			// 	sh := 8 - nsize
			// 	copy(code[sh:8], src[si:si+nsize])
			// 	tn = int64(binary.BigEndian.Uint64(code))
		}
		rr[i] = int64(tn)
	}
	return objects.NewListVal(rr), nil
}

// Regexp

func regexpMatch(cx base.Context, inst any, args []any) (any, error) {
	src, ok := inst.(*objects.Regexp)
	// fmt.Printf("#1 src %T : %v, \n", inst, inst)
	if !ok {
		return nil, fmt.Errorf("Bad instance in regexp.match: %T", inst)
	}
	if len(args) < 1 {
		return nil, fmt.Errorf("regexp.match needs 1 arg, but %d received", len(args))
	}
	s, ok := args[0].(string)
	if !ok {
		return nil, fmt.Errorf("regexp.match needs string arg, but %T received", s)
	}

	// fmt.Printf("#куі  %s : %v, \n", s, src.Match(s))
	return src.Match(s), nil
}

func regexpFind(cx base.Context, inst any, args []any) (any, error) {
	src, ok := inst.(*objects.Regexp)
	// fmt.Printf("#1 src %T : %v, \n", inst, inst)
	if !ok {
		return nil, fmt.Errorf("Bad instance in regexp.match: %T", inst)
	}
	if len(args) < 1 {
		return nil, fmt.Errorf("regexp.match needs 1 arg, but %d received", len(args))
	}
	s, ok := args[0].(string)
	if !ok {
		return nil, fmt.Errorf("regexp.match needs string arg, but %T received", s)
	}
	ss := src.Find(s)

	return objects.NewListVal(vals2anis(ss)), nil
}

func regexpFindSubs(cx base.Context, inst any, args []any) (any, error) {
	src, ok := inst.(*objects.Regexp)
	// fmt.Printf("#1 src %T : %v, \n", inst, inst)
	if !ok {
		return nil, fmt.Errorf("Bad instance in regexp.match: %T", inst)
	}
	if len(args) < 1 {
		return nil, fmt.Errorf("regexp.match needs 1 arg, but %d received", len(args))
	}
	s, ok := args[0].(string)
	if !ok {
		return nil, fmt.Errorf("regexp.match needs string arg, but %T received", s)
	}
	sss := src.FindSubs(s)
	res := make([]any, len(sss))
	for i, ss := range sss {
		res[i] = objects.NewListVal(vals2anis(ss))
	}
	return objects.NewListVal(res), nil
}

func regexpReplace(cx base.Context, inst any, args []any) (any, error) {
	src, ok := inst.(*objects.Regexp)
	// fmt.Printf("#1 src %T : %v, \n", inst, inst)
	if !ok {
		return nil, fmt.Errorf("Bad instance in regexp.match: %T", inst)
	}
	if len(args) < 2 {
		return nil, fmt.Errorf("regexp.match needs 2 arg, but %d received", len(args))
	}
	s, ok := args[0].(string)
	if !ok {
		return nil, fmt.Errorf("regexp.match needs string arg, but %T received", s)
	}
	repl, ok := args[1].(string)
	if !ok {
		return nil, fmt.Errorf("regexp.match needs string arg, but %T received", s)
	}
	return src.Replace(s, repl), nil
}

func regexpSplit(cx base.Context, inst any, args []any) (any, error) {
	src, ok := inst.(*objects.Regexp)
	// fmt.Printf("#1 src %T : %v, \n", inst, inst)
	if !ok {
		return nil, fmt.Errorf("Bad instance in regexp.match: %T", inst)
	}
	if len(args) < 1 {
		return nil, fmt.Errorf("regexp.match needs 1 arg, but %d received", len(args))
	}
	s, ok := args[0].(string)
	if !ok {
		return nil, fmt.Errorf("regexp.match needs string arg, but %T received", s)
	}
	ss := src.Split(s)
	return objects.NewListVal(vals2anis(ss)), nil
}

// ==== Maybe

func maybeIsNone(cx base.Context, inst any, args []any) (any, error) {
	mb, ok := inst.(*objects.Maybe)
	if !ok {
		return nil, fmt.Errorf("Bad instance in maybe.isNone: %T", inst)
	}
	return mb.IsNone(), nil
}

func maybeIsSome(cx base.Context, inst any, args []any) (any, error) {
	mb, ok := inst.(*objects.Maybe)
	if !ok {
		return nil, fmt.Errorf("Bad instance in maybe.isSome: %T", inst)
	}
	return !mb.IsNone(), nil
}

func maybeGet(cx base.Context, inst any, args []any) (any, error) {
	mb, ok := inst.(*objects.Maybe)
	if !ok {
		return nil, fmt.Errorf("Bad instance in maybe.get: %T", inst)
	}
	if mb.IsNone() {
		return nil, fmt.Errorf("maybe.get can't return value from none")
	}
	return mb.Val, nil
}

func maybeCallFunc(cx base.Context, fnVal any, fargs []any) (any, error) {
	var err error
	fn, err := objFunc(fnVal)
	if err != nil {
		return nil, err
	}
	nargs := map[string]any{}
	fn.SetArgVals(fargs, nargs)
	err = fn.Do(cx)
	if err != nil {
		return nil, err
	}
	fr := fn.Get()
	var nr any
	if fr == nil {
		nr = NullV()
	} else {
		nr = fr.V
	}
	return nr, nil
}

func maybeMap(cx base.Context, inst any, args []any) (any, error) {
	mb, ok := inst.(*objects.Maybe)
	if !ok {
		return nil, fmt.Errorf("Bad instance in maybe.map: %T", inst)
	}
	if len(args) != 1 {
		return nil, fmt.Errorf("maybe.map wait 1 arg passed: %d", len(args))
	}
	if mb.IsNone() {
		return objects.None(), nil
	}
	fargs := []any{mb.Val}
	nr, err := maybeCallFunc(cx, args[0], fargs)
	if err != nil {
		return nil, errors.Join(errors.New("error maybe.map "), err)
	}
	res := objects.Some(nr)
	return res, nil
}

func maybeFold(cx base.Context, inst any, args []any) (any, error) {
	mb, ok := inst.(*objects.Maybe)
	if !ok {
		return nil, fmt.Errorf("Bad instance in maybe.fold: %T", inst)
	}
	if len(args) != 2 {
		return nil, fmt.Errorf("maybe.fold wait 2 arg passed: %d", len(args))
	}
	acc := args[0] // accumulator
	if mb.IsNone() {
		return acc, nil
	}
	fargs := []any{acc, mb.Val}
	nr, err := maybeCallFunc(cx, args[1], fargs)
	if err != nil {
		return nil, errors.Join(errors.New("error maybe.fold "), err)
	}
	return nr, nil
}

func maybeMaybe(cx base.Context, inst any, args []any) (any, error) {
	mb, ok := inst.(*objects.Maybe)
	if !ok {
		return nil, fmt.Errorf("Bad instance in maybe.may: %T", inst)
	}
	if len(args) != 2 {
		return nil, fmt.Errorf("maybe.fold wait 2 arg passed: %d", len(args))
	}
	df := args[0] // default val
	if mb.IsNone() {
		return df, nil
	}
	fargs := []any{mb.Val}
	funcVal := args[1]
	nr, err := maybeCallFunc(cx, funcVal, fargs)
	if err != nil {
		return nil, errors.Join(errors.New("error maybe.fold "), err)
	}
	return nr, nil
}

// mb = some(val) | none
// mb.filter(f: function)
// if none => none; f(val): if false => none; if true =>
func maybeFilter(cx base.Context, inst any, args []any) (any, error) {
	mb, ok := inst.(*objects.Maybe)
	if !ok {
		return nil, fmt.Errorf("Bad instance in maybe.filter: %T", inst)
	}
	if mb.IsNone() {
		return objects.None(), nil
	}
	if len(args) != 1 {
		return nil, fmt.Errorf("maybe.filter wait 1 arg passed: %d", len(args))
	}
	fargs := []any{mb.Val}
	funcVal := args[0]
	res, err := maybeCallFunc(cx, funcVal, fargs)
	if err != nil {
		return nil, errors.Join(errors.New("error maybe.filter "), err)
	}
	switch rv := res.(type) {
	case bool:
		if rv {
			return mb, nil
		}
		return objects.None(), nil
	case *objects.Null:
		return objects.None(), nil
	}
	return nil, fmt.Errorf("maybe.filter passed function should return bool, but returned: %T", res)
}

// cut left indents in multiline string
func stringLCut(cx base.Context, inst any, args []any) (any, error) {
	s, ok := inst.(string)
	if !ok {
		return nil, fmt.Errorf("Bad instance of string in string.lcut: %T", inst)
	}
	if len(args) != 1 {
		return nil, fmt.Errorf("string.lcut wait 1 arg passed: %d", len(args))
	}
	a0, ok := args[0].(int64)
	if !ok {
		return nil, fmt.Errorf("string.lcut arg must be int: %d", len(args))
	}
	size := int(a0)
	vv := []string{}
	for n := range strings.Lines(s) {
		rs := []rune(n)
		// just crop all chars by size
		lrs := len(rs)
		if lrs < size {
			vv = append(vv, string(rs[lrs-1:lrs]))
			continue
		}
		cc := string(rs[size:])
		vv = append(vv, cc)
	}
	res := strings.Join(vv, "")
	return res, nil
}

func stringUpper(cx base.Context, inst any, args []any) (any, error) {
	s, ok := inst.(string)
	if !ok {
		return nil, fmt.Errorf("Bad instance of string in string.lcut: %T", inst)
	}
	return strings.ToUpper(s), nil
}

func stringLower(cx base.Context, inst any, args []any) (any, error) {
	s, ok := inst.(string)
	if !ok {
		return nil, fmt.Errorf("Bad instance of string in string.lcut: %T", inst)
	}
	return strings.ToLower(s), nil
}
