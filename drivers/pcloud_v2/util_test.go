package pcloud_v2

import "testing"

func TestAPIServerURL(t *testing.T) {
	tests := []struct {
		region string
		want   string
	}{
		{region: APIRegionUS, want: apiServerUS},
		{region: "", want: apiServerUS},
		{region: APIRegionEU, want: apiServerEU},
	}
	for _, tt := range tests {
		got, err := apiServerURL(tt.region)
		if err != nil {
			t.Fatalf("apiServerURL(%q) returned error: %v", tt.region, err)
		}
		if got != tt.want {
			t.Fatalf("apiServerURL(%q) = %q, want %q", tt.region, got, tt.want)
		}
	}
	if _, err := apiServerURL("invalid"); err == nil {
		t.Fatal("apiServerURL(invalid) expected error")
	}
}

func TestNumericAndNormalizedIDs(t *testing.T) {
	if got := numericID("d123"); got != "123" {
		t.Fatalf("numericID(d123) = %q", got)
	}
	if got := numericID("f456"); got != "456" {
		t.Fatalf("numericID(f456) = %q", got)
	}
	if got := normalizeFolderID("f456"); got != "d456" {
		t.Fatalf("normalizeFolderID(f456) = %q", got)
	}
	if got := normalizeFileID("d123"); got != "f123" {
		t.Fatalf("normalizeFileID(d123) = %q", got)
	}
	if got := numericID("root"); got != "" {
		t.Fatalf("numericID(root) = %q, want empty", got)
	}
}

func TestParsePCloudTime(t *testing.T) {
	got := parsePCloudTime("Sun, 29 Nov 2026 02:33:16 +0000")
	if got.IsZero() {
		t.Fatal("parsePCloudTime returned zero time for valid pCloud timestamp")
	}
	if got.Day() != 29 || got.Month().String() != "November" || got.Year() != 2026 {
		t.Fatalf("parsePCloudTime returned unexpected time: %v", got)
	}
}
