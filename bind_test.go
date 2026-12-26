package env

import (
	"reflect"
	"strings"
	"testing"

	"github.com/opencharly/sdk/plugintest"
	"github.com/opencharly/spec/spec"
)

func TestAVariableGetsTheValueANodeSetsOrItsDefault(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", nil)
	set := func(value string) *spec.BindProvide {
		return &spec.BindProvide{Node: "server", Config: spec.Opaque{"value": value}}
	}
	for _, c := range []struct {
		name    string
		config  spec.Opaque
		provide *spec.BindProvide
		value   string
	}{
		{"a need that a node sets", nil, set("http://server"), "http://server"},
		{"a use that a node sets", spec.Opaque{"default": "info"}, set("debug"), "debug"},
		{"a use that no node sets", spec.Opaque{"default": "info"}, nil, "info"},
		{"a node that sets the empty text", spec.Opaque{"default": "info"}, set(""), ""},
		{"an empty default", spec.Opaque{"default": ""}, nil, ""},
	} {
		got, failed := plugintest.Bind(t.Context(), t, plugin, spec.BindInput{
			Need: spec.BindNeed{Type: "env", Name: "LOG_LEVEL", Config: c.config}, Provide: c.provide, Deployment: "web",
		})
		want := spec.Binding{"env": map[string]any{"value": c.value}, "name": "LOG_LEVEL"}
		if failed != "" || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: bound %v, error %q, want %v", c.name, got, failed, want)
		}
	}
	got, failed := plugintest.Bind(t.Context(), t, plugin, spec.BindInput{Need: spec.BindNeed{Type: "env", Name: "LOG_LEVEL"}, Deployment: "web"})
	if !strings.Contains(failed, "no node sets LOG_LEVEL") {
		t.Errorf("a need that no node sets: bound %v, error %q", got, failed)
	}
}
