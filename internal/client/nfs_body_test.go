package client

import (
	"encoding/json"
	"testing"
)

func TestFileStorageVolumeWriteBody(t *testing.T) {
	t.Parallel()

	body, err := fileStorageVolumeWriteBody("tft-fs-n1", "terraform file storage test", "50", "N1")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got["availabilityZone"] != "N1" {
		t.Fatalf("availabilityZone = %v", got["availabilityZone"])
	}
	if got["size"] != float64(50) {
		t.Fatalf("size = %v, want JSON number 50", got["size"])
	}
	tags, ok := got["tags"].(map[string]any)
	if !ok || len(tags) != 0 {
		t.Fatalf("tags = %#v", got["tags"])
	}
	if _, err := fileStorageVolumeWriteBody("tft-fs-n1", "", "nope", "N1"); err == nil {
		t.Fatal("non-numeric size must be rejected")
	}
}
