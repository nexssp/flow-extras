// Package yamldoc provides small, comment-preserving edits for YAML documents.
//
// It operates on yaml.Node trees rather than decoded maps, so comments,
// ordering, and scalar styles that are not touched by an edit remain intact.
package yamldoc

import (
	"bytes"
	"fmt"

	"gopkg.in/yaml.v3"
)

// EnsureDocumentRoot returns the document's root mapping, creating an empty
// mapping for an empty document. Non-mapping documents are rejected.
func EnsureDocumentRoot(document *yaml.Node) (*yaml.Node, error) {
	if document == nil {
		return nil, fmt.Errorf("configuration root must be a mapping")
	}
	if document.Kind == 0 {
		document.Kind = yaml.DocumentNode
	}
	if len(document.Content) == 0 {
		document.Content = []*yaml.Node{{Kind: yaml.MappingNode, Tag: "!!map"}}
	}
	root := document.Content[0]
	if root.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("configuration root must be a mapping")
	}
	return root, nil
}

// MappingValue returns the value node for key in mapping, or nil.
func MappingValue(mapping *yaml.Node, key string) *yaml.Node {
	if mapping == nil {
		return nil
	}
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			return mapping.Content[i+1]
		}
	}
	return nil
}

// AppendMapping appends key/value to a mapping node without rewriting its
// existing entries.
func AppendMapping(mapping *yaml.Node, key string, value *yaml.Node) {
	mapping.Content = append(mapping.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key},
		value,
	)
}

// EnsureMappingChild returns the mapping at key, creating it when absent or
// replacing a non-mapping value with an empty mapping.
func EnsureMappingChild(parent *yaml.Node, key string) *yaml.Node {
	if existing := MappingValue(parent, key); existing != nil {
		if existing.Kind == yaml.MappingNode {
			return existing
		}
		existing.Kind = yaml.MappingNode
		existing.Tag = "!!map"
		existing.Value = ""
		existing.Style = 0
		existing.Content = nil
		return existing
	}
	child := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	AppendMapping(parent, key, child)
	return child
}

// SetScalar sets key to a string scalar, preserving the key's position when
// it already exists.
func SetScalar(parent *yaml.Node, key, value string) {
	if existing := MappingValue(parent, key); existing != nil {
		existing.Kind = yaml.ScalarNode
		existing.Tag = "!!str"
		existing.Value = value
		existing.Style = 0
		existing.Content = nil
		return
	}
	AppendMapping(parent, key, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value})
}

// StringSequence returns a YAML sequence containing the supplied strings.
func StringSequence(values []string) *yaml.Node {
	node := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
	for _, value := range values {
		node.Content = append(node.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value})
	}
	return node
}

// DeleteKey removes key from a mapping and reports whether it existed.
func DeleteKey(parent *yaml.Node, key string) bool {
	for i := 0; i+1 < len(parent.Content); i += 2 {
		if parent.Content[i].Value == key {
			parent.Content = append(parent.Content[:i], parent.Content[i+2:]...)
			return true
		}
	}
	return false
}

// Encode renders document as YAML with the requested indentation.
func Encode(document *yaml.Node, indent int) ([]byte, error) {
	if indent <= 0 {
		indent = 2
	}
	var buffer bytes.Buffer
	encoder := yaml.NewEncoder(&buffer)
	encoder.SetIndent(indent)
	if err := encoder.Encode(document); err != nil {
		return nil, fmt.Errorf("encode YAML document: %w", err)
	}
	if err := encoder.Close(); err != nil {
		return nil, fmt.Errorf("finish YAML document: %w", err)
	}
	return buffer.Bytes(), nil
}
