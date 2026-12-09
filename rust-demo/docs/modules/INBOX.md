# Inbox, discussions and notification preferences

## Observed workflow

All, unread, needs action, mentions, snoozed and archived support filters, sorting and bulk receipt actions. The detail keeps sender/recipient, source state, due date and thread. Mandatory in-app notifications remain actionable. Snoozes use wall clock, source deadlines use scenario context. Clearing filters retains mailbox/sort/actor/location. Recipient-specific state remains separate from completion.

| Feature and interaction | Inferred server result |
| --- | --- |
| [F63 inbox](../discovery/INTERACTION_MAP.md#inbox) · Switch mailbox, search/filter/sort, select rows and apply bulk state actions | Return scoped recipient receipts, counts and source state. Persist mailbox transitions |
| [F64 notification](../discovery/INTERACTION_MAP.md#notification) · Read, acknowledge, archive/restore, snooze, reply/mention or create follow-up | Persist recipient state and authorized thread/work commands |
| [F65 notification-preferences](../discovery/INTERACTION_MAP.md#notification-preferences) · Set category/channel, digest, quiet hours and defaults | Persist actor preferences and honor mandatory class rules |

## Source and test evidence

- Runtime [inbox.js](../../../clearsight-v2.15/assets/inbox.js), [governance-interactions.js](../../../clearsight-v2.15/assets/governance-interactions.js), [interaction-core.js](../../../clearsight-v2.15/assets/interaction-core.js), [role-experience.js](../../../clearsight-v2.15/assets/role-experience.js), [premium-workspaces.js](../../../clearsight-v2.15/assets/premium-workspaces.js).
- Presentation [inbox.css](../../../clearsight-v2.15/assets/inbox.css), [governance-interactions.css](../../../clearsight-v2.15/assets/governance-interactions.css), [interaction-core.css](../../../clearsight-v2.15/assets/interaction-core.css), [role-experience.css](../../../clearsight-v2.15/assets/role-experience.css), [premium-workspaces.css](../../../clearsight-v2.15/assets/premium-workspaces.css).
- Source notes [INBOX_V28.md](../../../clearsight-v2.15/docs/INBOX_V28.md), [QUEUE_CONTINUITY_V215.md](../../../clearsight-v2.15/docs/QUEUE_CONTINUITY_V215.md).
- Detailed Inbox model. [inbox_v28_model_checks.js](../../../clearsight-v2.15/tests/inbox_v28_model_checks.js)
- Inbox refinements and work return continuity. [queue_continuity_v215_checks.js](../../../clearsight-v2.15/tests/queue_continuity_v215_checks.js)
- Governance, queues and file approval interactions. [governance_interactions_v211_checks.js](../../../clearsight-v2.15/tests/governance_interactions_v211_checks.js)
- Current route/action source checks cover registered entry rendering. See [test inventory](../discovery/TEST_INVENTORY.md).

## Inferred backend contract

- **Operations and API candidates** `/notifications`, `/notification-preferences`, `/discussions`, `/notifications/bulk`. Final schemas and methods follow later contracts.
- **Candidate records** Event, recipient receipt, snooze, acknowledgement, thread, mention, delivery preference.
- **Validation and authorization** Enforce recipient and source visibility, known mention target, valid dates and mandatory in-app classes. Inbox actions leave source resolution to the source domain.

## Unresolved decisions

- [O13](../discovery/OPEN_QUESTIONS.md#o13)

## Phase 4 interface and storage

The [OpenAPI contract](../api/openapi.yaml) replaces the candidate paths above.

- **Operations** [listNotifications](../api/ENDPOINTS.md#listnotifications), [readNotification](../api/ENDPOINTS.md#readnotification), [updateNotification](../api/ENDPOINTS.md#updatenotification), [bulkNotifications](../api/ENDPOINTS.md#bulknotifications), [createNotificationFollowUp](../api/ENDPOINTS.md#createnotificationfollowup), [readNotificationPreferences](../api/ENDPOINTS.md#readnotificationpreferences), [updateNotificationPreferences](../api/ENDPOINTS.md#updatenotificationpreferences), [createDiscussion](../api/ENDPOINTS.md#creatediscussion), [readDiscussion](../api/ENDPOINTS.md#readdiscussion), [postDiscussionMessage](../api/ENDPOINTS.md#postdiscussionmessage), [resolveDiscussion](../api/ENDPOINTS.md#resolvediscussion).
- **Authoritative tables and projections** `notification_events`, `notification_receipts`, `notification_preferences`, `discussion_threads`, `discussion_messages`, `discussion_mentions`, `notification_deliveries`, `notification_delivery_secrets`. Shared subject, scope, audit and transaction rules apply. [Schema and relationships](../architecture/ENTITY_RELATIONSHIPS.md)
- **Client and workflow contracts** Route state, filters and deferred writes are detailed in the [interaction map](../api/INTERACTION_MAP.md). Use the [workflow and concurrency rules](../architecture/WORKFLOWS_AND_CONCURRENCY.md) for transitions and retry behavior.
