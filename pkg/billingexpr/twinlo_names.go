package billingexpr

// Twinlo: expressions compile with names the billing environment does not
// define (a call to an unknown function passes the compiler and fails when
// billed), so callers that take expressions from elsewhere check them here.

import (
	"sort"

	"github.com/expr-lang/expr/ast"
	"github.com/expr-lang/expr/parser"
)

// TwinloUnknownNames lists the variables and functions an expression uses that
// billing does not define, sorted. An expression that does not parse is an error.
func TwinloUnknownNames(exprStr string) ([]string, error) {
	version, body := ParseExprVersion(exprStr)
	tree, err := parser.Parse(body)
	if err != nil {
		return nil, err
	}
	env := getCompileEnv(version)
	seen := map[string]bool{}
	ast.Find(tree.Node, func(node ast.Node) bool {
		if identifier, ok := node.(*ast.IdentifierNode); ok {
			if _, known := env[identifier.Value]; !known {
				seen[identifier.Value] = true
			}
		}
		return false
	})
	names := make([]string, 0, len(seen))
	for name := range seen {
		names = append(names, name)
	}
	sort.Strings(names)
	return names, nil
}
