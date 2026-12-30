//go:build js

// Package store persists app preferences and session data to window.localStorage
// on browsers (js/wasm).
package store

import (
	"errors"
	"syscall/js"
)

const prefix = "zenmark:"

var errNotFound = errors.New("not found")

// Read reads a named state blob from window.localStorage.
func Read(key string) ([]byte, error) {
	ls := js.Global().Get("localStorage")
	if ls.IsUndefined() || ls.IsNull() {
		return nil, errNotFound
	}
	val := ls.Call("getItem", prefix+key)
	if val.IsNull() || val.IsUndefined() {
		return nil, errNotFound
	}
	return []byte(val.String()), nil
}

// Write persists a named state blob into window.localStorage.
func Write(key string, data []byte) error {
	ls := js.Global().Get("localStorage")
	if ls.IsUndefined() || ls.IsNull() {
		return nil
	}
	ls.Call("setItem", prefix+key, string(data))
	return nil
}
