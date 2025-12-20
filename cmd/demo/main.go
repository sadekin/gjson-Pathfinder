package main

import (
	"fmt"
	"log"

	"github.com/tidwall/gjson"
	"github.com/tidwall/gjson/pathfinder"
)

func main() {
	// Example 1: Basic usage
	fmt.Println("=== Example 1: Basic Usage ===")
	json1 := `{"name":"Tom","age":37,"active":true}`
	offset1 := 15 // Inside "Tom"

	result1, err := pathfinder.Pick(json1, offset1)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("JSON: %s\n", json1)
	fmt.Printf("Offset: %d (cursor at '%c')\n", offset1, json1[offset1])
	fmt.Printf("Generated path: %s\n", result1.Path)
	fmt.Printf("Valid: %v\n\n", result1.Valid)

	// Example 2: Nested structures
	fmt.Println("=== Example 2: Nested Structures ===")
	json2 := `{"user":{"name":{"first":"Tom","last":"Anderson"},"age":37}}`
	offset2 := 39 // Inside "Anderson"

	result2, err := pathfinder.Pick(json2, offset2)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("JSON: %s\n", json2)
	fmt.Printf("Offset: %d\n", offset2)
	fmt.Printf("Generated path: %s\n", result2.Path)
	value2 := gjson.Get(json2, result2.Path)
	fmt.Printf("Value from GJSON: %s\n\n", value2.String())

	// Example 3: Arrays
	fmt.Println("=== Example 3: Arrays ===")
	json3 := `{"children":["Sara","Alex","Jack"]}`
	offset3 := 22 // Inside "Alex"

	result3, err := pathfinder.Pick(json3, offset3)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("JSON: %s\n", json3)
	fmt.Printf("Offset: %d\n", offset3)
	fmt.Printf("Generated path: %s\n", result3.Path)
	value3 := gjson.Get(json3, result3.Path)
	fmt.Printf("Value from GJSON: %s\n\n", value3.String())

	// Example 4: Special characters (escaping)
	fmt.Println("=== Example 4: Special Characters ===")
	json4 := `{"fav.movie":"Deer Hunter","user@email":"test@example.com"}`
	offset4 := 21 // Inside "Deer Hunter"

	result4, err := pathfinder.Pick(json4, offset4)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("JSON: %s\n", json4)
	fmt.Printf("Offset: %d\n", offset4)
	fmt.Printf("Generated path: %s\n", result4.Path)
	fmt.Printf("Note: The dot in 'fav.movie' is escaped as 'fav\\.movie'\n")
	value4 := gjson.Get(json4, result4.Path)
	fmt.Printf("Value from GJSON: %s\n\n", value4.String())

	// Example 5: Path alternatives
	fmt.Println("=== Example 5: Path Alternatives ===")
	json5 := `{"friends":[{"first":"Dale","last":"Murphy","age":44}]}`
	offset5 := 27 // Inside "Dale"

	opts := pathfinder.DefaultOptions()
	result5, err := pathfinder.PickWithOptions(json5, offset5, opts)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("JSON: %s\n", json5)
	fmt.Printf("Offset: %d\n", offset5)
	fmt.Printf("Primary path: %s\n", result5.Path)
	fmt.Println("Alternatives:")
	for _, alt := range result5.Alternatives {
		fmt.Printf("  - %s: %s\n", alt.Description, alt.Path)
	}
	fmt.Println()

	// Example 6: Start web server
	fmt.Println("=== Example 6: Web UI Demo ===")
	fmt.Println("To start the interactive web demo, uncomment the following line:")
	fmt.Println("// pathfinder.RunServer()")
	fmt.Println("Then open http://localhost:8080/ui/ in your browser")
}
