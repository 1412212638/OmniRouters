package relayconvert

import (
	"testing"

	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/relaykit/relayconvert/convmeta"
	"github.com/QuantumNous/new-api/relaykit/relayconvert/kitutil"
	"github.com/QuantumNous/new-api/relaykit/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOpenAIFunctionToolWithUnionReachesClaude(t *testing.T) {
	// Exercise a programmatically constructed Chat DTO as well as the wire
	// representation in Responses. Both allow tools with conditional parameters.
	parameters := map[string]any{"oneOf": []map[string]any{
		{"properties": map[string]any{"id": map[string]any{"type": "string"}, "prompt": map[string]any{"type": "string"}}, "required": []string{"id", "prompt"}},
		{"properties": map[string]any{"id": map[string]any{"type": "string"}, "paused": map[string]any{"type": "boolean"}}, "required": []string{"id", "paused"}},
	}}
	chat, responses := claudeToolTestRequests(t, parameters)

	checkTool := func(t *testing.T, request *dto.ClaudeRequest) {
		t.Helper()
		tools, err := kitutil.Any2Type[[]dto.Tool](request.Tools)
		require.NoError(t, err)
		require.Len(t, tools, 1)
		assert.Equal(t, "automation_update", tools[0].Name)
		schema, err := kitutil.Marshal(tools[0].InputSchema)
		require.NoError(t, err)
		assert.JSONEq(t, `{"type":"object","properties":{"id":{"type":"string"},"prompt":{"type":"string"},"paused":{"type":"boolean"}},"required":["id"]}`, string(schema))
	}
	for _, test := range []struct {
		from    types.RelayFormat
		request any
		direct  func() (*dto.ClaudeRequest, error)
	}{
		{types.RelayFormatOpenAI, chat, func() (*dto.ClaudeRequest, error) { return OpenAIChatRequestToClaudeMessages(t.Context(), nil, *chat) }},
		{types.RelayFormatOpenAIResponses, responses, func() (*dto.ClaudeRequest, error) {
			return OpenAIResponsesRequestToClaudeMessages(t.Context(), nil, responses)
		}},
	} {
		t.Run(string(test.from), func(t *testing.T) {
			direct, err := test.direct()
			require.NoError(t, err)
			checkTool(t, direct)

			result, err := ConvertRequest(t.Context(), nil, types.RelayFormatClaude, test.request)
			require.NoError(t, err)
			checkTool(t, result.Value.(*dto.ClaudeRequest))
			require.Len(t, result.Diagnostics, 1)
			diagnostic := result.Diagnostics[0]
			assert.Equal(t, "claude_top_level_schema_union_flattened", diagnostic.Code)
			assert.Equal(t, "tools[0].input_schema", diagnostic.Path)
			assert.Equal(t, test.from, diagnostic.From)
			assert.Equal(t, types.RelayFormat(types.RelayFormatClaude), diagnostic.To)
			assert.Contains(t, diagnostic.Message, "oneOf")

			strict := &convmeta.Values{Options: &convmeta.Options{ToolLossPolicy: types.ConversionLossPolicyStrict}}
			_, err = ConvertRequest(t.Context(), strict, types.RelayFormatClaude, test.request)
			var loss *types.ConversionLossError
			require.ErrorAs(t, err, &loss)
			assert.Equal(t, []types.ConversionDiagnostic{diagnostic}, loss.Diagnostics)
		})
	}
}

func claudeToolTestRequests(t *testing.T, parameters map[string]any) (*dto.GeneralOpenAIRequest, *dto.OpenAIResponsesRequest) {
	t.Helper()
	maxTokens := uint(128)
	chat := &dto.GeneralOpenAIRequest{
		Model: "claude-test", MaxTokens: &maxTokens, Messages: []dto.Message{{Role: "user", Content: "change schedule"}},
		Tools: []dto.ToolCallRequest{{Type: "function", Function: dto.FunctionRequest{Name: "automation_update", Parameters: parameters}}},
	}
	responsesTools, err := kitutil.Marshal([]map[string]any{{"type": "function", "name": "automation_update", "parameters": parameters}})
	require.NoError(t, err)
	return chat, &dto.OpenAIResponsesRequest{Model: "claude-test", MaxOutputTokens: &maxTokens, Input: []byte(`"change schedule"`), Tools: responsesTools}
}

func TestOpenAIFunctionToolRefToFlattenedBranchFailsBeforeRelay(t *testing.T) {
	parameters := map[string]any{
		"oneOf":      []map[string]any{{"properties": map[string]any{"id": map[string]any{"type": "integer"}}}},
		"properties": map[string]any{"copy": map[string]any{"$ref": "#/oneOf/0/properties/id"}},
	}
	chat, responses := claudeToolTestRequests(t, parameters)
	for _, test := range []struct {
		name, directPath string
		request          any
		direct           func() (*dto.ClaudeRequest, error)
	}{
		{"chat", "tools[0].input_schema", chat, func() (*dto.ClaudeRequest, error) { return OpenAIChatRequestToClaudeMessages(t.Context(), nil, *chat) }},
		{"responses", "automation_update", responses, func() (*dto.ClaudeRequest, error) {
			return OpenAIResponsesRequestToClaudeMessages(t.Context(), nil, responses)
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			direct, err := test.direct()
			require.ErrorContains(t, err, test.directPath)
			assert.ErrorContains(t, err, "#/oneOf/0/properties/id")
			assert.Nil(t, direct)
			_, err = ConvertRequest(t.Context(), nil, types.RelayFormatClaude, test.request)
			require.ErrorContains(t, err, "tools[0].input_schema")
			assert.ErrorContains(t, err, "properties.copy.$ref")
		})
	}
}

func TestClaudeToolRegistryPreservesNestedAndDynamicArguments(t *testing.T) {
	for _, tt := range []struct{ name, schema, want, errPath string }{
		{"nested required argument",
			`{"allOf":[{"allOf":[{"type":"object","properties":{"city":{"type":"string"}},"required":["city"],"additionalProperties":false}]}]}`,
			`{"type":"object","properties":{"city":{"type":"string"}},"required":["city"],"additionalProperties":false}`, ""},
		{"declared number and additional string",
			`{"oneOf":[{"type":"object","properties":{"action":{"const":"lookup"},"identifier":{"type":"number"}},"required":["action","identifier"]},{"type":"object","properties":{"action":{"const":"search"}},"required":["action"],"additionalProperties":{"type":"string"}}]}`,
			`{"type":"object","properties":{"action":{"anyOf":[{"const":"lookup"},{"const":"search"}]},"identifier":{"anyOf":[{"type":"number"},{"type":"string"}]}},"required":["action"]}`, ""},
		{"nested pattern cannot be lifted safely",
			`{"anyOf":[{"allOf":[{"patternProperties":{"^tool_":{"type":"boolean"}}}]}]}`, "", "anyOf[0].allOf[0].patternProperties"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var params map[string]any
			require.NoError(t, kitutil.UnmarshalJsonStr(tt.schema, &params))
			chat, responses := claudeToolTestRequests(t, params)
			for _, route := range []struct {
				name    string
				request any
			}{{"chat", chat}, {"responses", responses}} {
				t.Run(route.name, func(t *testing.T) {
					result, err := ConvertRequest(t.Context(), nil, types.RelayFormatClaude, route.request)
					if tt.errPath != "" {
						require.ErrorContains(t, err, "tools[0].input_schema")
						assert.ErrorContains(t, err, tt.errPath)
						assert.Nil(t, result.Value)
						return
					}
					require.NoError(t, err)
					tools, err := kitutil.Any2Type[[]dto.Tool](result.Value.(*dto.ClaudeRequest).Tools)
					require.NoError(t, err)
					require.Len(t, tools, 1)
					schema, err := kitutil.Marshal(tools[0].InputSchema)
					require.NoError(t, err)
					assert.JSONEq(t, tt.want, string(schema))
					require.Len(t, result.Diagnostics, 1)
					assert.Equal(t, "claude_top_level_schema_union_flattened", result.Diagnostics[0].Code)
				})
			}
		})
	}
}
