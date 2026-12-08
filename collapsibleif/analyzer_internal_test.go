package collapsibleif

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

func TestMergedCondition(t *testing.T) {
	tests := []struct{ outer, inner, want string }{
		{"a", "b", "a && b"},
		{"a || b", "c", "(a || b) && c"},
		{"a", "b || c", "a && (b || c)"},
		{"a || b", "c || d", "(a || b) && (c || d)"},
		{"ready()", "retry()", "ready() && retry()"},
		{"p != nil", "p.ok", "p != nil && p.ok"},
		{"(a || b)", "c", "(a || b) && c"},
		{"a", "<-ch", "a && <-ch"},
		{"a &&\n b", "c", "a && b && c"},
		{"a", "func() bool { return b }()", "a && (func() bool literal)()"},
		{"a", "func() bool {\n return b\n}()", "a && (func() bool literal)()"},
		{"a", "s == `line1\nline2`", "a && s == `line1\nline2`"},
		{"a", "T{1}.ok", "a && T{…}.ok"},
	}
	for _, tt := range tests {
		t.Run(tt.outer+"/"+tt.inner, func(t *testing.T) {
			checkMergedCondition(t, tt.outer, tt.inner, tt.want)
		})
	}
}

func checkMergedCondition(t *testing.T, outerText, innerText, want string) {
	t.Helper()
	fset := token.NewFileSet()
	outer, err := parser.ParseExprFrom(fset, "outer.go", outerText, 0)
	if err != nil {
		t.Fatal(err)
	}
	inner, err := parser.ParseExprFrom(fset, "inner.go", innerText, 0)
	if err != nil {
		t.Fatal(err)
	}
	beforeOuter, beforeInner := render(t, fset, outer), render(t, fset, inner)
	got := mergedCondition(outer, inner)
	if got != want {
		t.Errorf("mergedCondition() = %q, want %q", got, want)
	}
	if !strings.Contains(got, " literal)") && !strings.Contains(got, "…") {
		if _, err := parser.ParseExpr(got); err != nil {
			t.Errorf("parse merged expression: %v", err)
		}
	}
	if render(t, fset, outer) != beforeOuter || render(t, fset, inner) != beforeInner {
		t.Error("mergedCondition mutated operands")
	}
}

func render(t *testing.T, fset *token.FileSet, expr ast.Expr) string {
	t.Helper()
	var buf bytes.Buffer
	if err := format.Node(&buf, fset, expr); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}
