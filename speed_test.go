package main

import (
	"fmt"
	"testing"
	"time"

	"github.com/lesnikyan/lisapet-go/cases"
	"github.com/lesnikyan/lisapet-go/objects"
	"github.com/lesnikyan/lisapet-go/parser"
	"github.com/stretchr/testify/assert"
)

type TTst = cases.TTst

func TestSpeedPrimeCount100(t *testing.T) {
	// LP code
	n := 300
	tt := cases.TTst2{
		/*language=lisapet*/ `
	pnum = 300
	num = 0
	while pnum > 0
		num+=1
		j=0
		for i <- [1 .. num]
			if num % i == 0
				j += 1
		if j == 2
			pnum -= 1
		#
	`, "r", int64(1)}
	t2 := time.Now()
	clines := parser.SplitCode(tt.Src[1:])
	block, err := cases.TreeBlock(clines)
	assert.Nil(t, err)
	ctx := objects.NewContext(nil)
	cases.PreloadContext(ctx)
	terr := block.Do(ctx)
	t3 := time.Now()
	if terr != nil {
		assert.Fail(t, terr.Error())
		return
	}
	dt2 := t3.Sub(t2).Seconds()
	fmt.Printf("Speed-Prime1 by %d-nums, LP  run: %.06f sec \n", n, dt2)

	// GO code
	t13 := time.Now()
	pnum := n
	num := 0
	for pnum > 0 {
		num++
		j := 0
		for i := 1; i <= num; i++ {
			if num%i == 0 {
				j++
			}
		}
		if j == 2 {
			pnum--
		}
	}
	t14 := time.Now()

	dt14 := t14.Sub(t13).Seconds()
	fmt.Printf("Speed-Prime2 by %d-nums, go  run: %.06f sec \n", n, dt14)
}

/*
TestSpeedPrimeCount100

n=100
Speed-Prime1 by 100-nums, LP  run: 0.119737 sec
Speed-Prime2 by 100-nums, go  run: 0.001024 sec

n=200
Speed-Prime1 by 200-nums, LP  run: 0.609372 sec
Speed-Prime2 by 200-nums, go  run: 0.006074 sec

n=300
Speed-Prime1 by 300-nums, LP  run: 1.609102 sec
Speed-Prime2 by 300-nums, go  run: 0.016979 sec
go x100 faster :D
*/

func TestSpeedLoop1Million01(t *testing.T) {
	n := 1000_000
	tt := cases.TTst2{
		fmt.Sprintf(`
		r = len([n; n <- [1 .. %d]])
		`, n), "r", int64(1)}
	t1 := time.Now()
	clines := parser.SplitCode(tt.Src[1:])
	block, err := cases.TreeBlock(clines)
	assert.Nil(t, err)
	// t.Log("--- --- --- Do ...")
	ctx := objects.NewContext(nil)
	cases.PreloadContext(ctx)
	t2 := time.Now()
	terr := block.Do(ctx)
	t3 := time.Now()
	if terr != nil {
		assert.Fail(t, terr.Error())
		return
	}
	dt1 := t2.Sub(t1).Seconds()
	dt2 := t3.Sub(t2).Seconds()
	fmt.Printf("Speed0 LP-code       parse and load: %.06f sec \n", dt1)
	fmt.Printf("Speed1 by %d-iters, LP [;;] run: %.06f sec \n", n, dt2)

	tt2 := cases.TTst2{
		fmt.Sprintf(`
		r = 0 
		nn = list(%d)
		for i, n <- nn
			false
			#r = i
		`, n), "r", int64(1)}
	// t01 := time.Now()
	clines = parser.SplitCode(tt2.Src[1:])
	block, err = cases.TreeBlock(clines)
	assert.Nil(t, err)
	// t.Log("--- --- --- Do ...")
	ctx = objects.NewContext(nil)
	cases.PreloadContext(ctx)
	t02 := time.Now()
	terr = block.Do(ctx)
	t03 := time.Now()
	if terr != nil {
		assert.Fail(t, terr.Error())
		return
	}
	// dt01 := t02.Sub(t01).Seconds()
	dt02 := t03.Sub(t02).Seconds()
	// fmt.Printf("Speed0 LP-code       parse and load: %.06f sec \n", dt01)
	fmt.Printf("Speed1 by %d-iters, LP for run:  %.06f sec \n", n, dt02)

	// Go test by append
	t11 := time.Now()
	r := 0
	aa := []int{}
	for i := range n {
		aa = append(aa, i)
	}
	r = len(aa)
	t12 := time.Now()

	// dt11 := t12.Sub(t1).Seconds()
	dt12 := t12.Sub(t11).Seconds()
	fmt.Printf("Speed2 by %d-iters go-appnd run: %.06f sec \n", r, dt12)

	// Go test by index
	t13 := time.Now()
	r = 0
	aa = make([]int, n)
	for i := range n {
		aa[i] = 0
	}
	r = len(aa)
	t14 := time.Now()

	// dt11 := t12.Sub(t1).Seconds()
	dt14 := t14.Sub(t13).Seconds()
	fmt.Printf("Speed3 by %d-iters go-set  run:  %.06f sec \n", r, dt14)

	/*
		TestSpeedLoop1Million01
		python console:
		# comprehension expression
		>>> t1 = time.time(); x=[0 for i in range(1000000)]; t2 = time.time(); print("%.06f" % (t2 - t1))
		-----------------------------------  0.063960
		# for loop expression
		>>> r=0
		>>> def foo():
		...     for i in range(10**6):
		...             r = i
		...
		>>> t1 = time.time(); foo(); t2 = time.time(); print("%.06f" % (t2 - t1))
		-----------------------------------  0.030977

		this test:
			Speed0 LP-code        parse and load: 0.000000 sec
			Speed1 by 1000000-iters, LP [;;] run: 0.197387 sec
			Speed1 by 1000000-iters, LP for run:  0.642253 sec
			Speed1 by 1000000-iters, LP for run:  0.404300 sec * `false` instead of operator
			Speed2 by 1000000-iters go-apnd run:  0.006983 sec
			Speed3 by 1000000-iters go-set  run:  0.002010 sec

			python1: 0.06  : x3 of LP1, x10 of LP2, x6.25 of L3
			python2: 0.03
			LP1    : 0.2  : we here, list comprehension
			LP2    : 0.64 : for-loop with assignment
			LP3    : 0.40 : for-loop with no operators
			go-appnd: 0.006 : x30 of LP comprehension
			go-index: 0.001 : x200 %-)

		after Val,PopUp-optimization:
		Speed1 by 1000000-iters, LP [;;] run: 0.176667 sec
		Speed1 by 1000000-iters, LP for run:  0.562905 sec -8% of time
		Speed1 by 1000000-iters, LP for run:  0.386928 sec * with false
		Speed2 by 1000000-iters go-appnd run: 0.009998 sec
		Speed3 by 1000000-iters go-set  run:  0.001014 sec

	*/
}
