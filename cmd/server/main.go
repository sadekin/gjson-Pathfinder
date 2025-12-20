package main

import (
	"fmt"
	"log"

	"github.com/tidwall/gjson/pathfinder"
)

func main() {
	fmt.Println("╔════════════════════════════════════════════════════════════════╗")
	fmt.Println("║           GJSON Pathfinder - Interactive Web Demo             ║")
	fmt.Println("╚════════════════════════════════════════════════════════════════╝")
	fmt.Println()
	fmt.Println("Starting server on http://localhost:8080")
	fmt.Println("Open http://localhost:8080/ui/ in your browser")
	fmt.Println()
	fmt.Println("Features:")
	fmt.Println("  • Click anywhere in JSON to generate GJSON paths")
	fmt.Println("  • Copy paths to clipboard")
	fmt.Println("  • Test paths with GJSON")
	fmt.Println("  • Toggle pipe form and query template generation")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop the server")
	fmt.Println("────────────────────────────────────────────────────────────────")
	fmt.Println()

	if err := pathfinder.ServeHTTP("localhost:8080"); err != nil {
		log.Fatal(err)
	}
}
