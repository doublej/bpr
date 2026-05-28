package render

import "encoding/json"

// project trims each emitted object to the requested fields via a JSON round
// trip, so any domain type can be field-projected without reflection. An empty
// field list returns the value unchanged.
func project(v any, fields []string) any {
	if len(fields) == 0 {
		return v
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return v
	}
	var decoded any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return v
	}
	keep := make(map[string]bool, len(fields))
	for _, f := range fields {
		keep[f] = true
	}
	return filterFields(decoded, keep)
}

func filterFields(v any, keep map[string]bool) any {
	switch t := v.(type) {
	case []any:
		for i := range t {
			t[i] = filterFields(t[i], keep)
		}
		return t
	case map[string]any:
		out := make(map[string]any, len(keep))
		for k, val := range t {
			if keep[k] {
				out[k] = val
			}
		}
		return out
	default:
		return v
	}
}
