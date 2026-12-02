//go:build js && wasm

package storage

import (
	"errors"
	"syscall/js"
)

// loadRaw reads the serialized progress string from browser window.localStorage.
func loadRaw() ([]byte, error) {
	ls := js.Global().Get("localStorage")
	if ls.IsUndefined() || ls.IsNull() {
		return nil, errors.New("localStorage is unavailable")
	}

	val := ls.Call("getItem", storageKey)
	if val.IsUndefined() || val.IsNull() {
		return nil, nil
	}
	return []byte(val.String()), nil
}

// saveRaw writes the serialized progress string into browser window.localStorage.
func saveRaw(data []byte) error {
	ls := js.Global().Get("localStorage")
	if ls.IsUndefined() || ls.IsNull() {
		return errors.New("localStorage is unavailable")
	}

	ls.Call("setItem", storageKey, string(data))
	return nil
}