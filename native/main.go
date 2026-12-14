//go:build yamlstar_shared

package main

/*
#include <stdint.h>
#include <stdlib.h>
*/
import "C"

import (
	"fmt"
	"unsafe"

	"github.com/glojurelang/glojure/pkg/glj"
	"github.com/glojurelang/glojure/pkg/lang"
	"github.com/yamlstar/yamlstar-plugin-parser-reference/parser"
)

//export yamlstar_plugin_v2_abi
func yamlstar_plugin_v2_abi() C.uint64_t {
	return 2
}

//export yamlstar_plugin_v2_manifest
func yamlstar_plugin_v2_manifest(output **C.uint8_t, size *C.size_t) C.int32_t {
	writeOutput(output, size, fmt.Sprintf(
		`{:abi 2 :api "yaml-parser" :name "reference" :kind "token-source" :version %q}`,
		parser.Version))
	return 0
}

//export yamlstar_plugin_v2_transform
func yamlstar_plugin_v2_transform(
	input *C.uint8_t, inputSize C.size_t,
	options *C.uint8_t, optionsSize C.size_t,
	output **C.uint8_t, size *C.size_t,
) (status C.int32_t) {
	defer func() {
		if value := recover(); value != nil {
			writeOutput(output, size, fmt.Sprint(value))
			status = 1
		}
	}()

	source := unsafe.Slice((*byte)(unsafe.Pointer(input)), inputSize)
	operation := string(unsafe.Slice((*byte)(unsafe.Pointer(options)), optionsSize))
	var result any
	var err error
	switch operation {
	case ":scan", ":lex":
		result, err = parser.Scan(source, operation == ":lex")
		if err == nil {
			result = glj.Var("clojure.core", "dissoc").Invoke(result, lang.NewKeyword("events"))
		}
	case ":production-chart":
		result, err = parser.ProductionChart()
	default:
		writeOutput(output, size, "Unknown reference tokenizer operation")
		return 1
	}
	if err != nil {
		writeOutput(output, size, err.Error())
		return 1
	}
	writeOutput(output, size, glj.Var("clojure.core", "pr-str").Invoke(result).(string))
	return 0
}

//export yamlstar_plugin_v2_free
func yamlstar_plugin_v2_free(output *C.uint8_t) {
	C.free(unsafe.Pointer(output))
}

func writeOutput(output **C.uint8_t, size *C.size_t, text string) {
	*output = (*C.uint8_t)(C.CBytes([]byte(text)))
	*size = C.size_t(len(text))
}

func main() {}
