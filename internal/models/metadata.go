package models

import (
	"bytes"
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// Metadata is a free-form JSON object owned by consumer apps. custapi only
// requires it to be an object and keeps each value verbatim, so numbers and
// nested structures round-trip without being reinterpreted.
type Metadata map[string]json.RawMessage //	@name	Metadata

func (m Metadata) Value() (driver.Value, error) {
	if m == nil {
		return "{}", nil
	}
	b, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

func (m *Metadata) Scan(src any) error {
	var b []byte
	switch v := src.(type) {
	case nil:
		*m = Metadata{}
		return nil
	case []byte:
		b = v
	case string:
		b = []byte(v)
	default:
		return fmt.Errorf("unsupported metadata type %T", src)
	}
	out := Metadata{}
	if err := json.Unmarshal(b, &out); err != nil {
		return err
	}
	*m = out
	return nil
}

// Split separates keys to set from keys to delete (those whose value is JSON null).
func (m Metadata) Split() (set Metadata, del []string) {
	set = Metadata{}
	del = []string{}
	for k, v := range m {
		if bytes.Equal(bytes.TrimSpace(v), []byte("null")) {
			del = append(del, k)
		} else {
			set[k] = v
		}
	}
	return set, del
}
