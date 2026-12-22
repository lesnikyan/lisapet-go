package cases

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"log"

	"github.com/lesnikyan/lisapet-go/base"
	obb "github.com/lesnikyan/lisapet-go/objects"
)

func GetDirPath() string {
	// mostly for tests
	// or run from project dir: `go run .`
	_, filename, _, _ := runtime.Caller(0)
	dir := filepath.Dir(filename)
	return filepath.Join(dir, "testdata")
}

func GetRunDir() string {
	// for run as a compilled app
	ex, err := os.Executable()
	if err != nil {
		panic(err)
	}
	return filepath.Dir(ex)
}

func GetModContent(file string) (string, error) {
	cf, err := os.Open(file)
	fstat, srr := cf.Stat()
	if srr != nil {
		return "", errors.Join(fmt.Errorf("file content err: file (%s) stat", file), srr)
	}
	// println(fstat)
	fsize := fstat.Size()
	if err != nil {
		return "", fmt.Errorf("can't open file %s", file)
	}
	defer func() {
		if err := cf.Close(); err != nil {
			log.Fatalf("import: close file error: %s \n", err.Error())
			// fmt.Printf()
		}
	}()
	rb := bufio.NewReader(cf)
	buf := make([]byte, 1024)
	bcont := make([]byte, fsize)
	c := 0
	for {
		n, rrr := rb.Read(buf)
		if rrr != nil && rrr != io.EOF {
			return "", rrr
		}
		if n == 0 {
			// end of reading
			break
		}
		st := c * n
		copy(bcont[st:st+n], buf[0:n])
		c++
	}
	return string(bcont), nil
}

func TLoadLocalMod(modname string, rcx base.Context) (*obb.ModuleNode, error) {
	// for tests or run from local dir
	// TODO: Add universal loader
	rootPath := GetDirPath()
	parts := strings.Split(modname, ".")
	mpath := modname
	if len(parts) > 0 {
		//complex path
		mpath = filepath.Join(parts...)
	}
	fpath := filepath.Join(rootPath, fmt.Sprintf("%s.et", mpath))
	// println("tloc, path: ", fpath)
	modCode, err := GetModContent(fpath)
	if err != nil {
		return nil, err
	}
	// println(modCode)
	return LoadStringMod(modname, modCode, rcx)
}

func LoadStringMod(name string, code string, rcx base.Context) (*obb.ModuleNode, error) {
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
