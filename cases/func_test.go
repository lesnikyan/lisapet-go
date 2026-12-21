package cases

import (
	"testing"
)

/*
TODO:
ok 1. func def
ok 2. func call
ok 3. func args
ok 4. return, return with res
ok 4.1 builtin functions, funcs len, iter
ok 4.2 named args
ok 5. default arg val
ok 6. var type
ok 6.1 arg type
ok 7. multi assign
ok 8. multi result: return a, b, 10
ok 12. constructors of builtin types: int(), list(), tuple(), etc
ok 15. builtin methods: 'a b c'.split(' ')
ok 11. nn... variative count of args, triple-dot operator
ok 14.1 multitype for var
ok 14.2 multitype for args
ok 13. func overaload: by arg count,
ok 13.1 overload by arg types
ok 13.2 overload methods
ok 13.3 overload callable constructor
ok 15. auto result from if-else
ok 9. return from: match-case
ok 16. mocked print
ok 17. match returning result.

*/

func TestFuncMatchReturn(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{ /*language=lisapet*/ `
		# lisapet comment
		pp = 00x3e
		tss = '123'
		print(123)
		rss = "4 qwe func {'123': qwe} null none"
		print(123)
		tripSing = '''
		123 432
		'''
		tripDub = """
		123 432
		"""
		func foo(x)
			match x
				1 /: -100
				2 /: -2000
				::int /: x * 100
				b :: byte /: ~'{b: x}'
				s::string /: s
				_ /: repr(x)
		r=[]
		r <- foo(1)
		r <- foo(2)
		r <- foo(0)
		r <- foo(-123)
		r <- foo("Hello")
		r <- foo(00xf)
		r <- foo([1,2,3])
		`, "r", Anis(-100, -2000, 0, -12300, "Hello", "f", "[1,2,3]")},
		{ /*language=lisapet*/ `
		func foo(x)
			if x :: dict
				x.keys().sort()
			else
				match x
					1 /: -100
					::int /: x * 100
					b :: byte /: ~'{b: x}'
					s::string /: s
					_ /: repr(x)
		r=[]
		r <- foo(1)
		r <- foo(-123)
		r <- foo("Hello")
		r <- foo([1,2,3])
		r <- foo({'a-key':1, 'b-key':2, 'key3':3})
		`, "r", Anis(-100, -12300, "Hello", "[1,2,3]", Anis("a-key", "b-key", "key3"))},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

func TestFuncReturnIfElse(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{ /*language=lisapet*/ `
		func foo(x:int)
			if x < 0
				x * -1 + 100000
			else
				x
		r=[]
		r <- foo(12)
		r <- foo(0)
		r <- foo(-1)
		r <- foo(-500)
		`, "r", Anis(12, 0, 100001, 100500)},
		{ /*language=lisapet*/ `
		func foo(x)
			if x :: int
				if x < 0
					x * -1
				else
					x * 10
			else if x :: string
				x
			else
				repr(x)
		r=[]
		r <- foo(-17)
		r <- foo(5)
		r <- foo("Hello")
		`, "r", Anis(17, 50, "Hello")},
		{ /*language=lisapet*/ `
		func foo(x)
			if x :: int
				if x > 0
					if x > 10
						if x < 100
							if x%2 != 0
								if x%5  != 0
									if x %10 == 7
										x
		r=[]
		r <- foo(37)
		r <- foo(1)
		r <- foo(-1)
		r <- foo("Hello")
		`, "r", Anis(37, Tnull(), Tnull(), Tnull())},
		{ /*language=lisapet*/ `
		func foo(x)
			if x :: int
				return x * 100
			else if x :: string
				return x
			#repr(x)
			'@1'
		r=[]
		r <- foo(14)
		r <- foo("Hello")
		r <- foo([1,3,5])
		`, "r", Anis(1400, "Hello", "@1")},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

func TestFuncOverloadAny(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		// any vs typed
		{ /*language=lisapet*/ `
		func foo()
			-11
		func foo(x)
			[x]
		func foo(x: int)
			x * 100
		#
		r = [foo(3) , foo(), foo(1.5)]
		`, "r", Anis(300, -11, Anis(1.5))},
		{ /*language=lisapet*/ `
		func foo()
			-11
		func foo(x)
			match x
				:: float
					x * 0.1
				:: string
					~"<{x}>"
				:: list
					{ ~'{i}': v ; i, v <- x}
		func foo(x: int)
			x * 100
		#
		r = [foo(3) , foo(), foo(15.0), foo('Hello'), foo([1,2,3])]
		`, "r", Anis(300, -11, 1.5, "<Hello>", adk(dk{"0": 1, "1": 2, "2": 3}))},
		{ /*language=lisapet*/ `
		func foo()
			-11
		func foo(x, y)
			[x]
		func foo(x: int, y:int)
			x * y
		func foo(x: float, y:float)
			x * y * 0.1
		func foo(x: float, y:int)
			[ x * i ; i <- [1 .. y]]
		#
		r = [foo(), foo(2, 3), foo(50.0, 6.1), foo(5.0, 3)]
		`, "r", Anis(-11, 6, 30.5, Anis(5., 10., 15.))},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

func TestFuncOverloadMethod(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{ /*language=lisapet*/ `
		struct A a:int
		func aa:A foo(x)
			x * aa.a
		func aa:A foo()
			aa.a
		#
		a1 = A{a:5}
		r = [a1.foo(3) , a1.foo()]
		`, "r", Anis(15, 5)},
		{ /*language=lisapet*/ `
		struct A a:int
		func aa:A foo()
			aa.a
		func aa:A foo(x)
			x * aa.a
		func aa:A foo(x, y)
			x * aa.a + y
		#
		a1 = A{a:5}
		r = [a1.foo(3) , a1.foo(), a1.foo(7, 100)]
		`, "r", Anis(15, 5, 135)},
		{ /*language=lisapet*/ `
		struct A a:int
		func aa:A foo()
			aa.a
		func aa:A foo(x)
			x * aa.a
		func aa:A foo(x:int, y:int)
			x * aa.a + y
		func aa:A foo(x:float, y:float)
			(x * float(aa.a) + y) * 0.1
		func aa:A foo(x:string, y:string)
			[x ; _ <- iter(aa.a)].join(y)
		#
		a1 = A{a:5}
		r = [a1.foo(2) , a1.foo(), a1.foo(7, 100), a1.foo(7.25, 20.0), a1.foo("Am", "-")]
		`, "r", Anis(10, 5, 135, 5.625, "Am-Am-Am-Am-Am-Am")},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

func TestFuncOverload(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{ /*language=lisapet*/ `
		func foo(a)
			a * 10
		func foo()
			-1
		#
		r = [foo(2), foo()]
		`, "r", Anis(20, -1)},
		{ /*language=lisapet*/ `
		func foo()
			-1
		func foo(a)
			a * 10
		func foo(a, b)
			a * b
		func foo(a, b, c)
			a * b + c
		#
		r = [foo(), foo(2), foo(3,4), foo(2,3,100)]
		`, "r", Anis(-1, 20, 12, 106)},
		{ /*language=lisapet*/ `
		func foo(a:int)
			a * 10
		func foo(a:string)
			~'={a}'
		#
		r = [foo(2), foo('w')]
		`, "r", Anis(20, "=w")},
		{ /*language=lisapet*/ `
		func foo(a:float)
			a * 10
		func foo(a:string)
			~'={a}'
		#
		r = [foo(float(2)), foo('w')]
		`, "r", Anis(20.0, "=w")},
		{ /*language=lisapet*/ `
		func foo(a:float)
			a * 10
		func foo(a:string)
			~'={a}'
		#
		r = [foo(2.0), foo('w')]
		`, "r", Anis(20.0, "=w")},
		{ /*language=lisapet*/ `
		func foo(a:int)
			a * 10
		func foo(a:float)
			a * 0.1
		func foo(a:string)
			~'={a}'
		#
		r = [foo(2.0), foo(3), foo('w')]
		`, "r", Anis(0.2, 30, "=w")},
		{ /*language=lisapet*/ `
		func foo()
			-1
		func foo(a:int)
			a * 10
		func foo(a:float)
			a * 0.1
		func foo(a:string)
			~'={a}'
		func foo(a:int, b:int)
			a * b
		func foo(a:int, b:float)
			a * b
		func foo(a:float, b:int)
			a * b
		func foo(a:float, b:float)
			a * b
		func foo(a:string, b:int)
			[n ; n <- a].join(' ')
		func foo(a:string, b:float)
			~'{a} {b:.4f}'
		func foo(a:string, b:string)
			~'{a}{b}'
		func foo(a:int, b:string)
			~'{a}+{b}'
		func foo(a:float, b:string)
			~'{a:.4f}-{b}'
		func foo(a:string, b:bool)
			b ? ~'<a>' : '_'
		#
		r = [foo(), foo(2), foo(3), foo('4'), foo(2,3), foo(20, 1.1), foo(1.2, 5), foo(10.0, 2.5), 
			foo('aa', 2), foo('bb', 1.5), foo('cc', true), foo('cc2', false), 
			foo(3, 'dd'), foo(2.5, 'ee'), foo('ff', 'gg'), ]
		`, "r", Anis(-1, 20, 30, "=4", 6, 22.0, 6.0, 25.0, "a a", "bb 1.5000", "<a>", "_", "3+dd", "2.5000-ee", "ffgg")},

		{ /*language=lisapet*/ `
		func foo()
			-1
		func foo(a)
			a * 10
		func foo(a1, a2)
			a1 + a2
		func foo(a1, a2, a3)
			a1 * a2 + a3
		func foo(a1, a2, a3, a4)
			[a1, a2, a3, a4]
		func foo(a1, a2, a3, a4, a5)
			[a1, a2, a3, a4, a5]
		func foo(a1, a2, a3, a4, a5, a6)
			[a1, a2, a3, a4, a5, a6]
		func foo(a1, a2, a3, a4, a5, a6, a7)
			[a1, a2, a3, a4, a5, a6, a7]
		func foo(a1, a2, a3, a4, a5, a6, a7, a8)
			[a1, a2, a3, a4, a5, a6, a7, a8]
		func foo(a1, a2, a3, a4, a5, a6, a7, a8, a9)
			[a1, a2, a3, a4, a5, a6, a7, a8, a9]
		func foo(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10)
			[a1, a2, a3, a4, a5, a6, a7, a8, a9, a10]
		#
		r = [foo(), foo(2), foo(10, 2),  foo(3, 5, 20),  foo(1,2,3,4),  foo(1,2,3,4,5),  foo(11,2,3,4,5,6),  
		foo(11,22,3,4,5,6,7),  foo(11,22,33,4,5,6,7,8),  foo(11,22,33,44,5,6,7,8,9),  foo(11,22,33,44,55,6,7,8,9,100), ]
		`, "r", Anis(-1, 20, 12, 35, Anis(1, 2, 3, 4), Anis(1, 2, 3, 4, 5),
			Anis(11, 2, 3, 4, 5, 6), Anis(11, 22, 3, 4, 5, 6, 7), Anis(11, 22, 33, 4, 5, 6, 7, 8),
			Anis(11, 22, 33, 44, 5, 6, 7, 8, 9), Anis(11, 22, 33, 44, 55, 6, 7, 8, 9, 100))},
		// alias of overloaded func
		{ /*language=lisapet*/ `
		func foo(a)
			a * 10
		func foo()
			-1
		ff = foo
		#
		r = [foo(2), foo(), ff(3), ff()]
		`, "r", Anis(20, -1, 30, -1)},
		//  pass overloaded func as arg, overload by type
		{ /*language=lisapet*/ `
		func foo(a: int)
			a * 10
		func foo(a: float)
			a * 0.1
		ff = foo
		#
		func bar(f, x)
			f(x)
		r = [bar(foo, 2), bar(foo, 15.0), bar(ff, 3), bar(ff, 22.0)]
		`, "r", Anis(20, 1.5, 30, 2.2)},
		// same, overload by count
		{ /*language=lisapet*/ `
		func foo(a)
			a * 10
		func foo(a, b)
			a * b
		ff = foo
		#
		func bar(f, x)
			f(x)
		func baz(f, a, b)
			f(a, b)
		#
		r = [bar(foo, 2), bar(ff, 3), baz(foo, 4,6), baz(ff, 5, 7), ]
		`, "r", Anis(20, 30, 24, 35)},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

// call: foo({k:v}...)
func TestFCallTriDotsDict(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{ /*language=lisapet*/ `
		func foo(a, b=1, c=1)
			a * b + c
		#
		dd = {'b':2, 'c':3}
		r = foo(5, dd...)
		`, "r", int64(13)},
		{ /*language=lisapet*/ `
		func foo(a, b=1, c=1)
			a * b + c
		#
		dd = {'c':3}
		r = []
		r <- foo(5, dd...)
		dd = {}
		r <- foo(20, dd...)
		`, "r", Anis(8, 21)},
		{ /*language=lisapet*/ `
		func foo(a, b=1, c=1)
			a * b + c
		#
		dd = {'b':7}
		r = foo(5, dd...)
		`, "r", int64(36)},
		{ /*language=lisapet*/ `
		func foo(nn..., a=1, b=1)
			[a * b + n ; n <- nn]
		#
		dd = {'b': 100}
		r = foo([11,22,33]..., a=5, dd...)
		`, "r", Anis(511, 522, 533)},
		{ /*language=lisapet*/ `
		dd = {'aa':1, 'rr':2}
		r = dict(x=101,  dd...)
		`, "r", adk(dk{"aa": 1, "rr": 2, "x": 101})},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

// call: foo(nn...)
func TestFuncCallTripleDot(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{ /*language=lisapet*/ `
		func foo(a, b, c)
			[a, b, c]
		#
		ss = [1, 2, 3]
		r = foo(ss...)
		`, "r", Anis(1, 2, 3)},
		{ /*language=lisapet*/ `
		func foo(nn...)
			[x * 10; x <- nn]
		#
		ss = [1, 2, 3]
		r = foo(ss...)
		`, "r", Anis(10, 20, 30)},
		{ /*language=lisapet*/ `
		func foo(nn...)
			[x * 10; x <- nn]
		#
		r = foo([4,5,6]...)
		`, "r", Anis(40, 50, 60)},
		{ /*language=lisapet*/ `
		func nums()
			[7,8,9]
		#
		func foo(nn...)
			[x * 10; x <- nn]
		#
		r = foo(nums()...)
		`, "r", Anis(70, 80, 90)},
		{ /*language=lisapet*/ `
		func foo(nn...)
			[x * 10; x <- nn]
		#
		ss = [1 .. 5]
		r = foo(ss...)
		`, "r", Anis(10, 20, 30, 40, 50)},
		{ /*language=lisapet*/ `
		func foo(nn...)
			[x * 10; x <- nn]
		#
		ss = [x ; x <- iter(4)]
		r = foo(ss...)
		`, "r", Anis(0, 10, 20, 30, 40)},
		{ /*language=lisapet*/ `
		func foo(a, b, nn...)
			[x * a + b; x <- nn]
		#
		ss = [1, 2, 3]
		r = foo(2, 100, ss...)
		`, "r", Anis(102, 104, 106)},
		{ /*language=lisapet*/ `
		func foo(a, b, nn...)
			[x * a + b; x <- nn]
		#
		ss = [1, 2, 3]
		r = foo(2, 100, 5, 6, 7,  ss...)
		`, "r", Anis(110, 112, 114, 102, 104, 106)},
		{ /*language=lisapet*/ `
		func foo(a, b, nn..., m=1, k=1)
			[x * a * m + b*k; x <- nn]
		#
		ss = [1, 2, 3]
		r = foo(3, 100, 5, 6, 7,  ss..., m=5, k=20)
		`, "r", Anis(2075, 2090, 2105, 2015, 2030, 2045)},
		{ /*language=lisapet*/ `
		func foo(a, b, m=1, nn...)
			[x * a * m + b; x <- nn]
		#
		ss = [1, 1000, 5, 1,2,3]
		r = foo(ss...)
		`, "r", Anis(1005, 1010, 1015)},
		{ /*language=lisapet*/ `
		# expand tuple
		func foo(a, b, m=1, nn...)
			[x * a * m + b; x <- nn]
		#
		ss = (2, 1000, 5, 1,2,3)
		r = foo(ss...)
		`, "r", Anis(1010, 1020, 1030)},
		{ /*language=lisapet*/ `
		# expand empty or 1-elem list
		func foo(a, m=1)
			a * m
		#
		r = []
		ss = [[2], [5]]
		for m <- ss
			r <- foo(7, m...)
		`, "r", Anis(14, 35)},
		{ /*language=lisapet*/ `
		# expand empty or 1-elem tuple
		func foo(a, m=1)
			a * m
		#
		r = []
		ss = [(2,), (5,), (,)]
		for m <- ss
			r <- foo(2, m...)
		`, "r", Anis(4, 10, 2)},
		{ /*language=lisapet*/ `
		# expand maybe
		func foo(a, m=1)
			a * m
		#
		r = []
		ss = [some(2), some(5), none]
		for m <- ss
			r <- foo(3, m...)
		`, "r", Anis(6, 15, 3)},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

// define: func foo(args...)
func TestFuncVariadicArgs(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{ /*language=lisapet*/ `
		func foo(nn...)
			nn
		#
		r = foo(1,2,3)
		`, "r", Anis(1, 2, 3)},
		{ /*language=lisapet*/ `
		func foo(a, b, nn...)
			nn + [a, b]
		#
		r = foo(1,2,3, 4, 5)
		`, "r", Anis(3, 4, 5, 1, 2)},
		{ /*language=lisapet*/ `
		func foo(nn..., c=0)
			nn + [c * 10]
		#
		r = foo(1,2,3, c = 4)
		`, "r", Anis(1, 2, 3, 40)},
		{ /*language=lisapet*/ `
		func foo(a, b, nn..., c=0)
			nn + [c * 10, a, b]
		#
		r = foo(1,2,3, 4, 5, c = 4)
		`, "r", Anis(3, 4, 5, 40, 1, 2)},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

func TestDefined(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{ /*language=lisapet*/ `
		a = true
		r = @defined(a)
		`, "r", true},
		{ /*language=lisapet*/ `
		a = null
		r = @defined(a)
		`, "r", true},
		{ /*language=lisapet*/ `
		func foo()
			1
		r = @defined(foo)
		`, "r", true},
		{ /*language=lisapet*/ `
		r = @defined(a)
		`, "r", false},
		{ /*language=lisapet*/ `
		a = 5
		r = 11
		if @defined(a)
			r = 12
		`, "r", int64(12)},
		{ /*language=lisapet*/ `
		r = 111
		if @defined(a)
			r = 12
		`, "r", int64(111)},
		{ /*language=lisapet*/ `
		# deeper call
		a = 1
		r = 10
		func f1()
			if @defined(a)
				r = 14
		#
		func f2()
			f1()
		f2()
		`, "r", int64(14)},
		{ /*language=lisapet*/ `
		# deeper call
		a = 1
		r = 10
		func f1()
			func f2()
				if @defined(a)
					r = 15
		#
		f1()()
		`, "r", int64(15)},
		{ /*language=lisapet*/ `
		r = [1]
		if ! @defined(a)
			r <- 16
			a = 100
			if @defined(a)
				r <- 1000
		#
		`, "r", Anis(1, 16, 1000)},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

func TestBuiltMethodNamedArg(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		// mur type
		{`
		r = mur(1)
		`, "r", mr(1)},
		{`
		m = mur(2)
		r = m.mult(3)
		`, "r", mr(6)},
		{`
		m = mur(2)
		r = m.mult(5, x=7)
		`, "r", mr(70)},
		// {``, "r",  Anis(11, )},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

func TestFuncBuiltNamedArg(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		// named only
		{`
		r = devNM(lorem=123, ipsum=1.25, ups=(1.5), dolor='Banana')
		`, "r", adk(dk{"dolor": "Banana", "ipsum": "1.25", "lorem": "123", "ups": "1.5"})},
		{`
		r=devNM(aaa=(1.25), bbb=2.5, cc=(3+4))
		`, "r", adk(dk{"aaa": "1.25", "bbb": "2.5", "cc": "7"})},
		// ordered and named
		{`
		r=devORNM(111, 'Bubble', 2.22, bbb=2.5, cc=(3+4))
		`, "r", adk(dk{"#ordered": Anis(111, "Bubble", 2.22), "bbb": "2.5", "cc": "7"})},
		{`
		r=devORNM(1,2,3,4,5, a=6, b=7, c=8, d=9, e=10, f=11, g=12, h=13, i=14, j=15, k=16)
		`, "r", adk(dk{"#ordered": Anis(1, 2, 3, 4, 5), "a": "6", "b": "7", "c": "8", "d": "9",
			"e": "10", "f": "11", "g": "12", "h": "13", "i": "14", "j": "15", "k": "16"})},
		// default args
		{`
		r=devDef33(10, 12.5, 'Com.port1')
		`, "r", "a=10, b=12.50, c=`Com.port1`; dd=6f ee=2.22, ff=FooBar"},
		{`
		r=devDef33(10, 12.5, 'Com.port2')
		`, "r", "a=10, b=12.50, c=`Com.port2`; dd=6f ee=2.22, ff=FooBar"},
		{`
		r=devDef33(10, 12.5, 'Com.port3', dd=0xf00ba11, ee=44.44, ff='FineBeer')
		`, "r", "a=10, b=12.50, c=`Com.port3`; dd=f00ba11 ee=44.44, ff=FineBeer"},
		// ordered default
		{`
		r=devDefOrd()
		`, "r", "a=10 , b=1.00 , c=`---`"},
		{`
		r=devDefOrd(11, 22.25, 'Homo')
		`, "r", "a=11 , b=22.25 , c=`Homo`"},
		{`
		r=devDefOrd(111, 22.25, 'Lama', sep='_/_')
		`, "r", "a=111 _/_ b=22.25 _/_ c=`Lama`"},
		// named as ordered
		{`
		r=devDefOrd(111, 22.25,  sep=';', c='Puma')
		`, "r", "a=111 ; b=22.25 ; c=`Puma`"},
		{`
		r=devDefOrd(sep=';', c='Pumba', b=33.55, a=10101)
		`, "r", "a=10101 ; b=33.55 ; c=`Pumba`"},
		// {``, "r",  Anis(11, )},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

func TestFuncNamedArgNestedBrackets(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{`
		func f1(a=1, b=2, c=3)
			[a, b, c]
		#
		r = f1(a=(1.25), b=2.5, c=(3,4))
		`, "r", Anis(1.25, 2.5, Tanis(3, 4))},
		{`
		func f1(a=1, b=2, c=3)
			[a, b, c]
		#
		func f2(a)
			a + 1000
		#
		r = f1(a=(2.25), b=4.5, c=f2(6))
		`, "r", Anis(2.25, 4.5, 1006)},
		// {``, "r",  Anis()},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

func TestFuncBuiltMethods(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{`
		#
		s = 'a b c'
		r = s.split(' ')
		`, "r", Anis("a", "b", "c")},
		// {``, "r",  Anis(11, )},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

func TestFuncCompatibledArgs(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{`
		func foo(x: int)
			x * 2
		#
		r = foo(true)
		`, "r", int64(2)},
		{`
		func foo(x: int, n=2)
			x * n + 1
		#
		r = foo(false)
		`, "r", int64(1)},
		{`
		func foo(x: float, y: float)
			x * y
		#
		r = foo(3, 5)
		`, "r", float64(15)},
		{`
		func foo(x: int, y: int = 2)
			x + y
		#
		r = foo(null, 3)
		`, "r", int64(3)},
		// {``, "r",  int64(205)},
		// {``, "r",  Anis(11, )},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

func TestFuncDefTypedArgs(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{`
		func foo(x: int)
			x * 2
		#
		r = foo(23)
		`, "r", int64(46)},
		{`
		func foo(x: int, n=2)
			x * n -1
		#
		r = foo(23)
		`, "r", int64(45)},
		{`
		func foo(x: int, y: int)
			x * y
		#
		r = foo(23, 3)
		`, "r", int64(69)},
		{`
		func foo(x: int, y: int = 2)
			x * y
		#
		r = foo(23, 3)
		`, "r", int64(69)},
		{`
		# all cases
		func foo(a:int, b:int=2, c=100)
			a * b + c
		#
		r = []
		r <- foo(1)
		r <- foo(1,5)
		r <- foo(11, 6, 200)
		r <- foo(3, 9)
		r <- foo(3, c=30)
		r <- foo(4, c=120, b=2)
		`, "r", Anis(102, 105, 266, 127, 36, 128)},
		// {``, "r",  int64(205)},
		// {``, "r",  Anis(11, )},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}
func TestFuncDefNamedArgs(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{`
		func foo(x, n = 2)
			x * n
		#
		r = foo(23)
		`, "r", int64(46)},
		{`
		func foo(a, b=2, c=100)
			a * b + c
		#
		r = []
		r <- foo(1)
		r <- foo(1,5)
		r <- foo(11, 6, 200)
		r <- foo(3, 9)
		r <- foo(3, c=30)
		r <- foo(4, c=120, b=2)
		`, "r", Anis(102, 105, 266, 127, 36, 128)},
		// {``, "r",  int64(205)},
		// {``, "r",  Anis(11, )},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

func TestFuncCallNamedArgs(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{`
		func foo(a, b)
			a * 100 + b
		#
		r = foo(2, b = 5)
		`, "r", int64(205)},
		{`
		func foo(a, b, c)
			a*100 + b*10 + c
		#
		r = foo(c=1, b=2, a=3)
		`, "r", int64(321)},
		{`
		func foo(a, b, c)
			a*1000 + b*100 + c+10
		#
		r = foo(1, c=3, b=4)
		`, "r", int64(1413)},
		{`
		func foo(a,b,c,d,e)
			a*10**4 + b * 10**3 + c * 10**2 + d * 10 + e
		#
		r = []
		r <- foo(1,2,3,4,5)
		r <- foo(a=2, b=3, c=4, d=5, e=6)
		r <- foo(e=1, d=2, c=3, b=4, a=5)
		r <- foo(1,2,c=3, e=7, d=5)
		r <- foo(1 ,2 ,3, e=9, d=6)
		`, "r", Anis(12345, 23456, 54321, 12357, 12369)},
		{`
		func foo(a=0, b:float=0)
			a + b
		#
		r = foo(a=9, b=1.25)
		`, "r", float64(10.25)},
		// {``, "r",  int64(205)},
		// {``, "r",  Anis(11, )},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

func TestFuncBuiltins(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{`
		r = len("hello! 12345")
		`, "r", int64(12)},
		{`
		s = "hello! 123"
		r = len(s)
		`, "r", int64(10)},
		{`
		s = []
		r = len(s)
		`, "r", int64(0)},
		{`
		s = [1,2,3,4,5]
		r = len(s)
		`, "r", int64(5)},
		{`
		r = len([1,2,3,4,5,6,7])
		`, "r", int64(7)},
		{`
		# print, just call
		print(1)
		print(1,2,3)
		print("Hey Print!")
		print([5,6,7])
		aa = [11,22]
		bb = [33,44]
		print(aa, bb)
		r = (16)
		`, "#print-result", "1\n1 2 3\n\"Hey Print!\"\n[5,6,7]\n[11,22] [33,44]\n"},
		{`
		a1 = join([], "")
		a2 = join(['a'], "")
		a3 = join(['q','w','e'], '=')
		s4 = ['aa','bb','11','22','33','44','55','66','77','88']
		a4 = join(s4, " ")
		r = [a1, a2, a3, a4]
		`, "r", Anis("", "a", "q=w=e", "aa bb 11 22 33 44 55 66 77 88")},
		// {``, "r",  Anis(11, )},
		// {``, "r",  Anis(11, )},
		// # r = [foo(5, 2), foo(3, 5), foo(10, 9)]
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
	// var aa []any = []any{1, 2, 3}
	// fmt.Println(aa)
}

func TestFuncReturn(t *testing.T) {
	// ok 1. return in function
	// ok 2. return with value
	// ok 3. return from `if`
	// ok 4. return from `for`, `while`
	// ok 5. return from deep inner block: for/for/if/if

	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{`
		func foo()
			return 12
		#
		r = foo()
		`, "r", int64(12)},
		{`
		func foo(x)
			return x * 10
		#
		r = foo(5)
		`, "r", int64(50)},
		{`
		func foo(x)
			if x > 5
				return x * 10
			x * 100
		#
		r = foo(2)
		`, "r", int64(200)},
		{`
		func foo(x)
			if x > 5
				return x * 10
			x * 100
		#
		r = foo(7)
		`, "r", int64(70)},
		{`
		func foo(x)
			if x == 1
				return x + 1000
			else if x < 0
				return x * -10
			else
				return x * 100
		#
		r = [foo(-2), foo(1), foo(5)]
		`, "r", Anis(20, 1001, 500)},
		{`
		func foo(x, y)
			res = []
			for n <- [0 .. x]
				if n == 13
					return 3000
				if y == n
					return n + 100
			return -1 * x
		#
		a = foo(1,2)
		r = [foo(4,5), foo(3,2), foo(15, 14)]
		`, "r", Anis(-4, 102, 3000)},
		{`
		func foo(x, y)
			res = []
			for n <- [0 .. x]
				if n == 13
					return 3000
				if y == n
					return n + 100
			-1 * x
		#
		a = foo(1,2)
		r = [foo(4,5), foo(3,2), foo(15, 14)]
		`, "r", Anis(-4, 102, 3000)},
		{`
		a = []
		func foo()
			for n <- [2 .. 10]
				if n == 6
					return
				a <- n
		foo()
		`, "a", Anis(2, 3, 4, 5)},
		// {``, "r",  Anis(11, )},
		// {``, "r",  Anis(11, )},
		// # r = [foo(5, 2), foo(3, 5), foo(10, 9)]
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}

func TestFuncDef(t *testing.T) {
	tdata := []struct {
		src   string
		vname string
		res   any
	}{
		{`
		# func def
		func foo()
			1
		#
		r = foo
		`, "foo", "foo"},
		{`
		# func def
		func foo()
			12
		#
		r = foo()
		`, "r", int64(12)},
		{`
		func foo(a)
			a + 10
		#
		r = 1
		r = foo(5)
		`, "r", int64(15)},
		{`
		func foo(s)
			"fres " + s
		#
		r = ""
		r = foo('abc')
		`, "r", "fres abc"},
		{`
		func foo(a, b)
			a * b
		#
		r = 0
		r = foo(2, 7)
		`, "r", int64(14)},
		{`
		func foo(a, b, c)
			[a, b, c]
		#
		r = 0
		r = foo(2, 7, -4)
		`, "r", Anis(2, 7, -4)},
		{`
		func foo(a, b, c, d, e, f, g, h, i, j, k)
			(a, b, c, d, e, f, g, h, i, j, k)
		#
		r = 0
		r = foo(1,2,3,4,5,6,7,8,9,0,-1)
		`, "r", Tanis(1, 2, 3, 4, 5, 6, 7, 8, 9, 0, -1)},
		// {``, "r",  int64(1)},
		// {``, "r",  Anis(11, 12, 13, 14)},
	}
	for i, tt := range tdata {
		RunTCodeVarExp(t, i, tt)
	}
}
