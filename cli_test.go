package main

import (
	"bufio"
	"bytes"
	"fmt"
	"regexp"
	"testing"

	"github.com/lesnikyan/lisapet-go/cases"
	obb "github.com/lesnikyan/lisapet-go/objects"
	"github.com/stretchr/testify/assert"
)

func splitCoomand(src string) []string {
	escRx := regexp.MustCompile(`\\\"`)
	rr := make([]string, len(src))
	sz := 0
	s := 0
	ln := 0
	var cur string
	runes := []rune(src)
	inbr := false
	for i, c := range runes {
		if inbr && c == '"' && runes[i-1] != '\\' {
			inbr = false
			ln++

			cur = string(runes[s+1 : s+ln-1])
			s = i + 1
			ln = 0
			rr[sz] = cur
			sz++
			continue
		}
		if !inbr && c == '"' {
			inbr = true
			ln++
			continue
		}

		if !inbr && c == ' ' {
			if ln == 0 {
				// space after space
				s = i + 1
				continue
			}
			cur = string(runes[s : s+ln])
			rr[sz] = cur
			s = i + 1
			ln = 0
			sz++
			continue
		}
		ln++
	}
	if ln > 0 {
		cur = string(runes[s : s+ln])
		// cur = strings.ReplaceAll(cur, `\"`, `"`)
		// cur = regexp.MustCompile(`\\\"`).ReplaceAllString(cur, `"`)
		// us, err := strconv.Unquote(cur)
		// if err != nil {
		// 	fmt.Printf(" unquote err: %s \n", err.Error())
		// 	panic(err.Error())
		// }
		// println("1>", cur)
		rr[sz] = cur
		sz++
	}
	res := make([]string, sz)
	for i, n := range rr[0:sz] {
		res[i] = escRx.ReplaceAllString(n, `"`)
	}
	return res
}

func CliTestRun(t *testing.T, i int, argstr string, exp string, expOut string) {
	t.Run(fmt.Sprintf("CliTest, %d) %s >>", i, cases.TrunkString(argstr)), func(t2 *testing.T) {
		args := splitCoomand(argstr)
		// println(strings.Join(args, " ## "))
		rcx := obb.NewRootContext(nil)
		cases.TestPreload(rcx)
		MainSetTestContext(rcx)
		var buf bytes.Buffer
		wr := bufio.NewWriter(&buf)
		cliWriter = wr
		DoMain(args)
		wr.Flush()
		res := buf.String()
		assert.Equal(t, exp, res)
		if len(expOut) > 0 {
			printOut := cases.GetTestResult(t, rcx, "#print-result")
			assert.Equal(t, expOut, printOut)
		}
	})
}

func TestCliRunPath(t *testing.T) {
	data := []struct {
		cmd string
		exp string
		out string
	}{
		{
			`run  -p "testf" t1.et`,
			"",
			"\"LP out string 1\"\n",
		},
		{
			`run  -p "testf" t1.et -r res`,
			">> 132\n",
			"\"LP out string 1\"\n",
		},
		{
			`run  -p "testf" t1.et`,
			"",
			"\"LP out string 1\"\n",
		},
	}
	for i, d := range data {
		CliTestRun(t, i, d.cmd, d.exp, d.out)
	}
}

func TestCliRunImports(t *testing.T) {
	data := []struct {
		cmd string
		exp string
	}{
		{
			`run  -p "testf"  -i "tbase" -c "res = tbase.varB" -r res`,
			">> \"tbase-stringVal\"\n",
		},
	}
	for i, d := range data {
		CliTestRun(t, i, d.cmd, d.exp, "")
	}
}

func TestCliRun(t *testing.T) {
	// args := `run -c "res = 1 + 200" -r res`
	// exp := ">> 201\n"
	data := []struct {
		cmd string
		exp string
	}{
		{
			`run -c "res = 1 + 200" -r res`,
			">> 201\n",
		},
		{
			`run -c "res = [x ; n <- [1 .. 5]; x = n +10]" -r res`,
			">> [11,12,13,14,15]\n",
		},
		{
			`run -c "res = [x ; n <- [1 .. 5]; x = n +10]" -r res --pref "=> "`,
			"=> [11,12,13,14,15]\n",
		},
		{
			`run -c "rr = a + 100" -s "a : [x ; n <- [1 .. 5]; x = n +10]" -l -r rr`,
			">> 111\n>> 112\n>> 113\n>> 114\n>> 115\n",
		},
		{
			`run -c "rr = a + b" -j "[{\"a\":1, \"b\":20},{\"a\":2, \"b\":30},{\"a\":4, \"b\":50}]" -l -r rr`,
			">> 21\n>> 32\n>> 54\n",
		},
		{
			`run -c "rr = a + b * c" -s "a=2; b=3; c=5" -r rr`,
			">> 17\n",
		},
		{
			`run -c "rr = a + b * c" -s "a, b, c = 2, 3, 6" -r rr`,
			">> 20\n",
		},
		{
			`run -c "rr = a + b" -s "[{'a':n, 'b':n*100}; n <- [1,2,3]]" -l -r rr`,
			">> 101\n>> 202\n>> 303\n",
		},
		{
			`run -h`,
			"Usage:\n    go run . filename.et [options]\nor\n    go run . -c \"code line ...\" [options] \nOptions:\n    " +
				"-c | --codeline : code string to exec: -c \"num = 10 + 100\"\n    " +
				"-r | --result : show result, value is a name of variable with result: -r num \n    " +
				"--pref : line prefis for result output, default is \">> \" : --pref \"=> \" \n    " +
				"-l | --multirun : run the code several times (depends of data source)" +
				"\nDatasource: source of data for executing code. List for multirun, Set of variables for single run.\n    " +
				`-s | --datasource : code that generates data:  ` + "\n    " +
				`  -s "a=1, b=1000" ## several vars for single run ` + "\n    " +
				`  -s "a, b, c = 1,2,3" ## another way to assign ` + "\n    " +
				`  -s "[{'a':1},{'a':2},{'a':3},{'a':4}]" ## list of dicts, key is var name, for multirun ` + "\n    " +
				`  -s "[{'a':i}; i<-[1..3]]" -l ## same, by comprehension ` + "\n    " +
				`  -s "a: [1,2,3]" ## one var name with several values, for multirun" ` + "\n    " +
				"-j | --json-source : data in json format -j \"{'a':1, 'b':1000}\" \n    " +
				"-f | --json-file : data from json file -f \"data.json\" \nFilesystem options.\n    " +
				"-p | --pathroot : root dir, matters for import\n    -i | --import : import options\nInfo.\n    " +
				"-e | --error : show native golang runtime error \n        with stacktrace caused by panic, mostly for debug \n    " +
				"-h | --help : this help\n\n",
		},
	}
	for i, d := range data {
		CliTestRun(t, i, d.cmd, d.exp, "")
	}
}
