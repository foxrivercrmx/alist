package icedrive

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-resty/resty/v2"
)

func TestIDHelpers(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
		err  bool
	}{
		{name: "root", got: mustFolderID(t, "0"), want: "0"},
		{name: "folder uid", got: mustFolderID(t, "folder-431975718"), want: "folder-431975718"},
		{name: "folder numeric", got: mustFolderID(t, "431975718"), want: "folder-431975718"},
		{name: "file uid", got: mustFileID(t, "file-3899292591"), want: "file-3899292591"},
		{name: "file numeric", got: mustFileID(t, "3899292591"), want: "file-3899292591"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Fatalf("got %q want %q", tt.got, tt.want)
			}
		})
	}
	if _, err := fileIDFromObjID("   "); err == nil {
		t.Fatal("expected error for empty file id")
	}
	if _, err := folderIDFromObjID("   "); err == nil {
		t.Fatal("expected error for empty folder id")
	}

	rootTests := []struct {
		input string
		want  string
	}{
		{input: "", want: "0"},
		{input: "0", want: "0"},
		{input: "431975718", want: "folder-431975718"},
		{input: "folder-431975718", want: "folder-431975718"},
	}
	for _, tt := range rootTests {
		got, err := normalizeRootFolderID(tt.input)
		if err != nil {
			t.Fatalf("normalizeRootFolderID(%q): %v", tt.input, err)
		}
		if got != tt.want {
			t.Fatalf("normalizeRootFolderID(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func mustFileID(t *testing.T, id string) string {
	t.Helper()
	got, err := fileIDFromObjID(id)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func mustFolderID(t *testing.T, id string) string {
	t.Helper()
	got, err := folderIDFromObjID(id)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestItemObject(t *testing.T) {
	item := Item{
		ID:       3899292591,
		UID:      "file-3899292591",
		Filename: "CAT.mp4",
		ModDate:  1790558674,
		IsFolder: 0,
		FileSize: 63848924,
	}
	obj, err := item.Object("/Folder")
	if err != nil {
		t.Fatal(err)
	}
	if obj.GetID() != "file-3899292591" {
		t.Fatalf("unexpected id: %s", obj.GetID())
	}
	if obj.GetName() != "CAT.mp4" {
		t.Fatalf("unexpected name: %s", obj.GetName())
	}
	if obj.GetPath() != "/Folder/CAT.mp4" {
		t.Fatalf("unexpected path: %s", obj.GetPath())
	}
	if obj.GetSize() != 63848924 {
		t.Fatalf("unexpected size: %d", obj.GetSize())
	}
	if obj.IsDir() {
		t.Fatal("expected file object")
	}
	if got := obj.ModTime(); !got.Equal(time.Unix(1790558674, 0)) {
		t.Fatalf("unexpected mod time: %v", got)
	}
}

func TestAPIResponseErr(t *testing.T) {
	if err := (APIResponse{}).Err(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	err := (APIResponse{Error: true, Code: 1000, Message: "Login required"}).Err()
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "1000") || !strings.Contains(err.Error(), "Login required") {
		t.Fatalf("unexpected error text: %v", err)
	}
}

func TestCheckHTTPResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/error" {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := resty.New()
	resp, err := client.R().Get(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if err := checkHTTPResponse(resp); err != nil {
		t.Fatalf("unexpected error for successful response: %v", err)
	}

	resp, err = client.R().Get(server.URL + "/error")
	if err != nil {
		t.Fatal(err)
	}
	if err := checkHTTPResponse(resp); err == nil {
		t.Fatal("expected error for non-success response")
	}

	if err := checkHTTPResponse(nil); err == nil {
		t.Fatal("expected error for nil response")
	}
}
