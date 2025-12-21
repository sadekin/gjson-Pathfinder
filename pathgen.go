package pathfinder

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/tidwall/gjson"
)

// GeneratePath generates a GJSON path for the given node using dot notation.
// Keys are properly escaped using gjson.Escape().
func GeneratePath(node *Node) string {
	if node == nil || node.Parent == nil {
		return ""
	}

	var components []string

	current := node
	for current.Parent != nil {
		var component string

		if current.Index != -1 {
			// Array element - use numeric index
			component = strconv.Itoa(current.Index)
		} else {
			// Object property - escape the key name
			component = gjson.Escape(current.KeyName)
		}

		components = append([]string{component}, components...)
		current = current.Parent
	}

	return strings.Join(components, ".")
}

// GeneratePipePath generates a GJSON path using pipe notation (|) only when
// the parent output is an array. Otherwise it uses dot notation.
// This avoids pipe where it doesn't change semantics.
func GeneratePipePath(node *Node) string {
	if node == nil || node.Parent == nil {
		return ""
	}

	type pathPart struct {
		component     string
		parentIsArray bool
	}

	var parts []pathPart
	current := node
	for current.Parent != nil {
		var component string

		if current.Index != -1 {
			// Array element - use numeric index
			component = strconv.Itoa(current.Index)
		} else {
			// Object property - escape the key name
			component = gjson.Escape(current.KeyName)
		}

		parts = append([]pathPart{{
			component:     component,
			parentIsArray: current.Parent.Type == NodeArray,
		}}, parts...)
		current = current.Parent
	}

	if len(parts) == 0 {
		return ""
	}

	path := parts[0].component
	for i := 1; i < len(parts); i++ {
		separator := "."
		if parts[i].parentIsArray {
			separator = "|"
		}
		path += separator + parts[i].component
	}

	return path
}

// GenerateQueryPath generates query template paths for array elements.
// For array elements containing objects, it creates paths like:
// friends.#(first=="Dale").first instead of friends.0.first
// Returns multiple query variants for different identifying keys.
func GenerateQueryPath(node *Node) []string {
	if node == nil {
		return nil
	}

	// Find the nearest ancestor that's an array element containing an object
	var arrayElement *Node
	var pathSuffix []string

	current := node
	for current != nil {
		if current.Index != -1 && current.Type == NodeObject {
			// Found an object that's an array element
			arrayElement = current
			break
		}
		// Add this component to the path suffix
		if current.Index != -1 {
			pathSuffix = append([]string{strconv.Itoa(current.Index)}, pathSuffix...)
		} else if current.KeyName != "" {
			pathSuffix = append([]string{gjson.Escape(current.KeyName)}, pathSuffix...)
		}
		current = current.Parent
	}

	if arrayElement == nil || len(arrayElement.Children) == 0 {
		// No object in array found
		return nil
	}

	// Get the base path to the parent array
	var basePath string
	if arrayElement.Parent != nil && arrayElement.Parent.Parent != nil {
		basePath = GeneratePath(arrayElement.Parent)
	} else {
		// Parent is root array
		basePath = ""
	}

	var queries []string

	// Generate query variants for each string or number property
	for _, child := range arrayElement.Children {
		var query string
		var suffix string
		if len(pathSuffix) > 0 {
			suffix = "." + strings.Join(pathSuffix, ".")
		}

		switch child.Type {
		case NodeString:
			// Extract the string value
			value := extractStringValue(child)
			if value != "" {
				key := gjson.Escape(child.KeyName)
				if basePath != "" {
					query = fmt.Sprintf("%s.#(%s==%q)%s", basePath, key, value, suffix)
				} else {
					query = fmt.Sprintf("#(%s==%q)%s", key, value, suffix)
				}
				queries = append(queries, query)
			}

		case NodeNumber:
			// Extract the number value
			value := arrayElement.Raw[child.ValueStart:child.ValueEnd]
			key := gjson.Escape(child.KeyName)
			if basePath != "" {
				query = fmt.Sprintf("%s.#(%s==%s)%s", basePath, key, value, suffix)
			} else {
				query = fmt.Sprintf("#(%s==%s)%s", key, value, suffix)
			}
			queries = append(queries, query)

		case NodeBoolean:
			// Extract boolean value
			value := arrayElement.Raw[child.ValueStart:child.ValueEnd]
			key := gjson.Escape(child.KeyName)
			if basePath != "" {
				query = fmt.Sprintf("%s.#(%s==%s)%s", basePath, key, value, suffix)
			} else {
				query = fmt.Sprintf("#(%s==%s)%s", key, value, suffix)
			}
			queries = append(queries, query)
		}
	}

	return queries
}

// GenerateGeneralizedPaths returns generalized path variants for array elements.
// These are intended to be more stable than index-based paths.
func GenerateGeneralizedPaths(node *Node) []PathAlternative {
	var alternatives []PathAlternative
	seen := make(map[string]bool)
	maxAlternatives := 4

	arrayElement := nearestArrayElement(node)
	if arrayElement != nil && isLastArrayElement(arrayElement) {
		basePath := arrayBasePath(arrayElement)
		suffix := buildSuffix(node, arrayElement)
		labelName := labelNameForNode(node, arrayElement, suffix)
		labelName = clampLabel(labelName, 32)
		lastElementPath := joinPathParts(basePath, "@reverse", "0", suffix)
		if lastElementPath != "" && !seen[lastElementPath] {
			alternatives = append(alternatives, PathAlternative{
				Path:        lastElementPath,
				Description: fmt.Sprintf("Generalized: Last %s", wrapLabelCode(labelName)),
			})
			seen[lastElementPath] = true
		}
	}

	objectElement := nearestObjectArrayElement(node)
	if objectElement != nil {
		basePath := arrayBasePath(objectElement)
		suffix := buildSuffix(node, objectElement)
		if suffix != "" {
			allValuesPath := joinPathParts(basePath, "#", suffix)
			if allValuesPath != "" && !seen[allValuesPath] {
				label := labelNameForNode(node, objectElement, suffix)
				label = clampLabel(label, 32)
				alternatives = append(alternatives, PathAlternative{
					Path:        allValuesPath,
					Description: fmt.Sprintf("Generalized: All %s values", wrapLabelCode(label)),
				})
				seen[allValuesPath] = true
			}
		}
		for _, candidate := range generalizedQueryCandidates(objectElement) {
			if !isLastMatchingCandidate(objectElement, candidate) {
				continue
			}
			query := fmt.Sprintf("#(%s==%s)#", candidate.keyEsc, candidate.valueExpr)
			suffixWithLast := joinPathParts("@reverse", "0", suffix)
			path := joinQueryPath(basePath, query, suffixWithLast)
			if path == "" || seen[path] {
				continue
			}
			expr := fmt.Sprintf("%s==%s", candidate.keyRaw, candidate.valueLabel)
			alternatives = append(alternatives, PathAlternative{
				Path:        path,
				Description: fmt.Sprintf("Generalized: Last matching %s", wrapLabelCode(expr)),
			})
			seen[path] = true
			if len(alternatives) >= maxAlternatives {
				break
			}
		}
	}

	return alternatives
}

type queryCandidate struct {
	keyRaw    string
	keyEsc    string
	valueExpr string
	valueLabel string
}

func generalizedQueryCandidates(arrayElement *Node) []queryCandidate {
	if arrayElement == nil || arrayElement.Type != NodeObject {
		return nil
	}

	preferredKeys := []string{
		"role", "type", "kind", "status", "category",
		"name", "title", "slug",
		"id", "uuid", "uid", "key",
	}
	skipFallbackKeys := map[string]bool{
		"content":    true,
		"message":    true,
		"text":       true,
		"body":       true,
		"prompt":     true,
		"completion": true,
	}

	preferred := make(map[string]queryCandidate)
	var fallback []queryCandidate

	for _, child := range arrayElement.Children {
		if child.KeyName == "" {
			continue
		}

		valueExpr, valueLabel, ok := queryValueForNode(child)
		if !ok {
			continue
		}

		candidate := queryCandidate{
			keyRaw:     child.KeyName,
			keyEsc:     gjson.Escape(child.KeyName),
			valueExpr:  valueExpr,
			valueLabel: valueLabel,
		}

		keyLower := strings.ToLower(child.KeyName)
		if containsString(preferredKeys, keyLower) {
			preferred[keyLower] = candidate
			continue
		}

		if skipFallbackKeys[keyLower] {
			continue
		}

		fallback = append(fallback, candidate)
	}

	var ordered []queryCandidate
	for _, key := range preferredKeys {
		if candidate, ok := preferred[key]; ok {
			ordered = append(ordered, candidate)
		}
	}

	if len(ordered) == 0 {
		for _, candidate := range fallback {
			ordered = append(ordered, candidate)
		}
	}

	maxCandidates := 2
	if len(ordered) > maxCandidates {
		ordered = ordered[:maxCandidates]
	}

	return ordered
}

func queryValueForNode(node *Node) (string, string, bool) {
	switch node.Type {
	case NodeString:
		value := extractStringValue(node)
		if value == "" {
			return "", "", false
		}
		label := strconv.Quote(value)
		label = clampLabel(label, 28)
		return strconv.Quote(value), label, true
	case NodeNumber, NodeBoolean:
		if node.ValueStart < 0 || node.ValueEnd > len(node.Raw) || node.ValueEnd <= node.ValueStart {
			return "", "", false
		}
		value := strings.TrimSpace(node.Raw[node.ValueStart:node.ValueEnd])
		if value == "" {
			return "", "", false
		}
		label := clampLabel(value, 28)
		return value, label, true
	default:
		return "", "", false
	}
}

func clampLabel(label string, maxLen int) string {
	if maxLen <= 0 || len(label) <= maxLen {
		return label
	}
	return label[:maxLen] + "..."
}

func wrapLabelCode(text string) string {
	if text == "" {
		return text
	}
	escaped := strings.ReplaceAll(text, "`", "\\`")
	return "`" + escaped + "`"
}

func labelNameForNode(node *Node, arrayElement *Node, suffix string) string {
	if node != nil && node.KeyName != "" {
		return node.KeyName
	}
	if suffix != "" {
		segments := splitPathSegments(suffix)
		if len(segments) > 0 {
			last := segments[len(segments)-1]
			if last != "" && !segmentIsIndex(last) {
				return last
			}
		}
	}
	if arrayElement != nil && arrayElement.Parent != nil && arrayElement.Parent.KeyName != "" {
		return arrayElement.Parent.KeyName
	}
	return "value"
}

func containsString(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

func nearestArrayElement(node *Node) *Node {
	current := node
	for current != nil {
		if current.Index != -1 {
			return current
		}
		current = current.Parent
	}
	return nil
}

func nearestObjectArrayElement(node *Node) *Node {
	current := node
	for current != nil {
		if current.Index != -1 && current.Type == NodeObject {
			return current
		}
		current = current.Parent
	}
	return nil
}

func isLastArrayElement(element *Node) bool {
	if element == nil || element.Parent == nil {
		return false
	}
	if element.Index < 0 {
		return false
	}
	if element.Parent.Type != NodeArray {
		return false
	}
	return element.Index == len(element.Parent.Children)-1
}

func isLastMatchingCandidate(arrayElement *Node, candidate queryCandidate) bool {
	if arrayElement == nil || arrayElement.Parent == nil {
		return false
	}
	if arrayElement.Index < 0 {
		return false
	}
	if arrayElement.Parent.Type != NodeArray {
		return false
	}

	for _, sibling := range arrayElement.Parent.Children {
		if sibling.Index <= arrayElement.Index {
			continue
		}
		if sibling.Type != NodeObject {
			continue
		}
		for _, child := range sibling.Children {
			if child.KeyName != candidate.keyRaw {
				continue
			}
			valueExpr, _, ok := queryValueForNode(child)
			if ok && valueExpr == candidate.valueExpr {
				return false
			}
		}
	}

	return true
}

func arrayBasePath(arrayElement *Node) string {
	if arrayElement == nil || arrayElement.Parent == nil {
		return ""
	}
	if arrayElement.Parent.Parent == nil {
		return ""
	}
	return GeneratePath(arrayElement.Parent)
}

func buildSuffix(node *Node, stop *Node) string {
	if node == nil || stop == nil {
		return ""
	}

	var parts []string
	current := node
	for current != nil && current != stop {
		var component string
		if current.Index != -1 {
			component = strconv.Itoa(current.Index)
		} else if current.KeyName != "" {
			component = gjson.Escape(current.KeyName)
		}

		if component != "" {
			parts = append([]string{component}, parts...)
		}

		current = current.Parent
	}

	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, ".")
}

func joinPathParts(parts ...string) string {
	var cleaned []string
	for _, part := range parts {
		if part == "" {
			continue
		}
		cleaned = append(cleaned, part)
	}
	if len(cleaned) == 0 {
		return ""
	}
	return strings.Join(cleaned, ".")
}

func joinQueryPath(basePath string, querySegment string, suffix string) string {
	if querySegment == "" {
		return joinPathParts(basePath, suffix)
	}

	path := querySegment
	if basePath != "" {
		path = basePath + "." + querySegment
	}

	trimmedSuffix := strings.TrimPrefix(suffix, ".")
	if trimmedSuffix == "" {
		return path
	}

	segments := splitPathSegments(trimmedSuffix)
	if len(segments) == 0 {
		return path
	}

	currentIsArray := querySegmentReturnsArray(querySegment)
	for _, segment := range segments {
		separator := "."
		if currentIsArray && segmentRequiresPipe(segment) {
			separator = "|"
		}
		path += separator + segment

		switch {
		case segmentIsIndex(segment), segmentIsCount(segment):
			currentIsArray = false
		case strings.HasPrefix(segment, "@"):
			// Modifiers preserve array-ness when applied to arrays.
		default:
			if !currentIsArray {
				currentIsArray = false
			}
		}
	}

	return path
}

func querySegmentReturnsArray(querySegment string) bool {
	trimmed := strings.TrimSpace(querySegment)
	return strings.HasSuffix(trimmed, "#")
}

func splitPathSegments(path string) []string {
	if path == "" {
		return nil
	}

	var parts []string
	var current strings.Builder
	escaped := false

	for i := 0; i < len(path); i++ {
		ch := path[i]
		if escaped {
			current.WriteByte(ch)
			escaped = false
			continue
		}
		if ch == '\\' {
			escaped = true
			current.WriteByte(ch)
			continue
		}
		if ch == '.' {
			parts = append(parts, current.String())
			current.Reset()
			continue
		}
		current.WriteByte(ch)
	}

	if escaped {
		// Preserve trailing backslash as a literal.
	}

	parts = append(parts, current.String())
	return parts
}

func segmentRequiresPipe(segment string) bool {
	if segment == "" {
		return false
	}
	if segmentIsCount(segment) || segmentIsIndex(segment) {
		return true
	}
	return strings.HasPrefix(segment, "@")
}

func segmentIsIndex(segment string) bool {
	for i := 0; i < len(segment); i++ {
		if segment[i] < '0' || segment[i] > '9' {
			return false
		}
	}
	return segment != ""
}

func segmentIsCount(segment string) bool {
	return segment == "#"
}

// extractStringValue extracts the unescaped string value from a string node
func extractStringValue(node *Node) string {
	if node.Type != NodeString {
		return ""
	}

	// The value includes quotes, so we need to extract and unescape it
	raw := node.Raw[node.ValueStart:node.ValueEnd]
	if len(raw) < 2 {
		return ""
	}

	// Remove quotes
	raw = raw[1 : len(raw)-1]

	// Simple unescape (handle common cases)
	// For a more complete implementation, we'd reuse the scanString logic
	result := strings.Builder{}
	i := 0
	for i < len(raw) {
		if raw[i] == '\\' && i+1 < len(raw) {
			i++
			switch raw[i] {
			case '"', '\\', '/':
				result.WriteByte(raw[i])
			case 'b':
				result.WriteByte('\b')
			case 'f':
				result.WriteByte('\f')
			case 'n':
				result.WriteByte('\n')
			case 'r':
				result.WriteByte('\r')
			case 't':
				result.WriteByte('\t')
			default:
				// For simplicity, skip complex escapes like \uXXXX
				result.WriteByte(raw[i])
			}
		} else {
			result.WriteByte(raw[i])
		}
		i++
	}

	return result.String()
}
