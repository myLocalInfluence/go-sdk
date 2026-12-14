// Copyright 2025 The Go MCP SDK Authors. All rights reserved.
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package mcp

import (
	"encoding/json"
	"testing"

	"strings"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/google/jsonschema-go/jsonschema"
)

// TestHeaderAnnotationsOfASchemaMatchItsJSON checks that a *jsonschema.Schema
// and the same schema as raw JSON, which always takes the marshaling path,
// give the same header bindings and the same validation outcome.
func TestHeaderAnnotationsOfASchemaMatchItsJSON(t *testing.T) {
	type nested struct {
		Region string `json:"region"`
	}
	type input struct {
		Name    string   `json:"name"`
		Count   int      `json:"count"`
		Enabled *bool    `json:"enabled"`
		Nested  nested   `json:"nested"`
		Tags    []string `json:"tags"`
	}
	inferred, err := jsonschema.For[input](nil)
	if err != nil {
		t.Fatal(err)
	}
	header := func(name any) map[string]any { return map[string]any{"x-mcp-header": name} }
	schemas := map[string]*jsonschema.Schema{
		"inferred, no annotation": inferred,
		"no properties":           {Type: "object"},
		"empty property, no annotation": {Type: "object", Properties: map[string]*jsonschema.Schema{
			"any": {},
		}},
		"annotated": {Type: "object", Properties: map[string]*jsonschema.Schema{
			"region": {Type: "string", Extra: header("Region")},
			"limit":  {Type: "integer", Extra: header("Limit")},
		}},
		"nested annotation": {Type: "object", Properties: map[string]*jsonschema.Schema{
			"outer": {Type: "object", Properties: map[string]*jsonschema.Schema{
				"tenant": {Type: "string", Extra: header("Tenant")},
			}},
		}},
		"annotation beside an empty property": {Type: "object", Properties: map[string]*jsonschema.Schema{
			"region": {Type: "string", Extra: header("Region")},
			"any":    {},
		}},
		"annotation beside a type array": {Type: "object", Properties: map[string]*jsonschema.Schema{
			"region": {Type: "string", Extra: header("Region")},
			"maybe":  {Types: []string{"null", "string"}},
		}},
		"annotation on an object": {Type: "object", Properties: map[string]*jsonschema.Schema{
			"outer": {Type: "object", Extra: header("Outer")},
		}},
		"null annotation": {Type: "object", Properties: map[string]*jsonschema.Schema{
			"region": {Type: "string", Extra: header(nil)},
		}},
		"duplicate annotation": {Type: "object", Properties: map[string]*jsonschema.Schema{
			"a": {Type: "string", Extra: header("Same")},
			"b": {Type: "string", Extra: header("same")},
		}},
	}
	for name, schema := range schemas {
		t.Run(name, func(t *testing.T) {
			data, err := json.Marshal(schema)
			if err != nil {
				t.Fatal(err)
			}
			direct := &Tool{Name: "t", InputSchema: schema}
			raw := &Tool{Name: "t", InputSchema: json.RawMessage(data)}
			// Properties are walked in map order, so neither the binding order
			// nor which of two duplicates is named is stable on either path.
			byPath := cmpopts.SortSlices(func(a, b paramHeaderBinding) bool {
				return strings.Join(a.Path, ".") < strings.Join(b.Path, ".")
			})
			if diff := cmp.Diff(extractParamHeaderAnnotations(raw), extractParamHeaderAnnotations(direct), byPath); diff != "" {
				t.Errorf("bindings differ (-json +schema):\n%s", diff)
			}
			wantErr, gotErr := validateParamHeaderAnnotations(raw), validateParamHeaderAnnotations(direct)
			if (wantErr == nil) != (gotErr == nil) {
				t.Errorf("validation differs: json %v, schema %v", wantErr, gotErr)
			}
		})
	}
}

func BenchmarkValidateParamHeaderAnnotations(b *testing.B) {
	schema := &jsonschema.Schema{Type: "object", Properties: map[string]*jsonschema.Schema{}}
	for _, name := range []string{"a", "b", "c", "d", "e", "f", "g", "h"} {
		schema.Properties[name] = &jsonschema.Schema{Type: "string", Description: "a property described at some length " + name}
	}
	tool := &Tool{Name: "t", InputSchema: schema}
	b.ReportAllocs()
	for b.Loop() {
		_ = validateParamHeaderAnnotations(tool)
	}
}
