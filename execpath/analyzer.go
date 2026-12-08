// Package execpath reports os/exec commands whose program is found via PATH.
package execpath

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/lugassawan/tidygo/internal/callee"
)

// Analyzer reports constant program names that are resolved through PATH.
var Analyzer = &analysis.Analyzer{
	Name: "execpath",
	Doc:  "reports os/exec commands whose program is resolved via PATH",
	Run:  run,
}

// nameArgIndex is the position of the program name in each function's arguments.
var nameArgIndex = map[string]int{
	"Command":        0,
	"CommandContext": 1,
	"LookPath":       0,
}

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		if strings.HasSuffix(pass.Fset.File(file.Pos()).Name(), "_test.go") {
			continue
		}
		ast.Inspect(file, func(node ast.Node) bool {
			if call, ok := node.(*ast.CallExpr); ok {
				checkCall(pass, call)
			}
			return true
		})
	}
	return nil, nil //nolint:nilnil // analysis.Analyzer.Run conventionally returns (nil, nil)
}

func checkCall(pass *analysis.Pass, call *ast.CallExpr) {
	if !callee.IsFunc(pass.TypesInfo, call, "os/exec", "Command", "CommandContext", "LookPath") {
		return
	}
	fn := callee.Func(pass.TypesInfo, call)
	index := nameArgIndex[fn.Name()]
	// A spread call such as f(g()) has fewer arguments than f has parameters.
	if index >= len(call.Args) {
		return
	}
	arg := call.Args[index]
	name, ok := constName(pass.TypesInfo, arg)
	if !ok || !searchesPath(name) {
		return
	}
	pass.Reportf(arg.Pos(), "%s.%s searches PATH for %q; use an absolute path or one from configuration",
		fn.Pkg().Name(), fn.Name(), name)
}

// searchesPath reports whether os/exec would look name up in PATH.
func searchesPath(name string) bool {
	switch name {
	case "", ".", "..": // rejected before PATH is read
		return false
	}
	// Windows accepts both separators.
	return !strings.ContainsAny(name, `/\`)
}

func constName(info *types.Info, expr ast.Expr) (string, bool) {
	value := info.Types[expr].Value
	if value == nil || value.Kind() != constant.String {
		return "", false
	}
	return constant.StringVal(value), true
}
