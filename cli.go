package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	// "github.com/lesnikyan/lisapet-go/base"
	// "github.com/lesnikyan/lisapet-go/nodes"
)

/*
-a // key-letter command
-b bbb // key with value
--cc-cc // word-command
--dd-dd ddd // wprd-command with value
-gg-ggg=value // ??
*/

func GetCode(op *Options) (string, error) {
	if op.CodeLine {
		return op.Code, nil
	}
	file := op.File
	// fix file path
	scont, err := FileContent(file)
	if err != nil {
		return "", err
	}
	// println("code#5: ", scont)
	return scont, nil
}

func FileContent(file string) (string, error) {
	cf, err := os.Open(file)
	fstat, srr := cf.Stat()
	if srr != nil {
		return "", errors.Join(fmt.Errorf("file content err: file (%s) stat", file), srr)
	}
	// println(fstat)
	fsize := fstat.Size()
	if err != nil {
		panic(fmt.Sprintf("can't open file %s", file))
	}
	defer func() {
		if err := cf.Close(); err != nil {
			panic(fmt.Sprintf("close file error: %s", err.Error()))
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

// -x // 1-letter key
var _key1 = regexp.MustCompile(`^-[a-zA-Z]$`)

// --com ; --com-mand // word-command
var _command = regexp.MustCompile(`^--[a-zA-Z\-_]+`)

type Options struct {
	File       string // "filename.et"
	CodeLine   bool   // -c "some code"
	Code       string // -c "some code"
	Result     string // show result from varname -r ; --result
	Multirun   bool   // -l --multirun
	DataSource string // -s ; --datasource
	JsonFile   string // -f --json-file
	JsonSource string // -j ; --json-source
	PathRoot   string // -p ; --pathroot
	Import     string // -i --import
	ShowError  bool   // -e ; --show-error
}

func RunOptions(opts map[string]string, order []string) *Options {
	op := &Options{}
	if code, ok := opts["c"]; ok {
		op.CodeLine = true
		op.Code = code
	} else if code, ok := opts["codeline"]; ok {
		op.CodeLine = true
		op.Code = code
	}
	// if val, ok := opts[""]; ok {
	// } else if val, ok := opts[""]; ok {
	// }

	// if v, ok := readOption(opts, "", ""); ok {

	// }
	if res, ok := readOption(opts, "r", "result"); ok {
		op.Result = res
	}

	if _, ok := readOption(opts, "l", "multirun"); ok {
		op.Multirun = true
	}
	if ds, ok := readOption(opts, "s", "datasource"); ok {
		op.DataSource = ds
	}
	if jf, ok := readOption(opts, "f", "json-file"); ok {
		op.JsonFile = jf
	}
	if js, ok := readOption(opts, "j", "json-source"); ok {
		op.JsonSource = js
	}
	if js, ok := readOption(opts, "p", "pathroot"); ok {
		op.PathRoot = js
	}
	if js, ok := readOption(opts, "i", "import"); ok {
		op.Import = js
	}
	if _, ok := readOption(opts, "e", "show-error"); ok {
		op.ShowError = true
	}

	if !op.CodeLine {
		// no code line, use 1-st value as a source file
		if file, ok := opts["0"]; ok {
			op.File = file
		} else {
			panic("cli options: no code or file")
		}
	}

	return op
}

func readOption(opts map[string]string, key string, alias string) (string, bool) {
	if val, ok := opts[key]; ok {
		return val, true
	} else if val, ok := opts[alias]; ok {
		return val, true
	}
	return "", false
}

func ParseArgs(args []string) (map[string]string, []string) {
	opts := make(map[string]string)
	keys := make([]string, len(args))
	var key string
	vnum := 0
	// var val string
	knum := 0
	add := func(val string) {
		opts[key] = val
		keys[knum] = key
		knum++
		key = ""
		// val = ""
	}
	for _, part := range args {
		plen := len(part)
		tkey := ""
		tval := ""
		if plen == 2 && _key1.MatchString(part) {
			// -x key
			tkey = string([]rune(part)[1:])
		} else if plen > 3 && _command.MatchString(part) {
			// -nn-nnn key
			tkey = string([]rune(part)[2:])
			if strings.Contains(tkey, "=") {
				tt := strings.SplitN(tkey, "=", 2)
				tkey = tt[0]
				tval = tt[1]
			}
		} else {
			// must be value
			tval = part
		}

		if tkey != "" {
			// command
			if key != "" {
				// fin prev command
				add("")
				// key = tkey
			} else {
				// opts[key] = ""
			}
			key = tkey
			if tval != "" {
				// --key=val
				add(tval)
			}
		} else {
			// value
			if key == "" {
				// key not defined previously
				// positional value
				posKey := fmt.Sprintf("%d", vnum)
				key = posKey
			}
			add(tval)
		}
	}
	if key != "" {
		// last command
		add("")
	}
	keyList := keys[0:knum]
	return opts, keyList
}

func DataFromCode(op *Options) (map[string]any, error) {
	if op.DataSource != "" {
		// code from commandline that generates data
		// TODO
	}
	return nil, nil
}

func DataFromJsonFile(jfile string) (map[string]any, error) {
	// var data map[string]any
	// jsrc := `{"d": 123}`
	jsrc, err := FileContent(jfile)
	println("#1", jsrc)
	if err != nil {
		return nil, err
	}
	return DataFromJson(jsrc)
}

func DataFromJson(jsrc string) (map[string]any, error) {
	var data map[string]any
	err := json.Unmarshal([]byte(jsrc), &data)
	if err != nil {
		return nil, err
	}
	return data, nil
}
