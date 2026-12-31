package yamldoc

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestEnsureDocumentRoot(t *testing.T) {
	empty := &yaml.Node{}
	root, err := EnsureDocumentRoot(empty)
	if err != nil {
		t.Fatal(err)
	}
	if root.Kind != yaml.MappingNode || len(root.Content) != 0 {
		t.Fatalf("root = %#v", root)
	}
	scalar := &yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{{Kind: yaml.ScalarNode}}}
	if _, err := EnsureDocumentRoot(scalar); err == nil {
		t.Fatal("scalar YAML root was accepted")
	}
	if _, err := EnsureDocumentRoot(nil); err == nil {
		t.Fatal("nil document was accepted")
	}
}

func TestEditsPreserveCommentsAndOrder(t *testing.T) {
	source := []byte("# header\nsecond: keep\nfirst: old # trailing\nitems:\n  - one\n")
	var document yaml.Node
	if err := yaml.Unmarshal(source, &document); err != nil {
		t.Fatal(err)
	}
	root, err := EnsureDocumentRoot(&document)
	if err != nil {
		t.Fatal(err)
	}
	SetScalar(root, "second", "changed")
	SetScalar(root, "first", "new")
	SetScalar(root, "third", "added")
	DeleteKey(root, "items")
	SetScalar(EnsureMappingChild(root, "config"), "enabled", "yes")
	AppendMapping(EnsureMappingChild(root, "config"), "names", StringSequence([]string{"a", "b"}))
	if DeleteKey(root, "missing") {
		t.Fatal("DeleteKey() = true for missing key")
	}
	encoded, err := Encode(&document, 2)
	if err != nil {
		t.Fatal(err)
	}
	text := string(encoded)
	for _, want := range []string{
		"# header", "second: changed", "first: new", "third: added",
		"config:", "enabled: yes", "names:", "- a", "- b",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("encoded YAML lacks %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "items:") {
		t.Fatalf("deleted key remains:\n%s", text)
	}
	if strings.Index(text, "second: changed") > strings.Index(text, "first: new") {
		t.Fatalf("existing key order changed:\n%s", text)
	}
}

func TestDeleteKey(t *testing.T) {
	root := &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{
		{Kind: yaml.ScalarNode, Value: "a"}, {Kind: yaml.ScalarNode, Value: "1"},
		{Kind: yaml.ScalarNode, Value: "b"}, {Kind: yaml.ScalarNode, Value: "2"},
	}}
	if !DeleteKey(root, "a") || len(root.Content) != 2 || root.Content[0].Value != "b" {
		t.Fatalf("root after delete = %#v", root.Content)
	}
}
