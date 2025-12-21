package pathfinder_test

import (
	"fmt"
	"log"
	"strings"

	"github.com/tidwall/gjson"
	"github.com/sadekin/gjson-Pathfinder"
)

// Example demonstrates basic usage of Pathfinder
func Example() {
	json := `{"name":"Tom","age":37,"active":true}`

	// Click on "Tom" (inside the value)
	offset := strings.Index(json, "Tom")
	result, err := pathfinder.Find(json, offset)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Path:", result.Path)
	fmt.Println("Valid:", result.Valid)

	// Verify the path works with gjson
	value := gjson.Get(json, result.Path)
	fmt.Println("Value:", value.String())

	// Output:
	// Path: name
	// Valid: true
	// Value: Tom
}

// Example_nested demonstrates path generation for nested structures
func Example_nested() {
	json := `{"user":{"name":{"first":"Tom","last":"Anderson"},"age":37}}`

	// Click on "Anderson" (offset around 39)
	offset := 39
	result, err := pathfinder.Find(json, offset)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Path:", result.Path)

	// Verify with gjson
	value := gjson.Get(json, result.Path)
	fmt.Println("Value:", value.String())

	// Output:
	// Path: user.name.last
	// Value: Anderson
}

// Example_array demonstrates path generation for array elements
func Example_array() {
	json := `{"children":["Sara","Alex","Jack"]}`

	// Click on "Alex" (offset 22)
	offset := 22
	result, err := pathfinder.Find(json, offset)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Path:", result.Path)

	// Verify with gjson
	value := gjson.Get(json, result.Path)
	fmt.Println("Value:", value.String())

	// Output:
	// Path: children.1
	// Value: Alex
}

// Example_specialCharacters demonstrates handling of special characters in keys
func Example_specialCharacters() {
	json := `{"fav.movie":"Deer Hunter","user@email":"test@example.com"}`

	// Click on "Deer Hunter" (offset around 21)
	offset := 21
	result, err := pathfinder.Find(json, offset)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Path:", result.Path)

	// The path properly escapes the dot in the key name
	value := gjson.Get(json, result.Path)
	fmt.Println("Value:", value.String())

	// Output:
	// Path: fav\.movie
	// Value: Deer Hunter
}

// Example_withOptions demonstrates using custom options
func Example_withOptions() {
	json := `{"friends":[{"first":"Dale","last":"Murphy","age":44}]}`

	// Click on "Dale" (position of 'D' in "Dale")
	offset := strings.Index(json, "Dale")

	opts := pathfinder.Options{
		IncludePipeForm:       true,
		IncludeQueryTemplates: true,
		MaxPathVariants:       5,
		PreferArrayQueries:    false,
	}

	result, err := pathfinder.FindWithOptions(json, offset, opts)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Primary path:", result.Path)
	fmt.Println("Alternatives:")
	for _, alt := range result.Alternatives {
		fmt.Printf("  %s: %s\n", alt.Description, alt.Path)
	}

	// Output:
	// Primary path: friends.0.first
	// Alternatives:
	//   Generalized: Last `first`: friends.@reverse.0.first
	//   Generalized: All `first` values: friends.#.first
	//   Generalized: Last matching `first=="Dale"`: friends.#(first=="Dale")#|@reverse|0.first
	//   Generalized: Last matching `last=="Murphy"`: friends.#(last=="Murphy")#|@reverse|0.first
	//   Pipe form: friends|0.first
}

// Example_buildTree demonstrates using the lower-level tree API
func Example_buildTree() {
	json := `{"name":"Tom","age":37}`

	// Build the position-aware tree
	root, err := pathfinder.BuildTree(json)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Root type:", root.Type)
	fmt.Println("Children:", len(root.Children))

	// Access first child
	fmt.Println("First child key:", root.Children[0].KeyName)
	fmt.Println("First child type:", root.Children[0].Type)

	// Output:
	// Root type: Object
	// Children: 2
	// First child key: name
	// First child type: String
}

// Example_findNode demonstrates finding nodes by offset
func Example_findNode() {
	json := `{"name":"Tom"}`

	root, err := pathfinder.BuildTree(json)
	if err != nil {
		log.Fatal(err)
	}

	// Find node at offset 9 (inside "Tom")
	node := pathfinder.FindNode(root, 9)
	if node != nil {
		fmt.Println("Found node type:", node.Type)
		fmt.Println("Key name:", node.KeyName)
	}

	// Output:
	// Found node type: String
	// Key name: name
}
