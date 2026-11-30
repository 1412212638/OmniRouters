package relay

import (
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/relaykit/types"
)

func newAPIErrorFromParamOverride(err error) *types.NewAPIError {
	return relaycommon.NewAPIErrorFromParamOverride(err)
}
