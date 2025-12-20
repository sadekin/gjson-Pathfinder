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

// GeneratePipePath generates a GJSON path using pipe notation (|).
// This is an alternative to dot notation with different semantics after # operations.
func GeneratePipePath(node *Node) string {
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

	return strings.Join(components, "|")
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
