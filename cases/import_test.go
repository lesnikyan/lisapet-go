package cases

import (
	"fmt"
	"testing"

	"github.com/lesnikyan/lisapet-go/base"
	obb "github.com/lesnikyan/lisapet-go/objects"
	"github.com/stretchr/testify/assert"
)

/*
ok 1. manually loaded module
ok 2. simple import
ok 3. import with mod alias
ok 4. import with long path
ok 5. import with subs alias
ok 6. import all names: > *
ok 7. imported vars, const
ok 8. imported funcs
ok 8.1 import func with sub alias
ok 9. imported enum
ok 10. imported struts, methods
ok 11. imported grup and its subs
12. import imported module
13. import module from local file
14. imported *NFunc
15. imported *MFunc
16. imported *OverFunc
17. builtin functions / methods ??
*/

func TLoadLocalMod(path string) {

}

func TLoadStringMod(name string, code string, rcx base.Context) (*obb.ModuleNode, error) {
	cx := obb.NewModuleContext(name, rcx)
	block, err := LoadTestCode(code, cx)
	if err != nil {
		return nil, err
	}
	terr := block.Do(cx)
	if terr != nil {
		return nil, terr
	}
	return obb.NewModule(name, block, cx), nil
}

var barCode = /*language=lisapet*/ `
varA = "a-mod.bar"
varB = 0
varC = "c-mod.bar"
# def func 
func foo(x:int)
	11 * x
# struct
struct A
	a: int
	b: string
# def method 1
func sn:A foo(x: int)
	sn.a * x
# def method 2
func sn:A bar(p: string)
	~"{p}{sn.b}"
#
enum Nums 
	a = 1
	b = 10
	c = 25
#
grup G1
	s = "G1Str01"
	n = 12345
	bbt = 00xf7
	func guu(a:int, b:string)
		~"{a:04d}~{b}"
# 
`

// end of module

func TestImportAll(t *testing.T) {
	// import mod > *
	tdata := []struct {
		modPath string
		src     string
		vname   string
		res     any
	}{
		{"bar",
			/*language=lisapet*/ `
		#
		import bar > *
		r = varA + '-*1'
		`, "r", "a-mod.bar-*1"},
		{"mod.bar",
			/*language=lisapet*/ `
		#
		import mod.bar > *
		r = varA + '-*2'
		`, "r", "a-mod.bar-*2"},
		{"mod.subm1.subm2",
			/*language=lisapet*/ `
		#
		import mod.subm1.subm2 > *
		r = varA + '-path-*3'
		`, "r", "a-mod.bar-path-*3"},
		{"mod.subm1.subm2",
			/*language=lisapet*/ `
		#
		import mod.subm1.subm2 > *
		r = foo(1003)
		`, "r", int64(11033)},
		// import type
		{"mod.bar",
			/*language=lisapet*/ `
		#
		import mod.bar > *
		a1 = A{a:2, b:'Q1'}
		r = []
		r <- a1.foo(6)
		r <- a1.bar('gig')
		`, "r", Anis(12, "gigQ1")},
		// import enumm, grup
		{"mod.bar",
			/*language=lisapet*/ `
		#
		import mod.bar > *
		r = [Nums.a]
		r <- Nums.b
		r <- Nums.c * 100
		r <- G1.n
		r <- G1.bbt
		r <- G1.guu(2, 'geg')
		r <- G1.guu(345, 'gyg')
		`, "r", Anis(1, 10, 2500, 12345, byte(0xf7), "0002~geg", "0345~gyg")},
	}
	for i, ttn := range tdata {
		// RunTCodeVarExp(t, i, tt)
		rcx := obb.NewRootContext(nil)
		cx := obb.NewModuleContext(ttn.modPath, rcx)
		module, err := TLoadStringMod(ttn.modPath, barCode, rcx)
		assert.Nil(t, err)
		// Load to root context
		rcx.AddModule(module)
		// cx.ImportModule(module)
		assert.Nil(t, err)
		tt := &TTst{ttn.src, ttn.vname, ttn.res}
		RunTCodeWContext(t, i, tt, cx)
	}
}

func TestImportPath(t *testing.T) {
	tdata := []struct {
		modPath string
		src     string
		vname   string
		res     any
	}{
		{"mod.bar",
			/*language=lisapet*/ `
		#
		import mod.bar
		r = bar.varA + '-path'
		`, "r", "a-mod.bar-path"},
		{"mod.subm1.subm2",
			/*language=lisapet*/ `
		#
		import mod.subm1.subm2
		r = subm2.varA + '-path2'
		`, "r", "a-mod.bar-path2"},
		{"mod.subm1.subm2",
			/*language=lisapet*/ `
		#
		import mod.subm1.subm2
		r = subm2.foo(1001)
		`, "r", int64(11011)},
		// import mod path and alias
		{"mod.subm1.subm2",
			/*language=lisapet*/ `
		#
		import mod.subm1.subm2 beer
		r = beer.varC + "/path-beer"
		`, "r", "c-mod.bar/path-beer"},
		{"mod.subm1.subm2",
			/*language=lisapet*/ `
		#
		import mod.subm1.subm2 > varC cc
		r = cc + "/alis-path-cc"
		`, "r", "c-mod.bar/alis-path-cc"},
		{"mod.subm1.subm2",
			/*language=lisapet*/ `
		#
		import mod.subm1.subm2 > varC cc, foo fu
		r = fu(1002)
		`, "r", int64(11022)},
	}
	for i, ttn := range tdata {
		// RunTCodeVarExp(t, i, tt)
		rcx := obb.NewRootContext(nil)
		cx := obb.NewModuleContext(ttn.modPath, rcx)
		module, err := TLoadStringMod(ttn.modPath, barCode, rcx)
		assert.Nil(t, err)
		// Load to root context
		rcx.AddModule(module)
		// cx.ImportModule(module)
		assert.Nil(t, err)
		tt := &TTst{ttn.src, ttn.vname, ttn.res}
		RunTCodeWContext(t, i, tt, cx)
	}
}

func TestImportSimple(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{ /*language=lisapet*/ `
		# 
		import bar
		r = bar.varA
		# r=1
		`, "r", "a-mod.bar"},
		// import mod alias
		{ /*language=lisapet*/ `
		# 
		import bar beer
		r = beer.varC + "/beer"
		# r=1
		`, "r", "c-mod.bar/beer"},
		{ /*language=lisapet*/ `
		# 
		import bar > varC cc
		r = cc + "/beer-cc"
		# r=1
		`, "r", "c-mod.bar/beer-cc"},
	}
	for i, tt := range tdata {
		// RunTCodeVarExp(t, i, tt)
		rcx := obb.NewRootContext(nil)
		cx := obb.NewModuleContext("bar", rcx)
		module, err := TLoadStringMod("bar", barCode, rcx)
		assert.Nil(t, err)
		// Load to root context
		rcx.AddModule(module)
		// cx.ImportModule(module)
		assert.Nil(t, err)
		RunTCodeWContext(t, i, &tt, cx)
	}
}

func TestModule(t *testing.T) {
	// manually set into context
	// foreign module `bar`
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{ /*language=lisapet*/ `
		# 
		r = bar.varA
		`, "r", "a-mod.bar"},
		{ /*language=lisapet*/ `
		# 
		r = bar.foo(7)
		`, "r", int64(77)},
		{ /*language=lisapet*/ `
		# 
		a1 = bar.A{a:3}
		r = []
		r <- a1.foo(4)
		r <- a1.foo(21)
		`, "r", Anis(12, 63)},
		{ /*language=lisapet*/ `
		# 
		a1 = bar.A{b:'karamba'}
		r = []
		r <- a1.bar('one-')
		r <- a1.bar('two/')
		`, "r", Anis("one-karamba", "two/karamba")},
		// set val
		{ /*language=lisapet*/ `
		# 
		r = []
		r <- bar.varB
		bar.varB = 3
		r <- bar.varB
		bar.varB = 123456789
		r <- bar.varB
		`, "r", Anis(0, 3, 123456789)},
		{ /*language=lisapet*/ `
		# 
		r = []
		r <- bar.Nums.a
		r <- bar.Nums.b
		r <- bar.Nums.c
		`, "r", Anis(1, 10, 25)},
	}
	for i, tt := range tdata {
		rcx := obb.NewRootContext(nil)
		cx := obb.NewModuleContext("bar", rcx)
		module, err := TLoadStringMod("bar", barCode, rcx)
		cx.ImportModule(module, "")
		assert.Nil(t, err)
		RunTCodeWContext(t, i, &tt, cx)
	}
}

func TestImportParse(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{ /*language=lisapet*/ `
		# 
		import mod00
		import mod01 alias01
		import mod02 > sub1, sub2
		import mod1.nest1.nest2 > f1 f11, f2 f22
		import mod4 > *
		import mod4.nest1.next2 > *
		
		#r = mod1.ConstPi
		r=1
		`, "r", 123},
	}
	for i, tt := range tdata {
		ctx := obb.NewContext(nil)
		block, err := LoadTestCode(tt.src[1:], ctx)
		assert.Nil(t, err, fmt.Sprintf("test import parse #%d", i))
		assert.NotNil(t, block)
		// ----
		// RunTCodeVarExp(t, i, tt)
		// ----
		// rcx := obb.NewRootContext(nil)
		// cx := obb.NewModuleContext("bar", rcx)
		// module, err := TLoadStringMod("bar", barCode, rcx)
		// cx.ImportModule(module)
		// assert.Nil(t, err)
		// RunTCodeWContext(t, i, tt, cx)
	}
}
