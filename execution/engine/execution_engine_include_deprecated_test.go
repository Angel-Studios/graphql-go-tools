package engine

import (
	"fmt"
	"testing"

	"github.com/wundergraph/graphql-go-tools/execution/graphql"
)

func TestExecutionEngine_IntrospectionIncludeDeprecated(t *testing.T) {
	targets := []struct {
		name               string
		selection          string
		withoutDeprecated  string
		includesDeprecated string
	}{
		{
			name:               "fields",
			selection:          `__type(name: "Query") { fields%s { name } }`,
			withoutDeprecated:  `"__type":{"fields":[{"name":"droid"},{"name":"search"},{"name":"searchResults"}]}`,
			includesDeprecated: `"__type":{"fields":[{"name":"hero"},{"name":"droid"},{"name":"search"},{"name":"searchResults"}]}`,
		},
		{
			name:               "enumValues",
			selection:          `__type(name: "Episode") { enumValues%s { name } }`,
			withoutDeprecated:  `"__type":{"enumValues":[{"name":"NEWHOPE"},{"name":"EMPIRE"}]}`,
			includesDeprecated: `"__type":{"enumValues":[{"name":"NEWHOPE"},{"name":"EMPIRE"},{"name":"JEDI"}]}`,
		},
		{
			name:               "inputFields",
			selection:          `__type(name: "ReviewInput") { inputFields%s { name } }`,
			withoutDeprecated:  `"__type":{"inputFields":[{"name":"stars"}]}`,
			includesDeprecated: `"__type":{"inputFields":[{"name":"stars"},{"name":"commentary"}]}`,
		},
		{
			name:               "args",
			selection:          `__type(name: "Mutation") { fields { name args%s { name } } }`,
			withoutDeprecated:  `"__type":{"fields":[{"name":"createReview","args":[{"name":"episode"}]}]}`,
			includesDeprecated: `"__type":{"fields":[{"name":"createReview","args":[{"name":"episode"},{"name":"review"}]}]}`,
		},
	}

	forms := []struct {
		name               string
		variableDefinition string
		argument           string
		extraSelection     string
		extraResponse      string
		variables          string
		includesDeprecated bool
	}{
		{name: "no argument"},
		{name: "literal true", argument: "(includeDeprecated: true)", includesDeprecated: true},
		{name: "literal false", argument: "(includeDeprecated: false)"},
		{
			name:               "variable true",
			variableDefinition: "($withDeprecated: Boolean)",
			argument:           "(includeDeprecated: $withDeprecated)",
			variables:          `{"withDeprecated":true}`,
			includesDeprecated: true,
		},
		{
			name:               "variable false",
			variableDefinition: "($withDeprecated: Boolean)",
			argument:           "(includeDeprecated: $withDeprecated)",
			variables:          `{"withDeprecated":false}`,
		},
		{
			name:               "literal true beside another variable",
			variableDefinition: "($typeName: String!)",
			argument:           "(includeDeprecated: true)",
			extraSelection:     "other: __type(name: $typeName) { name }",
			extraResponse:      `,"other":{"name":"Droid"}`,
			variables:          `{"typeName":"Droid"}`,
			includesDeprecated: true,
		},
	}

	for _, target := range targets {
		t.Run(target.name, func(t *testing.T) {
			for _, form := range forms {
				expected := target.withoutDeprecated
				if form.includesDeprecated {
					expected = target.includesDeprecated
				}

				selection := fmt.Sprintf(target.selection, form.argument)
				query := fmt.Sprintf("query IncludeDeprecated%s { %s %s }", form.variableDefinition, selection, form.extraSelection)

				t.Run(form.name, runWithoutError(ExecutionEngineTestCase{
					schema: graphql.StarwarsSchema(t),
					operation: func(t *testing.T) graphql.Request {
						return graphql.Request{
							OperationName: "IncludeDeprecated",
							Query:         query,
							Variables:     []byte(form.variables),
						}
					},
					expectedResponse: `{"data":{` + expected + form.extraResponse + `}}`,
				}))
			}
		})
	}
}
