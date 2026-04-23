package merge

import (
	"encoding/json"
	"testing"
)

func TestMergeJSONDeepMergesObjects(t *testing.T) {
	t.Parallel()

	destination := []byte(`{"permissions":{"read":true},"keep":"yes"}`)
	source := []byte(`{"permissions":{"write":false},"name":"dotx"}`)

	merged, changed, err := MergeJSON(destination, source)
	if err != nil {
		t.Fatalf("MergeJSON() error = %v", err)
	}
	if !changed {
		t.Fatal("expected merge to report changed")
	}

	var doc map[string]interface{}
	if err := json.Unmarshal(merged, &doc); err != nil {
		t.Fatalf("merged JSON invalid: %v", err)
	}
	if doc["keep"] != "yes" || doc["name"] != "dotx" {
		t.Fatalf("top-level fields not merged: %#v", doc)
	}
	permissions := doc["permissions"].(map[string]interface{})
	if permissions["read"] != true || permissions["write"] != false {
		t.Fatalf("nested fields not merged: %#v", permissions)
	}

	roundTrip, changed, err := MergeJSON(merged, source)
	if err != nil {
		t.Fatalf("MergeJSON() second pass error = %v", err)
	}
	if changed {
		t.Fatal("expected second merge to be idempotent")
	}
	if string(roundTrip) != string(merged) {
		t.Fatal("expected stable JSON output")
	}
}
