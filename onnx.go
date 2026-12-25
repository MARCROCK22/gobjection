package main

import (
	"errors"
	"fmt"
	"runtime"
	"unsafe"

	"github.com/ebitengine/purego"
)

// Network is a neural network that ONNX Runtime runs. That is a C library, but
// it is loaded while the program runs, so no C compiler is needed.
type Network struct {
	api     *onnxAPI
	session uintptr
	memory  uintptr // tells that the inputs and the output are in the usual memory
}

// onnxAPI has the functions of ONNX Runtime that are used here. Most of them
// return a status, which is 0 if there is no error, and set their last argument.
type onnxAPI struct {
	errorMessage          func(status uintptr) string
	createEnv             func(logLevel int32, name string, env *uintptr) uintptr
	disableTelemetry      func(env uintptr) uintptr
	createSession         func(env uintptr, model []byte, size uintptr, options uintptr, session *uintptr) uintptr
	run                   func(session, options uintptr, inputNames []*byte, inputs []uintptr, inputCount uintptr, outputNames []*byte, outputCount uintptr, outputs []uintptr) uintptr
	createSessionOptions  func(options *uintptr) uintptr
	createTensor          func(memory uintptr, data unsafe.Pointer, size uintptr, shape []int64, dimensions uintptr, elementType int32, tensor *uintptr) uintptr
	createMemoryInfo      func(allocator, memoryType int32, info *uintptr) uintptr
	releaseStatus         func(status uintptr)
	releaseTensor         func(tensor uintptr)
	releaseSessionOptions func(options uintptr)
}

const (
	// The version of the API. Newer libraries have the older ones as well.
	onnxAPIVersion = 23

	// Values of the enums of the C API.
	onnxLogErrors     = 3
	onnxArena         = 1
	onnxDefaultMemory = 0
	onnxFloat32       = 1
	onnxInt64         = 7
)

// loadONNX loads the library at an absolute path.
func loadONNX(path string) (*onnxAPI, error) {
	library, err := openLibrary(path)
	if err != nil {
		return nil, fmt.Errorf("load %s: %w", path, err)
	}
	getBase, err := findSymbol(library, "OrtGetApiBase")
	if err != nil {
		return nil, fmt.Errorf("load %s: %w", path, err)
	}
	var base func() *struct{ getAPI, getVersion uintptr }
	purego.RegisterFunc(&base, getBase)
	// The API is a list of functions that always keep their place.
	var getAPI func(version uint32) *[101]uintptr
	purego.RegisterFunc(&getAPI, base().getAPI)
	functions := getAPI(onnxAPIVersion)
	if functions == nil {
		return nil, fmt.Errorf("load %s: it is older than the version 1.%d", path, onnxAPIVersion)
	}

	api := new(onnxAPI)
	purego.RegisterFunc(&api.errorMessage, functions[2])
	purego.RegisterFunc(&api.createEnv, functions[3])
	purego.RegisterFunc(&api.disableTelemetry, functions[6])
	purego.RegisterFunc(&api.createSession, functions[8])
	purego.RegisterFunc(&api.run, functions[9])
	purego.RegisterFunc(&api.createSessionOptions, functions[10])
	purego.RegisterFunc(&api.createTensor, functions[49])
	purego.RegisterFunc(&api.createMemoryInfo, functions[69])
	purego.RegisterFunc(&api.releaseStatus, functions[93])
	purego.RegisterFunc(&api.releaseTensor, functions[96])
	purego.RegisterFunc(&api.releaseSessionOptions, functions[100])
	return api, nil
}

// check turns a status into an error.
func (a *onnxAPI) check(status uintptr) error {
	if status == 0 {
		return nil
	}
	defer a.releaseStatus(status)
	return errors.New(a.errorMessage(status))
}

// newNetwork prepares a model, which is the contents of an ".onnx" file. It
// stays in memory until the program ends.
func newNetwork(api *onnxAPI, model []byte) (*Network, error) {
	if len(model) == 0 {
		return nil, errors.New("the model is empty")
	}
	var env, options uintptr
	if err := api.check(api.createEnv(onnxLogErrors, "gobjection", &env)); err != nil {
		return nil, err
	}
	// On Windows, it is enabled by default.
	if err := api.check(api.disableTelemetry(env)); err != nil {
		return nil, err
	}
	if err := api.check(api.createSessionOptions(&options)); err != nil {
		return nil, err
	}
	defer api.releaseSessionOptions(options)

	network := &Network{api: api}
	if err := api.check(api.createMemoryInfo(onnxArena, onnxDefaultMemory, &network.memory)); err != nil {
		return nil, err
	}
	if err := api.check(api.createSession(env, model, uintptr(len(model)), options, &network.session)); err != nil {
		return nil, err
	}
	return network, nil
}

// run reads the inputs, by their names, and fills the output. Each one is a
// single row of values.
func (n *Network) run(inputs map[string][]int64, outputName string, output []float32) error {
	var (
		names   []*byte
		tensors []uintptr
		memory  runtime.Pinner // what the library uses without Go knowing it
	)
	defer memory.Unpin()
	defer func() {
		for _, tensor := range tensors {
			n.api.releaseTensor(tensor)
		}
	}()
	add := func(name string, data unsafe.Pointer, size uintptr, length int, elementType int32) error {
		memory.Pin(data)
		var tensor uintptr
		shape := []int64{1, int64(length)}
		if err := n.api.check(n.api.createTensor(n.memory, data, size, shape, uintptr(len(shape)), elementType, &tensor)); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		tensors = append(tensors, tensor)
		cName := unsafe.SliceData(append([]byte(name), 0))
		memory.Pin(cName)
		names = append(names, cName)
		return nil
	}

	for name, values := range inputs {
		if err := add(name, unsafe.Pointer(unsafe.SliceData(values)), uintptr(len(values))*8, len(values), onnxInt64); err != nil {
			return err
		}
	}
	if err := add(outputName, unsafe.Pointer(unsafe.SliceData(output)), uintptr(len(output))*4, len(output), onnxFloat32); err != nil {
		return err
	}
	last := len(names) - 1
	return n.api.check(n.api.run(n.session, 0, names[:last], tensors[:last], uintptr(last), names[last:], 1, tensors[last:]))
}
