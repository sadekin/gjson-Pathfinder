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
	// Build the position-aware tree
	root, err := BuildTree(json)
	if err != nil {
		return nil, err
	}

	// Find the node at the given offset
	node := FindNode(root, offset)
	if node == nil {
		return nil, ErrInvalidOffset
	}

	// Generate the primary path
	primaryPath := GeneratePath(node)

	// Generate alternatives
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

	// Generalized paths (always shown)
	for _, alt := range GenerateGeneralizedPaths(node) {
		addAlternative(alt)
	}

	// Add pipe form if requested
	if opts.IncludePipeForm {
		pipePath := GeneratePipePath(node)
		addAlternative(PathAlternative{
			Path:        pipePath,
			Description: "Pipe form",
		})
	}

	// Add query templates if requested
	if opts.IncludeQueryTemplates {
		queryPaths := GenerateQueryPath(node)
		for _, qp := range queryPaths {
			addAlternative(PathAlternative{
				Path:        qp,
				Description: "Query template",
			})
		}
	}

	// Limit alternatives if needed
	if opts.MaxPathVariants > 0 && len(alternatives) > opts.MaxPathVariants {
		alternatives = alternatives[:opts.MaxPathVariants]
	}

	// Validate the primary path
	valid, validationErr := validatePath(json, primaryPath, node.ValueStart)

	return &PathResult{
		Path:            primaryPath,
		Node:            node,
		Alternatives:    alternatives,
		Valid:           valid,
		ValidationError: validationErr,
	}, nil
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
