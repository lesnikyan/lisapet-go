package cases

import (
	"fmt"
	"testing"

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
ok 13. import module from local file
14. imported *NFunc
15. imported *MFunc
16. imported *OverFunc
17. builtin functions / methods ??
*/

func TestImportLocalSeveralModules(t *testing.T) {
	tdata := []struct {
		modNames []string
		src      string
		vname    string
		res      any
	}{
		{
			[]string{"basics", "sub1.mod2", "sub1.sub2.mod3"},
			/*language=lisapet*/ `
		#
		import basics # simple import
		import sub1.mod2 # simple nested module
		import sub1.sub2.mod3 mm3 # nested with alias
		r = [-1]
		r <- basics.modName
		r <- mod2.varD + '/multiimp11'
		r <- mm3.varE + '/nuliimp12'
		`, "r", Anis(-1, "basics", "sub1-mod2-D/multiimp11", "sub1-sub2-mod3-E/nuliimp12")},
	}

	for i, ttn := range tdata {
		rcx := obb.NewRootContext(nil)
		TestPreload(rcx)
		for _, mName := range ttn.modNames {
			module, err := TLoadLocalMod(mName, rcx)
			assert.Nil(t, err)
			// Load to root context
			// println("##1", module, err)
			rcx.AddModule(module)
			assert.Nil(t, err)
		}

		cx := obb.NewModuleContext("test_mod", rcx)
		tt := &TTst{ttn.src, ttn.vname, ttn.res}
		RunTCodeWContext(t, i, tt, cx)
	}
}

func TestImportLocal(t *testing.T) {
	tdata := []struct {
		modName string
		src     string
		vname   string
		res     any
	}{
		{
			"basics",
			/*language=lisapet*/ `
		#
		import basics
		r = basics.modName
		`, "r", "basics"},
		{
			"basics",
			/*language=lisapet*/ `
		#
		import basics bbs
		r = [bbs.numA]
		r <- bbs.numB
		r <- bbs.foo(12)
		r <- bbs.bar(17, 10001)
		a1 = bbs.A1(7, 2.5, 'bimba')
		r <- a1.foo(6)
		r <- a1.bar(5, 8)
		`, "r", Anis(12345, 64177, 1212, 170017, 42, Tanis(35, 20.0))},
		{
			"basics",
			/*language=lisapet*/ `
		#
		import basics bbs
		r = []
		r <- bbs.Nums.d
		r <- bbs.G2.sum(1000, 53)
		`, "r", Anis(5001, 1053)},
		{
			"sub1.mod2",
			/*language=lisapet*/ `
		#
		import sub1.mod2
		r = []
		r <- mod2.varD
		r <- mod2.foo(72)
		`, "r", Anis("sub1-mod2-D", 720072)},
		{
			"sub1.mod2",
			/*language=lisapet*/ `
		# sub1 with alias
		import sub1.mod2 subb
		r = []
		r <- subb.varD + '/subb1'
		r <- subb.foo(73)
		`, "r", Anis("sub1-mod2-D/subb1", 730073)},
		{
			"sub1.sub2.mod3",
			/*language=lisapet*/ `
		#
		import sub1.sub2.mod3
		r = []
		r <- mod3.varE
		r <- mod3.foo(74)
		`, "r", Anis("sub1-sub2-mod3-E", 74074074)},
		{
			"sub1.sub2.mod3",
			/*language=lisapet*/ `
		# sub1.sub2mod3 with alias
		import sub1.sub2.mod3 subd
		r = []
		r <- subd.varE + '/subd2'
		r <- subd.foo(75)
		`, "r", Anis("sub1-sub2-mod3-E/subd2", 75075075)},
		// fix test
		{
			"basics",
			/*language=lisapet*/ `
		#
		import basics bbs
		r = []
		r <- bbs.getNd()
		r <- bbs.Nums.a
		r <- bbs.G2.num
		r <- bbs.G2.sum(100, 13)
		`, "r", Anis(5001, 1, 335, 113)},
		{
			"basics",
			/*language=lisapet*/ `
		#
		import basics bs
		r = []
		b1 = bs.G2.B{name: 'Buba', num: 43}
		r <- b1.name
		b2 = bs.G2.B{num: 47}
		r <- b2.num
		r <- b1.info()
		`, "r", Anis("Buba", 47, "B(Buba, 43)")},
	}

	for i, ttn := range tdata {
		rcx := obb.NewRootContext(nil)
		TestPreload(rcx)
		module, err := TLoadLocalMod(ttn.modName, rcx)
		assert.Nil(t, err)
		// Load to root context
		// println("##1", module, err)
		rcx.AddModule(module)
		assert.Nil(t, err)
		tt := &TTst{ttn.src, ttn.vname, ttn.res}
		cx := obb.NewModuleContext("test_mod", rcx)
		RunTCodeWContext(t, i, tt, cx)
	}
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
		rcx := obb.NewRootContext(nil)
		TestPreload(rcx)
		cx := obb.NewModuleContext(ttn.modPath, rcx)
		module, err := TLoadStringMod(ttn.modPath, barCode, rcx)
		assert.Nil(t, err)
		// Load to root context
		rcx.AddModule(module)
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
		rcx := obb.NewRootContext(nil)
		TestPreload(rcx)
		cx := obb.NewModuleContext(ttn.modPath, rcx)
		module, err := TLoadStringMod(ttn.modPath, barCode, rcx)
		assert.Nil(t, err)
		// Load to root context
		rcx.AddModule(module)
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
		rcx := obb.NewRootContext(nil)
		TestPreload(rcx)
		cx := obb.NewModuleContext("bar", rcx)
		module, err := TLoadStringMod("bar", barCode, rcx)
		assert.Nil(t, err)
		// Load to root context
		rcx.AddModule(module)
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
		TestPreload(rcx)
		module, err := TLoadStringMod("bar", barCode, rcx)
		assert.Nil(t, err)
		err = rcx.AddModule(module)
		assert.Nil(t, err)
		cx := obb.NewModuleContext("test_mod", rcx)
		err = cx.ImportModule(module, "bar")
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
		block, err := LoadTestCode(tt.src[1:])
		assert.Nil(t, err, fmt.Sprintf("test import parse #%d", i))
		assert.NotNil(t, block)
	}
}
