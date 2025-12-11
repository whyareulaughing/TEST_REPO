//go:build !cgo_real
// +build !cgo_real

package core

import (
	"errors"
	"unsafe"
)

// Mock implementation for build environments without the C++ library

type MicoEngine struct {
	handle unsafe.Pointer
}

func NewMicoEngine(configJSON string) (*MicoEngine, error) {
	// Mock success
	return &MicoEngine{handle: unsafe.Pointer(uintptr(1))}, nil
}

func (e *MicoEngine) Close() {
	e.handle = nil
}

func (e *MicoEngine) RequestPrompt(requestJSON string) (string, bool, error) {
	if e.handle == nil {
		return "", false, errors.New("engine closed")
	}
	return "mock prompt response", true, nil
}

func (e *MicoEngine) RequestGenerate(requestJSON string) (string, bool, error) {
	if e.handle == nil {
		return "", false, errors.New("engine closed")
	}
	return "mock generate response", true, nil
}
