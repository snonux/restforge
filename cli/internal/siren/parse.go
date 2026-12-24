package siren

import (
	"bytes"
	"encoding/json"
	"fmt"

	"git.buetow.org/restforge/cli/internal/failure"
)

// ParseDocument decodes a Siren document from an HTTP response body.
//
// Never panics. Invalid JSON syntax and a body whose top level is not a
// JSON object both come back as a *failure.Failure with Kind Parse -- a
// document the caller can render a reason for, not a panic unwinding past
// the last good document still on screen (see docs/DESIGN.md, "A failed
// request is not an answer"). A well-formed object missing links, actions,
// sub-entities or properties is not a failure; EntityFromJSON treats those
// exactly like every other accessor in this package -- as simply absent.
//
// Mirrors parseSirenDocument's never-throws contract in
// flutter/lib/models/siren.dart. siren.js has no equivalent: it is only
// ever handed an already-decoded object, since pebble/src/pkjs/http.js
// owns JSON.parse there. Here the JSON-text boundary lives in this
// package instead, so its never-panic guarantee is tested at that boundary
// too.
func ParseDocument(body []byte) (Entity, error) {
	decoded, err := decodeJSON(body)
	if err != nil {
		return Entity{}, &failure.Failure{
			Kind:    failure.Parse,
			Message: fmt.Sprintf("invalid JSON: %v", err),
		}
	}
	document, ok := decoded.(map[string]any)
	if !ok {
		return Entity{}, &failure.Failure{
			Kind:    failure.Parse,
			Message: fmt.Sprintf("expected a JSON object, got %T", decoded),
		}
	}
	return EntityFromJSON(document), nil
}

// decodeJSON is json.Unmarshal into an any, except that a number stays a
// json.Number, the digits the server wrote: an action sends a field's default
// back, and a float64 would round an integer past 2^53 to a different one.
// Matches parseBody in internal/httpclient, which decodes the documents this
// app fetches and must not import this package.
//
// Only a Decoder can keep numbers, but it ignores whatever follows the first
// value. Going through Unmarshal first keeps that an error.
func decodeJSON(body []byte) (any, error) {
	var whole json.RawMessage
	if err := json.Unmarshal(body, &whole); err != nil {
		return nil, err
	}
	decoder := json.NewDecoder(bytes.NewReader(whole))
	decoder.UseNumber()
	var decoded any
	err := decoder.Decode(&decoded)
	return decoded, err
}
