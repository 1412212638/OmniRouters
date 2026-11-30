package claude

import (
	"testing"

	"github.com/QuantumNous/new-api/relaykit/relayconvert/kitutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClaudeInputSchemaCombinators(t *testing.T) {
	const plain = `{"type":"object","properties":{"value":{"oneOf":[{"type":"number"},{"type":"string"}]}},"required":["value"]}`
	tests := []struct {
		name, input, want string
		flattened         []string
	}{
		{"only nested combinators", plain, plain, nil},
		{"oneOf intersection and root keywords",
			`{"description":"change","additionalProperties":false,"oneOf":[{"properties":{"id":{"type":"string"},"prompt":{"type":"string"}},"required":["id","prompt"]},{"properties":{"id":{"type":"string"},"paused":{"type":"boolean"}},"required":["id","paused"]}]}`,
			`{"description":"change","additionalProperties":false,"type":"object","properties":{"id":{"type":"string"},"prompt":{"type":"string"},"paused":{"type":"boolean"}},"required":["id"]}`, []string{"oneOf"}},
		{"different anyOf property schemas, duplicates and empty intersection",
			`{"anyOf":[{"properties":{"value":{"type":"number"}},"required":["value"]},{"properties":{"value":{"type":"string"}}},{"properties":{"value":{"type":"number"}}}]}`,
			`{"type":"object","properties":{"value":{"anyOf":[{"type":"number"},{"type":"string"}]}}}`, []string{"anyOf"}},
		{"allOf keeps the root and every branch's constraints on the same field",
			`{"properties":{"count":{"type":"integer"}},"required":["base"],"allOf":[{"properties":{"count":{"minimum":1}},"required":["count"]},{"properties":{"count":{"maximum":5},"unit":{"const":"days"}},"required":["unit","base"]}]}`,
			`{"type":"object","properties":{"count":{"allOf":[{"type":"integer"},{"minimum":1},{"maximum":5}]},"unit":{"const":"days"}},"required":["base","count","unit"]}`, []string{"allOf"}},
		{"simultaneous combinators and nested property schemas",
			`{"oneOf":[{"properties":{"x":{"const":1}}},{"properties":{"x":{"const":2}}}],"allOf":[{"properties":{"x":{"minimum":1},"data":{"anyOf":[{"type":"string"},{"type":"object"}]}},"required":["x"]}]}`,
			`{"type":"object","properties":{"x":{"allOf":[{"anyOf":[{"const":1},{"const":2}]},{"minimum":1}]},"data":{"anyOf":[{"type":"string"},{"type":"object"}]}},"required":["x"]}`, []string{"oneOf", "allOf"}},

		{"root definitions can expose a named anchor",
			`{"$defs":{"A":{"$anchor":"payload","type":"string"}},"oneOf":[{"properties":{"id":{"$ref":"#payload"}}}]}`,
			`{"$defs":{"A":{"$anchor":"payload","type":"string"}},"type":"object","properties":{"id":{"$ref":"#payload"}}}`, []string{"oneOf"}},
		{"root definitions, references, literal reference data and escaped names",
			`{"$defs":{"Payload/v1~":{"type":"object"}},"definitions":{"Legacy":{"type":"number"}},"oneOf":[{"properties":{"body":{"$ref":"#/$defs/Payload~1v1~0"},"old":{"type":"array","items":{"$ref":"#/definitions/Legacy"}},"example":{"default":{"$ref":"#/oneOf/0"},"examples":[{"$ref":"#/absent"}]},"$ref":{"const":"#/oneOf/0"}}}]}`,
			`{"$defs":{"Payload/v1~":{"type":"object"}},"definitions":{"Legacy":{"type":"number"}},"type":"object","properties":{"body":{"$ref":"#/$defs/Payload~1v1~0"},"old":{"type":"array","items":{"$ref":"#/definitions/Legacy"}},"example":{"default":{"$ref":"#/oneOf/0"},"examples":[{"$ref":"#/absent"}]},"$ref":{"const":"#/oneOf/0"}}}`, []string{"oneOf"}},
		{"property retains its own reference scope",
			`{"oneOf":[{"properties":{"child":{"$id":"child.json","$defs":{"Local":{"type":"string"}},"properties":{"name":{"$ref":"#/$defs/Local"}}}}}]}`,
			`{"type":"object","properties":{"child":{"$id":"child.json","$defs":{"Local":{"type":"string"}},"properties":{"name":{"$ref":"#/$defs/Local"}}}}}`, []string{"oneOf"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var params map[string]any
			require.NoError(t, kitutil.UnmarshalJsonStr(tt.input, &params))
			schema, flattened, err := FunctionParametersToInputSchema(params)
			require.NoError(t, err)
			assert.Equal(t, tt.flattened, flattened)
			encoded, err := kitutil.Marshal(schema)
			require.NoError(t, err)
			assert.JSONEq(t, tt.want, string(encoded))
			original, err := kitutil.Marshal(params)
			require.NoError(t, err)
			assert.JSONEq(t, tt.input, string(original))
		})
	}
}

func TestClaudeToolSchemaProjectsBranchArguments(t *testing.T) {
	tests := []struct{ name, input, want string }{
		{"nested intersection retains its closed required argument",
			`{"allOf":[{"allOf":[{"type":"object","properties":{"city":{"type":"string"}},"required":["city"],"additionalProperties":false}]}]}`,
			`{"type":"object","properties":{"city":{"type":"string"}},"required":["city"],"additionalProperties":false}`},
		{"nested union takes the intersection of required names",
			`{"allOf":[{"anyOf":[{"properties":{"name":{"type":"string"},"email":{"type":"string"}},"required":["name","email"]},{"allOf":[{"properties":{"name":{"type":"string"},"phone":{"type":"string"}},"required":["phone","name"]}]}]}]}`,
			`{"type":"object","properties":{"name":{"type":"string"},"email":{"type":"string"},"phone":{"type":"string"}},"required":["name"]}`},
		{"typed additional arguments in a union accept both declared and fallback types",
			`{"oneOf":[{"properties":{"action":{"const":"lookup"},"identifier":{"type":"number"}},"required":["action","identifier"]},{"properties":{"action":{"const":"search"}},"required":["action"],"additionalProperties":{"type":"string"}}]}`,
			`{"type":"object","properties":{"action":{"anyOf":[{"const":"lookup"},{"const":"search"}]},"identifier":{"anyOf":[{"type":"number"},{"type":"string"}]}},"required":["action"]}`},
		{"root's typed additional arguments constrain newly lifted parameters",
			`{"additionalProperties":{"type":"string"},"allOf":[{"properties":{"identifier":{"minLength":2}}}]}`,
			`{"type":"object","properties":{"identifier":{"allOf":[{"type":"string"},{"minLength":2}]}},"additionalProperties":{"type":"string"}}`},
		{"root patterns keep handling the names they match",
			`{"patternProperties":{"^x":{"type":"number"}},"additionalProperties":{"type":"string"},"allOf":[{"properties":{"x":{"minimum":1}}}]}`,
			`{"type":"object","patternProperties":{"^x":{"type":"number"}},"properties":{"x":{"minimum":1}},"additionalProperties":{"type":"string"}}`},
		{"required-only arguments use the branch's additional schema",
			`{"allOf":[{"required":["slug"],"additionalProperties":{"type":"string"}},{"properties":{"slug":{"minLength":1}},"additionalProperties":{"type":"number"}}]}`,
			`{"type":"object","properties":{"slug":{"allOf":[{"type":"string"},{"minLength":1}]}},"required":["slug"],"additionalProperties":{"allOf":[{"type":"string"},{"type":"number"}]}}`},
		{"a nested implicitly open union retains an explicit fallback hint",
			`{"oneOf":[{"properties":{"identifier":{"type":"number"}},"additionalProperties":false},{"anyOf":[{"properties":{"other":{"type":"integer"}}},{"additionalProperties":{"type":"string"}}]}]}`,
			`{"type":"object","properties":{"identifier":{"anyOf":[{"type":"number"},{"type":"string"}]},"other":{"anyOf":[{"type":"integer"},{"type":"string"}]}}}`},
		{"closed and typed union keeps the constraint on unknown names",
			`{"anyOf":[{"properties":{"a":{"type":"integer"}},"additionalProperties":false},{"properties":{"b":{"type":"boolean"}},"additionalProperties":{"type":"string"}}]}`,
			`{"type":"object","properties":{"a":{"anyOf":[{"type":"integer"},{"type":"string"}]},"b":{"type":"boolean"}},"additionalProperties":{"type":"string"}}`},
		{"explicitly open alternative accepts every declared parameter type",
			`{"anyOf":[{"properties":{"id":{"type":"number"}},"additionalProperties":false},{"additionalProperties":true}]}`,
			`{"type":"object","properties":{"id":true},"additionalProperties":true}`},
		{"required-only union argument remains open even if another branch declares a type",
			`{"oneOf":[{"allOf":[{"required":["id"]}]},{"properties":{"id":{"type":"number"}}}]}`,
			`{"type":"object","properties":{"id":true}}`},
		{"an optional named argument discovered in an inner union survives projection",
			`{"oneOf":[{"anyOf":[{"required":["id"]},{"required":["country"]}]},{"properties":{"id":{"type":"number"}}}]}`,
			`{"type":"object","properties":{"id":true,"country":true}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var params map[string]any
			require.NoError(t, kitutil.UnmarshalJsonStr(tt.input, &params))
			schema, _, err := FunctionParametersToInputSchema(params)
			require.NoError(t, err)
			encoded, err := kitutil.Marshal(schema)
			require.NoError(t, err)
			assert.JSONEq(t, tt.want, string(encoded))
		})
	}
}

func TestClaudeToolSchemaRejectsUnprojectableNestedArguments(t *testing.T) {
	for _, tt := range []struct{ input, location string }{
		{`{"oneOf":[{"allOf":[{"properties":{"known":{"type":"string"}}},{"patternProperties":{"^arg":{"type":"string"}}}]}]}`, "oneOf[0].allOf[1].patternProperties"},
		{`{"allOf":[{"anyOf":[{"$ref":"#/$defs/Parameters"}]}]}`, "allOf[0].anyOf[0].$ref"},
		{`{"allOf":[{"if":{"required":["city"]},"then":{"properties":{"zip":{"type":"string"}}}}]}`, "allOf[0].if"},
		{`{"allOf":[{"dependentSchemas":{"location":{"properties":{"region":{"type":"string"}}}}}]}`, "allOf[0].dependentSchemas"},
		{`{"allOf":[{"unevaluatedProperties":{"type":"integer"}}]}`, "allOf[0].unevaluatedProperties"},
		{`{"allOf":[{"enum":[{"mode":"start"},{"mode":"stop"}]}]}`, "allOf[0].enum"},
		{`{"allOf":[{"type":["object","string"]}]}`, "allOf[0].type"},
		{`{"oneOf":[{"allOf":[{}],"additionalProperties":null}]}`, "oneOf[0].additionalProperties"},
	} {
		t.Run(tt.location, func(t *testing.T) {
			var params map[string]any
			require.NoError(t, kitutil.UnmarshalJsonStr(tt.input, &params))
			schema, _, err := FunctionParametersToInputSchema(params)
			require.ErrorContains(t, err, tt.location)
			assert.Nil(t, schema)
		})
	}
}

func TestClaudeInputSchemaInvalidCombinators(t *testing.T) {
	for _, input := range []string{
		`{"oneOf":null}`, `{"anyOf":[]}`, `{"allOf":{}}`, `{"oneOf":[null]}`,
		`{"oneOf":[{"required":"value"}]}`, `{"anyOf":[{"properties":"wrong"}]}`,
	} {
		t.Run(input, func(t *testing.T) {
			var params map[string]any
			require.NoError(t, kitutil.UnmarshalJsonStr(input, &params))
			_, _, err := FunctionParametersToInputSchema(params)
			require.Error(t, err)
		})
	}
}

func TestClaudeToolSchemaRefErrorsLocateUnsafeRewrites(t *testing.T) {
	tests := []struct{ name, input, location string }{
		{"branch definitions", `{"oneOf":[{"$defs":{"Payload":{"type":"string"}},"properties":{"body":{"$ref":"#/oneOf/0/$defs/Payload"}}}]}`, "oneOf[0].$defs"},
		{"branch legacy definitions", `{"allOf":[{"definitions":{"Local":{"type":"integer"}}}]}`, "allOf[0].definitions"},
		{"branch scope", `{"anyOf":[{"$id":"branch.json","properties":{"child":{"$ref":"external.json"}}}]}`, "anyOf[0].$id"},
		{"branch is a reference", `{"$defs":{"A":{"type":"object","properties":{"value":{"type":"string"}}}},"oneOf":[{"$ref":"#/$defs/A"}]}`, "oneOf[0].$ref"},
		{"root references a removed branch", `{"properties":{"copy":{"$ref":"#/oneOf/0/properties/id"}},"oneOf":[{"properties":{"id":{"type":"string"}}}]}`, "properties.copy.$ref"},
		{"definition points into removed branch", `{"$defs":{"Payload":{"allOf":[{"$ref":"#/%61nyOf/0/properties/x"}]}},"anyOf":[{"properties":{"x":{"type":"number"}}}]}`, "$defs.Payload.allOf[0].$ref"},
		{"reference into a moved property", `{"properties":{"object":{"properties":{"id":{"type":"string"}}},"copy":{"$ref":"#/properties/object/properties/id"}},"allOf":[{"properties":{"object":{"minProperties":1}}}]}`, "properties.copy.$ref"},
		{"refuse to remove a constraint that contains a referenced anchor", `{"properties":{"from":{"$ref":"#hidden"}},"oneOf":[{"not":{"$anchor":"hidden"}}]}`, "oneOf[0].not"},
		{"absolute self-reference into removed branch", `{"$id":"urn:example:tool","allOf":[{"properties":{"from":{"$ref":"urn:example:tool#/allOf/0"}}}]}`, "properties.from.$ref"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var params map[string]any
			require.NoError(t, kitutil.UnmarshalJsonStr(tt.input, &params))
			schema, _, err := FunctionParametersToInputSchema(params)
			require.ErrorContains(t, err, tt.location)
			assert.Nil(t, schema)
		})
	}
}
