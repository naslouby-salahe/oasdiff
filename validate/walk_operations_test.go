package validate

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/stretchr/testify/require"
)

const walkOperationsSpec = `
openapi: 3.2.0
info: {title: t, version: "1"}
paths:
  /pets:
    get:
      callbacks:
        onShared: {$ref: '#/components/callbacks/Shared'}
      responses:
        "200": {description: ok}
    post:
      callbacks:
        onEvent:
          '{$request.body#/url}':
            post:
              responses:
                "200": {description: ok}
        onShared: {$ref: '#/components/callbacks/Shared'}
      responses:
        "201": {description: created}
    additionalOperations:
      COPY:
        responses:
          "200": {description: ok}
webhooks:
  newPet:
    post:
      responses:
        "200": {description: ok}
components:
  callbacks:
    Shared:
      '{$request.body#/shared}':
        put:
          callbacks:
            onShared: {$ref: '#/components/callbacks/Shared'}
          responses:
            "200": {description: ok}
`

func TestWalkOperations(t *testing.T) {
	loader := openapi3.NewLoader()
	spec, err := loader.LoadFromData([]byte(walkOperationsSpec))
	require.NoError(t, err)

	type visit struct {
		pointer   string
		container operationContainer
	}
	var got []visit
	walkOperations(spec, func(pointer string, container operationContainer, op *openapi3.Operation) {
		require.NotNil(t, op)
		got = append(got, visit{pointer, container})
	})

	// The callback in components is visited once, at its definition, though
	// two operations and the callback itself reference it.
	require.Equal(t, []visit{
		{"/components/callbacks/Shared/{$request.body#~1shared}/put", operationInCallbacks},
		{"/paths/~1pets/additionalOperations/COPY", operationInPaths},
		{"/paths/~1pets/get", operationInPaths},
		{"/paths/~1pets/post", operationInPaths},
		{"/paths/~1pets/post/callbacks/onEvent/{$request.body#~1url}/post", operationInCallbacks},
		{"/webhooks/newPet/post", operationInWebhooks},
	}, got)
}
