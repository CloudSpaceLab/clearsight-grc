'use strict';

const fixedTime = '2026-11-13T12:00:00.000Z';

const grants = {
  'activity-draft': ['vendors.edit'],
  'case-draft': ['vendors.edit'],
  'dpia-draft': ['vendors.edit'],
  'setup-draft': ['risks.edit'],
  'kri-draft': ['kri.edit'],
  'report-draft': ['reports.edit'],
  'report-pack': ['reports.edit', 'reports.submit'],
  'external-request': ['documents.edit'],
  'external-recipient': ['documents.edit'],
};

const makeForm = `
  const external = fixture.startsWith('external-');
  S.governance.actorId='USR-05';
  const id = 'FORM-BASELINE';
  const fields = [faField('answer','Describe the accountable service process','paragraph',{required:true,mapping:[]})];
  if (external) fields.push(faField('source','Supporting document','evidence',{required:false,mapping:[]}));
  const form = {id,name:'Service assurance response',description:'Synthetic visual baseline form.',mode:'Human',status:'Published',revision:1,fields};
  faInit().forms.push(form);
  faInit().versions.push({id:id+'@1',formId:id,number:1,definition:clone(form),published:new Date().toISOString()});
  const assignment=atAssign({kind:'form',programId:'PRG-105',target:'ENG-01',formVersionId:id+'@1',
    respondentId:external?undefined:'USR-05',respondent:external?{id:'EXT-BASELINE',kind:'external',name:'Maya Rivers',organization:'Synthetic Supplier Ltd',email:'maya@supplier.example'}:undefined,
    coordinatorId:'USR-05',reviewerId:'USR-03',due:'2026-11-27'});
`;
const formRoutes = `
  if (fixture==='form-response') return {route:'form-response?binding='+assignment.bindingId};
  if (fixture==='external-request'||fixture==='external-recipient'){
    const request=ex212Create({assignmentId:assignment.id,title:'Service assurance response',
      instructions:'Complete the requested questions for the scoped service.',
      returnInstructions:'Download your response for the designated coordinator.',expiresOn:'2026-11-27'});
    if(fixture==='external-recipient')return {recipientHtml:(await ex212Export(request.id)).html};
    return {route:'external-assessment-request?id='+request.id};
  }
  atResponse(atAssignmentRaw(assignment.id)).answers.answer='The designated owner reviews documented service exceptions each week.';
  const submission=atSubmit(assignment.id);
  if(fixture==='submitted-response')return {route:atReviewRoute(submission.id)};
  return {route:atHistoryRoute(assignment)};
`;
const approval = `
  const bytes='Synthetic file approval source with exact, verifiable bytes.';
  const doc={id:'DOC-BASELINE-APPROVAL',title:'Synthetic approval source',folderId:'F-COMPLIANCE',
    classification:'Internal',orgScopeId:'U-IK-PAY',scopeMode:'scoped',ownerId:'USR-01',
    currentVersionId:'DOC-BASELINE-APPROVAL-V1',archived:false,createdAt:new Date().toISOString()};
  S.governance.actorId='USR-01';
  S.governance.documents.push(doc);
  S.governance.versions.push({id:doc.currentVersionId,documentId:doc.id,number:1,fileName:'approval.txt',
    mime:'text/plain',size:new TextEncoder().encode(bytes).length,sha256:recHashText(bytes),storage:'sample',
    sampleText:bytes,uploadedBy:'USR-01',createdAt:new Date().toISOString()});
  approvalStart({type:'document',id:doc.id});
  Object.assign(DOC_APPROVAL_DRAFT,{template:'review',reviewer:'USR-03',note:'Confirm the exact source and accountable service.'});
  DOC_APPROVAL_DRAFT.returnRoute='document?id='+doc.id;
  flStoreApproval();
  if (fixture==='approval-request')return {route:'approval-request',actor:'USR-01'};
  await approvalSend();
  return {route:'approval?id='+S.governance.requests.at(-1).id,actor:'USR-03'};
`;
const routeFixtures = {
  'named-response': `
    S.governance.actorId='USR-01';
    const a=atAssign({kind:'canonical',programId:'PRG-104',target:'Meridian Bank',respondentId:'USR-05',
      reviewerId:'USR-03',due:'2026-11-27'});
    return {route:atResponseRoute(a.id)};
  `,
  'form-response': makeForm + formRoutes,
  'response-history': makeForm + formRoutes,
  'submitted-response': makeForm + formRoutes,
  'external-request': makeForm + formRoutes,
  'external-recipient': makeForm + formRoutes,
  'processing-version': "return {route:'activity-version?id=ROPA-02&revision=1'};",
  'activity-draft': 'jStartActivity();',
  'case-draft': "jNewCase('Rights request');",
  'dpia-draft': "jStartDpia('ROPA-01');",
  'kri-draft': "actions['ix-new-cycle']();",
  'loss-draft': `S.governance.actorId='USR-01';l29NewDraft();return {route:location.hash.replace(/^#?[/]/,""),actor:'USR-01'};`,
  'report-draft': 'ixNewReport();',
  'report-pack': "ixNewReport();brEnsureDraft().coverageAcknowledged=true;actions['ix-publish-report']();",
  'setup-draft': "jStartOperation('cycle');",
  'vendor-draft': 'voStart();',
  'vendor-dossier': `
    S.governance.actorId='USR-01';
    const draft=voStart();
    Object.assign(draft.values,{supplierName:'Synthetic Eastline Systems',country:'Nigeria',registrationId:'SYN-BASELINE-01',
      contactName:'Maya Rivers',contactRole:'Supplier assurance lead',contactEmail:'maya@eastline.example',
      service:'Synthetic branch settlement support',
      description:'The supplier provides monitored reconciliation support for the scoped branch settlement service.',
      businessPurpose:'Support branch settlement exceptions with documented internal accountability.',
      dataContext:'Payment exception reference data processed only in the Nigerian service location.',
      personalData:'Yes',criticality:'High',criticalityReason:'Failure would delay daily settlement and customer exception resolution.',
      orgScopeId:'U-IK-PAY',ownerId:'USR-01',responseLeadId:'USR-01',riskReviewerId:'USR-03'});
    const dossier=voSubmit(draft.id);
    return {route:'vendor-onboarding?id='+dossier.id,actor:'USR-01'};
  `,
  'role-change': `
    gvDraftRole('ROLE-BOARD');
    Object.assign(gvState().draftRole,{description:'Read scoped management reporting with periodic access review.',
      reason:'Clarify the observer role purpose and its documented review responsibility.'});
    return {route:'role-change-review'};
  `,
  'approval-request': approval,
  'approval-review': approval,
  'work-item': "const task=workItems()[0];return {route:'work-item?id='+encodeURIComponent(task.id)};",
  'document-comparison': `
    const original=docVersion('DOC-SAMPLE-KRI-V1');
    const record=recRead('document',original.documentId);
    const bytes=original.sampleText+'\\nThe updated register includes a second assurance owner.';
    const next={...original,id:record.id+'-BASELINE-V2',number:2,
      sampleText:bytes,size:new TextEncoder().encode(bytes).length,sha256:recHashText(bytes)};
    S.governance.versions.push(next);
    record.currentVersionId=next.id;
    return {route:'document?id='+record.id+'&tab=compare&version='+next.id+'&compare='+original.id};
  `,
};

function prepareExpression(fixture, actor) {
  const setup = routeFixtures[fixture];
  if (!setup) throw new Error('Unknown fixture ' + fixture);
  const roleGrants = (grants[fixture] || []).map(permission => ({
    id: 'BASELINE-' + permission, userId: actor, permission, effect: 'allow',
    scopeId: '', starts: '2026-01-01', ends: '2026-12-31', status: 'Active',
    reason: 'Deterministic access for the captured baseline state',
  }));
  return '(async()=>{const fixture='+JSON.stringify(fixture)+';S.governance.actorId='+
    JSON.stringify(actor)+';gvState().directRules.push(...'+JSON.stringify(roleGrants)+');'+setup+';return {route:location.hash.replace(/^#?[/]/,"" )};})()';
}

module.exports = { fixedTime, prepareExpression };
