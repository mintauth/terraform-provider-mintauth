package client

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// flexInt64 accepts both JSON numbers and protojson-encoded int64 values,
// which are transmitted as decimal strings.
type flexInt64 int64

func (v *flexInt64) UnmarshalJSON(data []byte) error {
	raw := strings.TrimSpace(string(data))
	if raw == "" || raw == "null" {
		*v = 0
		return nil
	}
	if raw[0] == '"' {
		var quoted string
		if err := json.Unmarshal(data, &quoted); err != nil {
			return fmt.Errorf("decode quoted int64: %w", err)
		}
		raw = strings.TrimSpace(quoted)
		if raw == "" {
			*v = 0
			return nil
		}
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return fmt.Errorf("decode int64: %w", err)
	}
	*v = flexInt64(n)
	return nil
}

func flexInt64ToPtr(value *flexInt64) *int64 {
	if value == nil {
		return nil
	}
	n := int64(*value)
	return &n
}
