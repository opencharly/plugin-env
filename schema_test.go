package env

import (
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

func TestAVariableIsTakenAndSet(t *testing.T) {
	plugintest.Schema(t, map[string]map[string]bool{
		"#EnvType.key":  {`"LOG_LEVEL"`: true, `"log-level"`: false, `"1ST"`: false},
		"#EnvType.need": {`{}`: true, `{"default":"info"}`: false, `{"value":"info"}`: false, `{"exclusive":true}`: false},
		"#EnvType.use": {
			`{}`:                     true,
			`{"default":"info"}`:     true,
			`{"default":""}`:         true,
			`{"default":3}`:          false,
			`{"default":"%(HOME)s"}`: false,
			`{"value":"info"}`:       false,
		},
		"#EnvType.provide": {
			`{"value":"info"}`:                   true,
			`{}`:                                 false,
			`{"value":3}`:                        false,
			`{"value":"%(HOME)s"}`:               false,
			`{"value":"info","default":"debug"}`: false,
		},
	})
}
