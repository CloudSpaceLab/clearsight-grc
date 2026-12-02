BEGIN;
ALTER TABLE third_party_assessments
 ADD COLUMN require_coordinator_handoff boolean NOT NULL DEFAULT false,
 ADD COLUMN handoff_submission_id uuid,
 ADD COLUMN coordinator_received_at timestamptz,
 ADD COLUMN coordinator_forwarded_at timestamptz,
 ADD CONSTRAINT third_party_assessment_coordinator_handoff_check CHECK (
   (handoff_submission_id IS NULL AND coordinator_received_at IS NULL AND coordinator_forwarded_at IS NULL)
   OR (require_coordinator_handoff AND handoff_submission_id IS NOT NULL AND coordinator_received_at IS NOT NULL
       AND (coordinator_forwarded_at IS NULL OR coordinator_forwarded_at >= coordinator_received_at))
 );
ALTER TABLE third_party_events DROP CONSTRAINT third_party_events_event_type_check;
ALTER TABLE third_party_events ADD CONSTRAINT third_party_events_event_type_check CHECK (event_type IN (
    'VendorIdentityCreated','VendorIdentityUpdated','VendorBrandDiscovered','VendorBrandApproved','VendorBrandRemoved',
    'VendorRelationshipCreated','VendorRelationshipUpdated','VendorRelationshipActivated','AssessmentStarted','AssessmentSetupCompleted',
    'AssessmentSetupRetryQueued','AssessmentRequestPrepared','AssessmentRequestIssued','AssessmentRequestReissuePrepared',
    'AssessmentRequestReissued','AssessmentSubmitted','AssessmentReviewStarted','AssessmentDeficiencyLinked',
    'AssessmentDocumentValidated','AssessmentDocumentRejected','AssessmentDocumentExpired','AssessmentResponseApplied','AssessmentCompleted','AssessmentCancelled','AssessmentDocumentReconciled','AssessmentReusedDocumentReviewed','AssessmentResponseReceivedByCoordinator','AssessmentResponseForwardedByCoordinator'
));
COMMIT;
