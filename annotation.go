package entx

import (
	"encoding/json"

	"entgo.io/contrib/entgql"
	"entgo.io/ent/entc/gen"
	"entgo.io/ent/entc/load"
	"entgo.io/ent/schema"
	"github.com/samber/lo"
)

// DecodableAnnotation is an annotation that can decode itself from a raw value
type DecodableAnnotation interface {
	schema.Annotation
	Decode(annotation any) error
}

// CascadeAnnotationName is a name for our cascading delete annotation
var CascadeAnnotationName = "OPENLANE_CASCADE"

// CascadeThroughAnnotationName is a name for our cascading through edge delete annotation
var CascadeThroughAnnotationName = "OPENLANE_CASCADE_THROUGH"

// SchemaGenAnnotationName is a name for our graphql schema generation annotation
var SchemaGenAnnotationName = "OPENLANE_SCHEMAGEN"

// QueryGenAnnotationName is a name for our graphql query generation annotation
var QueryGenAnnotationName = "OPENLANE_QUERYGEN"

// SearchFieldAnnotationName is a name for the search field annotation
var SearchFieldAnnotationName = "OPENLANE_SEARCH"

// FeatureVisibilityAnnotationName is the annotation name used to flag schema visibility
var FeatureVisibilityAnnotationName = "OPENLANE_SCHEMA_VISIBILITY"

// WorkflowEligibleAnnotationName is the annotation name for workflow-eligible fields
var WorkflowEligibleAnnotationName = "OPENLANE_WORKFLOW_ELIGIBLE"

// TaskRuleAnnotationName is the annotation name for suggested-task generation rules
var TaskRuleAnnotationName = "OPENLANE_TASK_RULE"

// WebhookPayloadFieldAnnotationName is the annotation name for fields to include in webhook payloads
var WebhookPayloadFieldAnnotationName = "OPENLANE_WEBHOOK_PAYLOAD_FIELD"

// CaseInsensitiveFieldAnnotationName is the annotation name for case-insensitive ingest change detection
var CaseInsensitiveFieldAnnotationName = "OPENLANE_CASE_INSENSITIVE_FIELD"

// MatchAlternativeFieldAnnotationName is the annotation name for extra columns a field's ingest lookup matches
var MatchAlternativeFieldAnnotationName = "OPENLANE_MATCH_ALTERNATIVE_FIELD"

// CSVReferenceAnnotationName is the annotation name for CSV reference field mappings
var CSVReferenceAnnotationName = "OPENLANE_CSV_REFERENCE"

// IntegrationMappingFieldAnnotationName is the annotation name for integration mapping fields
var IntegrationMappingFieldAnnotationName = "OPENLANE_INTEGRATION_MAPPING_FIELD"

// IntegrationMappingSchemaAnnotationName is the annotation name for integration mapping schemas
var IntegrationMappingSchemaAnnotationName = "OPENLANE_INTEGRATION_MAPPING_SCHEMA"

// FileCategoryAnnotationName is the annotation name for default file categories.
var FileCategoryAnnotationName = "OPENLANE_FILE_CATEGORY"

// AnonymousFieldAnnotationName is the annotation name for a field anonymous callers may set in mutations
var AnonymousFieldAnnotationName = "OPENLANE_ANONYMOUS_FIELD"

// FGACrudAnnotationName is the annotation name for crud operations
var FGACrudAnnotationName = "OPENLANE_FGA_CRUD_OPERATIONS"

// FGACrudParentAnnotationName is the annotation name for parent objects for crud operations
var FGACrudParentAnnotationName = "OPENLANE_FGA_PARENT_CRUD_OPERATIONS"

// GroupPermissionsEnabledName is the annotation name for group permissions enabled on the object
var GroupPermissionsEnabledName = "OPENLANE_GROUP_PERMISSIONS_ENABLED"

// OrgOwnedSchemaName is the annotation name for org owned schemas
var OrgOwnedSchemaName = "OPENLANE_ORG_OWNED_SCHEMA"

// SystemOwnedSchemaName is the annotation name for org owned schemas
var SystemOwnedSchemaName = "OPENLANE_SYSTEM_OWNED_SCHEMA"

// ConsoleRouteAnnotationName is the annotation name for console routes on schemas
var ConsoleRouteAnnotationName = "OPENLANE_CONSOLE_ROUTE"

// DisplayNameAnnotationName is the annotation name for a schema's display-name field
var DisplayNameAnnotationName = "OPENLANE_DISPLAY_NAME"

// MentionSourceAnnotationName is the annotation name for mention-scanned rich-text fields
var MentionSourceAnnotationName = "OPENLANE_MENTION_SOURCE"

// ApprovalStatusAnnotationName is the annotation name for a schema's approval-status field
var ApprovalStatusAnnotationName = "OPENLANE_APPROVAL_STATUS"

// ApprovalApproverAnnotationName is the annotation name for a schema's approval-approver field
var ApprovalApproverAnnotationName = "OPENLANE_APPROVAL_APPROVER"

// PersonEmailAnnotationName is the annotation name for the field holding the address a row's person is reached at
var PersonEmailAnnotationName = "OPENLANE_PERSON_EMAIL"

// PeopleEdgeAnnotationName is the annotation name for the edge leading to the people a row stands for
var PeopleEdgeAnnotationName = "OPENLANE_PEOPLE_EDGE"

// DirectWriteAnnotationName is the annotation name for schemas entityops writes without GraphQL mutation inputs
var DirectWriteAnnotationName = "OPENLANE_DIRECT_WRITE"

// UsageLimitedAnnotationName is the annotation name for schemas whose rows a usage limit can cap
var UsageLimitedAnnotationName = "OPENLANE_USAGE_LIMITED"

// WorkflowEnabledAnnotationName is the annotation name for schemas that get workflow lookups and activity fields generated
var WorkflowEnabledAnnotationName = "OPENLANE_WORKFLOW_ENABLED"

// BulkCreateAnnotationName is the annotation to determine if to sequentially create
// bulk items or use the bulk builders.
var BulkCreateAnnotationName = "OPENLANE_BULK_CREATE_METHOD"

// CascadeAnnotation is an annotation used to indicate that an edge should be cascaded
type CascadeAnnotation struct {
	Field string
}

// CascadeThroughAnnotation is an annotation used to indicate that an edge should be cascaded through
type CascadeThroughAnnotation struct {
	Schemas []ThroughCleanup
}

// ThroughCleanup is a struct used to indicate the field and through edge to cascade through
type ThroughCleanup struct {
	Field   string
	Through string
}

// SchemaGenAnnotation is an annotation used to indicate that schema generation should be skipped for this type
// When Skip is true, the search schema generation is always skipped
// SkipSearch allow for schemas to be be opt out of search schema generation
type SchemaGenAnnotation struct {
	// Skip indicates that the schema generation should be skipped for this type
	Skip bool
	// SkipSearch indicates that the schema should not be searchable
	// Schemas are also not searchable if no fields are marked as searchable
	SkipSearch bool
}

// QueryGenAnnotation is an annotation used to indicate that query generation should be skipped for this type
type QueryGenAnnotation struct {
	Skip bool
}

// SearchFieldAnnotation is an annotation used to indicate that the field should be searchable
type SearchFieldAnnotation struct {
	// Searchable indicates that the field should be searchable
	Searchable bool
	// ExcludeAdmin indicates that the field will be excluded from the admin search which includes all fields by default
	ExcludeAdmin bool
	// JSONPath is the path to the field in the JSON object
	JSONPath string
	// JSONDotPath is the path to the field in the JSON object using dot notation
	JSONDotPath string
}

// WorkflowEligibleAnnotation is an annotation used to indicate that a field can be modified via workflow proposed changes
type WorkflowEligibleAnnotation struct {
	// Eligible indicates that the field can be included in workflow definitions and modified via proposed changes
	Eligible bool
}

// TaskRuleTrigger selects which mutation operations a TaskRuleSpec is evaluated on
type TaskRuleTrigger string

const (
	// TaskRuleOnCreateOrUpdate evaluates the rule on both create and update. This is the default
	// when Trigger is left unset, since most fields remain editable after creation
	TaskRuleOnCreateOrUpdate TaskRuleTrigger = "createOrUpdate"
	// TaskRuleOnCreateOnly evaluates the rule only when the entity is created; opt into this for
	// fields that can't change afterward (e.g. onboarding's answers)
	TaskRuleOnCreateOnly TaskRuleTrigger = "createOnly"
)

// TaskRuleSpec declares one suggested-task trigger: a CEL condition plus the RuleID a runtime
// engine uses to look up the task's template content
type TaskRuleSpec struct {
	// RuleID identifies which task template to render at rule evaluation time
	RuleID string
	// Expression is a CEL boolean expression; empty always fires
	Expression string
	// EachElement, when set, is a CEL expression resolving to a list within "value"
	EachElement string
	// Trigger selects create-and-update (the default, zero value) or create-only evaluation
	Trigger TaskRuleTrigger
}

// TaskRuleAnnotation marks a field (or schema, via SchemaTaskRule) as a source of suggested-task
// generation. Each rule is evaluated independently when the owning entity is created (or updated,
// for consumers that opt a schema into update-triggering)
type TaskRuleAnnotation struct {
	Rules []TaskRuleSpec
}

// WebhookPayloadFieldAnnotation is an annotation used to indicate that a field should be included in webhook payloads
type WebhookPayloadFieldAnnotation struct {
	// Include indicates that the field should be included in webhook payloads
	Include bool
}

// CaseInsensitiveFieldAnnotation marks a field compared case-insensitively in ingest change detection
type CaseInsensitiveFieldAnnotation struct {
	// CaseInsensitive compares the field case-insensitively in ingest change detection
	CaseInsensitive bool
}

// MatchAlternativeFieldAnnotation lists other columns of the same schema a field's ingest lookup also matches against
type MatchAlternativeFieldAnnotation struct {
	// Fields are the snake_case column names matched alongside the annotated field
	Fields []string
}

// CSVReferenceAnnotation is an annotation used to map CSV columns to ID fields via lookups
// All lookups are automatically scoped to the organization context from the request.
type CSVReferenceAnnotation struct {
	// CSVColumn is the friendly CSV header name that users will see (e.g., AssignedToUserEmail)
	CSVColumn string
	// MatchField is the field on the target entity to match against (e.g., email, name, ref_code)
	MatchField string
	// TargetEntity optionally specifies the target entity type when it cannot be inferred from edges
	TargetEntity string
	// CreateIfMissing allows auto-creation of missing records during CSV import (e.g., platforms)
	CreateIfMissing bool
	// ChildField is the string field on the edge's target entity set from the column, creating one linked child per row
	ChildField string
}

// IntegrationMappingFieldAnnotation marks a field as part of an integration mapping target.
// Key is optional; when empty, generators should derive the GraphQL input field name
// from the ent field name (lowerCamel, with initialisms preserved).
type IntegrationMappingFieldAnnotation struct {
	// Key is the mapping output key (GraphQL input field name).
	Key string
	// LookupKey indicates the field participates in stock ingest lookup matching
	LookupKey bool
	// SystemControlled excludes the field from provider mappings
	SystemControlled bool
	// Volatile excludes the field from triggering an ingest change
	Volatile bool
}

// IntegrationMappingSchemaAnnotation marks a schema as an integration mapping target.
// When present, generators should include all eligible fields by default.
type IntegrationMappingSchemaAnnotation struct {
	// StockPersist enables the generated stock ingest mapping and preparation semantics.
	StockPersist bool
	// Include restricts mapping to a specific set of ent field names (snake_case).
	Include []string
	// Exclude removes specific ent field names (snake_case) from mapping.
	Exclude []string
	// LookupAlternatives declares the ordered composite ingest lookup keys as snake_case field name sets
	LookupAlternatives [][]string
	// LookupWhereNull limits lookup matches to rows where these snake_case fields are null, mirroring a partial unique index
	LookupWhereNull []string
	// InstanceScoped treats same-key records from different source instances as distinct rows
	InstanceScoped bool
}

// FileCategoryAnnotation marks a schema with a default file category for uploads.
type FileCategoryAnnotation struct {
	Category string
}

// AnonymousFieldAnnotation marks a field anonymous callers may set in create and update mutations,
// every other mutation input field is rejected for anonymous callers
type AnonymousFieldAnnotation struct{}

// ConsoleRouteAnnotation declares how console URLs are built for a schema's objects.
// Every unset field falls back to convention: Base defaults to the schema's plural table
// name and object IDs default to a path segment. The annotation's presence also opts a
// schema into route generation when it is outside the entity-operations registry
type ConsoleRouteAnnotation struct {
	// Base is the console landing path for the schema (e.g. "automation/tasks")
	Base string
	// IDParam routes object links through a query parameter (base?<IDParam>=<id>) instead
	// of a path segment
	IDParam string
	// Suffix is a path segment appended after the object ID (e.g. "view"); mutually
	// exclusive with IDParam
	Suffix string
}

// SnapshotRemovalAnnotationName is the annotation name for a schema's removed_at-style field
var SnapshotRemovalAnnotationName = "OPENLANE_SNAPSHOT_REMOVAL"

// FieldSourceManagedAnnotationName is the annotation name for fields whose value is owned by the upstream source
var FieldSourceManagedAnnotationName = "OPENLANE_FIELD_SOURCE_MANAGED"

// CatalogEdgeAnnotationName is the annotation name for the self edge pointing at a schema's catalog row
var CatalogEdgeAnnotationName = "OPENLANE_CATALOG_EDGE"

// CatalogManagedDirectiveName is the GraphQL directive on catalog-copied fields
const CatalogManagedDirectiveName = "catalogManaged"

// DisplayNameAnnotation marks the single field carrying a schema's display name; at most
// one field per schema may carry it
type DisplayNameAnnotation struct{}

// SnapshotRemovalAnnotation marks the field recording when a record was removed from its source
type SnapshotRemovalAnnotation struct {
	// Episodic treats removal as a recurring observation rather than a permanent tombstone
	Episodic bool
}

// FieldSourceManagedAnnotation marks a field copied from the catalog row and kept in sync by refresh
type FieldSourceManagedAnnotation struct{}

// CatalogEdgeAnnotation marks the unique self edge whose foreign key points at the catalog row
type CatalogEdgeAnnotation struct{}

// MentionSourceAnnotation marks a rich-text field scanned for mentions; the generator
// classifies the field by its ent type: JSON fields carry the slate document and string
// fields carry the plain-text fallback
type MentionSourceAnnotation struct{}

// ApprovalStatusAnnotation marks the enum field carrying a schema's approval status
type ApprovalStatusAnnotation struct{}

// ApprovalApproverAnnotation marks the group-id field resolving a schema's approvers
type ApprovalApproverAnnotation struct{}

// PersonEmailAnnotation marks the string field holding the address a row's person is reached at, such as an identity holder's email
type PersonEmailAnnotation struct{}

// PeopleEdgeAnnotation marks the edge leading to the people a row stands for, such as an identity holder's user or an entity's contacts
type PeopleEdgeAnnotation struct{}

// DirectWriteAnnotation marks a schema with no GraphQL create or update input whose rows entityops still creates and updates, such as a workflow instance
type DirectWriteAnnotation struct{}

// UsageLimitedAnnotation marks a schema whose rows a usage limit can cap, such as vulnerabilities per organization
type UsageLimitedAnnotation struct{}

// WorkflowEnabledAnnotation marks a workflow-eligible schema that gets workflow lookups and activity fields generated
type WorkflowEnabledAnnotation struct{}

// FGACrudAnnotation marks the crud operations that are allowed for the schema to generate crud tuples
// If this annotation is not added, it uses the default based on annotations and policies on the schema
type FGACrudAnnotation struct {
	// Skip mode used for fga crud generation
	Skip FGASkipMode
}

// FGAParentCrudAnnotation indicates parent permission inheritance, e.g. organization setting updates can be inherited via
// permissions to organization
type FGAParentCrudAnnotation struct {
	// ParentSchemas are schemas that will also give access to this schema
	ParentSchemas []string
}

// GroupPermissionsEnabled marks the schema as having group permissions enabled
type GroupPermissionsEnabled struct{}

// OrgOwnedSchema marks the schema as being org owned
type OrgOwnedSchema struct{}

// SystemOwnedSchema marks the schema as being able to have system owned objects
type SystemOwnedSchema struct{}

// Name returns the name of the CascadeAnnotation
func (a CascadeAnnotation) Name() string {
	return CascadeAnnotationName
}

// Name returns the name of the CascadeThroughAnnotation
func (a CascadeThroughAnnotation) Name() string {
	return CascadeThroughAnnotationName
}

// Name returns the name of the SchemaGenAnnotation
func (a SchemaGenAnnotation) Name() string {
	return SchemaGenAnnotationName
}

// Name returns the name of the QueryGenAnnotation
func (a QueryGenAnnotation) Name() string {
	return QueryGenAnnotationName
}

// Name returns the name of the SearchFieldAnnotation
func (a SearchFieldAnnotation) Name() string {
	return SearchFieldAnnotationName
}

// Name returns the name of the WorkflowEligibleAnnotation
func (a WorkflowEligibleAnnotation) Name() string {
	return WorkflowEligibleAnnotationName
}

// Name returns the name of the TaskRuleAnnotation
func (a TaskRuleAnnotation) Name() string {
	return TaskRuleAnnotationName
}

// Name returns the name of the WebhookPayloadFieldAnnotation
func (a WebhookPayloadFieldAnnotation) Name() string {
	return WebhookPayloadFieldAnnotationName
}

// Name returns the name of the CaseInsensitiveFieldAnnotation
func (a CaseInsensitiveFieldAnnotation) Name() string {
	return CaseInsensitiveFieldAnnotationName
}

// Name returns the name of the MatchAlternativeFieldAnnotation
func (a MatchAlternativeFieldAnnotation) Name() string {
	return MatchAlternativeFieldAnnotationName
}

// Name returns the name of the CSVReferenceAnnotation
func (a CSVReferenceAnnotation) Name() string {
	return CSVReferenceAnnotationName
}

// Name returns the name of the IntegrationMappingFieldAnnotation
func (a IntegrationMappingFieldAnnotation) Name() string {
	return IntegrationMappingFieldAnnotationName
}

// Name returns the name of the IntegrationMappingSchemaAnnotation
func (a IntegrationMappingSchemaAnnotation) Name() string {
	return IntegrationMappingSchemaAnnotationName
}

// Name returns the name of the FileCategoryAnnotation
func (a FileCategoryAnnotation) Name() string {
	return FileCategoryAnnotationName
}

// Name returns the name of the AnonymousFieldAnnotation
func (a AnonymousFieldAnnotation) Name() string {
	return AnonymousFieldAnnotationName
}

// Name returns the name of the ConsoleRouteAnnotation
func (a ConsoleRouteAnnotation) Name() string {
	return ConsoleRouteAnnotationName
}

// Name returns the name of the DisplayNameAnnotation
func (a DisplayNameAnnotation) Name() string {
	return DisplayNameAnnotationName
}

// Name returns the name of the MentionSourceAnnotation
func (a MentionSourceAnnotation) Name() string {
	return MentionSourceAnnotationName
}

// Name returns the name of the SnapshotRemovalAnnotation
func (a SnapshotRemovalAnnotation) Name() string {
	return SnapshotRemovalAnnotationName
}

// Name returns the name of the FieldSourceManagedAnnotation
func (a FieldSourceManagedAnnotation) Name() string {
	return FieldSourceManagedAnnotationName
}

// Name returns the name of the CatalogEdgeAnnotation
func (a CatalogEdgeAnnotation) Name() string {
	return CatalogEdgeAnnotationName
}

// Name returns the name of the ApprovalStatusAnnotation
func (a ApprovalStatusAnnotation) Name() string {
	return ApprovalStatusAnnotationName
}

// Name returns the name of the ApprovalApproverAnnotation
func (a ApprovalApproverAnnotation) Name() string {
	return ApprovalApproverAnnotationName
}

// Name returns the name of the PersonEmailAnnotation
func (a PersonEmailAnnotation) Name() string {
	return PersonEmailAnnotationName
}

// Name returns the name of the PeopleEdgeAnnotation
func (a PeopleEdgeAnnotation) Name() string {
	return PeopleEdgeAnnotationName
}

// Name returns the name of the DirectWriteAnnotation
func (a DirectWriteAnnotation) Name() string {
	return DirectWriteAnnotationName
}

// Name returns the name of the UsageLimitedAnnotation
func (a UsageLimitedAnnotation) Name() string {
	return UsageLimitedAnnotationName
}

// Name returns the name of the WorkflowEnabledAnnotation
func (a WorkflowEnabledAnnotation) Name() string {
	return WorkflowEnabledAnnotationName
}

// Name returns the name of the FGACrudAnnotation
func (a FGACrudAnnotation) Name() string {
	return FGACrudAnnotationName
}

// Name returns the name of the FGAParentCrudAnnotation
func (a FGAParentCrudAnnotation) Name() string {
	return FGACrudParentAnnotationName
}

// Name returns the name of the GroupPermissionsEnabled
func (a GroupPermissionsEnabled) Name() string {
	return GroupPermissionsEnabledName
}

// Name returns the name of the OrgOwnedSchema
func (a OrgOwnedSchema) Name() string {
	return OrgOwnedSchemaName
}

// Name returns the name of the SystemOwnedSchema
func (a SystemOwnedSchema) Name() string {
	return SystemOwnedSchemaName
}

// CascadeAnnotationField sets the field name of the edge containing the ID of a record from the current schema
func CascadeAnnotationField(fieldname string) *CascadeAnnotation {
	return &CascadeAnnotation{
		Field: fieldname,
	}
}

// CascadeThroughAnnotationField sets the field name of the edge containing the ID of a record from the current schema
func CascadeThroughAnnotationField(schemas []ThroughCleanup) *CascadeThroughAnnotation {
	return &CascadeThroughAnnotation{
		Schemas: schemas,
	}
}

// SchemaGenSkip sets whether the schema generation should be skipped for this type
func SchemaGenSkip(skip bool) *SchemaGenAnnotation {
	return &SchemaGenAnnotation{
		Skip: skip,
	}
}

// SchemaSearchable sets if the schema should be searchable and generated in the search schema template
func SchemaSearchable(s bool) *SchemaGenAnnotation {
	return &SchemaGenAnnotation{
		SkipSearch: !s,
	}
}

// FileCategory marks a schema with the default category for files attached to it.
func FileCategory(category string) FileCategoryAnnotation {
	return FileCategoryAnnotation{
		Category: category,
	}
}

// AnonymousField marks a field anonymous callers may set in create and update mutations
func AnonymousField() AnonymousFieldAnnotation {
	return AnonymousFieldAnnotation{}
}

// ConsoleRouteOption configures a ConsoleRouteAnnotation deviation from convention
type ConsoleRouteOption func(*ConsoleRouteAnnotation)

// WithConsoleBase overrides the console landing path for a schema
func WithConsoleBase(base string) ConsoleRouteOption {
	return func(a *ConsoleRouteAnnotation) {
		a.Base = base
	}
}

// WithConsoleIDParam routes object links through a query parameter instead of a path segment
func WithConsoleIDParam(param string) ConsoleRouteOption {
	return func(a *ConsoleRouteAnnotation) {
		a.IDParam = param
	}
}

// WithConsoleSuffix appends a path segment after the object ID in object links
func WithConsoleSuffix(suffix string) ConsoleRouteOption {
	return func(a *ConsoleRouteAnnotation) {
		a.Suffix = suffix
	}
}

// ConsoleRoute declares a schema's console route; with no options it opts the schema into
// route generation with full convention defaults
func ConsoleRoute(opts ...ConsoleRouteOption) ConsoleRouteAnnotation {
	ann := ConsoleRouteAnnotation{}
	for _, opt := range opts {
		opt(&ann)
	}

	return ann
}

// DisplayName marks a field as the schema's display-name field
func DisplayName() DisplayNameAnnotation {
	return DisplayNameAnnotation{}
}

// MentionSource marks a rich-text field for mention scanning
func MentionSource() MentionSourceAnnotation {
	return MentionSourceAnnotation{}
}

// SnapshotRemovalBuilder provides a fluent interface for SnapshotRemovalAnnotation
type SnapshotRemovalBuilder struct {
	annotation SnapshotRemovalAnnotation
}

// SnapshotRemoval marks the field recording when a record was removed from its source
func SnapshotRemoval() *SnapshotRemovalBuilder {
	return &SnapshotRemovalBuilder{}
}

// Episodic marks removal as a recurring observation rather than a permanent tombstone
func (b *SnapshotRemovalBuilder) Episodic() *SnapshotRemovalBuilder {
	b.annotation.Episodic = true

	return b
}

// Name returns the annotation name, implementing the ent Annotation interface
func (b *SnapshotRemovalBuilder) Name() string {
	return b.annotation.Name()
}

// MarshalJSON serializes the builder as the underlying SnapshotRemovalAnnotation
func (b *SnapshotRemovalBuilder) MarshalJSON() ([]byte, error) {
	return json.Marshal(b.annotation)
}

// Decode unmarshalls the SnapshotRemovalAnnotation
func (a *SnapshotRemovalAnnotation) Decode(annotation any) error {
	return DecodeAnnotation(annotation, a)
}

// FieldSourceManagedBuilder provides a fluent interface for FieldSourceManagedAnnotation
type FieldSourceManagedBuilder struct {
	annotation FieldSourceManagedAnnotation
}

// FieldSourceManaged marks a field whose value is owned by its upstream source and overwritten on refresh or reconcile
func FieldSourceManaged() *FieldSourceManagedBuilder {
	return &FieldSourceManagedBuilder{}
}

// Name returns the annotation name, implementing the ent Annotation interface
func (b *FieldSourceManagedBuilder) Name() string {
	return b.annotation.Name()
}

// MarshalJSON serializes the builder as the underlying FieldSourceManagedAnnotation
func (b *FieldSourceManagedBuilder) MarshalJSON() ([]byte, error) {
	return json.Marshal(b.annotation)
}

// Decode unmarshalls the FieldSourceManagedAnnotation
func (a *FieldSourceManagedAnnotation) Decode(annotation any) error {
	return DecodeAnnotation(annotation, a)
}

// CatalogEdgeBuilder provides a fluent interface for CatalogEdgeAnnotation
type CatalogEdgeBuilder struct {
	annotation CatalogEdgeAnnotation
}

// CatalogEdge marks the unique self edge whose foreign key points at the catalog row
func CatalogEdge() *CatalogEdgeBuilder {
	return &CatalogEdgeBuilder{}
}

// Name returns the annotation name, implementing the ent Annotation interface
func (b *CatalogEdgeBuilder) Name() string {
	return b.annotation.Name()
}

// MarshalJSON serializes the builder as the underlying CatalogEdgeAnnotation
func (b *CatalogEdgeBuilder) MarshalJSON() ([]byte, error) {
	return json.Marshal(b.annotation)
}

// CatalogManagedField marks a catalog-copied field and adds the @catalogManaged directive
func CatalogManagedField() []schema.Annotation {
	return []schema.Annotation{
		FieldSourceManaged(),
		entgql.Directives(entgql.NewDirective(CatalogManagedDirectiveName)),
	}
}

// ApprovalStatus marks the enum field carrying a schema's approval status
func ApprovalStatus() ApprovalStatusAnnotation {
	return ApprovalStatusAnnotation{}
}

// ApprovalApprover marks the group-id field resolving a schema's approvers
func ApprovalApprover() ApprovalApproverAnnotation {
	return ApprovalApproverAnnotation{}
}

// PersonEmail marks the string field holding the address a row's person is reached at
func PersonEmail() PersonEmailAnnotation {
	return PersonEmailAnnotation{}
}

// PeopleEdge marks the edge leading to the people a row stands for
func PeopleEdge() PeopleEdgeAnnotation {
	return PeopleEdgeAnnotation{}
}

// DirectWrite marks a schema entityops creates and updates without GraphQL mutation inputs
func DirectWrite() DirectWriteAnnotation {
	return DirectWriteAnnotation{}
}

// UsageLimited marks a schema whose rows a usage limit can cap
func UsageLimited() UsageLimitedAnnotation {
	return UsageLimitedAnnotation{}
}

// WorkflowEnabled marks a workflow-eligible schema that gets workflow lookups and activity fields generated
func WorkflowEnabled() WorkflowEnabledAnnotation {
	return WorkflowEnabledAnnotation{}
}

// QueryGenSkip sets whether the query generation should be skipped for this type
func QueryGenSkip(skip bool) *QueryGenAnnotation {
	return &QueryGenAnnotation{
		Skip: skip,
	}
}

// IntegrationMappingFieldBuilder provides a fluent interface for IntegrationMappingFieldAnnotation.
type IntegrationMappingFieldBuilder struct {
	annotation IntegrationMappingFieldAnnotation
}

// IntegrationMappingSchemaBuilder provides a fluent interface for IntegrationMappingSchemaAnnotation.
type IntegrationMappingSchemaBuilder struct {
	annotation IntegrationMappingSchemaAnnotation
}

// IntegrationMappingField returns a builder for an integration mapping field annotation.
// The mapping key is derived from the ent field name unless explicitly overridden.
func IntegrationMappingField() *IntegrationMappingFieldBuilder {
	return &IntegrationMappingFieldBuilder{
		annotation: IntegrationMappingFieldAnnotation{},
	}
}

// IntegrationMappingSchema returns a builder for an integration mapping schema annotation.
func IntegrationMappingSchema() *IntegrationMappingSchemaBuilder {
	return &IntegrationMappingSchemaBuilder{
		annotation: IntegrationMappingSchemaAnnotation{},
	}
}

// StockPersist enables the generated stock ingest mapping and preparation semantics.
func (b *IntegrationMappingSchemaBuilder) StockPersist() *IntegrationMappingSchemaBuilder {
	b.annotation.StockPersist = true

	return b
}

// Key overrides the mapping output key (GraphQL input field name)
func (b *IntegrationMappingFieldBuilder) Key(key string) *IntegrationMappingFieldBuilder {
	b.annotation.Key = key

	return b
}

// LookupKey marks the field as part of the stock ingest lookup key
func (b *IntegrationMappingFieldBuilder) LookupKey() *IntegrationMappingFieldBuilder {
	b.annotation.LookupKey = true

	return b
}

// SystemControlled excludes the field from provider mappings
func (b *IntegrationMappingFieldBuilder) SystemControlled() *IntegrationMappingFieldBuilder {
	b.annotation.SystemControlled = true

	return b
}

// Volatile excludes the field from triggering an ingest change
func (b *IntegrationMappingFieldBuilder) Volatile() *IntegrationMappingFieldBuilder {
	b.annotation.Volatile = true

	return b
}

// Include restricts mapping to a specific set of ent field names (snake_case)
func (b *IntegrationMappingSchemaBuilder) Include(fields ...string) *IntegrationMappingSchemaBuilder {
	b.annotation.Include = append(b.annotation.Include, fields...)

	return b
}

// Exclude removes specific ent field names (snake_case) from mapping
func (b *IntegrationMappingSchemaBuilder) Exclude(fields ...string) *IntegrationMappingSchemaBuilder {
	b.annotation.Exclude = append(b.annotation.Exclude, fields...)

	return b
}

// LookupAlternative appends one ordered composite ingest lookup key of snake_case field names
func (b *IntegrationMappingSchemaBuilder) LookupAlternative(fields ...string) *IntegrationMappingSchemaBuilder {
	b.annotation.LookupAlternatives = append(b.annotation.LookupAlternatives, fields)

	return b
}

// LookupWhereNull limits lookup matches to rows where the given snake_case fields are null
func (b *IntegrationMappingSchemaBuilder) LookupWhereNull(fields ...string) *IntegrationMappingSchemaBuilder {
	b.annotation.LookupWhereNull = append(b.annotation.LookupWhereNull, fields...)

	return b
}

// InstanceScoped marks records with the same natural key but a different source instance as distinct rows
func (b *IntegrationMappingSchemaBuilder) InstanceScoped() *IntegrationMappingSchemaBuilder {
	b.annotation.InstanceScoped = true

	return b
}

// Name returns the annotation name, implementing the ent Annotation interface
func (b *IntegrationMappingFieldBuilder) Name() string {
	return b.annotation.Name()
}

// Name returns the annotation name, implementing the ent Annotation interface
func (b *IntegrationMappingSchemaBuilder) Name() string {
	return b.annotation.Name()
}

// Merge combines a schema-level mapping annotation with the mixed-in one
func (b *IntegrationMappingSchemaBuilder) Merge(other schema.Annotation) schema.Annotation {
	override, ok := other.(*IntegrationMappingSchemaBuilder)
	if !ok {
		return b
	}

	merged := IntegrationMappingSchema()
	merged.annotation.StockPersist = b.annotation.StockPersist || override.annotation.StockPersist
	merged.annotation.InstanceScoped = b.annotation.InstanceScoped || override.annotation.InstanceScoped
	merged.annotation.Include = lo.Union(b.annotation.Include, override.annotation.Include)
	merged.annotation.Exclude = lo.Union(b.annotation.Exclude, override.annotation.Exclude)
	merged.annotation.LookupWhereNull = lo.Union(b.annotation.LookupWhereNull, override.annotation.LookupWhereNull)
	merged.annotation.LookupAlternatives = b.annotation.LookupAlternatives

	if len(override.annotation.LookupAlternatives) > 0 {
		merged.annotation.LookupAlternatives = override.annotation.LookupAlternatives
	}

	return merged
}

// MarshalJSON serializes the builder as the underlying IntegrationMappingFieldAnnotation
func (b *IntegrationMappingFieldBuilder) MarshalJSON() ([]byte, error) {
	return json.Marshal(b.annotation)
}

// MarshalJSON serializes the builder as the underlying IntegrationMappingSchemaAnnotation
func (b *IntegrationMappingSchemaBuilder) MarshalJSON() ([]byte, error) {
	return json.Marshal(b.annotation)
}

// FieldJSONPathSearchable returns a new SearchFieldAnnotation with the searchable flag set and the JSONPath set
func FieldJSONPathSearchable(path string) *SearchFieldAnnotation {
	return &SearchFieldAnnotation{
		JSONPath:   path,
		Searchable: true,
	}
}

// FieldJSONDotPathSearchable returns a new SearchFieldAnnotation with the searchable flag set and the JSONDotPath set
func FieldJSONDotPathSearchable(path string) *SearchFieldAnnotation {
	return &SearchFieldAnnotation{
		JSONDotPath: path,
		Searchable:  true,
	}
}

// FieldSearchable returns a new SearchFieldAnnotation with the searchable flag set
func FieldSearchable() *SearchFieldAnnotation {
	return &SearchFieldAnnotation{
		Searchable: true,
	}
}

// FieldAdminSearchable returns a new SearchFieldAnnotation with the exclude admin searchable flag set
func FieldAdminSearchable(s bool) *SearchFieldAnnotation {
	return &SearchFieldAnnotation{
		ExcludeAdmin: !s,
	}
}

// FieldWorkflowEligible returns a new WorkflowEligibleAnnotation with the eligible flag set
func FieldWorkflowEligible() *WorkflowEligibleAnnotation {
	return &WorkflowEligibleAnnotation{
		Eligible: true,
	}
}

// FieldTaskRule attaches one or more suggested-task rules to a field
func FieldTaskRule(rules ...TaskRuleSpec) *TaskRuleAnnotation {
	return &TaskRuleAnnotation{Rules: rules}
}

// SchemaTaskRule attaches one or more unconditional suggested-task rules to the schema itself,
// fired regardless of field values
func SchemaTaskRule(rules ...TaskRuleSpec) *TaskRuleAnnotation {
	return &TaskRuleAnnotation{Rules: rules}
}

// FieldWebhookPayloadField returns a new WebhookPayloadFieldAnnotation with the include flag set
func FieldWebhookPayloadField() *WebhookPayloadFieldAnnotation {
	return &WebhookPayloadFieldAnnotation{
		Include: true,
	}
}

// FieldCaseInsensitive returns a new CaseInsensitiveFieldAnnotation with the flag set
func FieldCaseInsensitive() *CaseInsensitiveFieldAnnotation {
	return &CaseInsensitiveFieldAnnotation{
		CaseInsensitive: true,
	}
}

// FieldMatchAlternative returns a new MatchAlternativeFieldAnnotation so ingest lookups on the field also match the given columns
func FieldMatchAlternative(fields ...string) *MatchAlternativeFieldAnnotation {
	return &MatchAlternativeFieldAnnotation{
		Fields: fields,
	}
}

// CSVRefBuilder provides a fluent interface for building CSVReferenceAnnotation.
// All lookups are automatically scoped to the organization context from the request.
// The target entity is inferred from the edge associated with the annotated ID field.
// Use TargetEntity() only when no edge exists.
//
// Example - annotate a user_id field to be populated from CSV email column:
//
//	field.String("assigned_to_user_id").
//	    Annotations(
//	        entx.CSVRef().
//	            FromColumn("AssignedToEmail").
//	            MatchOn("email"),
//	    )
//
// Example - annotate a group_ids field:
//
//	field.Strings("blocked_group_ids").
//	    Annotations(
//	        entx.CSVRef().
//	            FromColumn("BlockedGroupNames").
//	            MatchOn("name"),
//	    )
//
// Example - specify target entity when no edge exists:
//
//	field.String("control_id").
//	    Annotations(
//	        entx.CSVRef().
//	            FromColumn("ControlRefCode").
//	            MatchOn("ref_code").
//	            TargetEntity("Control"),
//	    )
type CSVRefBuilder struct {
	annotation *CSVReferenceAnnotation
}

// CSVRef starts building a CSV reference annotation
// Place this annotation on ID fields that should be populated from friendly CSV values
func CSVRef() *CSVRefBuilder {
	return &CSVRefBuilder{
		annotation: &CSVReferenceAnnotation{},
	}
}

// FromColumn sets the CSV column header that users will see and provide values in
// For example, "AssignedToEmail" means the CSV will have a column with that header
func (b *CSVRefBuilder) FromColumn(csvColumn string) *CSVRefBuilder {
	b.annotation.CSVColumn = csvColumn

	return b
}

// MatchOn sets the field on the target entity to match against when resolving
// friendly CSV values to IDs. Common values: email, name, ref_code, slug.
func (b *CSVRefBuilder) MatchOn(field string) *CSVRefBuilder {
	b.annotation.MatchField = field

	return b
}

// TargetEntity explicitly sets the target entity type for lookups.
// Only needed when the target cannot be inferred from an edge definition.
func (b *CSVRefBuilder) TargetEntity(entity string) *CSVRefBuilder {
	b.annotation.TargetEntity = entity

	return b
}

// CreateIfMissing enables auto-creation of missing records during CSV import
// only for entities where auto-creation makes sense
func (b *CSVRefBuilder) CreateIfMissing() *CSVRefBuilder {
	b.annotation.CreateIfMissing = true

	return b
}

// CreateChild creates a new record on the annotated edge for each non-empty cell, setting field to the cell value
// and linking it to the row's entity, e.g. CSVRef().FromColumn("Comment").CreateChild("text") on a comments edge
func (b *CSVRefBuilder) CreateChild(field string) *CSVRefBuilder {
	b.annotation.ChildField = field

	return b
}

// Name returns the annotation name, implementing the ent Annotation interface
func (b *CSVRefBuilder) Name() string {
	return b.annotation.Name()
}

// MarshalJSON serializes the builder as the underlying CSVReferenceAnnotation.
// This ensures ent stores the annotation in the expected format for decoding.
func (b *CSVRefBuilder) MarshalJSON() ([]byte, error) {
	return json.Marshal(b.annotation)
}

// Decode unmarshalls the CascadeAnnotation
func (a *CascadeAnnotation) Decode(annotation any) error {
	return DecodeAnnotation(annotation, a)
}

// Decode unmarshalls the CascadeThroughAnnotation
func (a *CascadeThroughAnnotation) Decode(annotation any) error {
	return DecodeAnnotation(annotation, a)
}

// Decode unmarshalls the SchemaGenAnnotation
func (a *SchemaGenAnnotation) Decode(annotation any) error {
	return DecodeAnnotation(annotation, a)
}

// Decode unmarshals the FileCategoryAnnotation.
func (a *FileCategoryAnnotation) Decode(annotation any) error {
	return DecodeAnnotation(annotation, a)
}

// Decode unmarshals the ConsoleRouteAnnotation
func (a *ConsoleRouteAnnotation) Decode(annotation any) error {
	return DecodeAnnotation(annotation, a)
}

// Decode unmarshals the FGACrudAnnotation.
func (a *FGACrudAnnotation) Decode(annotation any) error {
	return DecodeAnnotation(annotation, a)
}

// Decode unmarshals the FGAParentCrudAnnotation.
func (a *FGAParentCrudAnnotation) Decode(annotation any) error {
	return DecodeAnnotation(annotation, a)
}

// Decode unmarshalls the QueryGenAnnotation
func (a *QueryGenAnnotation) Decode(annotation any) error {
	return DecodeAnnotation(annotation, a)
}

// Decode unmarshalls the SearchFieldAnnotation
func (a *SearchFieldAnnotation) Decode(annotation any) error {
	return DecodeAnnotation(annotation, a)
}

// Decode unmarshalls the WorkflowEligibleAnnotation
func (a *WorkflowEligibleAnnotation) Decode(annotation any) error {
	return DecodeAnnotation(annotation, a)
}

// Decode unmarshalls the TaskRuleAnnotation
func (a *TaskRuleAnnotation) Decode(annotation any) error {
	return DecodeAnnotation(annotation, a)
}

// Decode unmarshalls the WebhookPayloadFieldAnnotation
func (a *WebhookPayloadFieldAnnotation) Decode(annotation any) error {
	return DecodeAnnotation(annotation, a)
}

// Decode unmarshalls the CaseInsensitiveFieldAnnotation
func (a *CaseInsensitiveFieldAnnotation) Decode(annotation any) error {
	return DecodeAnnotation(annotation, a)
}

// Decode unmarshalls the MatchAlternativeFieldAnnotation
func (a *MatchAlternativeFieldAnnotation) Decode(annotation any) error {
	return DecodeAnnotation(annotation, a)
}

// Decode unmarshalls the CSVReferenceAnnotation
func (a *CSVReferenceAnnotation) Decode(annotation any) error {
	return DecodeAnnotation(annotation, a)
}

// Decode unmarshalls the IntegrationMappingFieldAnnotation
func (a *IntegrationMappingFieldAnnotation) Decode(annotation any) error {
	return DecodeAnnotation(annotation, a)
}

// Decode unmarshalls the IntegrationMappingSchemaAnnotation
func (a *IntegrationMappingSchemaAnnotation) Decode(annotation any) error {
	return DecodeAnnotation(annotation, a)
}

// DecodeAnnotation is a common wrapper to decode an annotation with
// json marshal and unmarshal into the target
func DecodeAnnotation(annotation any, target any) error {
	buf, err := json.Marshal(annotation)
	if err != nil {
		return err
	}

	return json.Unmarshal(buf, target)
}

// HasAnnotation returns true if the type has the provided annotation type
func HasAnnotation[T schema.Annotation, K any](t K) bool {
	annotations := getAnnotationForType(t)
	if annotations == nil {
		return false
	}

	return hasAnnotation[T](annotations)
}

// GetAnnotation returns the decoded annotation of type T if present on the node.
// T must be a pointer type, e.g. GetAnnotation[*MyAnnotation](node).
func GetAnnotation[T DecodableAnnotation, K any](t K) (T, bool) {
	var nilT T

	annotations := getAnnotationForType(t)
	if annotations == nil {
		return nilT, false
	}

	return getAnnotation[T](annotations)
}

// hasAnnotation returns true if the provided annotations has the provided annotation type
func hasAnnotation[T schema.Annotation](ants gen.Annotations) bool {
	var ant T

	_, ok := ants[ant.Name()]

	return ok
}

// getAnnotation returns the annotation value if set in the annotations
func getAnnotation[T DecodableAnnotation](ants gen.Annotations) (T, bool) {
	var nilT T

	// Allocate so value-receiver methods (like Name) can be called safely on a non-nil pointer
	var out T
	if err := json.Unmarshal([]byte("{}"), &out); err != nil {
		return nilT, false
	}

	val, ok := ants[out.Name()]
	if !ok {
		return nilT, false
	}

	if err := out.Decode(val); err != nil {
		return nilT, false
	}

	return out, true
}

func getAnnotationForType[K any](t K) map[string]any {
	switch v := any(t).(type) {
	case *load.Schema:
		return v.Annotations
	case *load.Field:
		return v.Annotations
	case *load.Edge:
		return v.Annotations
	case *gen.Type:
		return v.Annotations
	case *gen.Field:
		return v.Annotations
	case *gen.Edge:
		return v.Annotations
	}

	return nil
}
