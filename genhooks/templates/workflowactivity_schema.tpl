{{- range .Types }}
extend type {{ .Name }} {
    """
    Indicates if a workflow step is waiting on a person for this {{ .Name | ToLowerCamel }}
    """
    hasPendingWorkflowActivity: Boolean!
    """
    Returns what workflows have done to this {{ .Name | ToLowerCamel }} and what they are waiting on
    """
    workflowActivityTimeline(
        after: Cursor
        first: Int
        before: Cursor
        last: Int
        orderBy: [WorkflowActivityOrder!]
        where: WorkflowActivityWhereInput
    ): WorkflowActivityConnection!
}
{{ end }}
