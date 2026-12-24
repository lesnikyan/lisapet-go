package nodes

var _treeBuilder func(code string) (*BlockExpr, error)

func SetTreeBuilder(fn func(code string) (*BlockExpr, error)) {
	_treeBuilder = fn
}

func GetTreeBuilder() func(code string) (*BlockExpr, error) {
	return _treeBuilder
}
