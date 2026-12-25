package cases

import (
	"path/filepath"
	"runtime"

	"github.com/lesnikyan/lisapet-go/base"
	"github.com/lesnikyan/lisapet-go/nodes"
	obb "github.com/lesnikyan/lisapet-go/objects"
	par "github.com/lesnikyan/lisapet-go/parser"
)

func GetDirPath() string {
	// mostly for tests
	_, filename, _, _ := runtime.Caller(0)
	dir := filepath.Dir(filename)
	return filepath.Join(dir, "testdata")
}

// func GetRunDir() string {
// 	// for run as a compilled app
// 	ex, err := os.Executable()
// 	if err != nil {
// 		panic(err)
// 	}
// 	return filepath.Dir(ex)
// }

// func LoadLocalMod(modname string, rcx base.Context) (*obb.ModuleNode, error) {
// 	rootPath := GetDirPath()
// 	parts := strings.Split(modname, ".")
// 	mpath := modname
// 	if len(parts) > 0 {
// 		//complex path
// 		mpath = filepath.Join(parts...)
// 	}
// 	fpath := filepath.Join(rootPath, fmt.Sprintf("%s.et", mpath))
// 	// println("tloc, path: ", fpath)
// 	modCode, err := nodes.GetModContent(fpath)
// 	if err != nil {
// 		return nil, err
// 	}
// 	// println(modCode)
// 	return TLoadStringMod(modname, modCode, rcx)
// }

func TLoadLocalMod(modname string, rcx base.Context) (*obb.ModuleNode, error) {
	// for tests or run from local dir
	rootPath := GetDirPath()
	fpath := nodes.ModPath(rootPath, modname)

	// println("tloc, rpath: ", rootPath, "fpath", fpath)
	modCode, err := nodes.GetModContent(fpath)
	if err != nil {
		return nil, err
	}
	// println(modCode)
	return TLoadStringMod(modname, modCode, rcx)
}

func TLoadModule(code string) (*nodes.BlockExpr, error) {
	block, err := BuildTree(code)
	if err != nil {
		return nil, err
	}
	return block, nil
}

func TLoadStringMod(name string, code string, rcx base.Context) (*obb.ModuleNode, error) {
	cx := obb.NewModuleContext(name, rcx)
	block, err := TLoadModule(code)
	if err != nil {
		return nil, err
	}
	terr := block.Do(cx)
	if terr != nil {
		return nil, terr
	}
	return obb.NewModule(name, block, cx), nil
}

// used locally for tests
// in `nodes` is used as an inserted dependency
func BuildTree(code string) (*nodes.BlockExpr, error) {
	clines := par.SplitCode(code)
	block, err := TreeBlock(clines)
	return block, err
}
