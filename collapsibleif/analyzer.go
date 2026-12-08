// Package collapsibleif reports nested if statements that can be combined.
// See docs/analyzers/collapsibleif.md.
package collapsibleif

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer reports nested if statements that can be combined.
var Analyzer = &analysis.Analyzer{
	Name:     "collapsibleif",
	Doc:      "reports nested if statements that can be combined",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	insp, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !ok {
		return nil, nil //nolint:nilnil // analysis framework guarantees type
	}

	insp.Preorder([]ast.Node{(*ast.IfStmt)(nil)}, func(n ast.Node) {
		outer, ok := n.(*ast.IfStmt)
		if !ok {
			return
		}
		if outer.Init != nil || outer.Else != nil || len(outer.Body.List) != 1 {
			return
		}
		inner, ok := outer.Body.List[0].(*ast.IfStmt)
		if !ok || inner.Init != nil || inner.Else != nil {
			return
		}
		condition := mergedCondition(outer.Cond, inner.Cond)
		pass.Reportf(inner.If, "nested if can be merged with outer if; use if %s", condition)
	})
	return nil, nil //nolint:nilnil // analysis.Analyzer.Run convention
}

func mergedCondition(outer, inner ast.Expr) string {
	formatOperand := func(expr ast.Expr) string {
		text := types.ExprString(expr)
		if binary, ok := expr.(*ast.BinaryExpr); ok && binary.Op == token.LOR {
			text = "(" + text + ")"
		}
		return text
	}
	return formatOperand(outer) + " && " + formatOperand(inner)
}
