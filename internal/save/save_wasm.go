//go:build js

package save

import (
	"encoding/json"
	"errors"
	"syscall/js"
)

const localStorageKey = "super_mario_go_save_v1"

var memoryFallback []byte

// Write persists the game snapshot to browser localStorage (with in-memory fallback).
func Write(st State) error {
	raw, err := json.Marshal(st)
	if err != nil {
		return err
	}
	memoryFallback = raw
	ls := js.Global().Get("localStorage")
	if !ls.IsUndefined() && !ls.IsNull() {
		ls.Call("setItem", localStorageKey, string(raw))
	}
	return nil
}

// Read loads the saved game snapshot from browser localStorage (or memory fallback).
func Read() (State, error) {
	var st State
	ls := js.Global().Get("localStorage")
	if !ls.IsUndefined() && !ls.IsNull() {
		v := ls.Call("getItem", localStorageKey)
		if !v.IsUndefined() && !v.IsNull() && v.Type() == js.TypeString {
			if err := json.Unmarshal([]byte(v.String()), &st); err == nil {
				return st, nil
			}
		}
	}
	if len(memoryFallback) > 0 {
		if err := json.Unmarshal(memoryFallback, &st); err != nil {
			return st, err
		}
		return st, nil
	}
	return st, errors.New("no save found")
}
