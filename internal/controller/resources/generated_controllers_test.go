package resources

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGeneratedControllersFilterMirroredResourceUpdates(t *testing.T) {
	paths, err := filepath.Glob("zz_generated_*_controller.go")
	require.NoError(t, err)
	require.NotEmpty(t, paths)

	testCases := make([]struct {
		name string
		path string
	}, 0, len(paths))
	for _, path := range paths {
		testCases = append(testCases, struct {
			name string
			path string
		}{name: path, path: path})
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			files := token.NewFileSet()
			parsed, err := parser.ParseFile(files, testCase.path, nil, parser.SkipObjectResolution)
			require.NoError(t, err)

			primaryWatches := 0
			ast.Inspect(parsed, func(node ast.Node) bool {
				call, ok := node.(*ast.CallExpr)
				if !ok {
					return true
				}

				selector, ok := call.Fun.(*ast.SelectorExpr)
				if !ok || selector.Sel.Name != "For" {
					return true
				}

				primaryWatches++
				position := files.Position(call.Pos())
				assert.Len(t, call.Args, 2, "%s: For must include mirroredResourceEvents", position)
				if len(call.Args) < 2 {
					return true
				}

				option, ok := call.Args[1].(*ast.Ident)
				if assert.True(t, ok, "%s: the For option must be mirroredResourceEvents", position) {
					assert.Equal(t, "mirroredResourceEvents", option.Name, "%s: unexpected primary-watch predicate", position)
				}

				return true
			})

			assert.Equal(t, 1, primaryWatches, "%s: expected one primary For watch", testCase.path)
		})
	}
}
