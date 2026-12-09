package middleware

import (
	"testing"

	"github.com/QuantumNous/new-api/model"
)

func TestPlaygroundTokenAllowsGroup(t *testing.T) {
	tests := []struct {
		name          string
		token         model.Token
		requested     string
		allowed       bool
	}{
		{name: "omitted group uses key default", token: model.Token{Group: "standard"}, allowed: true},
		{name: "fixed group matches", token: model.Token{Group: "standard"}, requested: "standard", allowed: true},
		{name: "fixed group cannot be overridden", token: model.Token{Group: "standard"}, requested: "premium", allowed: false},
		{name: "auto key without per-key group list", token: model.Token{Group: "auto"}, requested: "premium", allowed: true},
		{name: "auto key allows listed group", token: model.Token{Group: "auto", AutoGroups: `["standard","premium"]`}, requested: "premium", allowed: true},
		{name: "auto key rejects unlisted group", token: model.Token{Group: "auto", AutoGroups: `["standard"]`}, requested: "premium", allowed: false},
		{name: "invalid auto group list fails closed", token: model.Token{Group: "auto", AutoGroups: `invalid`}, requested: "premium", allowed: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if actual := playgroundTokenAllowsGroup(&test.token, test.requested); actual != test.allowed {
				t.Fatalf("playgroundTokenAllowsGroup() = %v, want %v", actual, test.allowed)
			}
		})
	}
}
