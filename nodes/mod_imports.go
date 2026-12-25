package nodes

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/lesnikyan/lisapet-go/base"
	obb "github.com/lesnikyan/lisapet-go/objects"
)

// func NdGetDirPath() string {
// 	// mostly for tests
// 	// or run from project dir: `go run .`
// 	_, filename, _, _ := runtime.Caller(0)
// 	dir := filepath.Dir(filename)
// 	return filepath.Join(dir, "")
// }

// func NdGetRunDir() string {
// 	// for run as a compilled app
// 	ex, err := os.Executable()
// 	if err != nil {
// 		panic(err)
// 	}
// 	return filepath.Dir(ex)
// }

// func ModT01(mainPath string) {
// 	println(strings.Join(os.Args, "\n"))

// 	println("main:", mainPath, "\n")

// 	callrPath := NdGetDirPath()
// 	println("caller:", callrPath, "\n")

// 	execPath := NdGetRunDir()
// 	println("exec:", execPath, "\n")
// 	println(">>\n")
// }

func ModPath(baseDir string, modname string) string {
	parts := strings.Split(modname, ".")
	mpath := modname
	if len(parts) > 0 {
		//complex path
		mpath = filepath.Join(parts...)
	}
	fpath := filepath.Join(baseDir, fmt.Sprintf("%s.et", mpath))
	return fpath
}

func GetModContent(file string) (string, error) {
	cf, err := os.Open(file)
	fstat, srr := cf.Stat()
	if srr != nil {
		// panic("bad path: " + file)
		return "", errors.Join(fmt.Errorf("file module err: file (`%s`) stat", file), srr)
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

func LoadModBlock(name string, block *BlockExpr, rcx base.Context) (*obb.ModuleNode, error) {
	cx := obb.NewModuleContext(name, rcx)
	// block, err := LoadModule(code, cx)
	// if err != nil {
	// 	return nil, err
	// }
	terr := block.Do(cx)
	if terr != nil {
		return nil, terr
	}
	return obb.NewModule(name, block, cx), nil
}
