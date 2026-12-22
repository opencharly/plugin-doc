package doc

import (
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

func TestTheSchemaTakesADocAndNothingElse(t *testing.T) {
	plugintest.Schema(t, map[string]map[string]bool{
		"#Doc": {
			`{"description":"d"}`: true,
			`{"description":"d","projection":["registry","recipe"],"release_repo":["o/m"]}`: true,
			`{"projection":["cli"]}`:                           false,
			`{"description":"d","projection":["cli","cli"]}`:   false,
			`{"description":"d","projection":["no-such"]}`:     false,
			`{"description":"d","release_repo":["o/m","o/m"]}`: false,
		},
	})
}
