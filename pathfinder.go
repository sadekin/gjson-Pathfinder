// Package pathfinder generates valid GJSON paths from character offsets in raw JSON text.
// This enables click-to-path functionality for UIs and tools.
package pathfinder

import (
	"errors"
	"fmt"

	"github.com/tidwall/gjson"
)

// NodeType represents the type of a JSON node
type NodeType int

const (
	// NodeObject represents a JSON object
	NodeObject NodeType = iota
	// NodeArray represents a JSON array
	NodeArray
	// NodeString represents a JSON string value
	NodeString
	// NodeNumber represents a JSON number value
	NodeNumber
	// NodeBoolean represents a JSON boolean value (true/false)
	NodeBoolean
	// NodeNull represents a JSON null value
	NodeNull
)

// String returns the string representation of NodeType
func (t NodeType) String() string {
	switch t {
	case NodeObject:
		return "Object"
	case NodeArray:
		return "Array"
	case NodeString:
		return "String"
	case NodeNumber:
		return "Number"
	case NodeBoolean:
		return "Boolean"
	case NodeNull:
		return "Null"
	default:
		return "Unknown"
	}
}

// Node represents a single element in the JSON tree with position tracking
type Node struct {
	// Type of JSON element
	Type NodeType

	// Position information (byte offsets in original JSON)
	KeyStart   int // Start of key (objects only, -1 for array elements)
	KeyEnd     int // End of key (objects only, -1 for array elements)
	ValueStart int // Start of value (includes quotes for strings)
	ValueEnd   int // End of value (includes closing bracket/brace)

	// Tree structure
	Parent   *Node   // Parent node (nil for root)
	Children []*Node // Child nodes (for objects/arrays)

	// Metadata
	KeyName string // Unescaped key name (empty for array elements)
	Index   int    // Array index (-1 for object properties)

	// Original JSON content
	Raw string // Full JSON text (reference, not copy)
}

// Options configures pathfinder behavior
type Options struct {
	// IncludePipeForm includes pipe separators only after array outputs.
	IncludePipeForm bool

	// IncludeQueryTemplates includes query templates for array elements
	// e.g., friends.#(first=="Dale") alongside friends.0
	IncludeQueryTemplates bool

	// MaxPathVariants limits number of alternative paths returned (0 = unlimited)
	MaxPathVariants int

	// PreferArrayQueries uses #(...) over numeric indices when possible
	PreferArrayQueries bool
}

// DefaultOptions returns sensible default options
func DefaultOptions() Options {
	return Options{
		IncludePipeForm:       true,
		IncludeQueryTemplates: true,
		MaxPathVariants:       10,
		PreferArrayQueries:    false,
	}
}

// PathAlternative represents an alternative path representation
type PathAlternative struct {
	Path        string `json:"path"`        // The alternative path
	Description string `json:"description"` // Description of this variant (e.g., "Pipe form", "Query template")
}

// PathResult contains all path variants for a clicked position
type PathResult struct {
	// Primary path (standard dot notation with escaping)
	Path string

	// Node that was hit
	Node *Node

	// Alternative representations
	Alternatives []PathAlternative

	// Validation result
	Valid           bool
	ValidationError error
}

// Common errors
var (
	// ErrInvalidJSON is returned when the JSON is malformed
	ErrInvalidJSON = errors.New("invalid JSON")

	// ErrOffsetOutOfRange is returned when the offset is outside the JSON bounds
	ErrOffsetOutOfRange = errors.New("offset out of range")

	// ErrInvalidOffset is returned when the offset points to invalid location
	ErrInvalidOffset = errors.New("invalid offset")
)

// Find returns GJSON paths for the element at the given offset.
// Uses DefaultOptions for configuration.
func Find(json string, offset int) (*PathResult, error) {
	return FindWithOptions(json, offset, DefaultOptions())
}

// FindWithOptions returns GJSON paths for the element at the given offset
// with custom configuration options.
func FindWithOptions(json string, offset int, opts Options) (*PathResult, error) {
	originalJSON := json
	currentJSON := json
	currentOffset := offset
	var fromStrStack []*Node

	var node *Node
	for {
		root, err := BuildTree(currentJSON)
		if err != nil {
			return nil, err
		}

		node = FindNode(root, currentOffset)
		if node == nil {
			return nil, ErrInvalidOffset
		}

		decoded, innerOffset, ok := decodeJSONStringForOffset(node, currentOffset)
		if !ok {
			break
		}

		fromStrStack = append(fromStrStack, node)
		currentJSON = decoded
		currentOffset = innerOffset
	}

	result := buildPathResult(currentJSON, node, opts)

	for i := len(fromStrStack) - 1; i >= 0; i-- {
		result = wrapFromStrResult(fromStrStack[i], result, opts)
	}

	if len(fromStrStack) > 0 {
		valid, validationErr := validatePath(originalJSON, result.Path, fromStrStack[0].ValueStart)
		result.Valid = valid
		result.ValidationError = validationErr
	}

	return result, nil
}

// validatePath checks if the generated path correctly resolves to the expected position
func validatePath(json string, path string, expectedOffset int) (bool, error) {
	if path == "" {
		// Root path is always valid
		return true, nil
	}

	result := gjson.Get(json, path)
	if !result.Exists() {
		return false, fmt.Errorf("path does not exist")
	}

	// Check if the offset matches (note: gjson.Result.Index may be 0 for calculated values)
	if result.Index > 0 && result.Index != expectedOffset {
		return true, fmt.Errorf("offset mismatch: expected %d, got %d", expectedOffset, result.Index)
	}

	return true, nil
}

func buildPathResult(json string, node *Node, opts Options) *PathResult {
	primaryPath := GeneratePath(node)

	var alternatives []PathAlternative
	seenPaths := map[string]bool{
		primaryPath: true,
	}

	addAlternative := func(alt PathAlternative) {
		if alt.Path == "" {
			return
		}
		if seenPaths[alt.Path] {
			return
		}
		alternatives = append(alternatives, alt)
		seenPaths[alt.Path] = true
	}

	for _, alt := range GenerateGeneralizedPaths(node) {
		addAlternative(alt)
	}

	if opts.IncludePipeForm {
		addAlternative(PathAlternative{
			Path:        GeneratePipePath(node),
			Description: "Pipe form",
		})
	}

	if opts.IncludeQueryTemplates {
		for _, qp := range GenerateQueryPath(node) {
			addAlternative(PathAlternative{
				Path:        qp,
				Description: "Query template",
			})
		}
	}

	if opts.MaxPathVariants > 0 && len(alternatives) > opts.MaxPathVariants {
		alternatives = alternatives[:opts.MaxPathVariants]
	}

	valid, validationErr := validatePath(json, primaryPath, node.ValueStart)

	return &PathResult{
		Path:            primaryPath,
		Node:            node,
		Alternatives:    alternatives,
		Valid:           valid,
		ValidationError: validationErr,
	}
}

func wrapFromStrResult(outerNode *Node, inner *PathResult, opts Options) *PathResult {
	basePath := GeneratePath(outerNode)
	baseFromStr := joinPathParts(basePath, "@fromstr")
	combinedPath := joinPathParts(baseFromStr, inner.Path)

	var alternatives []PathAlternative
	seenPaths := map[string]bool{
		combinedPath: true,
	}

	addAlternative := func(alt PathAlternative) {
		if alt.Path == "" {
			return
		}
		if seenPaths[alt.Path] {
			return
		}
		alternatives = append(alternatives, alt)
		seenPaths[alt.Path] = true
	}

	for _, alt := range inner.Alternatives {
		addAlternative(PathAlternative{
			Path:        joinPathParts(baseFromStr, alt.Path),
			Description: alt.Description,
		})
	}

	for _, alt := range GenerateGeneralizedPaths(outerNode) {
		addAlternative(PathAlternative{
			Path:        joinPathParts(alt.Path, "@fromstr", inner.Path),
			Description: alt.Description,
		})
	}

	if opts.IncludePipeForm {
		addAlternative(PathAlternative{
			Path:        joinPathParts(GeneratePipePath(outerNode), "@fromstr", inner.Path),
			Description: "Pipe form",
		})
	}

	if opts.IncludeQueryTemplates {
		for _, qp := range GenerateQueryPath(outerNode) {
			addAlternative(PathAlternative{
				Path:        joinPathParts(qp, "@fromstr", inner.Path),
				Description: "Query template",
			})
		}
	}

	if opts.MaxPathVariants > 0 && len(alternatives) > opts.MaxPathVariants {
		alternatives = alternatives[:opts.MaxPathVariants]
	}

	return &PathResult{
		Path:         combinedPath,
		Node:         outerNode,
		Alternatives: alternatives,
		Valid:        inner.Valid,
		ValidationError: inner.ValidationError,
	}
}
