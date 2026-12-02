BEGIN;
ALTER TABLE third_party_assessments
 DROP CONSTRAINT third_party_assessment_coordinator_handoff_check,
 DROP COLUMN coordinator_forwarded_at,
 DROP COLUMN coordinator_received_at,
 DROP COLUMN handoff_submission_id,
 DROP COLUMN require_coordinator_handoff;
ALTER TABLE third_party_events DROP CONSTRAINT third_party_events_event_type_check;
ALTER TABLE third_party_events ADD CONSTRAINT third_party_events_event_type_check CHECK (event_type IN (
    'VendorIdentityCreated','VendorIdentityUpdated','VendorBrandDiscovered','VendorBrandApproved','VendorBrandRemoved',
    'VendorRelationshipCreated','VendorRelationshipUpdated','VendorRelationshipActivated','AssessmentStarted','AssessmentSetupCompleted',
    'AssessmentSetupRetryQueued','AssessmentRequestPrepared','AssessmentRequestIssued','AssessmentRequestReissuePrepared',
    'AssessmentRequestReissued','AssessmentSubmitted','AssessmentReviewStarted','AssessmentDeficiencyLinked',
    'AssessmentDocumentValidated','AssessmentDocumentRejected','AssessmentDocumentExpired','AssessmentResponseApplied','AssessmentCompleted','AssessmentCancelled','AssessmentDocumentReconciled','AssessmentReusedDocumentReviewed'
)) NOT VALID;
COMMIT;
