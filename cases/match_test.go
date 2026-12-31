package cases

import (
	"strings"
	"testing"
)

// (: ; <- ;) genereator
// (:: type) match case
func TestBrecketColon(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		// generator
		{`
		r = []
		g = (: x ; x <- [1..3])
		for n <- g
			r <- n
		`, "r", Anis(1, 2, 3)},
		// type-pattern
		{`
		r = []
		g = [3,4,'s']
		for n <- g
			match n
				(::int)
					r <- n
		`, "r", Anis(3, 4)},
		// some(::)
		{`
		r = []
		g = [3, some(4), some('ss')]
		for n <- g
			match n
				some(::int)
					r <- n.get()
				some(::string)
					r <- ~':{n.get()}'
		`, "r", Anis(4, ":ss")},
		// (::,)
		{`
		r = []
		g = [3, (5,), ('qq',)]
		for n <- g
			match n
				(::int,)
					r <- n[0]
				(::string,)
					r <- ~':{n[0]}'
		`, "r", Anis(5, ":qq")},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

func TestMatchEnum(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{`
		enum Abc a=1, b, c, d, e
		x = 3
		r = 0
		match x
			Abc.c
				r = 100 + x
		`, "r", int64(103)},
		{`
		enum Abc a=1, b, c, d, e
		x = 2
		r = 11
		match x
			Abc.c
				r = 100 + x
		`, "r", int64(11)},
		{`
		enum Abc a=1, b, c, d, e
		x = 3
		r = 11
		match x
			y @ Abc.c
				r = 100 + y
		`, "r", int64(103)},
		{`
		enum Abc a=1, b, c, d, e
		nn = [[1], [3], [3,2,1], [1,2], 10]
		r = []
		for x <- nn
			match x
				[Abc.c, *]
					r <- 103
				[*]
					r <- 100
				_ /: r <- 99
		`, "r", Anis(100, 103, 103, 100, 99)},
		{`
		enum Abc a=1, b, c, d, e
		nn = [[1], [3], [3,2,1], (3,4), (4,5), {3:33}, {'a':3}, {'a':33},  some(4), some(5), 10]
		r = []
		for x <- nn
			match x
				[Abc.c, *]
					r <- 103
				(Abc.d, *)
					r <- 204
				{Abc.c: v}
					r <- 3000 + v
				{k: Abc.c}
					r <- k
				some(Abc.e)
					r <- 405
				some()
					r <- 400
				[*]
					r <- 100
				(*)
					r <- 200
				{*}
					r <- 300
				_ /: r <- 99
		`, "r", Anis(100, 103, 103, 200, 204, 3033, "a", 300, 400, 405, 99)},
		{`
		enum N a=1, b, c, d, e
		struct A a: int
		struct B b: int
		struct C(A) c: int
		x = C{c:4}
		r = []
		match x
			_{b: N.b}
				r <- 202
			C{c: N.d}
				r <- 304
			_ /: r <- 99
		`, "r", Anis(304)},
		{`
		enum N a=1, b, c, d, e
		struct A a: int
		struct B b: int
		struct C(A) c: int
		nn = [[1], A{a:1}, A{a:3}, B{b: 2}, C{a:3}, C{c:4}, some(A{a:5}), 10]
		r = []
		for x <- nn
			match x
				A{a: N.a}
					r <- 101
				A{a:N.c}
					r <- 103
				_{b: N.b}
					r <- 202
				C{c: N.d}
					r <- 304
				_{}
					r <- 98
				some(A{a: N.e})
					r <- 1005
				_ /: r <- 99
		`, "r", Anis(99, 101, 103, 202, 103, 304, 1005, 99)},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

func TestMatchSubpatterns(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{`
		nn = [
			[(2,3), [1], {4:44}],
			[(3,33,333), [12,3,4], {4:44, 5:55}],
			[(4,), [2,2,2], {'':''}],
		]
		r = []
		for i, x <- nn
			match x
				[(2,*), [*], {*}]
					r <- 100 + i
				[(*), [2,*], {*}]
					r <- 200 + i
				[(*), [*], {4:_,*}]
					r <- 300 + i
		`, "r", Anis(100, 301, 202)},
		{`
		x = [[[[2,3,4]]]]
		r = 0
		match x
			[[[[2,*]]]]
				r = 80
		`, "r", int64(80)},
		{`
		x = [([(12,)],)]
		r = 0
		match x
			[([( ::int,)],)]
				r = 80
		`, "r", int64(80)},
		{`
		x = {'a':[{'b':[1,2,3]}]}
		r = 0
		match x
			{'a':[{'b':[a,*]}]}
				r = 100 + a
		`, "r", int64(101)},
		{`
		x = [(some(33),)]
		r = 0
		match x
			[(some(a::int),)]
				r = 100 + a
		`, "r", int64(133)},
		{`
		x = [(some('Bober'),)]
		r = ''
		match x
			[(some(a @ re''i),)]
				r = 'who: %s' << a
		`, "r", "who: Bober"},
		{`
		struct A name: string
		x = [(A{name: 'Viva'},)]
		r = ''
		match x
			[( aa @ A{name: re'[A-Z]+'i},)]
				r = 'wwo: %s' << aa.name
		`, "r", "wwo: Viva"},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

func TestMatchGuard(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{`
		x = 1
		r = 0
		match x
			a :: int :? a > 0
				r = 80
		`, "r", int64(80)},
		{`
		x = -1
		r = 2
		match x
			a :: int :? a > 0
				r = 80
		`, "r", int64(2)},
		{`
		x = [1,2,3]
		r = 3
		match x
			[*] :? len(x) > 1
				r = 81
		`, "r", int64(81)},
		{`
		x = [1,2,3]
		r = 3
		match x
			[*] :? len(x) > 3
				r = 81
		`, "r", int64(3)},
		{`
		x = 'Hello string val!'
		r = 4
		match x
			s :: string :? len(s) > 8
				r = 82
		`, "r", int64(82)},
		{`
		x = [1,2,3]
		r = 4
		match x
			[a,b,c] :? a :: int && b > 0
				r = 83
		`, "r", int64(83)},
		{`
		x = 'Hello'
		r = 4
		match x
			s :: string :? len(s) > 8
				r = 82
			_ /: r = 5
		`, "r", int64(5)},
		{`
		x = 'Hello'
		r = 4
		match x
			s :: string :? len(s) > 8 /: r = 81
			s @ re'h[a-z]+'i :? len(s) < 10 /: r = 83
			_ /: r = 5
		`, "r", int64(83)},
		{`
			struct A a:int, b:int
			struct B b: int
			nn = [null, 1, 2, 5, 10, -10, 100, 1.0, 10.0, -22.0, 9, 00x1e, 00xf1, A{b:100}, B{b:200}]
			r = []
			for i, x <- nn
				match x
					a :: int :? a > 9 /: r <- 1000 + a
					a :: int :? a < 0 /: r <- -2000 + a
					a :: int :? a %2 == 0 /: r <- 3000 + a
					a :: float :? a != float(int(a)) /: r <- 4000.0 + a
					a :: float :? a > 0 /: r <- 5000.0 + a
					(a :: int) | (a :: float) :? a != 0 /: r <- 6000 + a
					b :: byte :? b < 0x88 /: r <- 'b1:%x' << b
					b :: byte :? b >= 0x88 /: r <- 'b2:%x' << b
					aa :: A|B :? aa.b > 99 /: r <- 7000 + aa.b
					_  /: r <- 99
			`, "r", Anis(99, 6001, 3002, 6005, 1010, -2010, 1100, 5001., 5010., 5978., 6009,
			"b1:1e", "b2:f1", 7100, 7200)},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}
func TestMatchGuardXX1(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{

		{`
			struct A a:int, b:int
			struct B b: int
			nn = [null, A{b:100}, B{b:200}]
			r = []
			for i, x <- nn
				match x
					aa :: A|B :? aa.b > 99 /: r <- 8000 + aa.b
					_  /: r <- 99
			`, "r", Anis(99, 8100, 8200)},
		{`
			struct A a:int, b:int
			struct B b: int
			nn = [null, A{b:100}, B{b:200}]
			r = []
			for i, x <- nn
				match x
					aa :: (A|B) :? aa.b > 99 /: r <- 7000 + aa.b
					_  /: r <- 99
			`, "r", Anis(99, 7100, 7200)},
		{`
			struct A a:int, b:int
			struct B b: int
			struct C b: int
			nn = [ A{b:100}, B{b:200}, C{b:300}]
			r = []
			for i, x <- nn
				match x
					aa :: (A|B|C) :? aa.b > 99 /: r <- 7000 + aa.b
					_  /: r <- 99
			`, "r", Anis(7100, 7200, 7300)},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

func TestMatchCombo(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{`
		x = 1
		r = 0
		match x
			1 | 2
				r = 80
		`, "r", int64(80)},
		{`
		x = 2
		r = 0
		match x
			1 | 2
				r = 80
		`, "r", int64(80)},
		{`
		x = 3
		r = 0
		match x
			1 | 2 | 3
				r = 80
		`, "r", int64(80)},
		{`
		x = 4
		r = 0
		match x
			1 | 2 | 3 | 4
				r = 80
		`, "r", int64(80)},
		{`
		x = 5
		r = 0
		match x
			1 | 2 | 3 | 5
				r = 80
		`, "r", int64(80)},
		{`
		x = 51
		r = 10
		match x
			1 | 2 | 3 | 5
				r = 80
		`, "r", int64(10)},
		{`
		x = [1,2,3]
		r = "2"
		match x
			(a::list) | (a::tuple) /: r = 'nn:%d' << len(a)
		`, "r", "nn:3"},
		{`
			struct A a:int, b:int
			struct B b: int
			nn = [null, 1, 4, 5, 'Anna', 'Uno', A{b:111}, B{b:222}, [22, 33, 44], {3:33}, (44,), some(22)]
			r = []
			for i, x <- nn
				match x
					1 | 2 /: r <- x + 100
					4 | 5 /: r <- x + 200
					A{} | B{} /: r <- 3000 + x.b
					'Anna' | 'Uno' /: r <- 's:%s' << x
					(a::list) | (a::tuple) /: r <- 'nn:%d' << len(a)
					{3:a} | some(a) /:  r <- 500 + a
					none | null /:  r <- 98
					_  /: r <- 99
			`, "r", Anis(98, 101, 204, 205, "s:Anna", "s:Uno", 3111, 3222, "nn:3", 533, "nn:1", 522)},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

func TestMatchAt(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{`
		x = 175
		r = 0
		match x
			a @ ::int
				r = 8000 + a
		`, "r", int64(8175)},
		{`
		x = 'Hello'
		r = 0
		match x
			a @ re'H.+'
				r = 's:%s' << a
		`, "r", "s:Hello"},
		{`
		x = [12]
		r = ''
		match x
			[a @ ::int]
				r = '[int]: %d' << a
		`, "r", "[int]: 12"},
		{`
		struct A a:int, b:int
		x = [A{a:12}, [1,2,3]]
		r = ''
		match x
			[a1 @ A{}, nn @ [*]]
				r = 'A: %d, L:%d' << (a1.a, len(nn))
		`, "r", "A: 12, L:3"},
		{`
		struct A a:int, b:int
		nn = [null, 1, 4, 'Anna', A{a:11}, [A{a:11}], [22], {3:33}, (44,), some(22), [A{a:12}, [1,2,3,4]]]
		r = []
		for i, x <- nn
			match x
				a @ 1 /: r <- a
				a @ :: int /: r <- 1000 + a
				a @ re'A.+' /: r <- a
				[a @ ::int] /: r <- 'list: %d' << a
				(a @ ::int,) /: r <- 'tuple: %d' << a
				{_: a @ ::int} /: r <- 'dict: %d' << a
				some(a @ ::int) /: r <- 'some:%v' << a
				aa @ A{} /: r <- 'A %d, %d' << (aa.a, aa.b)
				[aa @ A{}]
					r <- '[A]:%d' << aa.a
				[m @ A{}, n @ [*]]
					r <- '[A: %d, %d ; L:%d]' << (m.a, m.b, len(n))
				none /:  r <- 97
				::null /:  r <- 98
				_  /: r <- 99
		`, "r", Anis(98, 1, 1004, "Anna", "A 11, 0", "[A]:11", "list: 22", "dict: 33", "tuple: 44", "some:22", "[A: 12, 0 ; L:4]")},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

func TestMatchInline(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{`
		x = 1
		r = 0
		match x
			1 /: r = 80
		`, "r", int64(80)},
		{`
		struct A a:int
		x = [1]
		r = 0
		match x
			[1] /: r = 80
		`, "r", int64(80)},
		{`
		struct A a:int
		x = A(11)
		r = 0
		match x
			A{} /: r = 80
		`, "r", int64(80)},
		{`
		x = 12
		r = 0
		match x
			11 /: r = 80
			_ /: r = 82
		`, "r", int64(82)},
		{`
		struct A a:int, b:int
		nn = [null, 1, 4, A{}, [11], {2:22}, (33,), some(22)]
		r = []
		for i, x <- nn
			match x
				1 /: r <- -1
				a :: int /: r <- 0 - a
				[*] /: r <- 'list: %d' << i
				(*,) /: r <- 'tuple: %d' << i
				{*} /: r <- 'dict: %d' << i
				some(a) /: r <- 'some:%v' << a
				_{} /: r <- 97
				none /:  r <- 97
				::null /:  r <- 98
				_  /: r <- 99
		`, "r", Anis(98, -1, -4, 97, "list: 4", "dict: 5", "tuple: 6", "some:22")},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}
func TestMatchMaybe(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{`
		struct A a:int
		x = none
		r = 0
		match x
			none
				r = 80
		`, "r", int64(80)},
		{`
		struct A a:int
		x = some(11)
		r = 0
		match x
			none
				r = 80
		`, "r", int64(0)},
		{`
		struct A a:int
		x = some(11)
		r = 0
		match x
			some()
				r = 80
		`, "r", int64(80)},
		{`
		struct A a:int
		x = some(11)
		r = 0
		match x
			some(11)
				r = 81
		`, "r", int64(81)},
		{`
		struct A a:int
		x = some(11)
		r = 0
		match x
			some(0)
				r = 800
		`, "r", int64(0)},
		// conflict with generators syntax, need fix
		{`
		struct A a:int
		x = some(11)
		r = 0
		match x
			some( ::int)
				r = 82
		`, "r", int64(82)},
		{`
		struct A a:int
		x = some([1])
		r = 0
		match x
			some([1])
				r = 83
		`, "r", int64(83)},
		// sub > list > sub-pattern
		{`
		struct A a:int
		x = some([1])
		r = 0
		match x
			some([::int])
				r = 84
		`, "r", int64(84)},
		{`
		struct A a:int, b:int
		nn = [some(1), some(12), some('Anna'), some('Any'), some('Some'), some('Rom'), 
			some(1.5), some([1,2]), some((1,2,3)), some({4:44}), some(00xf0), 
			some(true), some(false), some(A{}), some(some(1)), 
			null, 14]
		r = []
		for x <- nn
			match x
				some(1)
					r <- 1
				some( a::int)
					r <- a
				some(re'A.*')
					r <- 'A:%s' << x.get()
				some(s::string)
					r <- 's:%s' << s
				some(b::byte)
					r <- 's:%x' << b
				some(f::float)
					r <- 1000 + f
				some(true)
					r <- 11111
				some((*,))
					r <- 91
				some([*])
					r <- 92
				some({*})
					r <- 93
				some(_{})
					r <- 94
				some(m :: maybe)
					r <- 95
				none
					r <- 97
				::null
					r <- 98
				_
					r <- 99
		`, "r", Anis(1, 12, "A:Anna", "A:Any", "s:Some", "s:Rom", 1001.5, 92, 91, 93, "s:f0", 11111, 99, 94, 95, 98, 99)},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

func TestMatchStruct(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{`
		struct A a:int
		x = A{a:1}
		r = 0
		match x
			A{}
				r = 80
		`, "r", int64(80)},
		{`
		struct A a:int
		x = A{a:1}
		r = 0
		match x
			A{a:1}
				r = 80
		`, "r", int64(80)},
		{`
		struct A a:int, b:string
		x = A{a:1, b:'qwerty'}
		r = 0
		match x
			A{a:1, b:'qwerty'}
				r = 80
		`, "r", int64(80)},
		{`
		struct A a:int, b:string
		x = A{a:1}
		r = 11
		match x
			A{a:1, b:'qwerty'}
				r = 80
			A{a:1}
				r = 82
		`, "r", int64(82)},
		// inheritance
		{`
		struct A a:int, b:string
		struct B(A) bb: int
		x = B{a:1}
		r = 11
		match x
			A{a:1}
				r = 83
		`, "r", int64(83)},
		// var
		{`
		struct A a:int, b:int
		x = A{a:1, b:15}
		r = 11
		match x
			A{a:1, b:bv}
				r = bv
			A{a:1}
				r = 82
		`, "r", int64(15)},
		{`
		struct A a: int
		struct B b: int
		struct C c: int
		x = C{c:4}
		r = []
		match x
			_{b: 2}
				r <- 202
			C{c: 4}
				r <- 304
			_ /: r <- 99
		`, "r", Anis(304)},
		{`
		struct A a:int, b:string
		struct B(A) bb: int
		x = B{a:1}
		r = 11
		match x
			_{}
				r = 85
		`, "r", int64(85)},
		{`
		struct A a:int, b:int
		struct B(A) bb: string
		struct C c: int
		struct D d: int
		nn = [A{a:11}, B{b:10}, B{bb:'Anna'}, B{a:11}, C{c:22}, C{c:33}, D{}, null, 14]
		r = []
		for x <- nn
			match x
				B{b: 10}
					r <- 31
				B{bb: re'^[A-Z].+'}
					r <- x.bb
				A{a:11}
					r <- 61
				C{c:22}
					r <- 72
				C{}
					r <- 71
				_{}
					r <- 88
				::null
					r <- 98
				_
					r <- 99
		`, "r", Anis(61, 31, "Anna", 61, 72, 71, 88, 98, 99)},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

func TestMatchRegexp(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{`
		x = 'Abc'
		r = 0
		match x
			re'[a-z]+'
				r = 80
		`, "r", int64(80)},
		{`
		x = '123'
		r = 0
		match x
			re@@[a-z]+@@
				r = 80
			re@@[0-9]+@@
				r = 81
		`, "r", int64(81)},
		{`
		nn = ['Hello!', ' Hello?', '123-qwerty', ' yo!', 'aaffee5', '@mail.net', 'aa bb cc', '1', 'q', ' ', '@ @', ' #', ]
		r = []
		for x <- nn
			match x
				re'^\\d.+'
					r <- 'd:%s' << x
				re'^[a-z][a-z\\s]+[!\\?\\.]?'i
					r <- 'w:%s' << x
				re'^\\s.*'
					r <- 's:%s' << x
				re'^@'
					r <- '@:%s' << x
				re@@^\w$@@
					r <- '1:%s' << x
				::string
					r <- 98
				_
					r <- 99
		`, "r", Anis(
			"w:Hello!", "s: Hello?", "d:123-qwerty", "s: yo!", "w:aaffee5",
			"@:@mail.net", "w:aa bb cc", "1:1", "1:q", "s: ", "@:@ @", "s: #")},
	}
	for i, tt := range tdata {
		tt.src = strings.ReplaceAll(tt.src, "$%$", "```")
		tt.src = strings.ReplaceAll(tt.src, "@@", "`")
		RunTCodeVarExp(t, i, tt)
	}
}

func TestMatchDictOption(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{`
		x = {}
		r = 0
		match x
			{?}
				r = 80
		`, "r", int64(80)},
		{`
		x = {1:11}
		r = 0
		match x
			{?}
				r = 81
		`, "r", int64(81)},
		{`
		x = {'a':21}
		r = 0
		match x
			{'a':v, ?}
				r = v
		`, "r", int64(21)},
		{`
		x = {'a':21, 22:2}
		r = 0
		match x
			{'a':v, ?}
				r = v
		`, "r", int64(21)},
		{`
		nn = [{'a':21}, {'a':22, 22:2}, {'a':23, 22:2, 33:3}, {'a':24, 22:2, 33:3, 44:4}, {'a':25, 22:2, 33:3, 44:4, 55:5}, 
			{1:11},  {1:11, 2:22}, {1:11, 2:22, 3:3}, {}]
		r = []
		for x <- nn
			match x
				{'a':v, ?,?,?,?,?}
					r <- v
				{?}
					r <- 97
				{?, ?}
					r <- 98
				{*}
					r <- 99
		`, "r", Anis(21, 22, 23, 24, 25, 97, 98, 99, 97)},
		{`
		nn = [{'a':21}, {'a':22, 22:2}, {'a':23, 22:2, 33:3}, {'a':24, 22:2, 33:3, 44:4}, {'a':25, 22:2, 33:3, 44:4, 55:5}, 
			{1:11},  {21:11, 2:22}, {31:11, 2:22, 3:3}, {}]
		r = []
		for x <- nn
			match x
				{'a':v, ?, k:3, ?,?}
					r <- v * 100 + k
				{k:22, n:11, ?}
					r <- k * 1000 + n
				{?}
					r <- 97
				{?, ?}
					r <- 98
				{*}
					r <- 99
		`, "r", Anis(97, 98, 2333, 2433, 2533, 97, 2021, 2031, 97)},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

func TestMatchDictStar(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{`
		x = {}
		r = 0
		match x
			{*}
				r = 80
		`, "r", int64(80)},
		{`
		nn = [{}, {11:1}, {22:2, 33:3}, {'a':'', 'b':'',}, {'a':'', 'b':'', 'c':'', },
		{'1':'', '2':'', '3':'', '4':'', '5':'', },
		{'0':'', '1':'', '2':'', '3':'', '4':'', '5':'', '6':'', '7':'', '8':'', '9':'', }]
		r = []
		for i, x <- nn
			match x
				{*}
					r <- i * 1000 + 81
				_
					r <- 99
		`, "r", Anis(81, 1081, 2081, 3081, 4081, 5081, 6081)},
		{`
		x = {1:11}
		r = 0
		match x
			{_:_, *}
				r = 82
		`, "r", int64(82)},
		{`
		x = {'qq':11, 2:22, 3:33}
		r = 0
		match x
			{a:11, *}
				r = 83
		`, "r", int64(83)},
		// star + strict cases
		{`
		x =  {'a2':'a22', 'b':'x', 'c':'',}
		r = 0
		match x
			{k: 'd', *}
				r = 87
			{k: ::string, *}
				r = 88
			_
				r = 99
		`, "r", int64(88)},
		{`
		nn = [{}, {11:1}, {22:2, 33:3}, {'a1':'a11', 'b':'',}, {'a1':'a111', 'b':'', 'c':'', },
		{'1':'a', '2':'s', '3':'d', '4':'f', '5':'g', }, {'a2':'a22', 'b':'d', 'c':'', }, {'a2':'a22', 'b':'dx', 'c':'',}, {'a2':22, 'b':3, 'c':4, },
		{'0':'h', '1':'j', '2':'k', '3':'l', '4':'z', '5':'x', '6':'c', '7':'v', '8':'b', '9':'n', }]
		r = []
		for i, x <- nn
			match x
				{'a1': a, *}
					r <- '%v:%v' << (i, a)
				{k: 'd', *} # should be only 1 value = 'd'
					r <- '%v:d' << k
				{k: ::string, *}
					r <- 88000 + len(x)
				{k: _, *}
					r <- 89
				{*}
					r <- 98000 + len(x)
				_
					r <- 99
		`, "r", Anis(98000, 89, 89, "3:a11", "4:a111", "3:d", "b:d", 88003, 89, 88010)},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

func TestMatchDict(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{`
		x = {}
		r = 0
		match x
			{}
				r = 80
		`, "r", int64(80)},
		{`
		x = {'a': 111}
		r = 0
		match x
			{'a':v}
				r = v
		`, "r", int64(111)},
		{`
		x = {'a': 111}
		r = 0
		match x
			{'a':111}
				r = 101
		`, "r", int64(101)},
		{`
		x = {'a': 112}
		r = 0
		match x
			{:: string: v}
				r = v
		`, "r", int64(112)},
		{`
		x = {'a': 112}
		r = 0
		match x
			{'a' : 11}
				r = 11
			{'a': v}
				r = v
		`, "r", int64(112)},
		{`
		x = {'a': 113}
		r = 0
		match x
			{'a' : ::string}
				r = 12
			{'a': v :: int}
				r = v
		`, "r", int64(113)},
		{`
		x = {'a': 113}
		r = 0
		match x
			{'a' : ::string}
				r = 12
			{_: v :: int}
				r = v
		`, "r", int64(113)},
		{`
		x = {'a': 113}
		r = 0
		match x
			{'a' : ::string}
				r = 12
			{_: _}
				r = 114
		`, "r", int64(114)},
		{`
		x = {'a': 115, 22: 222}
		r = 0
		match x
			{_: _, 'a': v}
				r = v
		`, "r", int64(115)},
		{`
		x = {'a': 115, 22: 222}
		r = 0
		match x
			{'a': v, _: _ }
				r = v
		`, "r", int64(115)},
		{`
		x = {'a': 115, 'q': 116, 22: 222}
		r = 0
		match x
			{k :: string : v, 'a': 115, _: _ }
				r = v
		`, "r", int64(116)},
		{`
		x = {'a': 115, 'q': 116, 22: 222}
		r = 0
		match x
			{'a': 115, k :: string : v,  _: _ }
				r = v
		`, "r", int64(116)},
		{`
		x = {'a': 115, 22: 117, '22': 222}
		r = 0
		match x
			{'a': 115, k :: int : v,  _: _ }
				r = v
		`, "r", int64(117)},
		{`
		x = {'a': 115, true: 118, 22: 222}
		r = 0
		match x
			{'a': 115, k :: bool : v,  _: _ }
				r = v
		`, "r", int64(118)},
		{`
		x = {'a': 115, 00x11: 119, 22: 222}
		r = 0
		match x
			{'a': 115, k :: byte : v,  _: _ }
				r = v
		`, "r", int64(119)},
		{`
		x = {'a': 115, 00x11: 120, 22: [222]}
		r = 0
		match x
			{'a': 115, k :: byte : v,  k2 :: int : :: list }
				r = v + k2
		`, "r", int64(142)},
		{`
		x = {1111:2222}
		r = 0
		match x
			{k:v, a:b}
				r = 111
			{k:v}
				r = 222
		`, "r", int64(222)},
		{`
		nn = [{}, {11:'', 22:''}, {22:'', 33:''}, {11:111, 22:222, 33:333}, {11:1, 22:2, 33:3, 44:4},
			{1:11, 2:22, 3:33, 4:44, 5:55}, {1111:2222}, 5, null]
		r = []
		for x <- nn
			match x
				{}
					r <- 100
				{11:v, 22:b}
					r <- 112
				{k:v, a:b}
					r <- 122
				{a:b, c:d, e:f}
					# free order of elements
					r <- 131
				{a:b, c:d, 33:_, 44:_}
					r <- 132
				{1:a, 2:b, 3:c, 4:d, 5:e}
					r <- 151
				:: dict
					r <- 98
				_
					r <- 99
		`, "r", Anis(100, 112, 122, 131, 132, 151, 98, 99, 99)},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

func TestMatchTupleOptional(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{`
		nn = [(1,), (2,), (2,3), (4,5), (5,6,7), (4,5,6,7), (4,5,6,7,88), (4,5,6,7,8,9), 5, null]
		r = []
		for x <- nn
			match x
				(2,?)
					r <- 222
				(a,?)
					r <- 100 + a
				(?,?,b)
					r <- 200 + b
				(a,?,?,?, b)
					r <- 1000 * a + b
				(?)
					r <- 333
				::tuple
					r <- 98
				_
					r <- 99
		`, "r", Anis(101, 222, 222, 104, 207, 4007, 4088, 98, 99, 99)},
		{`
		x = (4, 5)
		r = 0
		match x
			(*)
				r = 544
		`, "r", int64(544)},
		{`
		nn = [(1,), (1,2,3,4,5), (2,), (2,3), (4,5), (4,5,6), (4,4,4,4,4,4,4,4,5,66), (5,6,7), (4,5,6,7), (1,3,1,3,1,7), (4,5,6,7,8,9), 5, null]
		r = []
		for x <- nn
			match x
				(1,*)
					r <- 111
				(*,2)
					r <- 222
				(*,5,a)
					r <- 5000 + a
				(*,3,*,3,*,a)
					r <- 3000 + a
				(a,*,7,*,b)
					r <- 70000 + a*1000 + b
				(*,_,a)
					r <- 8000 + a
				(*)
					r <- 999
				_
					r <- 99
		`, "r", Anis(111, 111, 222, 8003, 8005, 5006, (5066), 8007, 8007, 111, 74009, 99, 99)},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

func TestMatchTuple(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		// simple and basic case: vals, vars
		{`
		x = (4, 5)
		r = 0
		match x
			(4, 5)
				r = 555
		`, "r", int64(555)},
		{`
		x = (4, 5)
		r = 0
		match x
			(4, a)
				r = 500 + a
		`, "r", int64(505)},
		// one val
		{`
		x = (4,)
		r = 0
		match x
			(4,)
				r = 14
			_
				r = 99
		`, "r", int64(14)},
		// one var
		{`
		x = (17,)
		r = 0
		match x
			(4,)
				r = 14
			(a,)
				r = 100 + a
			_
				r = 99
		`, "r", int64(117)},
		// empty
		{`
		x = (,)
		r = 0
		match x
			(,)
				r = 100
			_
				r = 99
		`, "r", int64(100)},
		{`
		# empty tuple mp, no comma
		x = (,)
		r = 0
		match x
			()
				r = 1000
			_
				r = 99
		`, "r", int64(1000)},
		// vars
		{`
		nn = [(1,), (2,), tuple([3]), 5, null, (4,5), (5,6,7)]
		r = []
		for x <- nn
			match x
				(2,)
					r <- 222
				(a,)
					r <- 100 + a
				(a, b)
					r <- 1000 * a + b
				_
					r <- 99
		`, "r", Anis(101, 222, 103, 99, 99, 4005, 99)},
		// underscore sub pattern
		{`
		# empty tuple mp, no comma
		x = (4,)
		r = 0
		match x
			(1,)
				r = 100
			(_)
				r = 222
			_
				r = 99
		`, "r", int64(222)},
		{`
		nn = [(1), (2,3), (5, 1, 12), (7, 2, 21)]
		r = []
		for x <- nn
			match x
				(a, _)
					r <- 100 + a
				(7, a, b)
					r <- a * 100 + b
				(a, _, b)
					r <- a * 100 + b
				_
					r <- 99
		`, "r", Anis(99, 102, 512, 221)},
		{`
		nn = [(1), (2,3), (5, 1, 12), (7, 2, 21), (4,5,6,7)]
		r = []
		for x <- nn
			match x
				(a, _)
					r <- 100 + a
				(7, a, b)
					r <- a * 100 + b
				(a, _, b)
					r <- a * 100 + b
				(_, _, a, b)
					r <- a * 1000 + b
				_
					r <- 99
		`, "r", Anis(99, 102, 512, 221, 6007)},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

func TestMatchListStar(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		// simple *
		{`
		x = [11]
		r = 0
		match x
			[*]
				r = 111
		`, "r", int64(111)},
		{`
		x = []
		r = 0
		match x
			[*]
				r = 110
		`, "r", int64(110)},
		{`
		nn = [[1], [2,3], [5, 1, 11], [1 .. 10], [1..100]]
		r = []
		for x <- nn
			match x
				[*]
					r <- len(x)
				_
					r <- 99
		`, "r", Anis(1, 2, 3, 10, 100)},
		{`
		nn = [[], [1], [2,3], [5, 1, 11], [7, 1, 11], [7, 1, 1,1,1,1], [8 .. 18], [9..100]]
		r = []
		for i, x <- nn
			match x
				[7, *]
					r <- -(7000 + len(x))
				[a, *]
					r <- a * 1000 + len(x)
				[*]
					r <- 100 + len(x)
				_
					r <- 99
		`, "r", Anis(100, 1001, 2002, 5003, -7003, -7006, 8011, 9092)},
		{`
		nn = [[], [11], [21,2], [31,2,3], [41,2,3,4], [51,2,3,4,5], [61,2,3,4,5,6]]
		r = []
		for i, x <- nn
			match x
				[*, a]
					r <- 1200+a
				:: list
					r <- 98
				_
					r <- 99
		`, "r", Anis(98, 1211, 1202, 1203, 1204, 1205, 1206)},
		{`
		nn = [[1], [2,4], [5, 1, 4], [7, 2, 21], [8,,1,1,1,1,1,1,1,22], [9,23]]
		r = []
		for x <- nn
			match x
				[a, *, 4]
					r <- 1000 + a
				[a, *, b]
					r <- a* 10000 + b
				_
					r <- 99
		`, "r", Anis(99, 1002, 1005, 70021, 80022, 90023)},
		{`
		nn = [[1], [2,4], [5, 1, 4], [7, 2, 21], [8,,1,1,1,1,1,1,1,22], [9,2,23], [9,2,3,24], [9,2,3,4,4,4,25], [], 10]
		r = []
		for x <- nn
			match x
				[a, *, 4]
					r <- 1000 + a
				[a, _, *, b]
					r <- a* 10000 + b
				[]
					r <- 97
				_
					r <- 99
		`, "r", Anis(99, 1002, 1005, 70021, 80022, 90023, 90024, 90025, 97, 99)},
		{`
		x = [3,2,1]
		r = 0
		match x
			[*, 1, *, 1, *, a]
				r = 111
			[a, *, 2, *,  b]
					r = 333
		`, "r", int64(333)},
		{`
		x = [1,5,1,6,1,7]
		r = 0
		match x
			[*, 1, *, 1, *, a]
				r = 111
		`, "r", int64(111)},
		{`
		nn = [[1..5], [1..10], [1,5,1,6,1,7], [2,1, 3, 1, 4], [3,4,5,11,12,17], [5,5,18], [1,1,3,4,5,6,11], , [1,2,3], [3,2,1], 10]
		r = []
		for x <- nn
			match x
				[*, 1, *, 1, *, a]
					r <- 1000 + a
				[a, *, 2, *,  b]
					r <- a* 10000 + b
				[*, 5, *, a]
					r <- 50000 + a
				_
					r <- 99
		`, "r", Anis(10005, 10010, 1007, 1004, 50017, 50018, 1011, 10003, 30001, 99)},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

func TestMatchListOptional(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		// simple ?
		{`
		x = [11]
		r = 0
		match x
			[?]
				r = 111
		`, "r", int64(111)},
		{`
		x = []
		r = 0
		match x
			[?]
				r = 110
		`, "r", int64(110)},
		{`
		x = [1,2]
		r = 0
		match x
			[?]
				r = 110
			[?,?]
				r = 120
		`, "r", int64(120)},
		{`
		x = [4, 5, 6]
		r = 0
		match x
			[4, 5, ?]
				r = 114
		`, "r", int64(114)},
		{`
		x = [4, 5, 6]
		r = 0
		match x
			[4, ?, 6]
				r = 115
		`, "r", int64(115)},
		{`
		x = [4, 5, 6]
		r = 0
		match x
			[?, 5, ?]
				r = 116
		`, "r", int64(116)},
		{`
		x = [4, 5, 6, 7, 8, 9]
		r = 0
		match x
			[?, 5, ?, ?, ?, ?]
				r = 117
		`, "r", int64(117)},
		{`
		x = [4, 5]
		r = 0
		match x
			[?, 5, ?, ?, ?, ?]
				r = 118
		`, "r", int64(118)},
		{`
		#nn = [[1,2,3,4], [1,2,4], [1,3,4], [1,4,5,6,7], [1,4,8]]
		nn = [[4], [1,4], [1,2,3,4],  [1,2,4], [1,3,4],[1,4,5,6,7], [1,4,8], [1,1,1,4,4,4,4], [1,1,1,4,4,4,4,5]]
		r = []
		for i, x <- nn
			match x
				[1, ?, ?, 4, ?, ?, ?]
					r <- 1000*i + len(x)
				[?,4,?]
					r <- 98
				_
					r <- 99
		`, "r", Anis(98, 1002, 2004, 3003, 4003, 5005, 6003, 7007, 99)},
		{`
		nn = [[], [1], [1,2], [1,2,3], [1,2,3,4], [1,2,3,4,5], [1,2,3,4,5,6], [1 .. 10]]
		r = []
		for i, x <- nn
			match x
				[?]
					r <- 11
				[?,?]
					r <- 12
				[?,?,?]
					r <- 13
				[?,?,?,?]
					r <- 14
				[?,?,?,?,?,?,?,?]
					r <- 15
				:: list
					r <- 98
				_
					r <- 99
		`, "r", Anis(11, 11, 12, 13, 14, 15, 15, 98)},

		{`
		x = [5]
		r = 0
		match x
			[?,a]
				r = 1100 + a
		`, "r", int64(1105)},
		{`
		x = [2, 3]
		r = 0
		match x
			[?,a]
				r = 1200 + a
		`, "r", int64(1203)},
		{`
		x = [2, 3, 4]
		r = 0
		match x
			[?,a]
				r = 1200 + a
			[?,?,a]
				r = 1300 + a
		`, "r", int64(1304)},
		{`
		x = [3,4,5]
		r = 0
		match x
			[?,a]
				r = 1200 + a
			[?,a,b]
				r = 1000 + a*100 + b
		`, "r", int64(1405)},
		{`
		nn = [[], [1], [1,2], [1,2,3], [1,2,3,4], [1,2,3,4,5], [1,2,3,4,5,6]]
		r = []
		for i, x <- nn
			match x
				[?,a]
					r <- 12
				[?,?,a]
					r <- 100 + a
				[?,?,?,a]
					r <- 200 + a
				[?,?,?,?,?,?,?,a]
					r <- 300 + a
				:: list
					r <- 98
				_
					r <- 99
		`, "r", Anis(98, 12, 12, 103, 204, 305, 306)},
		{`
		nn = [[], [11], [21,2], [31,2,3], [41,2,3,4], [51,2,3,4,5], [61,2,3,4,5,6]]
		r = []
		for i, x <- nn
			match x
				[a, ?]
					r <- 1200+a
				[a,?,?]
					r <- 1000 + a
				[a,?,?,?]
					r <- 2000 + a
				[a,?,?,?,?,?,?,?]
					r <- 3000 + a
				:: list
					r <- 98
				_
					r <- 99
		`, "r", Anis(98, 1211, 1221, 1031, 2041, 3051, 3061)},
		{`
		nn = [[], [2,1,1,11], [1,1,1], [1,2,1,2], [2,2,2,1,1,3], [2,2,2,2,1,2,1,4], [1,2,2,1,2,2,5], 
			[2,2,2,1,3,3,1,4,4,6], [2,2,2,1,3,3,3,1,4,7]]
		r = []
		for i, x <- nn
			match x
				[?,?,?, 1,?,?, 1,?,?, a]
					r <- 1000 + a
				[?,?,?,?,?,?,1,?, 1,?, a]
					r <- 2000 + a
				[?,?,?,1,?,?,?,?,?, 1,?, a]
					r <- 3000 + a
				:: list
					r <- 98
		`, "r", Anis(98, 1011, 1001, 1002, 1003, 2004, 1005, 1006, 3007)},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

func TestMatchList(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		// simple and basic case: vals, vars
		{`
		x = [4, 5, 6, 7]
		r = 0
		match x
			[4, 5, a, b]
				r = 1000 + a * 10 +b
		`, "r", int64(1067)},
		// one val
		{`
		x = [4]
		r = 0
		match x
			[4]
				r = 14
			_
				r = 99
		`, "r", int64(14)},
		// one var
		{`
		x = [17]
		r = 0
		match x
			[4]
				r = 14
			[a]
				r = 100 + a
			_
				r = 99
		`, "r", int64(117)},
		// empty list
		{`
		x = []
		r = 0
		match x
			[]
				r = 100
			_
				r = 99
		`, "r", int64(100)},
		// one var
		{`
		nn = [[1], [2], [3], 5, null, [4,5], [5,6,7]]
		r = []
		for x <- nn
			match x
				[2]
					r <- 222
				[a]
					r <- 100 + a
				[a, b]
					r <- 1000 * a + b
				_
					r <- 99
		`, "r", Anis(101, 222, 103, 99, 99, 4005, 99)},
		// underscore sub pattern
		{`
		nn = [[1], [2,3], [5, 1, 11], [7, 2, 21]]
		r = []
		for x <- nn
			match x
				[a, _]
					r <- 100 + a
				[7, a, b]
					r <- a * 100 + b
				[a, _, b]
					r <- a * 100 + b
				_
					r <- 99 
		`, "r", Anis(99, 102, 511, 221)},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

func TestMatchMultitype(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		// no brackets
		{`
		x = 23
		r = 0
		match x
			a :: int | float
				r = a + 100
		`, "r", int64(123)},
		// in brackets
		{`
		x = 22.4
		r = 0
		match x
			a :: (int | float)
				r = a + 100
		`, "r", float64(122.4)},
		{`
		nn = [-88, 61.5, 0, 22, g'Q', 00x41, null]
		r = []
		for x <- nn
			match x
				a :: (int | float)
					r <- a + 100
				b :: (list | tuple)
					r += list(b)
				c :: (byte | int | glif)
					r <- glif(c)
				s :: (string | bytes)
					r <- string(s)
				_
					r <- 99
		`, "r", Anis(12, 161.5, 100, 122, 'Q', 'A', 99)},
		{`
		struct A a: int
		struct B a: int
		struct C c: int
		struct D c: int, d : int
		struct E(D) e: int
		nn = [A(11), B(12), C(13), D(14, 24), E(15, 25, 16), null, none, 22]
		r = []
		for x <- nn
			match x
				a :: (A | B)
					r <- a.a 
				c :: C | D
					r <- c.c
					match c
						e :: E
							r <- e.e
						d :: D
							r <- d.d
				:: null | maybe
					r <- 98
				_
					r <- 99
		`, "r", Anis(11, 12, 13, 14, 24, 15, 16, 98, 98, 99)},
		{`
		nn = [101, 00x22, g'W', 1.4, "Hello", true, null, re'[0-9]']
		r = []
		ss = "aa2bb4cc"
		for x <- nn
			match x
				a :: int | float | byte | glif | bool | string | regexp
					match a
						b :: regexp
							r += b.split(ss)
							continue
					r <- a
				_
					r <- 99000099
		`, "r", Anis(101, byte(0x22), 'W', 1.4, "Hello", true, 99000099, "aa", "bb", "cc")},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

func TestMatchTypeVar(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{`
		x = 23
		r = 0
		match x
			a :: int
				r = 100 + a
		`, "r", int64(123)},
		// simple vals
		{`
		nn = [11, 12, 3.5, 4.002, g'Q', g'S', 'hello', null]
		
		#nn = [44, g'Q']
		r = []
		for x <- nn
			match x
				a :: int
					r <- 100 + a
				b :: float
					r <- 200.0 + b
				c :: glif
					r <- "'%c'" << c
				s :: string
					r <- '%% %s %%' << s
				_
					r <- 99
		`, "r", Anis(111, 112, 203.5, 204.002, "'Q'", "'S'", "% hello %", 99)},
		// containers
		{`
		nn = [{11:111}, (2,3), [4,5,6], some(7), none, null]
		r = []
		for x <- nn
			match x
				a :: list
					r += a
				b :: tuple
					for t <- b
						r <- t
				d :: dict
					for k, v <- d
						r <- k
						r <- v
				c :: maybe
					if c.isSome()
						r <- c.get()
					else
						r <- 98
				_
					r <- 99
		`, "r", Anis(11, 111, 2, 3, 4, 5, 6, 7, 98, 99)},
		// structs
		{`
		struct A a: int
		struct B b: float
		struct C(A) c: string
		struct D(A) d: bool
		#
		nn = [A(11), A(22), B(3.2), C(4, 'cats'), D(55, false), null, 19]
		r = []
		for x <- nn
			match x
				c :: C
					r <- 'C.c:%s' << c.c
				b :: B
					r <- 200.0 + b.b
				a :: A
					r <- 100 + a.a
				n :: null
					r <- n 
				_
					r <- 99
		`, "r", Anis(111, 122, 203.2, "C.c:cats", 155, Tnull(), 99)},
		// functions
		{`
		struct A a: int
		#
		func foo(x)
			x * 5
		func bar(x)
			x + 100
		func ns:A sum(x)
			x + ns.a
		#
		a1 = A(300)
		nn = [foo, bar, a1.sum, \x -> x * 3, 19]
		r = []
		for x <- nn
			match x
				f :: function
					r <- f(12)
				_
					r <- 999
		`, "r", Anis(60, 112, 312, 36, 999)},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

func TestMatchReturn(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		// match / return
		{`
		func foo(x)
			match x
				:: int
					return 'num %d' << x
				"hello"
					return "greeting"
				:: string
					return 'str: %s' << x
				_
					return '_48'
		nn = [1, "quatro", 'hello', 2.5, 224]
		r = []
		for n <- nn
			r <- foo(n)
		`, "r", Anis("num 1", "str: quatro", "greeting", "_48", "num 224")},
		// match / if / return
		{`
		func foo(x)
			match x
				:: int
					if x % 2 == 0
						return 'x2 num %d' << x
					return 'num %d' << x
				"hello"
					return "greeting"
				:: string
					if len(x) > 8
						return 's: %s' << x[0:9]
					else
						return 'str: %s' << x
				_
					return '_49'
		nn = [1, "quatro", 'hello Barbarian', 2.5, 224]
		r = []
		for n <- nn
			r <- foo(n)
		`, "r", Anis("num 1", "str: quatro", "s: hello Bar", "_49", "x2 num 224")},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

func TestMatchTypeNoVar(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{`
		x = 111
		r = 0
		match x
			:: int
				r = 5
		`, "r", int64(5)},
		{`
		nn = [1, -5, 1.5, true, false, null, "", "hello", 00xf1, g'Q', mur(1)]
		r = []
		for x <- nn
			r <- x
			match x
				:: int
					r <- 5
				:: float
					r <- 6
				:: glif
					r <- 7
				:: bool
					r <- 9
				:: byte
					r <- 8
				:: string
					r <- 11
				:: null
					r <- 1100
				_
					r <- 99
		`, "r", Anis(1, 5, -5, 5, 1.5, 6, true, 9, false, 9, Tnull(), 1100, "", 11, "hello", 11, byte(0xf1), 8, 'Q', 7, mr(1), 99)},
		{`
		nn = [1, "", 0x[], [], (,), {}, 0x[ff 00 11], [3,4,5], (5,6,7), {'a':'ant'}]
		#nn = [1, "", [], (,), {}]
		r = []
		for x <- nn
			match x
				:: list
					r <- 11
				:: tuple
					r <- 12
				:: dict
					r <- 13
				:: string
					r <- 14
				:: bytes
					r <- 15
				_
					r <- 99
		`, "r", Anis(99, 14, 15, 11, 12, 13, 15, 11, 12, 13)},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

func TestMatchValue(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{`
		x = 111
		r = 0
		match x
			111
				r = 5
		`, "r", int64(5)},

		{`
		# DEbug
		x = -111
		r = 0
		match x
			-111
				r = 5
		`, "r", int64(5)},

		{`
		x = "is"
		r = 0
		match x
			111
				r = 5
			"is"
				r = 8
		`, "r", int64(8)},
		{`
		x = 00x22
		r = 0
		match x
			111
				r = 5
			"is"
				r = 8
			00x22
				r = 16
		`, "r", int64(16)},
		{`
		nn = [1, -100, "#11", g'Q', g'W', 00xf7, false, true, [1,2,3], null, 1.5, 2.2]
		rr = []
		for x <- nn
			r = 0
			match x
				-100
					r = 1011
				"#11"
					r = 12
				00xf7
					r = 13
				true
					r = 15
				null
					r = 17
				1.5
					r = 18
				g'Q'
					r = 14
			rr <- r
		`, "rr", Anis(0, 1011, 12, 14, 0, 13, 0, 15, 0, 17, 18, 0)},
		{`
		nn = [1, 2, 3, 4]
		rr = []
		for x <- nn
			r = 0
			rr <- 1000 + x
			match x
				1
					rr <- 5
				3
					rr <- 6
				_
					rr <- 119
		`, "rr", Anis(1001, 5, 1002, 119, 1003, 6, 1004, 119)},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}
