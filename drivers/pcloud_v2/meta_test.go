package pcloud_v2

import (
	"testing"

	"github.com/alist-org/alist/v3/internal/driver"
	"github.com/alist-org/alist/v3/internal/op"
)

func TestDriverRegistered(t *testing.T) {
	info, ok := op.GetDriverInfoMap()[config.Name]
	if !ok {
		t.Fatalf("driver %q not registered", config.Name)
	}
	if !info.Config.NoUpload {
		t.Fatal("pCloud V2 config must be read-only")
	}

	want := map[string]struct {
		typeValue string
		options   string
		defaultV  string
		required  bool
	}{
		"auth_code":      {typeValue: "string", defaultV: "", required: true},
		"root_folder_id": {typeValue: "string", defaultV: "0", required: true},
		"api_region":     {typeValue: "select", options: "us,eu", defaultV: "us"},
		"user_agent":     {typeValue: "string", defaultV: DefaultUserAgent},
	}

	found := map[string]bool{}
	counts := map[string]int{}
	for _, item := range info.Additional {
		counts[item.Name]++
		expected, ok := want[item.Name]
		if !ok {
			continue
		}
		found[item.Name] = true
		if item.Type != expected.typeValue {
			t.Errorf("%s type = %q, want %q", item.Name, item.Type, expected.typeValue)
		}
		if item.Options != expected.options {
			t.Errorf("%s options = %q, want %q", item.Name, item.Options, expected.options)
		}
		if item.Default != expected.defaultV {
			t.Errorf("%s default = %q, want %q", item.Name, item.Default, expected.defaultV)
		}
		if item.Required != expected.required {
			t.Errorf("%s required = %v, want %v", item.Name, item.Required, expected.required)
		}
	}
	for name := range want {
		if !found[name] {
			t.Errorf("field %q not exposed in driver info", name)
		}
	}
	if count := counts["root_folder_id"]; count != 1 {
		t.Fatalf("root_folder_id exposed %d times, want exactly once", count)
	}

	if _, ok := interface{}(Addition{}).(driver.IRootId); !ok {
		t.Fatal("Addition must implement IRootId")
	}
	if _, ok := interface{}(&PCloudV2{}).(driver.GetRooter); !ok {
		t.Fatal("PCloudV2 must implement GetRooter")
	}
}
