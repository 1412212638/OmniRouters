package constant

import "github.com/QuantumNous/new-api/relaykit/types"

// EndpointType moved to types with the conversion kit; aliases keep host
// code compiling unchanged.
type EndpointType = types.EndpointType

const (
	EndpointTypeOpenAI                = types.EndpointTypeOpenAI
	EndpointTypeOpenAIResponse        = types.EndpointTypeOpenAIResponse
	EndpointTypeOpenAIResponseCompact = types.EndpointTypeOpenAIResponseCompact
	EndpointTypeOpenAIAlphaSearch     = types.EndpointTypeOpenAIAlphaSearch
	EndpointTypeDeepSeekToolsSearch   = types.EndpointTypeDeepSeekToolsSearch
	EndpointTypeDeepSeekToolsFetch    = types.EndpointTypeDeepSeekToolsFetch
	EndpointTypeAnthropic             = types.EndpointTypeAnthropic
	EndpointTypeGemini                = types.EndpointTypeGemini
	EndpointTypeJinaRerank            = types.EndpointTypeJinaRerank
	EndpointTypeImageGeneration       = types.EndpointTypeImageGeneration
	EndpointTypeEmbeddings            = types.EndpointTypeEmbeddings
	EndpointTypeVideoGeneration       = types.EndpointTypeVideoGeneration
	EndpointTypeOpenAIVideo           = types.EndpointTypeOpenAIVideo
	EndpointTypeDoubaoAudio           = types.EndpointTypeDoubaoAudio
	EndpointTypeDoubaoVideoCreate     = types.EndpointTypeDoubaoVideoCreate
	EndpointTypeDoubaoVideoQuery      = types.EndpointTypeDoubaoVideoQuery
	EndpointTypeMiniMaxH3Create       = types.EndpointTypeMiniMaxH3Create
	EndpointTypeMiniMaxH3Query        = types.EndpointTypeMiniMaxH3Query
)

// Model names the distributor assigns to /v1/tools/search and /v1/tools/fetch,
// whose bodies carry no model. Channels serve the endpoints by listing them.
const (
	DeepSeekSearchModel = "deepseek-search"
	DeepSeekFetchModel  = "deepseek-fetch"
)
