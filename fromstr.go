package pathfinder

import (
	"encoding/json"
	"strconv"
	"strings"
)

func decodeJSONStringForOffset(node *Node, offset int) (string, int, bool) {
	if node == nil || node.Type != NodeString {
		return "", 0, false
	}
	if offset <= node.ValueStart || offset >= node.ValueEnd-1 {
		return "", 0, false
	}
	if node.KeyStart != -1 && offset >= node.KeyStart && offset < node.KeyEnd {
		return "", 0, false
	}
	if node.ValueEnd-node.ValueStart < 2 {
		return "", 0, false
	}

	raw := node.Raw[node.ValueStart+1 : node.ValueEnd-1]
	rawOffset := offset - (node.ValueStart + 1)
	if rawOffset < 0 {
		rawOffset = 0
	}
	if rawOffset > len(raw) {
		rawOffset = len(raw)
	}

	decoded, innerOffset := unescapeJSONStringWithOffset(raw, rawOffset)
	if strings.TrimSpace(decoded) == "" {
		return "", 0, false
	}
	if !json.Valid([]byte(decoded)) {
		return "", 0, false
	}

	return decoded, innerOffset, true
}

func unescapeJSONStringWithOffset(raw string, rawOffset int) (string, int) {
	if rawOffset < 0 {
		rawOffset = 0
	}
	if rawOffset > len(raw) {
		rawOffset = len(raw)
	}

	var builder strings.Builder
	builder.Grow(len(raw))
	outputOffset := -1

	i := 0
	for i < len(raw) {
		if i == rawOffset {
			outputOffset = builder.Len()
		}

		if raw[i] != '\\' {
			builder.WriteByte(raw[i])
			i++
			continue
		}

		escapeStart := i
		if i+1 >= len(raw) {
			builder.WriteByte(raw[i])
			i++
			continue
		}

		i++
		esc := raw[i]
		if rawOffset >= escapeStart && rawOffset <= i {
			outputOffset = builder.Len()
		}

		switch esc {
		case '"', '\\', '/':
			builder.WriteByte(esc)
			i++
		case 'b':
			builder.WriteByte('\b')
			i++
		case 'f':
			builder.WriteByte('\f')
			i++
		case 'n':
			builder.WriteByte('\n')
			i++
		case 'r':
			builder.WriteByte('\r')
			i++
		case 't':
			builder.WriteByte('\t')
			i++
		case 'u':
			if i+4 < len(raw) {
				if rawOffset >= escapeStart && rawOffset <= i+4 {
					outputOffset = builder.Len()
				}
				hex := raw[i+1 : i+5]
				if val, err := strconv.ParseInt(hex, 16, 32); err == nil {
					builder.WriteRune(rune(val))
				} else {
					builder.WriteString(raw[escapeStart : i+5])
				}
				i += 5
			} else {
				builder.WriteByte(esc)
				i++
			}
		default:
			builder.WriteByte(esc)
			i++
		}
	}

	if rawOffset == len(raw) {
		outputOffset = builder.Len()
	}
	if outputOffset < 0 {
		outputOffset = builder.Len()
	}

	return builder.String(), outputOffset
}
