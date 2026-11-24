package agentkit

import (
	"strings"
	"testing"
)

// TestValidateSchemaReportsInKeyOrder: the same bad arguments always get the same message,
// whatever order Go's maps iterate in.
func TestValidateSchemaReportsInKeyOrder(t *testing.T) {
	str := &schemaNode{Type: "array"}
	node := &schemaNode{Type: "object", Properties: map[string]*schemaNode{"reads": str, "writes": str, "keeps": str, "adds": str}}
	value := map[string]any{"reads": "x", "writes": "x", "keeps": "x", "adds": "x"}
	want := "args.adds: expected array, got string; args.keeps: expected array, got string; args.reads: expected array, got string; args.writes: expected array, got string"
	for i := 0; i < 20; i++ {
		if got := strings.Join(validateSchema(node, value, "args"), "; "); got != want {
			t.Fatalf("got %q", got)
		}
	}
}
