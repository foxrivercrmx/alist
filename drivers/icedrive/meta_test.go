package icedrive

import (
	"reflect"
	"testing"

	"github.com/alist-org/alist/v3/internal/driver"
	"github.com/alist-org/alist/v3/internal/op"
)

func TestConfig(t *testing.T) {
	if config.Name != "Icedrive" {
		t.Fatalf("unexpected driver name: %s", config.Name)
	}
	if !config.NoUpload {
		t.Fatal("expected NoUpload to be true")
	}
	if config.DefaultRoot != "0" {
		t.Fatalf("unexpected DefaultRoot: %s", config.DefaultRoot)
	}
}

func TestRegistration(t *testing.T) {
	info, ok := op.GetDriverInfoMap()[config.Name]
	if !ok {
		t.Fatalf("driver %q not registered", config.Name)
	}
	if info.Config.Name != config.Name {
		t.Fatalf("unexpected registered name: %s", info.Config.Name)
	}
	count := 0
	for _, item := range info.Additional {
		if item.Name == "root_folder_id" {
			count++
			if item.Default != "0" {
				t.Fatalf("root_folder_id default = %q, want 0", item.Default)
			}
		}
	}
	if count != 1 {
		t.Fatalf("root_folder_id exposed %d times in driver info, want exactly once", count)
	}
}

func TestAdditionFields(t *testing.T) {
	typ := reflect.TypeOf(Addition{})
	want := map[string]bool{
		"token":          true,
		"user_agent":     true,
		"root_folder_id": true,
	}
	seen := map[string]bool{}
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		jsonName := field.Tag.Get("json")
		if idx := len(jsonName); idx > 0 {
			for j := 0; j < idx; j++ {
				if jsonName[j] == ',' {
					jsonName = jsonName[:j]
					break
				}
			}
		}
		seen[jsonName] = true
	}
	if !reflect.DeepEqual(seen, want) {
		t.Fatalf("unexpected Addition fields: got %v want %v", seen, want)
	}
	if got := (Addition{}).GetRootId(); got != "0" {
		t.Fatalf("unexpected default root id: %s", got)
	}
	if got := (Addition{RootFolderID: "431975718"}).GetRootId(); got != "folder-431975718" {
		t.Fatalf("unexpected normalized root id: %s", got)
	}
	if _, ok := interface{}(Addition{}).(driver.IRootId); !ok {
		t.Fatal("Addition must implement IRootId")
	}
}
