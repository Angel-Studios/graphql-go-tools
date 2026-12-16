package plan

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wundergraph/astjson"

	"github.com/wundergraph/graphql-go-tools/v2/pkg/engine/resolve"
	"github.com/wundergraph/graphql-go-tools/v2/pkg/internal/unsafeparser"
)

func TestVisitor_resolveSkipArrayItem_includeDeprecated(t *testing.T) {
	deprecatedItem := astjson.MustParse(`{"isDeprecated":true}`)
	currentItem := astjson.MustParse(`{"isDeprecated":false}`)

	testCases := []struct {
		name              string
		argument          string
		variables         string
		remapVariables    map[string]string
		includeDeprecated bool
	}{
		{name: "no argument"},
		{name: "literal true", argument: "(includeDeprecated: true)", includeDeprecated: true},
		{name: "literal false", argument: "(includeDeprecated: false)"},
		{name: "variable true", argument: "(includeDeprecated: $a)", variables: `{"a":true}`, includeDeprecated: true},
		{name: "variable false", argument: "(includeDeprecated: $a)", variables: `{"a":false}`},
		{name: "variable missing", argument: "(includeDeprecated: $a)", variables: `{}`},
		{
			name:              "renamed variable true",
			argument:          "(includeDeprecated: $a)",
			variables:         `{"withDeprecated":true}`,
			remapVariables:    map[string]string{"a": "withDeprecated"},
			includeDeprecated: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			operation := unsafeparser.ParseGraphqlDocumentString(`query Q($a: Boolean) { __type(name: "Query") { fields` + tc.argument + ` { name } } }`)
			fieldRef := -1
			for ref := range operation.Fields {
				if operation.FieldNameString(ref) == "fields" {
					fieldRef = ref
				}
			}
			require.NotEqual(t, -1, fieldRef)

			v := &Visitor{Operation: &operation}
			skip := v.resolveSkipArrayItem(fieldRef, "fields", "__Type")
			require.NotNil(t, skip)

			ctx := resolve.NewContext(t.Context())
			if tc.variables != "" {
				ctx.Variables = astjson.MustParse(tc.variables)
			}
			ctx.RemapVariables = tc.remapVariables

			assert.Equal(t, !tc.includeDeprecated, skip(ctx, deprecatedItem))
			assert.False(t, skip(ctx, currentItem))
		})
	}
}
