package pathpicker

// FindNode locates the node at the specified byte offset in the JSON.
// Returns nil if the offset is out of range or invalid.
func FindNode(root *Node, offset int) *Node {
	if root == nil {
		return nil
	}

	return findNodeAtOffset(root, offset)
}

// findNodeAtOffset recursively finds the deepest node containing the offset
func findNodeAtOffset(node *Node, offset int) *Node {
	// Check if offset is within this node's bounds
	if offset < node.ValueStart || offset >= node.ValueEnd {
		return nil
	}

	// For objects, check if offset is in a key region
	if node.Type == NodeObject {
		for _, child := range node.Children {
			if child.KeyStart != -1 && offset >= child.KeyStart && offset < child.KeyEnd {
				// Clicked on the key itself
				return child
			}
		}
	}

	// Check children (depth-first search for deepest match)
	for _, child := range node.Children {
		if offset >= child.ValueStart && offset < child.ValueEnd {
			// Recursively search this child
			result := findNodeAtOffset(child, offset)
			if result != nil {
				return result
			}
			// If child has no deeper match, return the child itself
			return child
		}
	}

	// Offset is in this node but not in any child
	// (e.g., in whitespace, punctuation, or container brackets)
	return node
}
