package awssmithy

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

var smithyPreludeShapes = map[string]bool{
	"smithy.api#Unit":             true,
	"smithy.api#Blob":             true,
	"smithy.api#PrimitiveBlob":    true,
	"smithy.api#Boolean":          true,
	"smithy.api#PrimitiveBoolean": true,
	"smithy.api#Byte":             true,
	"smithy.api#PrimitiveByte":    true,
	"smithy.api#Short":            true,
	"smithy.api#PrimitiveShort":   true,
	"smithy.api#Integer":          true,
	"smithy.api#PrimitiveInteger": true,
	"smithy.api#Long":             true,
	"smithy.api#PrimitiveLong":    true,
	"smithy.api#Float":            true,
	"smithy.api#PrimitiveFloat":   true,
	"smithy.api#Double":           true,
	"smithy.api#PrimitiveDouble":  true,
	"smithy.api#BigInteger":       true,
	"smithy.api#BigDecimal":       true,
	"smithy.api#String":           true,
	"smithy.api#Timestamp":        true,
	"smithy.api#Document":         true,
}

func isPreludeShape(id string) bool {
	return smithyPreludeShapes[id]
}

func splitSmithyURI(uri string) (string, map[string]string, []string) {
	uri = strings.TrimSpace(uri)
	if uri == "" {
		uri = "/"
	}
	path := uri
	query := ""
	if idx := strings.Index(uri, "?"); idx >= 0 {
		path = uri[:idx]
		query = uri[idx+1:]
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	var greedy []string
	path = regexp.MustCompile(`\{([^}/{}+]+)\+\}`).ReplaceAllStringFunc(path, func(label string) string {
		name := strings.TrimSuffix(strings.TrimPrefix(label, "{"), "+}")
		greedy = append(greedy, name)
		return "{" + name + "}"
	})
	literals := map[string]string{}
	for _, part := range strings.Split(query, "&") {
		if part == "" {
			continue
		}
		name, value, _ := strings.Cut(part, "=")
		if name != "" {
			literals[name] = value
		}
	}
	if len(literals) == 0 {
		literals = nil
	}
	return path, literals, greedy
}

func operationPathKey(path string, queryLiterals map[string]string) string {
	if len(queryLiterals) == 0 {
		return path
	}
	parts := make([]string, 0, len(queryLiterals))
	for _, name := range sortedKeysStringMap(queryLiterals) {
		if queryLiterals[name] == "" {
			parts = append(parts, name)
			continue
		}
		parts = append(parts, name+"="+queryLiterals[name])
	}
	return path + "?" + strings.Join(parts, "&")
}

func pathLabels(path string) []string {
	matches := regexp.MustCompile(`\{([^{}]+)\}`).FindAllStringSubmatch(path, -1)
	out := make([]string, 0, len(matches))
	for _, match := range matches {
		if len(match) > 1 {
			out = append(out, match[1])
		}
	}
	return out
}

func sortedKeysStringMap(m map[string]string) []string {
	if len(m) == 0 {
		return nil
	}
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func traits(shape map[string]any) map[string]any {
	return mapValueOrNil(shape["traits"])
}

func hasTrait(shape map[string]any, name string) bool {
	_, ok := traits(shape)[name]
	return ok
}

func smithyDocumentation(shape map[string]any) string {
	return cleanDocumentation(stringValue(traits(shape)["smithy.api#documentation"]))
}

func cleanDocumentation(s string) string {
	s = strings.ReplaceAll(s, "\n", " ")
	s = regexp.MustCompile(`<[^>]+>`).ReplaceAllString(s, " ")
	s = regexp.MustCompile(`\s+`).ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

func requiredMapField(root map[string]any, field, context string) (map[string]any, bool, error) {
	value, ok := root[field]
	if !ok {
		return nil, false, nil
	}
	m, ok := value.(map[string]any)
	if !ok {
		return nil, false, fmt.Errorf("%s field %q must be an object", context, field)
	}
	return m, true, nil
}

func optionalMapField(root map[string]any, field, context string) (map[string]any, error) {
	value, ok := root[field]
	if !ok {
		return nil, nil
	}
	m, ok := value.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("%s field %q must be an object", context, field)
	}
	return m, nil
}

func mapValueOrNil(v any) map[string]any {
	switch t := v.(type) {
	case map[string]any:
		return t
	default:
		return nil
	}
}

func sliceValueOrNil(v any) []any {
	switch t := v.(type) {
	case []any:
		return t
	default:
		return nil
	}
}

func stringValue(v any) string {
	switch t := v.(type) {
	case string:
		return strings.TrimSpace(t)
	default:
		return ""
	}
}

func intValue(v any, fallback int) int {
	switch t := v.(type) {
	case float64:
		return int(t)
	case int:
		return t
	default:
		return fallback
	}
}

func targetValue(v any) string {
	m := mapValueOrNil(v)
	return stringValue(m["target"])
}

func sortedKeys(m map[string]any) []string {
	if len(m) == 0 {
		return nil
	}
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func localName(id string) string {
	if idx := strings.LastIndex(id, "#"); idx >= 0 {
		id = id[idx+1:]
	}
	if idx := strings.LastIndex(id, "$"); idx >= 0 {
		id = id[idx+1:]
	}
	return id
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
