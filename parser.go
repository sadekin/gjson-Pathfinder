package pathfinder

import (
	"fmt"
	"unicode/utf8"
)

// BuildTree parses JSON into a position-aware tree structure.
// It returns the root node or an error if the JSON is invalid.
func BuildTree(json string) (*Node, error) {
	if len(json) == 0 {
		return nil, ErrInvalidJSON
	}

	pos := skipWhitespace(json, 0)
	if pos >= len(json) {
		return nil, ErrInvalidJSON
	}

	root, _, err := parseValue(json, pos, nil)
	if err != nil {
		return nil, err
	}

	return root, nil
}

// parseValue parses a JSON value at the given position
func parseValue(json string, pos int, parent *Node) (*Node, int, error) {
	if pos >= len(json) {
		return nil, pos, ErrInvalidJSON
	}

	node := &Node{
		Parent:     parent,
		Raw:        json,
		ValueStart: pos,
		KeyStart:   -1,
		KeyEnd:     -1,
		Index:      -1,
	}

	c := json[pos]
	switch c {
	case '{':
		return parseObject(json, pos, node)
	case '[':
		return parseArray(json, pos, node)
	case '"':
		return parseString(json, pos, node)
	case 't', 'f':
		return parseBoolean(json, pos, node)
	case 'n':
		return parseNull(json, pos, node)
	case '-', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		return parseNumber(json, pos, node)
	default:
		return nil, pos, fmt.Errorf("%w: unexpected character '%c' at position %d", ErrInvalidJSON, c, pos)
	}
}

// parseObject parses a JSON object
func parseObject(json string, pos int, node *Node) (*Node, int, error) {
	node.Type = NodeObject
	pos++ // skip '{'

	pos = skipWhitespace(json, pos)
	if pos >= len(json) {
		return nil, pos, ErrInvalidJSON
	}

	// Empty object
	if json[pos] == '}' {
		node.ValueEnd = pos + 1
		return node, pos + 1, nil
	}

	for {
		// Parse key
		if pos >= len(json) || json[pos] != '"' {
			return nil, pos, fmt.Errorf("%w: expected key at position %d", ErrInvalidJSON, pos)
		}

		keyStart := pos + 1 // after opening quote
		keyStr, nextPos, err := scanString(json, pos)
		if err != nil {
			return nil, pos, err
		}
		keyEnd := nextPos - 1 // before closing quote

		pos = skipWhitespace(json, nextPos)
		if pos >= len(json) || json[pos] != ':' {
			return nil, pos, fmt.Errorf("%w: expected ':' at position %d", ErrInvalidJSON, pos)
		}
		pos++ // skip ':'

		pos = skipWhitespace(json, pos)

		// Parse value
		child, nextPos, err := parseValue(json, pos, node)
		if err != nil {
			return nil, pos, err
		}

		child.KeyName = keyStr
		child.KeyStart = keyStart
		child.KeyEnd = keyEnd
		child.Index = -1

		node.Children = append(node.Children, child)

		pos = skipWhitespace(json, nextPos)
		if pos >= len(json) {
			return nil, pos, ErrInvalidJSON
		}

		if json[pos] == '}' {
			node.ValueEnd = pos + 1
			return node, pos + 1, nil
		}

		if json[pos] != ',' {
			return nil, pos, fmt.Errorf("%w: expected ',' or '}' at position %d", ErrInvalidJSON, pos)
		}
		pos++ // skip ','
		pos = skipWhitespace(json, pos)
	}
}

// parseArray parses a JSON array
func parseArray(json string, pos int, node *Node) (*Node, int, error) {
	node.Type = NodeArray
	pos++ // skip '['

	pos = skipWhitespace(json, pos)
	if pos >= len(json) {
		return nil, pos, ErrInvalidJSON
	}

	// Empty array
	if json[pos] == ']' {
		node.ValueEnd = pos + 1
		return node, pos + 1, nil
	}

	idx := 0
	for {
		// Parse element
		child, nextPos, err := parseValue(json, pos, node)
		if err != nil {
			return nil, pos, err
		}

		child.Index = idx
		child.KeyStart = -1
		child.KeyEnd = -1
		child.KeyName = ""

		node.Children = append(node.Children, child)

		pos = skipWhitespace(json, nextPos)
		if pos >= len(json) {
			return nil, pos, ErrInvalidJSON
		}

		if json[pos] == ']' {
			node.ValueEnd = pos + 1
			return node, pos + 1, nil
		}

		if json[pos] != ',' {
			return nil, pos, fmt.Errorf("%w: expected ',' or ']' at position %d", ErrInvalidJSON, pos)
		}
		pos++ // skip ','
		pos = skipWhitespace(json, pos)
		idx++
	}
}

// parseString parses a JSON string
func parseString(json string, pos int, node *Node) (*Node, int, error) {
	node.Type = NodeString

	_, nextPos, err := scanString(json, pos)
	if err != nil {
		return nil, pos, err
	}

	node.ValueEnd = nextPos
	return node, nextPos, nil
}

// parseNumber parses a JSON number
func parseNumber(json string, pos int, node *Node) (*Node, int, error) {
	node.Type = NodeNumber

	start := pos

	// Optional minus
	if json[pos] == '-' {
		pos++
	}

	if pos >= len(json) {
		return nil, pos, ErrInvalidJSON
	}

	// Integer part
	if json[pos] == '0' {
		pos++
	} else if json[pos] >= '1' && json[pos] <= '9' {
		pos++
		for pos < len(json) && json[pos] >= '0' && json[pos] <= '9' {
			pos++
		}
	} else {
		return nil, pos, ErrInvalidJSON
	}

	// Fractional part
	if pos < len(json) && json[pos] == '.' {
		pos++
		if pos >= len(json) || json[pos] < '0' || json[pos] > '9' {
			return nil, pos, ErrInvalidJSON
		}
		for pos < len(json) && json[pos] >= '0' && json[pos] <= '9' {
			pos++
		}
	}

	// Exponent part
	if pos < len(json) && (json[pos] == 'e' || json[pos] == 'E') {
		pos++
		if pos < len(json) && (json[pos] == '+' || json[pos] == '-') {
			pos++
		}
		if pos >= len(json) || json[pos] < '0' || json[pos] > '9' {
			return nil, pos, ErrInvalidJSON
		}
		for pos < len(json) && json[pos] >= '0' && json[pos] <= '9' {
			pos++
		}
	}

	if pos <= start {
		return nil, pos, ErrInvalidJSON
	}

	node.ValueEnd = pos
	return node, pos, nil
}

// parseBoolean parses a JSON boolean (true or false)
func parseBoolean(json string, pos int, node *Node) (*Node, int, error) {
	node.Type = NodeBoolean

	if pos+4 <= len(json) && json[pos:pos+4] == "true" {
		node.ValueEnd = pos + 4
		return node, pos + 4, nil
	}

	if pos+5 <= len(json) && json[pos:pos+5] == "false" {
		node.ValueEnd = pos + 5
		return node, pos + 5, nil
	}

	return nil, pos, fmt.Errorf("%w: invalid boolean at position %d", ErrInvalidJSON, pos)
}

// parseNull parses a JSON null value
func parseNull(json string, pos int, node *Node) (*Node, int, error) {
	node.Type = NodeNull

	if pos+4 <= len(json) && json[pos:pos+4] == "null" {
		node.ValueEnd = pos + 4
		return node, pos + 4, nil
	}

	return nil, pos, fmt.Errorf("%w: invalid null at position %d", ErrInvalidJSON, pos)
}

// skipWhitespace skips whitespace characters and returns the next non-whitespace position
func skipWhitespace(json string, pos int) int {
	for pos < len(json) {
		c := json[pos]
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' {
			pos++
		} else {
			break
		}
	}
	return pos
}

// scanString scans a JSON string and returns its unescaped value and the position after the closing quote
func scanString(json string, pos int) (string, int, error) {
	if pos >= len(json) || json[pos] != '"' {
		return "", pos, fmt.Errorf("%w: expected string at position %d", ErrInvalidJSON, pos)
	}

	pos++ // skip opening quote
	start := pos

	var result []rune

	for pos < len(json) {
		c := json[pos]

		if c == '"' {
			// End of string
			if result == nil {
				// No escapes, return direct slice
				return json[start:pos], pos + 1, nil
			}
			return string(result), pos + 1, nil
		}

		if c == '\\' {
			// Escape sequence
			if result == nil {
				// First escape, copy everything before
				result = []rune(json[start:pos])
			}

			pos++
			if pos >= len(json) {
				return "", pos, ErrInvalidJSON
			}

			switch json[pos] {
			case '"', '\\', '/':
				result = append(result, rune(json[pos]))
			case 'b':
				result = append(result, '\b')
			case 'f':
				result = append(result, '\f')
			case 'n':
				result = append(result, '\n')
			case 'r':
				result = append(result, '\r')
			case 't':
				result = append(result, '\t')
			case 'u':
				// Unicode escape
				if pos+4 >= len(json) {
					return "", pos, ErrInvalidJSON
				}
				var hex rune
				for i := 1; i <= 4; i++ {
					c := json[pos+i]
					hex <<= 4
					if c >= '0' && c <= '9' {
						hex |= rune(c - '0')
					} else if c >= 'a' && c <= 'f' {
						hex |= rune(c - 'a' + 10)
					} else if c >= 'A' && c <= 'F' {
						hex |= rune(c - 'A' + 10)
					} else {
						return "", pos, ErrInvalidJSON
					}
				}
				result = append(result, hex)
				pos += 4
			default:
				return "", pos, fmt.Errorf("%w: invalid escape sequence at position %d", ErrInvalidJSON, pos)
			}
			pos++
		} else if c < 0x20 {
			// Control characters must be escaped
			return "", pos, fmt.Errorf("%w: unescaped control character at position %d", ErrInvalidJSON, pos)
		} else {
			// Regular character
			if result != nil {
				r, size := utf8.DecodeRuneInString(json[pos:])
				result = append(result, r)
				pos += size
			} else {
				pos++
			}
		}
	}

	return "", pos, fmt.Errorf("%w: unterminated string", ErrInvalidJSON)
}
