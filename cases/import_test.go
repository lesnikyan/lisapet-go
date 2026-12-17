package cases

import (
	"testing"

	"github.com/lesnikyan/lisapet-go/base"
	obb "github.com/lesnikyan/lisapet-go/objects"
	"github.com/stretchr/testify/assert"
)

func loadLocalMod(path string) {

}

func loadStringMod(name string, code string, rcx base.Context) (*obb.ModuleNode, error) {
	cx := obb.NewModuleContext(name, rcx)
	block, err := LoadTestCode(code, cx)
	if err != nil {
		return nil, err
	}
	// fmt.Println("--- --- --- Do ...")
	terr := block.Do(cx)
	if terr != nil {
		// assert.Fail(t2, terr.Error())
		return nil, terr
	}
	return obb.NewModule(name, block, cx), nil
}

var barCode = /*language=lisapet*/ `
varA = "a-mod.bar"
varB = 0
func foo(x:int)
	11 * x
struct A
	a: int
	b: string
func sn:A foo(x: int)
	sn.a * x
func sn:A bar(p: string)
	~"{p}{sn.b}"
#
enum Nums 
	a = 1
	b = 10
	c = 25

`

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
		// RunTCodeVarExp(t, i, tt)
		rcx := obb.NewRootContext(nil)
		cx := obb.NewModuleContext("bar", rcx)
		module, err := loadStringMod("bar", barCode, rcx)
		cx.ImportModule(module)
		assert.Nil(t, err)
		RunTCodeWContext(t, i, tt, cx)
	}
}

func _TestImportSimple(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{ /*language=lisapet*/ `
		# 
		import mod1
		r = mod1.ConstPi
		`, "r", 123},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}
