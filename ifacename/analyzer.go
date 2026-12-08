// Package ifacename defines an analyzer that requires a single-method interface
// to be named after its method's agent noun (Read → Reader, GetUser → UserGetter).
// Methods that are not verbs are skipped, and Config exempts what cannot be
// derived mechanically.
// See docs/analyzers/ifacename.md.
package ifacename

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Config controls the optional behaviour of the analyzer.
type Config struct {
	// AllowedNames lists interface names that are exempt from the check.
	AllowedNames []string
	// IgnoredMethods lists method names whose interfaces are skipped.
	IgnoredMethods []string
}

type exemptions struct {
	names   map[string]bool
	methods map[string]bool
}

// Analyzer reports single-method interfaces that are not named after their
// method, using the default (zero) Config.
var Analyzer = New(Config{})

// New builds an ifacename analyzer with the given configuration.
func New(cfg Config) *analysis.Analyzer {
	ex := exemptions{names: toSet(cfg.AllowedNames), methods: toSet(cfg.IgnoredMethods)}
	return &analysis.Analyzer{
		Name:     "ifacename",
		Doc:      "requires single-method interfaces to be named after the agent noun of their verb method",
		Requires: []*analysis.Analyzer{inspect.Analyzer},
		Run: func(pass *analysis.Pass) (any, error) {
			return run(pass, ex)
		},
	}
}

func toSet(items []string) map[string]bool {
	set := make(map[string]bool, len(items))
	for _, item := range items {
		set[item] = true
	}
	return set
}

func run(pass *analysis.Pass, ex exemptions) (any, error) {
	insp, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !ok {
		return nil, nil //nolint:nilnil // analysis framework guarantees type
	}

	nodeFilter := []ast.Node{
		(*ast.TypeSpec)(nil),
	}

	insp.Preorder(nodeFilter, func(n ast.Node) {
		ts, ok := n.(*ast.TypeSpec)
		if !ok {
			return
		}
		checkSpec(pass, ex, ts)
	})

	return nil, nil //nolint:nilnil // analysis.Analyzer.Run conventionally returns (nil, nil)
}

func checkSpec(pass *analysis.Pass, ex exemptions, ts *ast.TypeSpec) {
	iface, ok := ts.Type.(*ast.InterfaceType)
	if !ok || ts.Name.Name == "_" {
		return
	}
	method, ok := singleMethod(iface)
	if !ok || !ast.IsExported(method) {
		return // unexported sole method: a sealed or marker interface (isNode, apply)
	}
	name := ts.Name.Name
	if ex.names[name] || ex.methods[method] || isNonVerb(method) || isAcceptedName(method, name) {
		return
	}
	pass.Reportf(ts.Name.Pos(),
		"single-method interface %s should be named after its method %s (e.g. %s)",
		name, method, suggest(method, ast.IsExported(name)),
	)
}

// singleMethod returns the method name when the interface body is exactly one
// named method. Embedded interfaces and type-set elements are fields without
// names, so any of them (or a second method) yields false.
func singleMethod(iface *ast.InterfaceType) (string, bool) {
	if iface.Methods == nil || len(iface.Methods.List) != 1 {
		return "", false
	}
	field := iface.Methods.List[0]
	if len(field.Names) != 1 {
		return "", false
	}
	return field.Names[0].Name, true
}
