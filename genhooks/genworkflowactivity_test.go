package genhooks

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"entgo.io/ent/entc/gen"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/theopenlane/entx"
)

func workflowActivityNodes(extra ...*gen.Type) []*gen.Type {
	return append([]*gen.Type{
		{Name: workflowActivityNode, Fields: []*gen.Field{{Name: "action_key"}, {Name: "details"}}},
		{Name: workflowResponseNode, Fields: []*gen.Field{{Name: "email"}, {Name: "responded_at"}}},
	}, extra...)
}

func eligibleNode(name string) *gen.Type {
	return &gen.Type{
		Name: name,
		Fields: []*gen.Field{
			{Name: "status", Annotations: gen.Annotations{entx.WorkflowEligibleAnnotationName: entx.FieldWorkflowEligible()}},
		},
	}
}

func enabledNode(name string) *gen.Type {
	node := eligibleNode(name)
	node.Annotations = gen.Annotations{entx.WorkflowEnabledAnnotationName: entx.WorkflowEnabled()}

	return node
}

func TestGenWorkflowActivity(t *testing.T) {
	tests := []struct {
		name            string
		nodes           []*gen.Type
		expectFiles     bool
		schemaContains  []string
		queryContains   []string
		schemaNotExpect []string
	}{
		{
			name:        "writes fields and queries for enabled types in name order",
			nodes:       workflowActivityNodes(enabledNode("Vendor"), enabledNode("Control"), eligibleNode("Risk"), &gen.Type{Name: "Note", Fields: []*gen.Field{{Name: "text"}}}),
			expectFiles: true,
			schemaContains: []string{
				"extend type Control {",
				"extend type Vendor {",
				"hasPendingWorkflowActivity: Boolean!",
				"): WorkflowActivityConnection!",
			},
			queryContains: []string{
				"query GetControlWorkflowActivityTimeline($controlId: ID!",
				"query GetVendorWorkflowActivityTimeline($vendorId: ID!",
				"actionKey",
				"workflowResponses {",
				"respondedAt",
			},
			schemaNotExpect: []string{"extend type Note {", "extend type Risk {", "extend type WorkflowActivity {"},
		},
		{
			name:  "writes nothing without eligible types",
			nodes: workflowActivityNodes(&gen.Type{Name: "Note", Fields: []*gen.Field{{Name: "text"}}}),
		},
		{
			name:  "writes nothing for eligible types without the annotation",
			nodes: workflowActivityNodes(eligibleNode("Control")),
		},
		{
			name:  "writes nothing for annotated types without eligible fields",
			nodes: workflowActivityNodes(&gen.Type{Name: "Note", Fields: []*gen.Field{{Name: "text"}}, Annotations: gen.Annotations{entx.WorkflowEnabledAnnotationName: entx.WorkflowEnabled()}}),
		},
		{
			name:  "writes nothing without the workflow activity schemas",
			nodes: []*gen.Type{enabledNode("Control")},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			schemaDir := filepath.Join(t.TempDir(), "schema")
			queryDir := filepath.Join(t.TempDir(), "query")
			require.NoError(t, os.Mkdir(schemaDir, 0o755))
			require.NoError(t, os.Mkdir(queryDir, 0o755))

			err := GenWorkflowActivity(schemaDir, queryDir)(mockGenerator{}).Generate(&gen.Graph{Nodes: tt.nodes})
			require.NoError(t, err)

			schema, schemaErr := os.ReadFile(filepath.Join(schemaDir, workflowActivityFile))
			query, queryErr := os.ReadFile(filepath.Join(queryDir, workflowActivityFile))

			if !tt.expectFiles {
				assert.True(t, os.IsNotExist(schemaErr))
				assert.True(t, os.IsNotExist(queryErr))

				return
			}

			require.NoError(t, schemaErr)
			require.NoError(t, queryErr)

			for _, expected := range tt.schemaContains {
				assert.Contains(t, string(schema), expected)
			}

			for _, expected := range tt.queryContains {
				assert.Contains(t, string(query), expected)
			}

			for _, unexpected := range tt.schemaNotExpect {
				assert.NotContains(t, string(schema), unexpected)
			}

			assert.Less(t, strings.Index(string(schema), "extend type Control {"), strings.Index(string(schema), "extend type Vendor {"))
		})
	}
}
