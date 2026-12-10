// Package utils holds the small helpers shared by the app's packages.
package utils

import (
	"encoding/json"
	"strconv"
)

// Quote renders s as a JSON string literal.
func Quote(s string) string {
	data, err := json.Marshal(s)
	if err != nil {
		return strconv.Quote(s)
	}
	return string(data)
}

// DecodeJSON decodes saved state; a value this build cannot read leaves its
// owner at its defaults.
func DecodeJSON(data []byte, into any) bool {
	if len(data) == 0 {
		return false
	}
	return json.Unmarshal(data, into) == nil
}
