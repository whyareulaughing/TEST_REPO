//go:build cgo_real
// +build cgo_real

package core

/*
#cgo LDFLAGS: -L${SRCDIR}/../../../../xiaomi-miloco/output/lib -lllama-mico
#include <stdlib.h>
#include <stdint.h>

typedef struct {
    void* ptr;
} MicoHandle;

int32_t llama_mico_init(const char* config_json, void** handle);
int32_t llama_mico_free(void* handle);
int32_t llama_mico_request_prompt(void* handle, const char* request_json_str, int32_t* is_finished, const char** content);
int32_t llama_mico_request_generate(void* handle, const char* request_json_str, int32_t* is_finished, const char** content);

*/
import "C"
import (
	"errors"
	"unsafe"
)

type MicoEngine struct {
	handle unsafe.Pointer
}

func NewMicoEngine(configJSON string) (*MicoEngine, error) {
	cConfig := C.CString(configJSON)
	defer C.free(unsafe.Pointer(cConfig))

	var handle unsafe.Pointer
	ret := C.llama_mico_init(cConfig, &handle)
	if ret != 0 {
		return nil, errors.New("failed to initialize llama-mico")
	}

	return &MicoEngine{handle: handle}, nil
}

func (e *MicoEngine) Close() {
	if e.handle != nil {
		C.llama_mico_free(e.handle)
		e.handle = nil
	}
}

func (e *MicoEngine) RequestPrompt(requestJSON string) (string, bool, error) {
	cRequest := C.CString(requestJSON)
	defer C.free(unsafe.Pointer(cRequest))

	var isFinished C.int32_t
	var content *C.char

	ret := C.llama_mico_request_prompt(e.handle, cRequest, &isFinished, &content)
	if ret != 0 {
		return "", false, errors.New("request prompt failed")
	}
	
	res := C.GoString(content)
	return res, isFinished != 0, nil
}

func (e *MicoEngine) RequestGenerate(requestJSON string) (string, bool, error) {
	cRequest := C.CString(requestJSON)
	defer C.free(unsafe.Pointer(cRequest))

	var isFinished C.int32_t
	var content *C.char

	ret := C.llama_mico_request_generate(e.handle, cRequest, &isFinished, &content)
	if ret != 0 {
		return "", false, errors.New("request generate failed")
	}

	res := C.GoString(content)
	return res, isFinished != 0, nil
}
