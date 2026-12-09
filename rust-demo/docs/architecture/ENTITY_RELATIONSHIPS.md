# Database tables, relationships and indexes

The [MySQL design DDL](schema.mysql.sql) is authoritative for columns, nullability, foreign keys, checks and explicit indexes. Root extensions share the subject ID. The diagram groups relationships by migration cluster and omits each repeated organization membership edge in the overview. Each cluster table lists all foreign keys.

## Aggregate relationships

```mermaid
erDiagram
    ORGANIZATIONS ||--o{ MEMBERSHIPS : contains
    ACCOUNTS ||--o{ MEMBERSHIPS : joins
    ORGANIZATIONS ||--o{ LOCATIONS : defines
    LOCATIONS ||--o{ SUBJECTS : scopes
    SUBJECTS ||--o{ SUBJECT_REVISIONS : snapshots
    SUBJECTS ||--o{ SUBJECT_SCOPES : accounts_for
    SUBJECTS ||--o| PROGRAMS : anchors
    PROGRAMS ||--o{ PROGRAM_TARGETS : targets
    PROGRAM_TARGETS ||--o{ ASSESSMENT_ASSIGNMENTS : routes
    ASSESSMENT_ASSIGNMENTS ||--o{ ASSESSMENT_CYCLES : repeats
    ASSESSMENT_CYCLES ||--o| ASSESSMENT_SUBMISSIONS : freezes
    ASSESSMENT_SUBMISSIONS ||--o| ASSESSMENT_REVIEWS : decides
    SUBJECTS ||--o{ DOCUMENT_LINKS : references
    DOCUMENTS ||--o{ DOCUMENT_VERSIONS : versions
    FILE_OBJECTS ||--o{ DOCUMENT_VERSIONS : stores
    DOCUMENT_VERSIONS ||--o{ DOCUMENT_LINKS : pins
    DOCUMENT_LINKS ||--o| EVIDENCE_REVIEWS : contextualizes
    APPROVAL_REQUESTS ||--o{ APPROVAL_STEPS : routes
    APPROVAL_STEPS ||--o| APPROVAL_DECISIONS : decides
    VENDORS ||--o{ ENGAGEMENTS : supplies
    RISKS ||--o{ RCSA_REVIEWS : assesses
    KRI_CYCLES ||--o{ KRI_RETURNS : collects
    LOSS_EVENTS ||--o{ LOSS_RECEIPTS : recovers
    LOSS_RECEIPTS ||--o{ LOSS_REVERSALS : reverses
    PROCESSING_ACTIVITIES ||--o{ ACTIVITY_VERSIONS : versions
    SUBJECTS o|--o{ WORK_ITEMS : creates
    NOTIFICATION_EVENTS ||--o{ NOTIFICATION_RECEIPTS : delivers
    REPORT_SNAPSHOTS ||--o{ REPORT_SNAPSHOT_SOURCES : freezes
    REPORT_SNAPSHOTS ||--o{ REPORT_PACKS : supplies
```

## M01 Organization, scope and integrity

| Table | FK columns → target | Explicit access keys in addition to primary key |
| --- | --- | --- |
| `organizations` | — | index `status,id` |
| `accounts` | — | unique `email_canonical` |
| `memberships` | `org_id` → `organizations` (`id`); `account_id` → `accounts` (`id`) | unique `org_id,id`; unique `org_id,account_id`; index `org_id,status,id` |
| `locations` | `org_id` → `organizations` (`id`); `org_id,parent_id` → `locations` (`org_id,id`) | unique `org_id,id`; unique `org_id,code`; index `org_id,parent_id,status,id` |
| `location_paths` | `org_id` → `organizations` (`id`); `org_id,ancestor_id` → `locations` (`org_id,id`); `org_id,descendant_id` → `locations` (`org_id,id`) | unique `org_id,id`; unique `org_id,ancestor_id,descendant_id`; index `org_id,descendant_id,ancestor_id` |
| `subjects` | `org_id` → `organizations` (`id`); `org_id,location_id` → `locations` (`org_id,id`); `org_id,created_by` → `memberships` (`org_id,id`) | unique `org_id,id`; index `org_id,kind,location_id,state,updated_at,id`; index `org_id,kind,state,updated_at,id` |
| `legacy_source_keys` | `org_id` → `organizations` (`id`); `org_id,subject_id` → `subjects` (`org_id,id`) | unique `org_id,id`; unique `org_id,source_kind,legacy_key`; index `org_id,subject_id,id` |
| `subject_scopes` | `org_id` → `organizations` (`id`); `org_id,subject_id` → `subjects` (`org_id,id`); `org_id,location_id` → `locations` (`org_id,id`) | unique `org_id,id`; unique `org_id,subject_id,location_id`; index `org_id,location_id,subject_id` |
| `subject_revisions` | `org_id` → `organizations` (`id`); `org_id,subject_id` → `subjects` (`org_id,id`); `org_id,actor_id` → `memberships` (`org_id,id`) | unique `org_id,id`; unique `org_id,subject_id,revision`; unique `org_id,subject_id,id` |
| `record_links` | `org_id` → `organizations` (`id`); `org_id,source_subject_id` → `subjects` (`org_id,id`); `org_id,target_subject_id` → `subjects` (`org_id,id`); `org_id,context_revision_id` → `subject_revisions` (`org_id,id`) | unique `org_id,id`; unique `org_id,source_subject_id,target_subject_id,relation`; index `org_id,target_subject_id,relation,source_subject_id` |
| `audit_events` | `org_id` → `organizations` (`id`); `org_id,actor_id` → `memberships` (`org_id,id`); `org_id,subject_id` → `subjects` (`org_id,id`); `org_id,source_revision_id` → `subject_revisions` (`org_id,id`) | unique `org_id,id`; index `org_id,subject_id,occurred_at,id`; index `org_id,actor_id,occurred_at,id`; index `org_id,occurred_at,id` |
| `security_events` | `account_id` → `accounts` (`id`); `org_id` → `organizations` (`id`) | index `account_id,occurred_at,id`; index `occurred_at,id` |
| `idempotency_keys` | `org_id` → `organizations` (`id`); `org_id,actor_id` → `memberships` (`org_id,id`); `org_id,response_ref` → `subjects` (`org_id,id`) | unique `org_id,id`; unique `org_id,actor_id,operation,key_digest`; index `org_id,expires_at,id` |
| `outbox_events` | `org_id` → `organizations` (`id`); `org_id,subject_id` → `subjects` (`org_id,id`); `org_id,source_revision_id` → `subject_revisions` (`org_id,id`) | unique `org_id,id`; unique `org_id,dedupe_key`; index `state,available_at,id`; index `state,lease_until,id` |
| `reference_codes` | `org_id` → `organizations` (`id`) | unique `org_id,id`; unique `org_id,family,code,valid_from`; index `org_id,family,valid_until,id` |

## M02 Authentication and access

| Table | FK columns → target | Explicit access keys in addition to primary key |
| --- | --- | --- |
| `password_credentials` | `account_id` → `accounts` (`id`) | unique `account_id` |
| `sessions` | `org_id` → `organizations` (`id`); `org_id,membership_id` → `memberships` (`org_id,id`) | unique `org_id,id`; unique `org_id,token_digest`; index `org_id,membership_id,revoked_at,id`; index `absolute_expires_at,id` |
| `account_tokens` | `account_id` → `accounts` (`id`); `org_id` → `organizations` (`id`) | unique `digest`; index `account_id,purpose,expires_at,id`; index `expires_at,id` |
| `invitations` | `org_id` → `organizations` (`id`); `org_id,invited_by` → `memberships` (`org_id,id`); `org_id,accepted_by` → `memberships` (`org_id,id`) | unique `org_id,id`; index `org_id,email_canonical,status,expires_at,id`; unique `org_id,token_digest` |
| `login_rate_buckets` | — | unique `bucket_digest`; index `expires_at,id` |
| `roles` | `org_id` → `organizations` (`id`) | unique `org_id,id`; unique `org_id,code`; index `org_id,status,name,id` |
| `role_revisions` | `org_id` → `organizations` (`id`); `org_id,role_id` → `roles` (`org_id,id`); `org_id,scope_root_id` → `locations` (`org_id,id`) | unique `org_id,id`; unique `org_id,role_id,revision`; unique `org_id,role_id,id` |
| `role_heads` | `org_id` → `organizations` (`id`); `org_id,role_id` → `roles` (`org_id,id`); `org_id,active_revision_id` → `role_revisions` (`org_id,id`); `org_id,role_id,active_revision_id` → `role_revisions` (`org_id,role_id,id`) | unique `org_id,id`; unique `org_id,role_id` |
| `role_rules` | `org_id` → `organizations` (`id`); `org_id,role_revision_id` → `role_revisions` (`org_id,id`) | unique `org_id,id`; unique `org_id,role_revision_id,capability` |
| `role_assignments` | `org_id` → `organizations` (`id`); `org_id,membership_id` → `memberships` (`org_id,id`); `org_id,role_id` → `roles` (`org_id,id`); `org_id,location_id` → `locations` (`org_id,id`) | unique `org_id,id`; unique `org_id,membership_id,role_id,location_id,starts_on`; index `org_id,membership_id,status,starts_on,ends_on,id` |
| `direct_access_rules` | `org_id` → `organizations` (`id`); `org_id,membership_id` → `memberships` (`org_id,id`); `org_id,location_id` → `locations` (`org_id,id`) | unique `org_id,id`; index `org_id,membership_id,capability,status,starts_on,id` |
| `access_change_requests` | `org_id,id` → `subjects` (`org_id,id`); `org_id` → `organizations` (`id`); `org_id,role_id` → `roles` (`org_id,id`); `org_id,assignment_id` → `role_assignments` (`org_id,id`); `org_id,direct_rule_id` → `direct_access_rules` (`org_id,id`); `org_id,reviewer_id` → `memberships` (`org_id,id`) | unique `org_id,id`; index `org_id,reviewer_id,status,submitted_at,id` |
| `access_change_decisions` | `org_id` → `organizations` (`id`); `org_id,request_id` → `access_change_requests` (`org_id,id`); `org_id,reviewer_id` → `memberships` (`org_id,id`) | unique `org_id,id`; unique `org_id,request_id` |
| `user_workspace_preferences` | `org_id` → `organizations` (`id`); `org_id,membership_id` → `memberships` (`org_id,id`) | unique `org_id,id`; unique `org_id,membership_id` |

## M03 Frameworks, programs and forms

| Table | FK columns → target | Explicit access keys in addition to primary key |
| --- | --- | --- |
| `frameworks` | `org_id` → `organizations` (`id`) | unique `org_id,id`; unique `org_id,code` |
| `framework_editions` | `org_id` → `organizations` (`id`); `org_id,framework_id` → `frameworks` (`org_id,id`) | unique `org_id,id`; unique `org_id,framework_id,edition` |
| `requirements` | `org_id` → `organizations` (`id`); `org_id,edition_id` → `framework_editions` (`org_id,id`) | unique `org_id,id`; unique `org_id,edition_id,code`; index `org_id,edition_id,position,id` |
| `questions` | `org_id` → `organizations` (`id`); `org_id,edition_id` → `framework_editions` (`org_id,id`) | unique `org_id,id`; unique `org_id,edition_id,code` |
| `requirement_questions` | `org_id` → `organizations` (`id`); `org_id,requirement_id` → `requirements` (`org_id,id`); `org_id,question_id` → `questions` (`org_id,id`) | unique `org_id,id`; unique `org_id,requirement_id,question_id`; index `org_id,requirement_id,position,id` |
| `programs` | `org_id,id` → `subjects` (`org_id,id`); `org_id` → `organizations` (`id`); `org_id,edition_id` → `framework_editions` (`org_id,id`); `org_id,owner_id` → `memberships` (`org_id,id`); `org_id,reviewer_id` → `memberships` (`org_id,id`) | unique `org_id,id`; index `org_id,owner_id,status,due_on,id`; index `org_id,status,name,id` |
| `program_targets` | `org_id` → `organizations` (`id`); `org_id,program_id` → `programs` (`org_id,id`); `org_id,target_subject_id` → `subjects` (`org_id,id`); `org_id,location_id` → `locations` (`org_id,id`) | unique `org_id,id`; unique `org_id,program_id,target_key`; unique `org_id,program_id,id`; index `org_id,location_id,program_id,id` |
| `program_requirements` | `org_id` → `organizations` (`id`); `org_id,program_id` → `programs` (`org_id,id`); `org_id,requirement_id` → `requirements` (`org_id,id`); `org_id,owner_id` → `memberships` (`org_id,id`) | unique `org_id,id`; unique `org_id,program_id,requirement_id`; unique `org_id,program_id,id` |
| `program_question_policies` | `org_id` → `organizations` (`id`); `org_id,program_id` → `programs` (`org_id,id`); `org_id,question_id` → `questions` (`org_id,id`) | unique `org_id,id`; unique `org_id,program_id,question_id` |
| `requirement_evaluations` | `org_id` → `organizations` (`id`); `org_id,program_id` → `programs` (`org_id,id`); `org_id,program_target_id` → `program_targets` (`org_id,id`); `org_id,program_requirement_id` → `program_requirements` (`org_id,id`); `org_id,source_subject_revision_id` → `subject_revisions` (`org_id,id`); `org_id,reviewer_id` → `memberships` (`org_id,id`); `org_id,program_id,program_target_id` → `program_targets` (`org_id,program_id,id`); `org_id,program_id,program_requirement_id` → `program_requirements` (`org_id,program_id,id`) | unique `org_id,id`; index `org_id,program_target_id,program_requirement_id,decided_at,id` |
| `forms` | `org_id,id` → `subjects` (`org_id,id`); `org_id` → `organizations` (`id`) | unique `org_id,id`; index `org_id,status,name,id` |
| `form_revisions` | `org_id` → `organizations` (`id`); `org_id,form_id` → `forms` (`org_id,id`) | unique `org_id,id`; unique `org_id,form_id,revision`; unique `org_id,form_id,id` |
| `form_heads` | `org_id` → `organizations` (`id`); `org_id,form_id` → `forms` (`org_id,id`); `org_id,active_revision_id` → `form_revisions` (`org_id,id`); `org_id,draft_revision_id` → `form_revisions` (`org_id,id`); `org_id,form_id,active_revision_id` → `form_revisions` (`org_id,form_id,id`); `org_id,form_id,draft_revision_id` → `form_revisions` (`org_id,form_id,id`) | unique `org_id,id`; unique `org_id,form_id` |
| `form_fields` | `org_id` → `organizations` (`id`); `org_id,form_revision_id` → `form_revisions` (`org_id,id`) | unique `org_id,id`; unique `org_id,form_revision_id,field_key`; index `org_id,form_revision_id,position,id` |

## M04 Assessment and external exchange

| Table | FK columns → target | Explicit access keys in addition to primary key |
| --- | --- | --- |
| `external_contacts` | `org_id` → `organizations` (`id`) | unique `org_id,id`; index `org_id,email,id` |
| `assessment_assignments` | `org_id,id` → `subjects` (`org_id,id`); `org_id` → `organizations` (`id`); `org_id,program_target_id` → `program_targets` (`org_id,id`); `org_id,form_revision_id` → `form_revisions` (`org_id,id`); `org_id,respondent_id` → `memberships` (`org_id,id`); `org_id,external_contact_id` → `external_contacts` (`org_id,id`); `org_id,coordinator_id` → `memberships` (`org_id,id`); `org_id,reviewer_id` → `memberships` (`org_id,id`) | unique `org_id,id`; index `org_id,respondent_id,status,due_on,id`; index `org_id,reviewer_id,status,due_on,id` |
| `assessment_cycles` | `org_id` → `organizations` (`id`); `org_id,assignment_id` → `assessment_assignments` (`org_id,id`); `org_id,previous_cycle_id` → `assessment_cycles` (`org_id,id`) | unique `org_id,id`; unique `org_id,assignment_id,cycle_no`; unique `org_id,assignment_id,id` |
| `assessment_submissions` | `org_id` → `organizations` (`id`); `org_id,cycle_id` → `assessment_cycles` (`org_id,id`); `org_id,source_revision_id` → `subject_revisions` (`org_id,id`); `org_id,submitted_by` → `memberships` (`org_id,id`) | unique `org_id,id`; unique `org_id,cycle_id`; unique `org_id,source_revision_id` |
| `assessment_reviews` | `org_id` → `organizations` (`id`); `org_id,submission_id` → `assessment_submissions` (`org_id,id`); `org_id,reviewer_id` → `memberships` (`org_id,id`) | unique `org_id,id`; unique `org_id,submission_id`; index `org_id,reviewer_id,decided_at,id` |
| `external_requests` | `org_id,id` → `subjects` (`org_id,id`); `org_id` → `organizations` (`id`); `org_id,assignment_id` → `assessment_assignments` (`org_id,id`); `org_id,cycle_id` → `assessment_cycles` (`org_id,id`); `org_id,previous_request_id` → `external_requests` (`org_id,id`); `org_id,assignment_id,cycle_id` → `assessment_cycles` (`org_id,assignment_id,id`) | unique `org_id,id`; unique `org_id,manifest_digest`; index `org_id,cycle_id,status,expires_at,id` |
| `external_receipts` | `org_id` → `organizations` (`id`); `org_id,request_id` → `external_requests` (`org_id,id`); `org_id,imported_by` → `memberships` (`org_id,id`) | unique `org_id,id`; unique `org_id,request_id`; unique `org_id,recipient_digest` |

## M05 Documents and approvals

| Table | FK columns → target | Explicit access keys in addition to primary key |
| --- | --- | --- |
| `file_objects` | `org_id` → `organizations` (`id`) | unique `org_id,id`; unique `org_id,object_key`; index `org_id,storage_state,created_at,id` |
| `file_uploads` | `org_id` → `organizations` (`id`); `org_id,actor_id` → `memberships` (`org_id,id`); `org_id,file_object_id` → `file_objects` (`org_id,id`) | unique `org_id,id`; index `org_id,actor_id,state,created_at,id`; index `org_id,state,expires_at,id` |
| `document_folders` | `org_id` → `organizations` (`id`); `org_id,parent_id` → `document_folders` (`org_id,id`) | unique `org_id,id`; unique `org_id,folder_key`; index `org_id,parent_id,name,id` |
| `documents` | `org_id,id` → `subjects` (`org_id,id`); `org_id` → `organizations` (`id`); `org_id,folder_id` → `document_folders` (`org_id,id`); `org_id,owner_id` → `memberships` (`org_id,id`) | unique `org_id,id`; index `org_id,folder_id,archived_at,title,id`; index `org_id,owner_id,archived_at,id` |
| `document_versions` | `org_id` → `organizations` (`id`); `org_id,document_id` → `documents` (`org_id,id`); `org_id,file_object_id` → `file_objects` (`org_id,id`); `org_id,created_by` → `memberships` (`org_id,id`) | unique `org_id,id`; unique `org_id,document_id,version_no`; unique `org_id,document_id,id`; index `org_id,file_object_id,id` |
| `external_request_files` | `org_id` → `organizations` (`id`); `org_id,request_id` → `external_requests` (`org_id,id`); `org_id,document_version_id` → `document_versions` (`org_id,id`) | unique `org_id,id`; unique `org_id,request_id,document_version_id,relation` |
| `document_tags` | `org_id` → `organizations` (`id`); `org_id,document_id` → `documents` (`org_id,id`) | unique `org_id,id`; unique `org_id,document_id,tag`; index `org_id,tag,document_id` |
| `document_metadata_changes` | `org_id` → `organizations` (`id`); `org_id,document_id` → `documents` (`org_id,id`); `org_id,actor_id` → `memberships` (`org_id,id`) | unique `org_id,id`; index `org_id,document_id,changed_at,id` |
| `document_links` | `org_id` → `organizations` (`id`); `org_id,document_version_id` → `document_versions` (`org_id,id`); `org_id,subject_id` → `subjects` (`org_id,id`); `org_id,source_revision_id` → `subject_revisions` (`org_id,id`); `org_id,linked_by` → `memberships` (`org_id,id`); `org_id,subject_id,source_revision_id` → `subject_revisions` (`org_id,subject_id,id`) | unique `org_id,id`; unique `org_id,document_version_id,subject_id,context_key,relation`; index `org_id,subject_id,relation,id` |
| `evidence_reviews` | `org_id,id` → `subjects` (`org_id,id`); `org_id` → `organizations` (`id`); `org_id,document_link_id` → `document_links` (`org_id,id`); `org_id,reviewer_id` → `memberships` (`org_id,id`) | unique `org_id,id`; unique `org_id,document_link_id`; index `org_id,reviewer_id,status,expires_on,id` |
| `evidence_decisions` | `org_id` → `organizations` (`id`); `org_id,evidence_review_id` → `evidence_reviews` (`org_id,id`); `org_id,actor_id` → `memberships` (`org_id,id`) | unique `org_id,id`; index `org_id,evidence_review_id,decided_at,id` |
| `approval_requests` | `org_id,id` → `subjects` (`org_id,id`); `org_id` → `organizations` (`id`); `org_id,source_subject_id` → `subjects` (`org_id,id`); `org_id,source_revision_id` → `subject_revisions` (`org_id,id`); `org_id,requester_id` → `memberships` (`org_id,id`); `org_id,reviewer_id` → `memberships` (`org_id,id`); `org_id,source_subject_id,source_revision_id` → `subject_revisions` (`org_id,subject_id,id`) | unique `org_id,id`; index `org_id,reviewer_id,status,due_on,id` |
| `approval_snapshot_items` | `org_id` → `organizations` (`id`); `org_id,approval_id` → `approval_requests` (`org_id,id`); `org_id,document_version_id` → `document_versions` (`org_id,id`) | unique `org_id,id`; unique `org_id,approval_id,document_version_id` |
| `approval_steps` | `org_id` → `organizations` (`id`); `org_id,approval_id` → `approval_requests` (`org_id,id`); `org_id,reviewer_id` → `memberships` (`org_id,id`) | unique `org_id,id`; unique `org_id,approval_id,position`; index `org_id,reviewer_id,status,id` |
| `approval_decisions` | `org_id` → `organizations` (`id`); `org_id,step_id` → `approval_steps` (`org_id,id`); `org_id,reviewer_id` → `memberships` (`org_id,id`) | unique `org_id,id`; unique `org_id,step_id` |

## M06 Vendor lifecycle

| Table | FK columns → target | Explicit access keys in addition to primary key |
| --- | --- | --- |
| `vendors` | `org_id,id` → `subjects` (`org_id,id`); `org_id` → `organizations` (`id`) | unique `org_id,id`; index `org_id,legal_name,id`; index `org_id,registration_ref,id` |
| `engagements` | `org_id,id` → `subjects` (`org_id,id`); `org_id` → `organizations` (`id`); `org_id,vendor_id` → `vendors` (`org_id,id`); `org_id,owner_id` → `memberships` (`org_id,id`) | unique `org_id,id`; index `org_id,vendor_id,status,id`; index `org_id,owner_id,status,review_due,id` |
| `vendor_dossiers` | `org_id,id` → `subjects` (`org_id,id`); `org_id` → `organizations` (`id`); `org_id,engagement_id` → `engagements` (`org_id,id`); `org_id,external_contact_id` → `external_contacts` (`org_id,id`); `org_id,preparer_id` → `memberships` (`org_id,id`); `org_id,owner_id` → `memberships` (`org_id,id`); `org_id,reviewer_id` → `memberships` (`org_id,id`) | unique `org_id,id`; index `org_id,engagement_id,status,id`; index `org_id,reviewer_id,status,id` |
| `vendor_diligence_items` | `org_id` → `organizations` (`id`); `org_id,dossier_id` → `vendor_dossiers` (`org_id,id`); `org_id,assignment_id` → `assessment_assignments` (`org_id,id`); `org_id,document_version_id` → `document_versions` (`org_id,id`); `org_id,approval_id` → `approval_requests` (`org_id,id`) | unique `org_id,id`; unique `org_id,dossier_id,item_key` |
| `vendor_decisions` | `org_id` → `organizations` (`id`); `org_id,engagement_id` → `engagements` (`org_id,id`); `org_id,dossier_id` → `vendor_dossiers` (`org_id,id`); `org_id,source_revision_id` → `subject_revisions` (`org_id,id`); `org_id,decider_id` → `memberships` (`org_id,id`) | unique `org_id,id`; index `org_id,engagement_id,decided_at,id`; index `org_id,dossier_id,decided_at,id` |

## M07 Operational risk, controls and RCSA

| Table | FK columns → target | Explicit access keys in addition to primary key |
| --- | --- | --- |
| `risks` | `org_id,id` → `subjects` (`org_id,id`); `org_id` → `organizations` (`id`); `org_id,owner_id` → `memberships` (`org_id,id`) | unique `org_id,id`; index `org_id,owner_id,status,id`; index `org_id,taxonomy_code,status,id` |
| `controls` | `org_id,id` → `subjects` (`org_id,id`); `org_id` → `organizations` (`id`); `org_id,owner_id` → `memberships` (`org_id,id`) | unique `org_id,id`; index `org_id,owner_id,status,id` |
| `risk_control_links` | `org_id` → `organizations` (`id`); `org_id,risk_id` → `risks` (`org_id,id`); `org_id,control_id` → `controls` (`org_id,id`) | unique `org_id,id`; unique `org_id,risk_id,control_id`; index `org_id,control_id,risk_id` |
| `control_requirement_links` | `org_id` → `organizations` (`id`); `org_id,control_id` → `controls` (`org_id,id`); `org_id,program_requirement_id` → `program_requirements` (`org_id,id`) | unique `org_id,id`; unique `org_id,control_id,program_requirement_id` |
| `control_tests` | `org_id,id` → `subjects` (`org_id,id`); `org_id` → `organizations` (`id`); `org_id,control_id` → `controls` (`org_id,id`); `org_id,tester_id` → `memberships` (`org_id,id`); `org_id,reviewer_id` → `memberships` (`org_id,id`) | unique `org_id,id`; index `org_id,control_id,status,test_on,id`; index `org_id,reviewer_id,status,id` |
| `control_test_decisions` | `org_id` → `organizations` (`id`); `org_id,test_id` → `control_tests` (`org_id,id`); `org_id,source_revision_id` → `subject_revisions` (`org_id,id`); `org_id,reviewer_id` → `memberships` (`org_id,id`) | unique `org_id,id`; unique `org_id,test_id,source_revision_id` |
| `rcsa_cycles` | `org_id,id` → `subjects` (`org_id,id`); `org_id` → `organizations` (`id`); `org_id,owner_id` → `memberships` (`org_id,id`) | unique `org_id,id`; index `org_id,status,due_on,id` |
| `rcsa_reviews` | `org_id,id` → `subjects` (`org_id,id`); `org_id` → `organizations` (`id`); `org_id,cycle_id` → `rcsa_cycles` (`org_id,id`); `org_id,risk_id` → `risks` (`org_id,id`); `org_id,preparer_id` → `memberships` (`org_id,id`); `org_id,reviewer_id` → `memberships` (`org_id,id`) | unique `org_id,id`; unique `org_id,cycle_id,risk_id`; index `org_id,reviewer_id,status,id` |
| `rcsa_decisions` | `org_id` → `organizations` (`id`); `org_id,review_id` → `rcsa_reviews` (`org_id,id`); `org_id,source_revision_id` → `subject_revisions` (`org_id,id`); `org_id,reviewer_id` → `memberships` (`org_id,id`) | unique `org_id,id`; unique `org_id,review_id,source_revision_id` |

## M08 KRI and indicators

| Table | FK columns → target | Explicit access keys in addition to primary key |
| --- | --- | --- |
| `indicators` | `org_id,id` → `subjects` (`org_id,id`); `org_id` → `organizations` (`id`); `org_id,owner_id` → `memberships` (`org_id,id`) | unique `org_id,id`; unique `org_id,code`; index `org_id,owner_id,status,id` |
| `indicator_thresholds` | `org_id` → `organizations` (`id`); `org_id,indicator_id` → `indicators` (`org_id,id`) | unique `org_id,id`; unique `org_id,indicator_id,revision`; index `org_id,indicator_id,effective_on,id` |
| `indicator_observations` | `org_id` → `organizations` (`id`); `org_id,indicator_id` → `indicators` (`org_id,id`); `org_id,threshold_id` → `indicator_thresholds` (`org_id,id`); `org_id,source_revision_id` → `subject_revisions` (`org_id,id`) | unique `org_id,id`; index `org_id,indicator_id,observed_on,id` |
| `kri_questions` | `org_id` → `organizations` (`id`) | unique `org_id,id`; unique `org_id,code` |
| `kri_question_revisions` | `org_id` → `organizations` (`id`); `org_id,question_id` → `kri_questions` (`org_id,id`) | unique `org_id,id`; unique `org_id,question_id,revision` |
| `kri_cycles` | `org_id,id` → `subjects` (`org_id,id`); `org_id` → `organizations` (`id`); `org_id,owner_id` → `memberships` (`org_id,id`) | unique `org_id,id`; index `org_id,period,status,id` |
| `kri_cycle_questions` | `org_id` → `organizations` (`id`); `org_id,cycle_id` → `kri_cycles` (`org_id,id`); `org_id,question_revision_id` → `kri_question_revisions` (`org_id,id`) | unique `org_id,id`; unique `org_id,cycle_id,question_revision_id`; index `org_id,cycle_id,position,id` |
| `kri_returns` | `org_id,id` → `subjects` (`org_id,id`); `org_id` → `organizations` (`id`); `org_id,cycle_id` → `kri_cycles` (`org_id,id`); `org_id,location_id` → `locations` (`org_id,id`); `org_id,respondent_id` → `memberships` (`org_id,id`); `org_id,reviewer_id` → `memberships` (`org_id,id`) | unique `org_id,id`; unique `org_id,cycle_id,location_id`; index `org_id,respondent_id,status,id`; index `org_id,reviewer_id,status,id` |
| `kri_values` | `org_id` → `organizations` (`id`); `org_id,return_id` → `kri_returns` (`org_id,id`); `org_id,question_revision_id` → `kri_question_revisions` (`org_id,id`) | unique `org_id,id`; unique `org_id,return_id,question_revision_id` |
| `kri_return_decisions` | `org_id` → `organizations` (`id`); `org_id,return_id` → `kri_returns` (`org_id,id`); `org_id,source_revision_id` → `subject_revisions` (`org_id,id`); `org_id,reviewer_id` → `memberships` (`org_id,id`) | unique `org_id,id`; unique `org_id,return_id,source_revision_id` |

## M09 Loss register

| Table | FK columns → target | Explicit access keys in addition to primary key |
| --- | --- | --- |
| `loss_events` | `org_id,id` → `subjects` (`org_id,id`); `org_id` → `organizations` (`id`); `org_id,owner_id` → `memberships` (`org_id,id`); `org_id,risk_id` → `risks` (`org_id,id`) | unique `org_id,id`; index `org_id,currency,status,occurred_on,id`; index `org_id,currency,status,recognized_on,id`; index `org_id,currency,status,reporting_period,id`; index `org_id,reference,id` |
| `loss_revisions` | `org_id` → `organizations` (`id`); `org_id,loss_id` → `loss_events` (`org_id,id`); `org_id,source_revision_id` → `subject_revisions` (`org_id,id`); `org_id,maker_id` → `memberships` (`org_id,id`); `org_id,reviewer_id` → `memberships` (`org_id,id`) | unique `org_id,id`; unique `org_id,loss_id,revision`; unique `org_id,source_revision_id` |
| `loss_receipts` | `org_id,id` → `subjects` (`org_id,id`); `org_id` → `organizations` (`id`); `org_id,loss_id` → `loss_events` (`org_id,id`); `org_id,entered_by` → `memberships` (`org_id,id`); `org_id,verified_by` → `memberships` (`org_id,id`) | unique `org_id,id`; index `org_id,loss_id,status,cash_on,id`; index `org_id,currency,status,cash_on,id` |
| `loss_reversals` | `org_id,id` → `subjects` (`org_id,id`); `org_id` → `organizations` (`id`); `org_id,receipt_id` → `loss_receipts` (`org_id,id`); `org_id,entered_by` → `memberships` (`org_id,id`); `org_id,verified_by` → `memberships` (`org_id,id`) | unique `org_id,id`; index `org_id,receipt_id,status,effective_on,id` |
| `loss_recovery_estimates` | `org_id` → `organizations` (`id`); `org_id,loss_id` → `loss_events` (`org_id,id`); `org_id,source_revision_id` → `subject_revisions` (`org_id,id`) | unique `org_id,id`; index `org_id,loss_id,expected_on,id` |
| `loss_closure_decisions` | `org_id` → `organizations` (`id`); `org_id,loss_id` → `loss_events` (`org_id,id`); `org_id,source_revision_id` → `subject_revisions` (`org_id,id`); `org_id,reviewer_id` → `memberships` (`org_id,id`) | unique `org_id,id`; unique `org_id,loss_id,source_revision_id` |
| `loss_import_batches` | `org_id,id` → `subjects` (`org_id,id`); `org_id` → `organizations` (`id`); `org_id,file_object_id` → `file_objects` (`org_id,id`); `org_id,uploaded_by` → `memberships` (`org_id,id`) | unique `org_id,id`; index `org_id,uploaded_by,status,created_at,id`; index `org_id,content_digest,id` |
| `loss_import_rows` | `org_id` → `organizations` (`id`); `org_id,batch_id` → `loss_import_batches` (`org_id,id`); `org_id,created_loss_id` → `loss_events` (`org_id,id`) | unique `org_id,id`; unique `org_id,batch_id,row_no`; unique `org_id,created_loss_id`; index `org_id,batch_id,status,row_no,id` |

## M10 Privacy

| Table | FK columns → target | Explicit access keys in addition to primary key |
| --- | --- | --- |
| `processing_activities` | `org_id,id` → `subjects` (`org_id,id`); `org_id` → `organizations` (`id`); `org_id,owner_id` → `memberships` (`org_id,id`); `org_id,published_revision_id` → `subject_revisions` (`org_id,id`); `org_id,id,published_revision_id` → `subject_revisions` (`org_id,subject_id,id`) | unique `org_id,id`; index `org_id,owner_id,status,id` |
| `activity_versions` | `org_id` → `organizations` (`id`); `org_id,activity_id` → `processing_activities` (`org_id,id`); `org_id,subject_revision_id` → `subject_revisions` (`org_id,id`); `org_id,reviewer_id` → `memberships` (`org_id,id`); `org_id,activity_id,subject_revision_id` → `subject_revisions` (`org_id,subject_id,id`) | unique `org_id,id`; unique `org_id,activity_id,revision` |
| `dpias` | `org_id,id` → `subjects` (`org_id,id`); `org_id` → `organizations` (`id`); `org_id,activity_id` → `processing_activities` (`org_id,id`); `org_id,owner_id` → `memberships` (`org_id,id`); `org_id,reviewer_id` → `memberships` (`org_id,id`) | unique `org_id,id`; index `org_id,activity_id,status,id`; index `org_id,reviewer_id,status,due_on,id` |
| `dpia_mitigations` | `org_id` → `organizations` (`id`); `org_id,dpia_id` → `dpias` (`org_id,id`); `org_id,owner_id` → `memberships` (`org_id,id`) | unique `org_id,id`; index `org_id,dpia_id,status,due_on,id` |
| `privacy_cases` | `org_id,id` → `subjects` (`org_id,id`); `org_id` → `organizations` (`id`); `org_id,activity_id` → `processing_activities` (`org_id,id`); `org_id,owner_id` → `memberships` (`org_id,id`); `org_id,reviewer_id` → `memberships` (`org_id,id`) | unique `org_id,id`; index `org_id,owner_id,status,due_at,id`; index `org_id,case_kind,status,due_at,id` |
| `privacy_case_events` | `org_id` → `organizations` (`id`); `org_id,case_id` → `privacy_cases` (`org_id,id`); `org_id,source_revision_id` → `subject_revisions` (`org_id,id`); `org_id,actor_id` → `memberships` (`org_id,id`) | unique `org_id,id`; index `org_id,case_id,occurred_at,id` |

## M11 Work, notifications and escalation

| Table | FK columns → target | Explicit access keys in addition to primary key |
| --- | --- | --- |
| `work_items` | `org_id,id` → `subjects` (`org_id,id`); `org_id` → `organizations` (`id`); `org_id,source_subject_id` → `subjects` (`org_id,id`); `org_id,source_revision_id` → `subject_revisions` (`org_id,id`); `org_id,owner_id` → `memberships` (`org_id,id`); `org_id,source_subject_id,source_revision_id` → `subject_revisions` (`org_id,subject_id,id`) | unique `org_id,id`; unique `org_id,dedupe_key`; index `org_id,owner_id,status,due_on,id`; index `org_id,status,work_type,due_on,id`; index `org_id,source_subject_id,status,id` |
| `work_events` | `org_id` → `organizations` (`id`); `org_id,work_id` → `work_items` (`org_id,id`); `org_id,actor_id` → `memberships` (`org_id,id`) | unique `org_id,id`; index `org_id,work_id,occurred_at,id` |
| `notification_events` | `org_id` → `organizations` (`id`); `org_id,source_subject_id` → `subjects` (`org_id,id`); `org_id,source_revision_id` → `subject_revisions` (`org_id,id`); `org_id,source_subject_id,source_revision_id` → `subject_revisions` (`org_id,subject_id,id`) | unique `org_id,id`; unique `org_id,dedupe_key`; index `org_id,source_subject_id,occurred_at,id` |
| `notification_receipts` | `org_id` → `organizations` (`id`); `org_id,event_id` → `notification_events` (`org_id,id`); `org_id,recipient_id` → `memberships` (`org_id,id`) | unique `org_id,id`; unique `org_id,event_id,recipient_id`; index `org_id,recipient_id,archived_at,created_at,id`; index `org_id,recipient_id,read_at,created_at,id`; index `org_id,recipient_id,snoozed_until,id` |
| `notification_preferences` | `org_id` → `organizations` (`id`); `org_id,membership_id` → `memberships` (`org_id,id`) | unique `org_id,id`; unique `org_id,membership_id` |
| `discussion_threads` | `org_id,id` → `subjects` (`org_id,id`); `org_id` → `organizations` (`id`); `org_id,source_subject_id` → `subjects` (`org_id,id`) | unique `org_id,id`; index `org_id,source_subject_id,status,id` |
| `discussion_messages` | `org_id` → `organizations` (`id`); `org_id,thread_id` → `discussion_threads` (`org_id,id`); `org_id,author_id` → `memberships` (`org_id,id`) | unique `org_id,id`; index `org_id,thread_id,created_at,id` |
| `discussion_mentions` | `org_id` → `organizations` (`id`); `org_id,message_id` → `discussion_messages` (`org_id,id`); `org_id,recipient_id` → `memberships` (`org_id,id`) | unique `org_id,id`; unique `org_id,message_id,recipient_id` |
| `notification_deliveries` | `org_id` → `organizations` (`id`); `org_id,receipt_id` → `notification_receipts` (`org_id,id`); `account_token_id` → `account_tokens` (`id`); `org_id,invitation_id` → `invitations` (`org_id,id`) | unique `org_id,id`; unique `org_id,receipt_id,channel`; unique `org_id,account_token_id,channel`; unique `org_id,invitation_id,channel`; index `state,next_attempt_at,id` |
| `notification_delivery_secrets` | `org_id` → `organizations` (`id`); `org_id,delivery_id` → `notification_deliveries` (`org_id,id`) | unique `org_id,id`; unique `org_id,delivery_id`; index `org_id,expires_at,id` |
| `escalation_policies` | `org_id,id` → `subjects` (`org_id,id`); `org_id` → `organizations` (`id`); `org_id,owner_id` → `memberships` (`org_id,id`); `org_id,active_revision_id` → `subject_revisions` (`org_id,id`); `org_id,id,active_revision_id` → `subject_revisions` (`org_id,subject_id,id`) | unique `org_id,id`; index `org_id,status,id` |
| `escalation_policy_revisions` | `org_id` → `organizations` (`id`); `org_id,policy_id` → `escalation_policies` (`org_id,id`); `org_id,source_revision_id` → `subject_revisions` (`org_id,id`); `org_id,policy_id,source_revision_id` → `subject_revisions` (`org_id,subject_id,id`) | unique `org_id,id`; unique `org_id,policy_id,revision`; index `org_id,trigger_code,severity,id` |
| `escalation_levels` | `org_id` → `organizations` (`id`); `org_id,policy_revision_id` → `escalation_policy_revisions` (`org_id,id`) | unique `org_id,id`; unique `org_id,policy_revision_id,position` |
| `escalation_events` | `org_id` → `organizations` (`id`); `org_id,source_subject_id` → `subjects` (`org_id,id`) | unique `org_id,id`; unique `org_id,dedupe_key`; index `org_id,source_subject_id,triggered_at,id` |
| `escalation_occurrences` | `org_id` → `organizations` (`id`); `org_id,event_id` → `escalation_events` (`org_id,id`); `org_id,policy_revision_id` → `escalation_policy_revisions` (`org_id,id`); `org_id,level_id` → `escalation_levels` (`org_id,id`); `org_id,source_subject_id` → `subjects` (`org_id,id`) | unique `org_id,id`; unique `org_id,dedupe_key`; index `status,due_at,id` |

## M12 Monitoring and data health

| Table | FK columns → target | Explicit access keys in addition to primary key |
| --- | --- | --- |
| `integration_configs` | `org_id,id` → `subjects` (`org_id,id`); `org_id` → `organizations` (`id`) | unique `org_id,id`; index `org_id,adapter_kind,status,id` |
| `check_definitions` | `org_id` → `organizations` (`id`); `org_id,integration_id` → `integration_configs` (`org_id,id`); `org_id,question_id` → `questions` (`org_id,id`) | unique `org_id,id`; unique `org_id,code,revision` |
| `check_runs` | `org_id,id` → `subjects` (`org_id,id`); `org_id` → `organizations` (`id`); `org_id,definition_id` → `check_definitions` (`org_id,id`); `org_id,source_subject_id` → `subjects` (`org_id,id`); `org_id,requested_by` → `memberships` (`org_id,id`) | unique `org_id,id`; index `org_id,definition_id,requested_at,id`; index `org_id,execution_state,requested_at,id` |
| `response_observations` | `org_id` → `organizations` (`id`); `org_id,cycle_id` → `assessment_cycles` (`org_id,id`); `org_id,run_id` → `check_runs` (`org_id,id`) | unique `org_id,id`; unique `org_id,cycle_id,run_id,field_key` |
| `data_quality_findings` | `org_id` → `organizations` (`id`); `org_id,source_subject_id` → `subjects` (`org_id,id`) | unique `org_id,id`; index `org_id,state,detected_at,id`; index `org_id,source_subject_id,state,id` |

## M13 Reporting and guided drafts

| Table | FK columns → target | Explicit access keys in addition to primary key |
| --- | --- | --- |
| `saved_report_views` | `org_id` → `organizations` (`id`); `org_id,owner_id` → `memberships` (`org_id,id`) | unique `org_id,id`; index `org_id,owner_id,updated_at,id` |
| `report_snapshots` | `org_id` → `organizations` (`id`); `org_id,requested_location_id` → `locations` (`org_id,id`) | unique `org_id,id`; index `org_id,perspective,captured_at,id` |
| `report_snapshot_sources` | `org_id` → `organizations` (`id`); `org_id,snapshot_id` → `report_snapshots` (`org_id,id`); `org_id,source_revision_id` → `subject_revisions` (`org_id,id`) | unique `org_id,id`; unique `org_id,snapshot_id,source_revision_id` |
| `report_snapshot_scopes` | `org_id` → `organizations` (`id`); `org_id,snapshot_id` → `report_snapshots` (`org_id,id`); `org_id,location_id` → `locations` (`org_id,id`) | unique `org_id,id`; unique `org_id,snapshot_id,location_id` |
| `report_packs` | `org_id,id` → `subjects` (`org_id,id`); `org_id` → `organizations` (`id`); `org_id,snapshot_id` → `report_snapshots` (`org_id,id`); `org_id,owner_id` → `memberships` (`org_id,id`); `org_id,published_by` → `memberships` (`org_id,id`) | unique `org_id,id`; index `org_id,status,published_at,id`; index `org_id,owner_id,status,id` |
| `report_decision_items` | `org_id` → `organizations` (`id`); `org_id,pack_id` → `report_packs` (`org_id,id`); `org_id,source_subject_id` → `subjects` (`org_id,id`); `org_id,owner_id` → `memberships` (`org_id,id`) | unique `org_id,id`; unique `org_id,pack_id,position` |
| `workspace_drafts` | `org_id,id` → `subjects` (`org_id,id`); `org_id` → `organizations` (`id`); `org_id,owner_id` → `memberships` (`org_id,id`) | unique `org_id,id`; index `org_id,owner_id,draft_type,status,id` |
