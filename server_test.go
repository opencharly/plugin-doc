package doc

import (
	"reflect"
	"testing"

	"github.com/opencharly/sdk/plugintest"
	"github.com/opencharly/spec/spec"
)

func TestTheKindResolvesToItsBody(t *testing.T) {
	body := spec.Opaque{"description": "d", "projection": []any{"recipe"}, "landing": "README.md"}
	seen, failed := plugintest.Resolve(t.Context(), t, plugintest.Start(t, "./cmd/serve", nil), "doc", spec.NodeInput{Identity: "n", Body: body})
	if failed != "" || !reflect.DeepEqual(seen.Value, body) {
		t.Errorf("resolved to %+v, error %q, want the body %+v", seen.Value, failed, body)
	}
}
