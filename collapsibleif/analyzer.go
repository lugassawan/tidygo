// Package collapsibleif reports nested if statements that can be combined.
// See docs/analyzers/collapsibleif.md.
package collapsibleif

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/token"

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

	var renderErr error
	insp.Preorder([]ast.Node{(*ast.IfStmt)(nil)}, func(n ast.Node) {
		outer, ok := n.(*ast.IfStmt)
		if !ok || renderErr != nil {
			return
		}
		if outer.Init != nil || outer.Else != nil || len(outer.Body.List) != 1 {
			return
		}
		inner, ok := outer.Body.List[0].(*ast.IfStmt)
		if !ok || inner.Init != nil || inner.Else != nil {
			return
		}
		condition, err := mergedCondition(pass.Fset, outer.Cond, inner.Cond)
		if err != nil {
			renderErr = fmt.Errorf("format merged if condition: %w", err)
			return
		}
		pass.Reportf(inner.If, "nested if can be merged with outer if; use if %s", condition)
	})
	if renderErr != nil {
		return nil, renderErr
	}
	return nil, nil //nolint:nilnil // analysis.Analyzer.Run convention
}

func mergedCondition(fset *token.FileSet, outer, inner ast.Expr) (string, error) {
	formatOperand := func(expr ast.Expr) (string, error) {
		var buf bytes.Buffer
		if err := format.Node(&buf, fset, expr); err != nil {
			return "", err
		}
		text := buf.String()
		if binary, ok := expr.(*ast.BinaryExpr); ok && binary.Op == token.LOR {
			text = "(" + text + ")"
		}
		return text, nil
	}
	left, err := formatOperand(outer)
	if err != nil {
		return "", err
	}
	right, err := formatOperand(inner)
	if err != nil {
		return "", err
	}
	return left + " && " + right, nil
}
