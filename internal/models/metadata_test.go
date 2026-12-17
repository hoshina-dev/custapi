package models

import (
	"encoding/json"
	"sort"
	"testing"
)

func TestMetadataValue(t *testing.T) {
	v, err := Metadata(nil).Value()
	if err != nil || v != "{}" {
		t.Fatalf("nil metadata: got %v, %v", v, err)
	}

	v, err = Metadata{"theme": json.RawMessage(`"dark"`)}.Value()
	if err != nil || v != `{"theme":"dark"}` {
		t.Fatalf("got %v, %v", v, err)
	}
}

func TestMetadataScan(t *testing.T) {
	var m Metadata
	if err := m.Scan([]byte(`{"big":12345678901234567890,"nested":{"a":[1,2]}}`)); err != nil {
		t.Fatal(err)
	}
	if string(m["big"]) != "12345678901234567890" || string(m["nested"]) != `{"a":[1,2]}` {
		t.Fatalf("values not kept verbatim: %v", m)
	}

	if err := m.Scan(nil); err != nil || m == nil || len(m) != 0 {
		t.Fatalf("nil scan: got %v, %v", m, err)
	}
	if err := m.Scan(`[1]`); err == nil {
		t.Fatal("expected error for non-object JSON")
	}
	if err := m.Scan(42); err == nil {
		t.Fatal("expected error for unsupported source type")
	}
}

func TestMetadataSplit(t *testing.T) {
	set, del := Metadata{
		"keep":  json.RawMessage(`1`),
		"drop":  json.RawMessage(`null`),
		"empty": json.RawMessage(`""`),
	}.Split()
	if len(set) != 2 || set["keep"] == nil || set["empty"] == nil {
		t.Fatalf("set: %v", set)
	}
	if len(del) != 1 || del[0] != "drop" {
		t.Fatalf("del: %v", del)
	}

	set, del = Metadata(nil).Split()
	if set == nil || del == nil || len(set) != 0 || len(del) != 0 {
		t.Fatalf("nil split must return empty, non-nil values: %v %v", set, del)
	}
}

func TestUserRequestMetadataMustBeObject(t *testing.T) {
	for _, body := range []string{`{"metadata":"x"}`, `{"metadata":[1]}`, `{"metadata":1}`} {
		var req UpdateUserRequest
		if err := json.Unmarshal([]byte(body), &req); err == nil {
			t.Errorf("%s: expected decode error", body)
		}
	}

	var req UpdateUserRequest
	if err := json.Unmarshal([]byte(`{"metadata":null}`), &req); err != nil || req.Metadata != nil {
		t.Fatalf("null metadata must mean no change: %v, %v", req.Metadata, err)
	}
}

func TestCreateUserRequestDropsNullMetadata(t *testing.T) {
	req := CreateUserRequest{Password: "pw", Metadata: Metadata{
		"a": json.RawMessage(`{"x":true}`),
		"b": json.RawMessage(`null`),
	}}
	user, err := req.ToDomain()
	if err != nil {
		t.Fatal(err)
	}
	keys := make([]string, 0, len(user.Metadata))
	for k := range user.Metadata {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if len(keys) != 1 || keys[0] != "a" {
		t.Fatalf("got keys %v", keys)
	}
}

func TestUserResponseMetadataNeverNull(t *testing.T) {
	b, err := json.Marshal((&User{}).ToResponse())
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]json.RawMessage
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	if string(out["metadata"]) != "{}" {
		t.Fatalf("metadata: %s", out["metadata"])
	}

	b, _ = json.Marshal((&User{Metadata: Metadata{"k": json.RawMessage(`[1,"two"]`)}}).ToDetailResponse())
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	if string(out["metadata"]) != `{"k":[1,"two"]}` {
		t.Fatalf("metadata: %s", out["metadata"])
	}
}
