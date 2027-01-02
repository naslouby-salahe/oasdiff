package validate

import (
	"maps"
	"slices"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/go-openapi/jsonpointer"
)

// operationContainer is the part of a spec that holds an operation.
type operationContainer int

const (
	operationInPaths operationContainer = iota
	operationInWebhooks
	operationInCallbacks // under an operation or under components.callbacks
)

// walkOperations calls fn for every operation of the spec: those of paths, of
// webhooks and of callbacks. pointer is the JSON pointer of the operation,
// and container says which part of the spec holds it, so that fn can skip
// the parts it has no use for. Keys are visited in sorted order. A callback
// is visited once, and components are visited first, so a callback that
// several operations reference is visited at its definition.
func walkOperations(spec *openapi3.T, fn func(pointer string, container operationContainer, op *openapi3.Operation)) {
	w := operationWalker{fn: fn, seenCallbacks: map[*openapi3.Callback]bool{}}
	if spec.Components != nil {
		w.callbacks("/components/callbacks/", spec.Components.Callbacks)
	}
	if spec.Paths != nil {
		w.pathItems("/paths/", operationInPaths, spec.Paths.Map())
	}
	w.pathItems("/webhooks/", operationInWebhooks, spec.Webhooks)
}

type operationWalker struct {
	fn func(pointer string, container operationContainer, op *openapi3.Operation)
	// the operations of a callback can list the same callback
	seenCallbacks map[*openapi3.Callback]bool
}

func (w operationWalker) pathItems(prefix string, container operationContainer, items map[string]*openapi3.PathItem) {
	for _, key := range slices.Sorted(maps.Keys(items)) {
		item := items[key]
		if item == nil {
			continue
		}
		operations := item.Operations()
		for _, method := range slices.Sorted(maps.Keys(operations)) {
			op := operations[method]
			if op == nil {
				continue
			}
			pointer := prefix + jsonpointer.Escape(key) + operationPointerSuffix(item, method, op)
			w.fn(pointer, container, op)
			w.callbacks(pointer+"/callbacks/", op.Callbacks)
		}
	}
}

func (w operationWalker) callbacks(prefix string, callbacks openapi3.Callbacks) {
	for _, name := range slices.Sorted(maps.Keys(callbacks)) {
		ref := callbacks[name]
		if ref == nil || ref.Value == nil || w.seenCallbacks[ref.Value] {
			continue
		}
		w.seenCallbacks[ref.Value] = true
		w.pathItems(prefix+jsonpointer.Escape(name)+"/", operationInCallbacks, ref.Value.Map())
	}
}

// operationPointerSuffix returns the part of an operation's JSON pointer that
// follows its path item: the method for a fixed field such as get, and the
// key under additionalOperations for any other method.
func operationPointerSuffix(item *openapi3.PathItem, method string, op *openapi3.Operation) string {
	if item.AdditionalOperations[method] == op {
		return "/additionalOperations/" + jsonpointer.Escape(method)
	}
	return "/" + strings.ToLower(method)
}
