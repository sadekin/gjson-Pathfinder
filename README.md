# GJSON Pathfinder

Pathfinder is an open-source extension for [GJSON](https://github.com/tidwall/gjson) that generates valid GJSON paths from character offsets in raw JSON text. This project is maintained in its own repository (it is not part of the GJSON library) and ships an interactive web UI plus a Go library you can embed in other tools.

Hosted UI: https://www.gjson-pathfinder.dev/

## Features

- **Position-Aware Parsing**: Builds a complete JSON tree with byte offset tracking for every node
- **Hit Testing**: Find JSON nodes at specific character positions (cursor clicks)
- **Path Generation**: Automatically generate GJSON paths with proper escaping
- **Generalized Suggestions**: Adds stable alternatives for arrays (all values, last matching, etc.)
- **Multiple Path Variants**: Generate dot notation, pipe notation, and query templates
- **Stringified JSON Support**: Click through `@fromstr` layers inside JSON strings
- **Path Validation**: Verify generated paths work with GJSON
- **Web UI Demo**: Interactive demo with playground, syntax highlighting, and themes

## Installation

```bash
go get github.com/sadekin/gjson-Pathfinder
```

## Quick Start

```go
package main

import (
    "fmt"
    "log"

    "github.com/tidwall/gjson"
    "github.com/sadekin/gjson-Pathfinder"
)

func main() {
    json := `{"name":"Tom","age":37,"active":true}`

    // User clicks at position 15 (inside "Tom")
    // Note: offset is a 0-based byte index (UTF-8).
    offset := 15

    result, err := pathfinder.Find(json, offset)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println("Path:", result.Path)  // "name"

    // Verify the path works
    value := gjson.Get(json, result.Path)
    fmt.Println("Value:", value.String())  // "Tom"
}
```

## Usage Examples

### Basic Path Generation

```go
json := `{"name":{"first":"Tom","last":"Anderson"}}`
offset := 24  // Inside "Tom"

result, err := pathfinder.Find(json, offset)
// result.Path == "name.first"
```

### Array Elements

```go
json := `{"children":["Sara","Alex","Jack"]}`
offset := 22  // Inside "Alex"

result, err := pathfinder.Find(json, offset)
// result.Path == "children.1"
```

### Special Characters (Escaping)

```go
json := `{"fav.movie":"Deer Hunter"}`
offset := 21  // Inside "Deer Hunter"

result, err := pathfinder.Find(json, offset)
// result.Path == "fav\.movie" (dot is escaped)

// Verify it works with GJSON
value := gjson.Get(json, result.Path)  // "Deer Hunter"
```

### Path Alternatives

```go
json := `{"friends":[{"first":"Dale","last":"Murphy"}]}`
offset := 27  // Inside "Dale"

opts := pathfinder.DefaultOptions()
result, err := pathfinder.FindWithOptions(json, offset, opts)

// Primary path
fmt.Println(result.Path)  // "friends.0.first"

// Alternatives
for _, alt := range result.Alternatives {
    fmt.Printf("%s: %s\n", alt.Description, alt.Path)
}
// Examples:
//   Generalized: All `first` values: friends.#.first
//   Generalized: Last matching `first=="Dale"`: friends.#(first=="Dale")#|@reverse|0.first
//   Pipe form: friends|0.first
//   Query template: friends.#(first=="Dale").first
//   Query template: friends.#(last=="Murphy").first
```

### Stringified JSON (@fromstr)

```go
json := `{"item":"product","details":"{\"id\":123, \"name\":\"Widget\"}"}`
offset := strings.Index(json, "Widget")

result, err := pathfinder.Find(json, offset)
// result.Path == "details.@fromstr.name"
```

## API Reference

### Main Functions

#### `Find(json string, offset int) (*PathResult, error)`

Generate GJSON paths for the element at the given offset using default options.

- **json**: Raw JSON string
- **offset**: Character offset (0-indexed byte position in UTF-8)
- **Returns**: PathResult with primary path and alternatives

#### `FindWithOptions(json string, offset int, opts Options) (*PathResult, error)`

Generate paths with custom configuration.

```go
type Options struct {
    IncludePipeForm       bool  // Generate pipe separators only after array outputs
    IncludeQueryTemplates bool  // Generate query paths for array elements
    MaxPathVariants       int   // Limit number of alternatives (0=unlimited)
    PreferArrayQueries    bool  // Prefer queries over numeric indices
}
```

### Lower-Level API

#### `BuildTree(json string) (*Node, error)`

Parse JSON into a position-aware tree structure.

#### `FindNode(root *Node, offset int) *Node`

Find the deepest node containing the given offset.

#### `GeneratePath(node *Node) string`

Generate a GJSON path for a node using dot notation with escaping.

## Web UI Demo

Pathfinder includes an interactive web demo:

```go
package main

import "github.com/sadekin/gjson-Pathfinder"

func main() {
    pathfinder.RunServer()
    // Open http://localhost:8080/ui/ in your browser
}
```

Or customize the server:

```go
err := pathfinder.ServeHTTP("localhost:3000")
```

The demo UI allows you to:
- Click anywhere in JSON to generate paths
- Copy paths to clipboard
- Auto-run the GJSON playground as you type
- Copy/Play paths into the playground
- Toggle pipe form and query template generation (off by default in the UI)

## How It Works

1. **Parsing**: Pathfinder builds a complete JSON tree with position tracking for:
   - Object keys (start/end offsets)
   - Values (start/end offsets)
   - Parent/child relationships
   - Array indices

2. **Hit Testing**: When you click at a position, Pathfinder:
   - Finds the deepest node containing that offset
   - Handles clicks on keys, values, whitespace, and punctuation
   - Returns the most specific node possible

3. **Path Generation**: For the selected node:
   - Walks from node to root collecting path components
   - Escapes special characters using `gjson.Escape()`
   - Generates alternatives (pipe form, query templates)
   - Validates paths with `gjson.Get()`

## Escaping Rules

Pathfinder automatically escapes special characters in key names:

| Character | Escaped | Example Key | GJSON Path |
|-----------|---------|-------------|------------|
| `.` | `\.` | `fav.movie` | `fav\.movie` |
| `*` | `\*` | `key*` | `key\*` |
| `?` | `\?` | `key?` | `key\?` |
| `|` | `\|` | `key|pipe` | `key\|pipe` |
| `#` | `\#` | `key#hash` | `key\#hash` |
| `@` | `\@` | `key@at` | `key\@at` |
| `[`, `]` | `\[`, `\]` | `key[0]` | `key\[0\]` |
| `{`, `}` | `\{`, `\}` | `key{a}` | `key\{a\}` |
| `\` | `\\` | `key\slash` | `key\\slash` |

## Potential Use Cases

- **JSON Editors**: Click-to-path functionality for IDE plugins
- **API Explorers**: Generate GJSON queries from clicked JSON responses
- **Documentation Tools**: Auto-generate path examples from sample JSON
- **Testing Tools**: Create GJSON assertions by clicking on test data
- **Learning Tools**: Help users understand GJSON path syntax

## Performance

Pathfinder uses a simplicity-first approach:
- Builds a complete tree for every request (no streaming optimization)
- Suitable for typical JSON documents (< few MB)
- Optimized for correctness and maintainability over raw speed

Benchmarks:
```
BenchmarkBuildTree_Small-8      100000    12000 ns/op
BenchmarkBuildTree_Medium-8      50000    30000 ns/op
BenchmarkFindNode-8            1000000     1200 ns/op
BenchmarkGeneratePath-8        2000000      800 ns/op
```

## Testing

Run tests:
```bash
go test -v ./...
```

Run benchmarks:
```bash
go test -bench=. ./...
```

## Contributing

Pathfinder is an open-source extension for GJSON. Contributions welcome!

## License

Pathfinder is released under the MIT License. See `LICENSE`.

## Related Projects

- [GJSON](https://github.com/tidwall/gjson) - Get JSON values with path syntax
- [SJSON](https://github.com/tidwall/sjson) - Set JSON values with path syntax
- [JJ](https://github.com/tidwall/jj) - JSON command line tool

## Credits

Created as a community extension for GJSON.
