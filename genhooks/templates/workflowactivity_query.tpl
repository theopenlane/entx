{{- range .Types }}
query Get{{ .Name }}WorkflowActivityTimeline(${{ .Name | ToLowerCamel }}Id: ID!, $first: Int, $last: Int, $after: Cursor, $before: Cursor, $orderBy: [WorkflowActivityOrder!], $where: WorkflowActivityWhereInput) {
  {{ .Name | ToLowerCamel }}(id: ${{ .Name | ToLowerCamel }}Id) {
    id
    hasPendingWorkflowActivity
    workflowActivityTimeline(
      first: $first
      last: $last
      after: $after
      before: $before
      orderBy: $orderBy
      where: $where
    ) {
      totalCount
      pageInfo {
        startCursor
        endCursor
        hasPreviousPage
        hasNextPage
      }
      edges {
        node {
          {{- range $.ActivityFields }}
          {{ . }}
          {{- end }}
          workflowResponses {
            edges {
              node {
                {{- range $.ResponseFields }}
                {{ . }}
                {{- end }}
              }
            }
          }
        }
      }
    }
  }
}
{{ end }}
