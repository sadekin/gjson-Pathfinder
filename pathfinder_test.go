package pathfinder

import (
	"strings"
	"testing"

	"github.com/tidwall/gjson"
)

// TestBuildTree_SimpleObject tests parsing a simple object
func TestBuildTree_SimpleObject(t *testing.T) {
	json := `{"name":"Tom","age":37}`
	root, err := BuildTree(json)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if root.Type != NodeObject {
		t.Errorf("expected NodeObject, got %v", root.Type)
	}

	if len(root.Children) != 2 {
		t.Errorf("expected 2 children, got %d", len(root.Children))
	}

	// Check first child
	if root.Children[0].KeyName != "name" {
		t.Errorf("expected key 'name', got '%s'", root.Children[0].KeyName)
	}
	if root.Children[0].Type != NodeString {
		t.Errorf("expected NodeString, got %v", root.Children[0].Type)
	}

	// Check second child
	if root.Children[1].KeyName != "age" {
		t.Errorf("expected key 'age', got '%s'", root.Children[1].KeyName)
	}
	if root.Children[1].Type != NodeNumber {
		t.Errorf("expected NodeNumber, got %v", root.Children[1].Type)
	}
}

// TestBuildTree_SimpleArray tests parsing a simple array
func TestBuildTree_SimpleArray(t *testing.T) {
	json := `["Sara","Alex","Jack"]`
	root, err := BuildTree(json)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if root.Type != NodeArray {
		t.Errorf("expected NodeArray, got %v", root.Type)
	}

	if len(root.Children) != 3 {
		t.Errorf("expected 3 children, got %d", len(root.Children))
	}

	// Check indices
	for i, child := range root.Children {
		if child.Index != i {
			t.Errorf("expected index %d, got %d", i, child.Index)
		}
		if child.Type != NodeString {
			t.Errorf("expected NodeString, got %v", child.Type)
		}
	}
}

// TestBuildTree_NestedStructure tests parsing nested objects and arrays
func TestBuildTree_NestedStructure(t *testing.T) {
	json := `{"name":{"first":"Tom","last":"Anderson"},"children":["Sara","Alex"]}`
	root, err := BuildTree(json)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if root.Type != NodeObject {
		t.Errorf("expected NodeObject, got %v", root.Type)
	}

	if len(root.Children) != 2 {
		t.Errorf("expected 2 children, got %d", len(root.Children))
	}

	// Check nested object
	nameNode := root.Children[0]
	if nameNode.KeyName != "name" || nameNode.Type != NodeObject {
		t.Errorf("unexpected name node")
	}
	if len(nameNode.Children) != 2 {
		t.Errorf("expected 2 nested children, got %d", len(nameNode.Children))
	}

	// Check nested array
	childrenNode := root.Children[1]
	if childrenNode.KeyName != "children" || childrenNode.Type != NodeArray {
		t.Errorf("unexpected children node")
	}
	if len(childrenNode.Children) != 2 {
		t.Errorf("expected 2 array elements, got %d", len(childrenNode.Children))
	}
}

// TestBuildTree_AllTypes tests parsing all JSON types
func TestBuildTree_AllTypes(t *testing.T) {
	json := `{"str":"hello","num":42,"bool":true,"null":null,"obj":{},"arr":[]}`
	root, err := BuildTree(json)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	types := []NodeType{NodeString, NodeNumber, NodeBoolean, NodeNull, NodeObject, NodeArray}
	for i, expectedType := range types {
		if root.Children[i].Type != expectedType {
			t.Errorf("child %d: expected %v, got %v", i, expectedType, root.Children[i].Type)
		}
	}
}

// TestBuildTree_InvalidJSON tests error handling for invalid JSON
func TestBuildTree_InvalidJSON(t *testing.T) {
	tests := []string{
		``,                    // Empty
		`{`,                   // Incomplete object
		`[`,                   // Incomplete array
		`{"key"}`,             // Missing value
		`{"key":}`,            // Missing value
		`{"key":"val",}`,      // Trailing comma (invalid in strict JSON)
		`[1,2,]`,              // Trailing comma
		`tru`,                 // Incomplete boolean
		`nul`,                 // Incomplete null
		`{"key"::value}`,      // Double colon
		`{"key" "value"}`,     // Missing colon
		`[1 2 3]`,             // Missing commas
		`{"unclosed":"string`, // Unclosed string
	}

	for _, tc := range tests {
		_, err := BuildTree(tc)
		if err == nil {
			t.Errorf("expected error for invalid JSON: %q", tc)
		}
	}
}

// TestFindNode_KeyPosition tests finding nodes by key position
func TestFindNode_KeyPosition(t *testing.T) {
	json := `{"name":"Tom","age":37}`
	root, err := BuildTree(json)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Click on "name" key (position 2 is the 'n' in "name")
	node := FindNode(root, 2)
	if node == nil || node.KeyName != "name" {
		t.Errorf("expected to find 'name' node")
	}

	// Click on "age" key (position 15 is the 'a' in "age")
	node = FindNode(root, 15)
	if node == nil || node.KeyName != "age" {
		t.Errorf("expected to find 'age' node")
	}
}

// TestFindNode_ValuePosition tests finding nodes by value position
func TestFindNode_ValuePosition(t *testing.T) {
	json := `{"name":"Tom","age":37}`
	root, err := BuildTree(json)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Click on "Tom" value (position 9-11)
	node := FindNode(root, 10)
	if node == nil || node.KeyName != "name" || node.Type != NodeString {
		t.Errorf("expected to find 'name' string value")
	}

	// Click on 37 value (position 20-21)
	node = FindNode(root, 20)
	if node == nil || node.KeyName != "age" || node.Type != NodeNumber {
		t.Errorf("expected to find 'age' number value")
	}
}

// TestFindNode_Whitespace tests handling whitespace positions
func TestFindNode_Whitespace(t *testing.T) {
	json := `{ "name" : "Tom" }`
	root, err := BuildTree(json)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Click on whitespace at position 1 (after opening brace)
	node := FindNode(root, 1)
	if node == nil {
		t.Errorf("expected to find root node for whitespace")
	}
	if node.Type != NodeObject {
		t.Errorf("expected root object node, got %v", node.Type)
	}
}

// TestFindNode_Punctuation tests handling punctuation positions
func TestFindNode_Punctuation(t *testing.T) {
	json := `{"name":"Tom"}`
	root, err := BuildTree(json)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Click on opening brace
	node := FindNode(root, 0)
	if node == nil || node.Type != NodeObject {
		t.Errorf("expected root object")
	}

	// Click on closing brace
	node = FindNode(root, len(json)-1)
	if node == nil || node.Type != NodeObject {
		t.Errorf("expected root object")
	}
}

// TestFindNode_OutOfRange tests out of range offsets
func TestFindNode_OutOfRange(t *testing.T) {
	json := `{"name":"Tom"}`
	root, err := BuildTree(json)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Negative offset
	node := FindNode(root, -1)
	if node != nil {
		t.Errorf("expected nil for negative offset")
	}

	// Beyond end
	node = FindNode(root, len(json)+10)
	if node != nil {
		t.Errorf("expected nil for offset beyond end")
	}
}

// TestGeneratePath_Simple tests basic path generation
func TestGeneratePath_Simple(t *testing.T) {
	json := `{"name":"Tom","age":37}`
	root, err := BuildTree(json)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Get path for "name" field
	path := GeneratePath(root.Children[0])
	if path != "name" {
		t.Errorf("expected 'name', got '%s'", path)
	}

	// Get path for "age" field
	path = GeneratePath(root.Children[1])
	if path != "age" {
		t.Errorf("expected 'age', got '%s'", path)
	}
}

// TestGeneratePath_Nested tests nested path generation
func TestGeneratePath_Nested(t *testing.T) {
	json := `{"name":{"first":"Tom","last":"Anderson"}}`
	root, err := BuildTree(json)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Get path for "name.first"
	nameNode := root.Children[0]
	firstNode := nameNode.Children[0]
	path := GeneratePath(firstNode)
	if path != "name.first" {
		t.Errorf("expected 'name.first', got '%s'", path)
	}
}

// TestGeneratePath_Array tests array path generation
func TestGeneratePath_Array(t *testing.T) {
	json := `{"children":["Sara","Alex","Jack"]}`
	root, err := BuildTree(json)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	childrenNode := root.Children[0]
	for i := 0; i < 3; i++ {
		path := GeneratePath(childrenNode.Children[i])
		expected := "children." + string(rune('0'+i))
		if path != expected {
			t.Errorf("expected '%s', got '%s'", expected, path)
		}
	}
}

func TestGeneratePipePath_ArrayBoundaries(t *testing.T) {
	json := `{"friends":[{"first":"Dale","last":"Murphy"}],"meta":{"count":1}}`
	root, err := BuildTree(json)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	friendsNode := root.Children[0]
	firstFriend := friendsNode.Children[0]
	firstName := firstFriend.Children[0]
	path := GeneratePipePath(firstName)
	if path != "friends|0.first" {
		t.Errorf("expected pipe only after array, got %q", path)
	}

	metaCount := root.Children[1].Children[0]
	path = GeneratePipePath(metaCount)
	if path != "meta.count" {
		t.Errorf("expected dot path for object output, got %q", path)
	}
}

// TestGeneratePath_DotsInKeys tests escaping dots in key names
func TestGeneratePath_DotsInKeys(t *testing.T) {
	json := `{"fav.movie":"Deer Hunter"}`
	root, err := BuildTree(json)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	path := GeneratePath(root.Children[0])
	expected := `fav\.movie`
	if path != expected {
		t.Errorf("expected %q, got %q", expected, path)
	}

	// Validate round-trip
	result := gjson.Get(json, path)
	if result.String() != "Deer Hunter" {
		t.Errorf("path validation failed: expected 'Deer Hunter', got '%s'", result.String())
	}
}

// TestGeneratePath_SpecialChars tests escaping special characters
func TestGeneratePath_SpecialChars(t *testing.T) {
	cases := []struct {
		key      string
		json     string
		expected string
	}{
		{"key.with.dots", `{"key.with.dots":"value"}`, `key\.with\.dots`},
		{"key*with*stars", `{"key*with*stars":"value"}`, `key\*with\*stars`},
		{"key?with?question", `{"key?with?question":"value"}`, `key\?with\?question`},
		{"key|with|pipe", `{"key|with|pipe":"value"}`, `key\|with\|pipe`},
		{"key#with#hash", `{"key#with#hash":"value"}`, `key\#with\#hash`},
		{"key@with@at", `{"key@with@at":"value"}`, `key\@with\@at`},
		{"key[with]brackets", `{"key[with]brackets":"value"}`, `key\[with\]brackets`},
		{"key{with}braces", `{"key{with}braces":"value"}`, `key\{with\}braces`},
		{"key\\with\\backslash", `{"key\\with\\backslash":"value"}`, `key\\with\\backslash`},
	}

	for _, tc := range cases {
		root, err := BuildTree(tc.json)
		if err != nil {
			t.Fatalf("unexpected error for key %q: %v", tc.key, err)
		}

		path := GeneratePath(root.Children[0])
		if path != tc.expected {
			t.Errorf("key %q: expected %q, got %q", tc.key, tc.expected, path)
		}

		// Validate round-trip
		result := gjson.Get(tc.json, path)
		if !result.Exists() || result.String() != "value" {
			t.Errorf("path validation failed for key %q: path=%q, result=%v", tc.key, path, result)
		}
	}
}

// TestGeneratePath_ComplexNesting tests deeply nested structures
func TestGeneratePath_ComplexNesting(t *testing.T) {
	json := `{"a":{"b":{"c":{"d":"value"}}}}`
	root, err := BuildTree(json)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Navigate to deepest node
	node := root.Children[0].Children[0].Children[0].Children[0]
	path := GeneratePath(node)
	expected := "a.b.c.d"
	if path != expected {
		t.Errorf("expected %q, got %q", expected, path)
	}

	// Validate round-trip
	result := gjson.Get(json, path)
	if result.String() != "value" {
		t.Errorf("path validation failed")
	}
}

// TestFind_Integration tests the main Find API
func TestFind_Integration(t *testing.T) {
	json := `{
  "name": {"first": "Tom", "last": "Anderson"},
  "age": 37,
  "children": ["Sara","Alex","Jack"],
  "fav.movie": "Deer Hunter",
  "friends": [
    {"first": "Dale", "last": "Murphy", "age": 44},
    {"first": "Roger", "last": "Craig", "age": 68}
  ]
}`

	tests := []struct {
		offset       int
		description  string
		expectedPath string
	}{
		{strings.Index(json, "name"), "Inside 'name' key", "name"},
		{strings.Index(json, "Tom"), "Inside 'Tom' value", "name.first"},
		{strings.Index(json, "Sara"), "Inside 'Sara' value", "children.0"},
		{strings.Index(json, "Dale"), "Inside 'Dale' value", "friends.0.first"},
	}

	for _, tt := range tests {
		result, err := Find(json, tt.offset)
		if err != nil {
			t.Errorf("%s (offset %d): unexpected error: %v", tt.description, tt.offset, err)
			continue
		}

		if result.Path != tt.expectedPath {
			t.Errorf("%s (offset %d): expected path %q, got %q", tt.description, tt.offset, tt.expectedPath, result.Path)
			continue
		}

		// Validate the path works (except for root)
		if result.Path != "" {
			gjsonResult := gjson.Get(json, result.Path)
			if !gjsonResult.Exists() {
				t.Errorf("%s (offset %d): generated path %q does not exist", tt.description, tt.offset, result.Path)
			}
		}
	}
}

func TestFind_FromStr(t *testing.T) {
	json := `{"item":"product","details":"{\"id\":123, \"name\":\"Widget\"}"}`
	offset := strings.Index(json, "Widget")
	if offset == -1 {
		t.Fatalf("expected to find Widget in test JSON")
	}

	result, err := Find(json, offset)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := "details.@fromstr.name"
	if result.Path != expected {
		t.Fatalf("expected path %q, got %q", expected, result.Path)
	}

	if gjson.Get(json, result.Path).String() != "Widget" {
		t.Fatalf("expected path to resolve to Widget")
	}
}

func TestFind_FromStrNested(t *testing.T) {
	json := `{"event_id":"998877","metadata":"{\"source\": \"cloud-sensor\", \"payload\": \"{\\\"temperature\\\": 22.5, \\\"status\\\": \\\"active\\\"}\"}"}`
	offset := strings.Index(json, "temperature")
	if offset == -1 {
		t.Fatalf("expected to find temperature in test JSON")
	}

	result, err := Find(json, offset)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := "metadata.@fromstr.payload.@fromstr.temperature"
	if result.Path != expected {
		t.Fatalf("expected path %q, got %q", expected, result.Path)
	}

	if gjson.Get(json, result.Path).Float() != 22.5 {
		t.Fatalf("expected path to resolve to 22.5")
	}
}

// TestGenerateQueryPath tests query template generation
func TestGenerateQueryPath(t *testing.T) {
	json := `{"friends":[{"first":"Dale","last":"Murphy","age":44}]}`
	root, err := BuildTree(json)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Get the first friend object
	friendsNode := root.Children[0]
	firstFriend := friendsNode.Children[0]

	queries := GenerateQueryPath(firstFriend)
	if len(queries) == 0 {
		t.Errorf("expected query paths, got none")
	}

	// Verify at least one query works
	found := false
	for _, query := range queries {
		result := gjson.Get(json, query)
		if result.Exists() && result.Type == gjson.JSON {
			found = true
			break
		}
	}

	if !found {
		t.Errorf("no valid query paths found: %v", queries)
	}
}

func TestGeneralizedLastMatchingUsesPipe(t *testing.T) {
	json := `{"messages":[{"role":"user","content":"a"},{"role":"assistant","content":"b"},{"role":"user","content":"c"}]}`
	offset := strings.LastIndex(json, `"c"`)
	if offset == -1 {
		t.Fatalf("expected to find content value")
	}
	offset++

	opts := DefaultOptions()
	opts.IncludePipeForm = false
	opts.IncludeQueryTemplates = false

	result, err := FindWithOptions(json, offset, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var generalized string
	for _, alt := range result.Alternatives {
		if strings.Contains(alt.Description, "Last matching") {
			generalized = alt.Path
			break
		}
	}

	if generalized == "" {
		t.Fatalf("expected a generalized last-matching path")
	}
	if !strings.Contains(generalized, "#|@reverse|0") {
		t.Errorf("expected pipe after query, got %q", generalized)
	}
	if strings.Contains(generalized, "|0|") {
		t.Errorf("expected dot after index, got %q", generalized)
	}

	value := gjson.Get(json, generalized)
	if !value.Exists() || value.String() != "c" {
		t.Errorf("generalized path returned %q", value.String())
	}
}

func TestGeneralizedAllValuesForKey(t *testing.T) {
	json := `{"messages":[{"role":"user","content":"a"},{"role":"assistant","content":"b"},{"role":"user","content":"c"}]}`
	marker := `"content":"b"`
	pos := strings.Index(json, marker)
	if pos == -1 {
		t.Fatalf("expected to find content marker")
	}
	offset := pos + len(`"content":"`)

	opts := DefaultOptions()
	opts.IncludePipeForm = false
	opts.IncludeQueryTemplates = false

	result, err := FindWithOptions(json, offset, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var allValuesPath string
	for _, alt := range result.Alternatives {
		if strings.Contains(alt.Description, "All `") {
			allValuesPath = alt.Path
			break
		}
	}

	if allValuesPath == "" {
		t.Fatalf("expected an all-values generalized path")
	}

	value := gjson.Get(json, allValuesPath)
	if !value.Exists() {
		t.Fatalf("all-values path does not exist: %q", allValuesPath)
	}
	if !value.IsArray() {
		t.Fatalf("expected array result for %q, got %v", allValuesPath, value.Type)
	}

	values := value.Array()
	if len(values) != 3 {
		t.Fatalf("expected 3 values, got %d", len(values))
	}
	if values[0].String() != "a" || values[1].String() != "b" || values[2].String() != "c" {
		t.Fatalf("unexpected array contents: %v", value.Raw)
	}
}

func TestGeneralizedLastOnlyWhenApplicable(t *testing.T) {
	json := `{"messages":[{"role":"system","content":"a"},{"role":"user","content":"b"},{"role":"assistant","content":"c"},{"role":"user","content":"d"}]}`
	pos := strings.Index(json, `"content":"b"`)
	if pos == -1 {
		t.Fatalf("expected to find content marker")
	}
	offset := pos + len(`"content":"`)

	opts := DefaultOptions()
	opts.IncludePipeForm = false
	opts.IncludeQueryTemplates = false

	result, err := FindWithOptions(json, offset, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, alt := range result.Alternatives {
		if strings.Contains(alt.Description, "Generalized: Last ") && !strings.Contains(alt.Description, "Last matching") {
			t.Fatalf("unexpected last element alternative for non-last selection")
		}
		if strings.Contains(alt.Description, "Last matching") {
			t.Fatalf("unexpected last matching alternative for non-last selection")
		}
	}
}

// TestPositionTracking tests that positions are correctly tracked
func TestPositionTracking(t *testing.T) {
	json := `{"name":"Tom"}`
	root, err := BuildTree(json)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Check root positions
	if root.ValueStart != 0 {
		t.Errorf("root ValueStart: expected 0, got %d", root.ValueStart)
	}
	if root.ValueEnd != len(json) {
		t.Errorf("root ValueEnd: expected %d, got %d", len(json), root.ValueEnd)
	}

	// Check child key positions
	nameNode := root.Children[0]
	keyInJSON := json[nameNode.KeyStart:nameNode.KeyEnd]
	if keyInJSON != "name" {
		t.Errorf("key position incorrect: got %q", keyInJSON)
	}

	// Check child value positions
	valueInJSON := json[nameNode.ValueStart:nameNode.ValueEnd]
	if valueInJSON != `"Tom"` {
		t.Errorf("value position incorrect: got %q", valueInJSON)
	}
}

// TestEdgeCases tests various edge cases
func TestEdgeCases(t *testing.T) {
	cases := []struct {
		name   string
		json   string
		offset int
		// Just verify no panic/error
	}{
		{"Empty object", `{}`, 0},
		{"Empty array", `[]`, 0},
		{"Whitespace heavy", `{  "key"  :  "val"  }`, 5},
		{"Unicode in value", `{"emoji":"🎉"}`, 12},
		{"Escaped quotes", `{"key":"val\"ue"}`, 8},
		{"Large number", `{"num":123456789.123456789e10}`, 10},
		{"Negative number", `{"num":-42}`, 8},
		{"Boolean true", `{"flag":true}`, 10},
		{"Boolean false", `{"flag":false}`, 10},
		{"Null value", `{"val":null}`, 9},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root, err := BuildTree(tc.json)
			if err != nil {
				t.Fatalf("BuildTree failed: %v", err)
			}

			node := FindNode(root, tc.offset)
			if node == nil {
				// Some offsets might not hit a specific node (e.g., punctuation)
				// That's okay as long as we don't panic
				return
			}

			path := GeneratePath(node)
			// Path might be empty for root, that's okay
			_ = path
		})
	}
}

// TestParseStringEscapes tests string parsing with various escape sequences
func TestParseStringEscapes(t *testing.T) {
	cases := []struct {
		json     string
		expected string
	}{
		{`{"key":"simple"}`, "simple"},
		{`{"key":"with\nnewline"}`, "with\nnewline"},
		{`{"key":"with\ttab"}`, "with\ttab"},
		{`{"key":"with\\backslash"}`, "with\\backslash"},
		{`{"key":"with\"quote"}`, `with"quote`},
		{`{"key":"with\/slash"}`, "with/slash"},
	}

	for _, tc := range cases {
		root, err := BuildTree(tc.json)
		if err != nil {
			t.Fatalf("unexpected error for %q: %v", tc.json, err)
		}

		if root.Children[0].KeyName != "key" {
			t.Errorf("expected key 'key', got '%s'", root.Children[0].KeyName)
		}
	}
}

// Benchmark tests
func BenchmarkBuildTree_Small(b *testing.B) {
	json := `{"name":"Tom","age":37,"active":true}`
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		BuildTree(json)
	}
}

func BenchmarkBuildTree_Medium(b *testing.B) {
	json := `{"users":[{"name":"Tom","age":37},{"name":"Jane","age":34}],"meta":{"count":2}}`
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		BuildTree(json)
	}
}

func BenchmarkBuildTree_Large(b *testing.B) {
	// Build a larger JSON
	var sb strings.Builder
	sb.WriteString(`{"items":[`)
	for i := 0; i < 100; i++ {
		if i > 0 {
			sb.WriteString(",")
		}
		sb.WriteString(`{"id":`)
		sb.WriteString(string(rune('0' + (i % 10))))
		sb.WriteString(`,"name":"item"}`)
	}
	sb.WriteString(`]}`)
	json := sb.String()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		BuildTree(json)
	}
}

func BenchmarkFindNode(b *testing.B) {
	json := `{"name":"Tom","age":37,"children":["Sara","Alex","Jack"]}`
	root, _ := BuildTree(json)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		FindNode(root, 25)
	}
}

func BenchmarkGeneratePath(b *testing.B) {
	json := `{"name":{"first":"Tom","last":"Anderson"}}`
	root, _ := BuildTree(json)
	node := root.Children[0].Children[0]

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		GeneratePath(node)
	}
}
