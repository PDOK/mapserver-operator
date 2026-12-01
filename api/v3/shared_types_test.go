package v3

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/pdok/mapserver-operator/config/crd/bases"
)

func TestTIFGetFeatureInfoIncludesClassJSON(t *testing.T) {
	for _, tt := range []struct {
		name  string
		value bool
	}{
		{name: "false", value: false},
		{name: "true", value: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(TIF{BlobKey: "a/b/c.tif", GetFeatureInfoIncludesClass: tt.value})
			if err != nil {
				t.Fatal(err)
			}

			var fields map[string]json.RawMessage
			if err := json.Unmarshal(data, &fields); err != nil {
				t.Fatal(err)
			}

			raw, ok := fields["getFeatureInfoIncludesClass"]
			if !ok {
				t.Fatalf("getFeatureInfoIncludesClass missing from %s", data)
			}
			var got bool
			if err := json.Unmarshal(raw, &got); err != nil {
				t.Fatal(err)
			}
			if got != tt.value {
				t.Fatalf("getFeatureInfoIncludesClass = %t, want %t", got, tt.value)
			}
		})
	}
}

func TestTIFFeatureInfoClassSchemaRemainsOptional(t *testing.T) {
	crd, err := bases.GetWmsCRD()
	if err != nil {
		t.Fatal(err)
	}

	for _, version := range crd.Spec.Versions {
		if version.Name != "v3" {
			continue
		}
		layer := version.Schema.OpenAPIV3Schema.Properties["spec"].Properties["service"].Properties["layer"]
		for depth := 1; depth <= 2; depth++ {
			layers := layer.Properties["layers"]
			if layers.Items == nil || layers.Items.Schema == nil {
				t.Fatalf("missing layer schema at depth %d", depth)
			}
			layer = *layers.Items.Schema
			tif := layer.Properties["data"].Properties["tif"]
			field, ok := tif.Properties["getFeatureInfoIncludesClass"]
			if !ok || field.Default == nil || string(field.Default.Raw) != "false" {
				t.Fatalf("missing false default at depth %d", depth)
			}
			if slices.Contains(tif.Required, "getFeatureInfoIncludesClass") {
				t.Fatalf("getFeatureInfoIncludesClass is required at depth %d", depth)
			}
		}
		return
	}
	t.Fatal("WMS v3 schema not found")
}
