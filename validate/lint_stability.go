package validate

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/go-openapi/jsonpointer"
	"github.com/oasdiff/oasdiff/formatters"
	"github.com/oasdiff/oasdiff/internal/fingerprint"
	"github.com/oasdiff/oasdiff/internal/stability"
)

// InvalidStabilityLevelID applies to a single spec, even if the invalid value never changed.
const InvalidStabilityLevelID = "invalid-stability-level"

func lintStabilityLevels(spec *openapi3.T, source string) formatters.Findings {
	var findings formatters.Findings
	report := func(section string, extensions map[string]any, origin *openapi3.Origin) {
		_, err := stability.Level(extensions)
		if err == nil {
			return
		}
		f := formatters.Finding{
			Id:      InvalidStabilityLevelID,
			Text:    err.Error(),
			Level:   RuleLevel(InvalidStabilityLevelID),
			Section: section,
			Source:  formatters.Source{File: source},
		}
		if loc := fieldLoc(origin, stability.Extension); loc != nil {
			f.Source.Line, f.Source.Column = loc.Line, loc.Column
		}
		f.Fingerprint = fingerprint.Of(f.Id, "", section, []any{stability.Value(err)})
		findings = append(findings, f)
	}
	walkOperations(spec, func(pointer string, container operationContainer, op *openapi3.Operation) {
		// the level of an operation in a callback is not read
		if container != operationInCallbacks {
			report(pointer, op.Extensions, op.Origin)
		}
	})
	_ = spec.WalkSchemas(func(pointer string, ref *openapi3.SchemaRef) error {
		for name, prop := range ref.Value.Properties {
			if prop != nil && prop.Value != nil {
				report(pointer+"/properties/"+jsonpointer.Escape(name), prop.Value.Extensions, prop.Value.Origin)
			}
		}
		return nil
	})
	return findings
}
