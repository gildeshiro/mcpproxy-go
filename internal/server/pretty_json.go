package server

import "encoding/json"

// prettyMarshal serializes v as indented JSON (2-space indent).
// Use this for any payload that surfaces in tool responses or the HTTP API
// so human readers (and LLM consumers) see formatted output.
func prettyMarshal(v interface{}) ([]byte, error) {
	return json.MarshalIndent(v, "", "  ")
}
