package dispatch

import "testing"

func TestEncodeDecodeID(t *testing.T) {
	tests := []struct {
		backend string
		inner   string
	}{
		{"batch", "abc-123"},
		{"stepfunctions", "arn:aws:states:us-east-1:123:execution:sm:run"}, // inner contains colons
		{"omics", "1234567"},
	}
	for _, tt := range tests {
		id := EncodeID(tt.backend, tt.inner)
		gotB, gotI, err := DecodeID(id)
		if err != nil {
			t.Fatalf("DecodeID(%q) error: %v", id, err)
		}
		if gotB != tt.backend || gotI != tt.inner {
			t.Errorf("round-trip %q -> (%q,%q), want (%q,%q)", id, gotB, gotI, tt.backend, tt.inner)
		}
	}
}

func TestDecodeIDErrors(t *testing.T) {
	for _, bad := range []string{"", "nocolon", ":leading", "trailing:"} {
		if _, _, err := DecodeID(bad); err == nil {
			t.Errorf("DecodeID(%q) expected error, got nil", bad)
		}
	}
}

func TestAdapterPath(t *testing.T) {
	got := AdapterPath("/usr/local/lib/ood-adapters", "batch")
	want := "/usr/local/lib/ood-adapters/ood-batch-adapter"
	if got != want {
		t.Errorf("AdapterPath = %q, want %q", got, want)
	}
}
