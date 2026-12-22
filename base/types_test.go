package base

import (
	"fmt"
	"testing"
	"time"
)

type V struct {
	Num  int
	Name string
}

func GetAny(t int) any {
	if t%2 == 0 {
		return t + 1
	}
	return &V{Num: t + 1, Name: "Any-val"}
}

type N struct {
	Val any
}

func GetN(t int) N {
	if t%2 == 0 {
		return N{Val: t + 1}
	}
	return N{Val: &V{Num: t + 1, Name: "Nnn-val"}}
}

func GetNPoint(t int) *N {
	if t%2 == 0 {
		return &N{Val: t + 1}
	}
	return &N{Val: &V{Num: t + 1, Name: "*Nn-val"}}
}

func TestReturningSpeed(t *testing.T) {
	// any
	n := 10_000_000
	t1 := time.Now()
	var r any
	for i := range n {
		r = GetAny(i)
	}
	if vv, ok := r.(*V); ok {
		println("vv1:", vv.Num-n)
	}
	t2 := time.Now()
	dt1 := t2.Sub(t1).Seconds()
	fmt.Printf("Res any: %.4f \n", dt1)
	///
	// N
	t1 = time.Now()
	var rN N
	for i := range n {
		rN = GetN(i)
	}
	if vv, ok := rN.Val.(*V); ok {
		println("vv2:", vv.Num-n)
	}
	t2 = time.Now()
	dt2 := t2.Sub(t1).Seconds()
	fmt.Printf("Res _N_: %.4f \n", dt2)
	///
	// *N
	t1 = time.Now()
	var rP *N
	for i := range n {
		rP = GetNPoint(i)
	}
	if vv, ok := rP.Val.(*V); ok {
		println("vv2:", vv.Num-n)
	}
	t2 = time.Now()
	dt3 := t2.Sub(t1).Seconds()
	fmt.Printf("Res *N_: %.4f \n", dt3)
}

/*
vv1: 0
Res any: 0.2297
vv2: 0
Res _N_: 0.2253
vv2: 0
Res *N_: 0.5600
*/
