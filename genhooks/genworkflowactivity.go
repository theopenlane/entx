package genhooks

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"text/template"

	"entgo.io/ent/entc/gen"
	"github.com/99designs/gqlgen/codegen/templates"

	"github.com/theopenlane/entx/entityops"
)

const (
	// workflowActivityNode is the schema holding a record's workflow timeline entries
	workflowActivityNode = "WorkflowActivity"
	// workflowResponseNode is the schema holding the people a step asked
	workflowResponseNode = "WorkflowResponse"
	// workflowActivityFile is the file the generated schema and queries are written to
	workflowActivityFile = "workflowactivityfields.graphql"
	// workflowActivityFileMode is the mode of the generated files
	workflowActivityFileMode = 0o600
)

// workflowActivityData is the data for the workflow activity templates
type workflowActivityData struct {
	// Types are the workflow-enabled types
	Types []workflowActivityType
	// ActivityFields are the fields queried on a timeline entry
	ActivityFields []string
	// ResponseFields are the fields queried on a person asked
	ResponseFields []string
}

// workflowActivityType is one workflow-enabled type
type workflowActivityType struct {
	// Name is the type name
	Name string
}

// GenWorkflowActivity gives every workflow-enabled type its workflow activity fields and client query
func GenWorkflowActivity(graphSchemaDir, graphQueryDir string) gen.Hook {
	return func(next gen.Generator) gen.Generator {
		return gen.GenerateFunc(func(g *gen.Graph) error {
			data := workflowActivityData{}

			for _, node := range g.Nodes {
				enabled, err := entityops.WorkflowEnabled(node)
				if err != nil {
					return err
				}

				switch {
				case node.Name == workflowActivityNode:
					data.ActivityFields = getFieldNames(node.Fields)
				case node.Name == workflowResponseNode:
					data.ResponseFields = getFieldNames(node.Fields)
				case enabled && !isHistorySchema(node):
					data.Types = append(data.Types, workflowActivityType{Name: node.Name})
				}
			}

			if len(data.Types) == 0 || len(data.ActivityFields) == 0 || len(data.ResponseFields) == 0 {
				return next.Generate(g)
			}

			slices.SortFunc(data.Types, func(a, b workflowActivityType) int { return strings.Compare(a.Name, b.Name) })

			if err := writeWorkflowActivityFile("workflowactivity_schema.tpl", graphSchemaDir, data); err != nil {
				return err
			}

			if err := writeWorkflowActivityFile("workflowactivity_query.tpl", graphQueryDir, data); err != nil {
				return err
			}

			return next.Generate(g)
		})
	}
}

// writeWorkflowActivityFile renders a template into the workflow activity file of a directory
func writeWorkflowActivityFile(name, dir string, data workflowActivityData) error {
	tmpl, err := template.New(name).Funcs(template.FuncMap{"ToLowerCamel": templates.ToGoPrivate}).ParseFS(_templates, "templates/"+name)
	if err != nil {
		return err
	}

	var out strings.Builder
	if err := tmpl.Execute(&out, data); err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(dir, workflowActivityFile), []byte(out.String()), workflowActivityFileMode)
}
