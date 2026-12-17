package utils

import (
	"encoding/json"
	"strings"
)

// ObjectRewriter mutates a single JSON object in place. Unlike FieldConverter,
// which only ever sees one value, a rewriter may add, drop, rename or merge
// the object's fields.
type ObjectRewriter func(obj map[string]interface{})

// RewriteFields applies an object-level rewriter to the objects selected by
// each rule key.
//
// Unlike ConvertFields, whose key addresses a field, the key of rules addresses
// the object that owns the fields to be rewritten:
//   - Root mode (""): selects the root object.
//   - Path mode: e.g. "meetings" or "meetings.records", where each segment
//     corresponds to a JSON object key and arrays are automatically expanded
//     (every element is rewritten individually).
//
// A path that does not exist is skipped, as is a nil rewriter. Rewrites change
// the payload's shape, so they belong after value conversion and before any
// trimming; see output.WithRewrite for the ordering contract. The original data
// is returned unchanged if it cannot be unmarshalled or the result cannot be
// marshalled. maxDepth only guards against a non-positive budget, since path
// addressing is explicit.
func RewriteFields(data []byte, maxDepth int, rules map[string]ObjectRewriter) []byte {
	if maxDepth <= 0 || len(rules) == 0 {
		return data
	}

	var root interface{}
	if err := json.Unmarshal(data, &root); err != nil {
		return data
	}

	for path, rewrite := range rules {
		if rewrite == nil {
			continue
		}
		var parts []string
		if path != "" {
			parts = strings.Split(path, ".")
		}
		rewriteByPath(root, parts, rewrite)
	}

	updatedData, err := json.Marshal(root)
	if err != nil {
		return data
	}
	return updatedData
}

// rewriteByPath walks the remaining path segments, auto-expanding arrays, and
// runs the rewriter against each object it reaches.
func rewriteByPath(data interface{}, pathParts []string, rewrite ObjectRewriter) {
	switch v := data.(type) {
	case []interface{}:
		// Auto-expand array: continue matching the current path for each element.
		for _, item := range v {
			rewriteByPath(item, pathParts, rewrite)
		}

	case map[string]interface{}:
		if len(pathParts) == 0 {
			// Reached the target object, apply the rewriter.
			rewrite(v)
			return
		}
		// Continue traversing along the path.
		if next, exists := v[pathParts[0]]; exists {
			rewriteByPath(next, pathParts[1:], rewrite)
		}
	}
}
