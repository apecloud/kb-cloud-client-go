// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"time"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// AgentTask one execution of an agent task
type AgentTask struct {
	// Unique execution identifier, returned only by listAgentTasks and listAdminAgentTasks.
	TaskId *string `json:"taskId,omitempty"`
	// Organization name, returned only by listAgentTasks and listAdminAgentTasks.
	OrgName *string `json:"orgName,omitempty"`
	// Execution creation time, returned only by listAgentTasks and listAdminAgentTasks.
	CreatedAt   *time.Time            `json:"createdAt,omitempty"`
	Kind        *AgentTaskKind        `json:"kind,omitempty"`
	SubjectKind *AgentTaskSubjectKind `json:"subjectKind,omitempty"`
	// Canonical positive decimal platform cluster ID for diagnose_alert and diagnose_inspection.
	SubjectRef *string `json:"subjectRef,omitempty"`
	// Source selected at admission, interpreted by kind. The original alert fingerprint for diagnose_alert or inspection task ID for diagnose_inspection is retained on reuse and in terminal phases.
	SourceRef *string `json:"sourceRef,omitempty"`
	// Display name of the subject cluster.
	SubjectName *string `json:"subjectName,omitempty"`
	// lifecycle phase of one agent task
	Phase *AgentTaskPhase `json:"phase,omitempty"`
	// investigation verdict, present only when the task succeeded
	Verdict *AgentTaskVerdict `json:"verdict,omitempty"`
	// version of the scenario definition the task was created from, snapshotted at creation
	ScenarioVersion *int32 `json:"scenarioVersion,omitempty"`
	// trigger source of the task, user or admin
	TriggerKind *string `json:"triggerKind,omitempty"`
	// identity of the requesting organization user. Empty for administrator triggers.
	TriggerRef *string `json:"triggerRef,omitempty"`
	// Full snapshot of observed checks in start order. Only returned by GET for a running task with tools when available.
	Progress []AgentTaskProgressItem `json:"progress,omitempty"`
	// validated conclusion of a successful investigation
	Conclusion     *AgentTaskConclusion `json:"conclusion,omitempty"`
	Narrative      *string              `json:"narrative,omitempty"`
	Error          *string              `json:"error,omitempty"`
	InvestigatedAt *time.Time           `json:"investigatedAt,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAgentTask instantiates a new AgentTask object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAgentTask() *AgentTask {
	this := AgentTask{}
	return &this
}

// NewAgentTaskWithDefaults instantiates a new AgentTask object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAgentTaskWithDefaults() *AgentTask {
	this := AgentTask{}
	return &this
}

// GetTaskId returns the TaskId field value if set, zero value otherwise.
func (o *AgentTask) GetTaskId() string {
	if o == nil || o.TaskId == nil {
		var ret string
		return ret
	}
	return *o.TaskId
}

// GetTaskIdOk returns a tuple with the TaskId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentTask) GetTaskIdOk() (*string, bool) {
	if o == nil || o.TaskId == nil {
		return nil, false
	}
	return o.TaskId, true
}

// HasTaskId returns a boolean if a field has been set.
func (o *AgentTask) HasTaskId() bool {
	return o != nil && o.TaskId != nil
}

// SetTaskId gets a reference to the given string and assigns it to the TaskId field.
func (o *AgentTask) SetTaskId(v string) {
	o.TaskId = &v
}

// GetOrgName returns the OrgName field value if set, zero value otherwise.
func (o *AgentTask) GetOrgName() string {
	if o == nil || o.OrgName == nil {
		var ret string
		return ret
	}
	return *o.OrgName
}

// GetOrgNameOk returns a tuple with the OrgName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentTask) GetOrgNameOk() (*string, bool) {
	if o == nil || o.OrgName == nil {
		return nil, false
	}
	return o.OrgName, true
}

// HasOrgName returns a boolean if a field has been set.
func (o *AgentTask) HasOrgName() bool {
	return o != nil && o.OrgName != nil
}

// SetOrgName gets a reference to the given string and assigns it to the OrgName field.
func (o *AgentTask) SetOrgName(v string) {
	o.OrgName = &v
}

// GetCreatedAt returns the CreatedAt field value if set, zero value otherwise.
func (o *AgentTask) GetCreatedAt() time.Time {
	if o == nil || o.CreatedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentTask) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil || o.CreatedAt == nil {
		return nil, false
	}
	return o.CreatedAt, true
}

// HasCreatedAt returns a boolean if a field has been set.
func (o *AgentTask) HasCreatedAt() bool {
	return o != nil && o.CreatedAt != nil
}

// SetCreatedAt gets a reference to the given time.Time and assigns it to the CreatedAt field.
func (o *AgentTask) SetCreatedAt(v time.Time) {
	o.CreatedAt = &v
}

// GetKind returns the Kind field value if set, zero value otherwise.
func (o *AgentTask) GetKind() AgentTaskKind {
	if o == nil || o.Kind == nil {
		var ret AgentTaskKind
		return ret
	}
	return *o.Kind
}

// GetKindOk returns a tuple with the Kind field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentTask) GetKindOk() (*AgentTaskKind, bool) {
	if o == nil || o.Kind == nil {
		return nil, false
	}
	return o.Kind, true
}

// HasKind returns a boolean if a field has been set.
func (o *AgentTask) HasKind() bool {
	return o != nil && o.Kind != nil
}

// SetKind gets a reference to the given AgentTaskKind and assigns it to the Kind field.
func (o *AgentTask) SetKind(v AgentTaskKind) {
	o.Kind = &v
}

// GetSubjectKind returns the SubjectKind field value if set, zero value otherwise.
func (o *AgentTask) GetSubjectKind() AgentTaskSubjectKind {
	if o == nil || o.SubjectKind == nil {
		var ret AgentTaskSubjectKind
		return ret
	}
	return *o.SubjectKind
}

// GetSubjectKindOk returns a tuple with the SubjectKind field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentTask) GetSubjectKindOk() (*AgentTaskSubjectKind, bool) {
	if o == nil || o.SubjectKind == nil {
		return nil, false
	}
	return o.SubjectKind, true
}

// HasSubjectKind returns a boolean if a field has been set.
func (o *AgentTask) HasSubjectKind() bool {
	return o != nil && o.SubjectKind != nil
}

// SetSubjectKind gets a reference to the given AgentTaskSubjectKind and assigns it to the SubjectKind field.
func (o *AgentTask) SetSubjectKind(v AgentTaskSubjectKind) {
	o.SubjectKind = &v
}

// GetSubjectRef returns the SubjectRef field value if set, zero value otherwise.
func (o *AgentTask) GetSubjectRef() string {
	if o == nil || o.SubjectRef == nil {
		var ret string
		return ret
	}
	return *o.SubjectRef
}

// GetSubjectRefOk returns a tuple with the SubjectRef field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentTask) GetSubjectRefOk() (*string, bool) {
	if o == nil || o.SubjectRef == nil {
		return nil, false
	}
	return o.SubjectRef, true
}

// HasSubjectRef returns a boolean if a field has been set.
func (o *AgentTask) HasSubjectRef() bool {
	return o != nil && o.SubjectRef != nil
}

// SetSubjectRef gets a reference to the given string and assigns it to the SubjectRef field.
func (o *AgentTask) SetSubjectRef(v string) {
	o.SubjectRef = &v
}

// GetSourceRef returns the SourceRef field value if set, zero value otherwise.
func (o *AgentTask) GetSourceRef() string {
	if o == nil || o.SourceRef == nil {
		var ret string
		return ret
	}
	return *o.SourceRef
}

// GetSourceRefOk returns a tuple with the SourceRef field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentTask) GetSourceRefOk() (*string, bool) {
	if o == nil || o.SourceRef == nil {
		return nil, false
	}
	return o.SourceRef, true
}

// HasSourceRef returns a boolean if a field has been set.
func (o *AgentTask) HasSourceRef() bool {
	return o != nil && o.SourceRef != nil
}

// SetSourceRef gets a reference to the given string and assigns it to the SourceRef field.
func (o *AgentTask) SetSourceRef(v string) {
	o.SourceRef = &v
}

// GetSubjectName returns the SubjectName field value if set, zero value otherwise.
func (o *AgentTask) GetSubjectName() string {
	if o == nil || o.SubjectName == nil {
		var ret string
		return ret
	}
	return *o.SubjectName
}

// GetSubjectNameOk returns a tuple with the SubjectName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentTask) GetSubjectNameOk() (*string, bool) {
	if o == nil || o.SubjectName == nil {
		return nil, false
	}
	return o.SubjectName, true
}

// HasSubjectName returns a boolean if a field has been set.
func (o *AgentTask) HasSubjectName() bool {
	return o != nil && o.SubjectName != nil
}

// SetSubjectName gets a reference to the given string and assigns it to the SubjectName field.
func (o *AgentTask) SetSubjectName(v string) {
	o.SubjectName = &v
}

// GetPhase returns the Phase field value if set, zero value otherwise.
func (o *AgentTask) GetPhase() AgentTaskPhase {
	if o == nil || o.Phase == nil {
		var ret AgentTaskPhase
		return ret
	}
	return *o.Phase
}

// GetPhaseOk returns a tuple with the Phase field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentTask) GetPhaseOk() (*AgentTaskPhase, bool) {
	if o == nil || o.Phase == nil {
		return nil, false
	}
	return o.Phase, true
}

// HasPhase returns a boolean if a field has been set.
func (o *AgentTask) HasPhase() bool {
	return o != nil && o.Phase != nil
}

// SetPhase gets a reference to the given AgentTaskPhase and assigns it to the Phase field.
func (o *AgentTask) SetPhase(v AgentTaskPhase) {
	o.Phase = &v
}

// GetVerdict returns the Verdict field value if set, zero value otherwise.
func (o *AgentTask) GetVerdict() AgentTaskVerdict {
	if o == nil || o.Verdict == nil {
		var ret AgentTaskVerdict
		return ret
	}
	return *o.Verdict
}

// GetVerdictOk returns a tuple with the Verdict field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentTask) GetVerdictOk() (*AgentTaskVerdict, bool) {
	if o == nil || o.Verdict == nil {
		return nil, false
	}
	return o.Verdict, true
}

// HasVerdict returns a boolean if a field has been set.
func (o *AgentTask) HasVerdict() bool {
	return o != nil && o.Verdict != nil
}

// SetVerdict gets a reference to the given AgentTaskVerdict and assigns it to the Verdict field.
func (o *AgentTask) SetVerdict(v AgentTaskVerdict) {
	o.Verdict = &v
}

// GetScenarioVersion returns the ScenarioVersion field value if set, zero value otherwise.
func (o *AgentTask) GetScenarioVersion() int32 {
	if o == nil || o.ScenarioVersion == nil {
		var ret int32
		return ret
	}
	return *o.ScenarioVersion
}

// GetScenarioVersionOk returns a tuple with the ScenarioVersion field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentTask) GetScenarioVersionOk() (*int32, bool) {
	if o == nil || o.ScenarioVersion == nil {
		return nil, false
	}
	return o.ScenarioVersion, true
}

// HasScenarioVersion returns a boolean if a field has been set.
func (o *AgentTask) HasScenarioVersion() bool {
	return o != nil && o.ScenarioVersion != nil
}

// SetScenarioVersion gets a reference to the given int32 and assigns it to the ScenarioVersion field.
func (o *AgentTask) SetScenarioVersion(v int32) {
	o.ScenarioVersion = &v
}

// GetTriggerKind returns the TriggerKind field value if set, zero value otherwise.
func (o *AgentTask) GetTriggerKind() string {
	if o == nil || o.TriggerKind == nil {
		var ret string
		return ret
	}
	return *o.TriggerKind
}

// GetTriggerKindOk returns a tuple with the TriggerKind field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentTask) GetTriggerKindOk() (*string, bool) {
	if o == nil || o.TriggerKind == nil {
		return nil, false
	}
	return o.TriggerKind, true
}

// HasTriggerKind returns a boolean if a field has been set.
func (o *AgentTask) HasTriggerKind() bool {
	return o != nil && o.TriggerKind != nil
}

// SetTriggerKind gets a reference to the given string and assigns it to the TriggerKind field.
func (o *AgentTask) SetTriggerKind(v string) {
	o.TriggerKind = &v
}

// GetTriggerRef returns the TriggerRef field value if set, zero value otherwise.
func (o *AgentTask) GetTriggerRef() string {
	if o == nil || o.TriggerRef == nil {
		var ret string
		return ret
	}
	return *o.TriggerRef
}

// GetTriggerRefOk returns a tuple with the TriggerRef field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentTask) GetTriggerRefOk() (*string, bool) {
	if o == nil || o.TriggerRef == nil {
		return nil, false
	}
	return o.TriggerRef, true
}

// HasTriggerRef returns a boolean if a field has been set.
func (o *AgentTask) HasTriggerRef() bool {
	return o != nil && o.TriggerRef != nil
}

// SetTriggerRef gets a reference to the given string and assigns it to the TriggerRef field.
func (o *AgentTask) SetTriggerRef(v string) {
	o.TriggerRef = &v
}

// GetProgress returns the Progress field value if set, zero value otherwise.
func (o *AgentTask) GetProgress() []AgentTaskProgressItem {
	if o == nil || o.Progress == nil {
		var ret []AgentTaskProgressItem
		return ret
	}
	return o.Progress
}

// GetProgressOk returns a tuple with the Progress field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentTask) GetProgressOk() (*[]AgentTaskProgressItem, bool) {
	if o == nil || o.Progress == nil {
		return nil, false
	}
	return &o.Progress, true
}

// HasProgress returns a boolean if a field has been set.
func (o *AgentTask) HasProgress() bool {
	return o != nil && o.Progress != nil
}

// SetProgress gets a reference to the given []AgentTaskProgressItem and assigns it to the Progress field.
func (o *AgentTask) SetProgress(v []AgentTaskProgressItem) {
	o.Progress = v
}

// GetConclusion returns the Conclusion field value if set, zero value otherwise.
func (o *AgentTask) GetConclusion() AgentTaskConclusion {
	if o == nil || o.Conclusion == nil {
		var ret AgentTaskConclusion
		return ret
	}
	return *o.Conclusion
}

// GetConclusionOk returns a tuple with the Conclusion field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentTask) GetConclusionOk() (*AgentTaskConclusion, bool) {
	if o == nil || o.Conclusion == nil {
		return nil, false
	}
	return o.Conclusion, true
}

// HasConclusion returns a boolean if a field has been set.
func (o *AgentTask) HasConclusion() bool {
	return o != nil && o.Conclusion != nil
}

// SetConclusion gets a reference to the given AgentTaskConclusion and assigns it to the Conclusion field.
func (o *AgentTask) SetConclusion(v AgentTaskConclusion) {
	o.Conclusion = &v
}

// GetNarrative returns the Narrative field value if set, zero value otherwise.
func (o *AgentTask) GetNarrative() string {
	if o == nil || o.Narrative == nil {
		var ret string
		return ret
	}
	return *o.Narrative
}

// GetNarrativeOk returns a tuple with the Narrative field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentTask) GetNarrativeOk() (*string, bool) {
	if o == nil || o.Narrative == nil {
		return nil, false
	}
	return o.Narrative, true
}

// HasNarrative returns a boolean if a field has been set.
func (o *AgentTask) HasNarrative() bool {
	return o != nil && o.Narrative != nil
}

// SetNarrative gets a reference to the given string and assigns it to the Narrative field.
func (o *AgentTask) SetNarrative(v string) {
	o.Narrative = &v
}

// GetError returns the Error field value if set, zero value otherwise.
func (o *AgentTask) GetError() string {
	if o == nil || o.Error == nil {
		var ret string
		return ret
	}
	return *o.Error
}

// GetErrorOk returns a tuple with the Error field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentTask) GetErrorOk() (*string, bool) {
	if o == nil || o.Error == nil {
		return nil, false
	}
	return o.Error, true
}

// HasError returns a boolean if a field has been set.
func (o *AgentTask) HasError() bool {
	return o != nil && o.Error != nil
}

// SetError gets a reference to the given string and assigns it to the Error field.
func (o *AgentTask) SetError(v string) {
	o.Error = &v
}

// GetInvestigatedAt returns the InvestigatedAt field value if set, zero value otherwise.
func (o *AgentTask) GetInvestigatedAt() time.Time {
	if o == nil || o.InvestigatedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.InvestigatedAt
}

// GetInvestigatedAtOk returns a tuple with the InvestigatedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentTask) GetInvestigatedAtOk() (*time.Time, bool) {
	if o == nil || o.InvestigatedAt == nil {
		return nil, false
	}
	return o.InvestigatedAt, true
}

// HasInvestigatedAt returns a boolean if a field has been set.
func (o *AgentTask) HasInvestigatedAt() bool {
	return o != nil && o.InvestigatedAt != nil
}

// SetInvestigatedAt gets a reference to the given time.Time and assigns it to the InvestigatedAt field.
func (o *AgentTask) SetInvestigatedAt(v time.Time) {
	o.InvestigatedAt = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o AgentTask) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.TaskId != nil {
		toSerialize["taskId"] = o.TaskId
	}
	if o.OrgName != nil {
		toSerialize["orgName"] = o.OrgName
	}
	if o.CreatedAt != nil {
		if o.CreatedAt.Nanosecond() == 0 {
			toSerialize["createdAt"] = o.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["createdAt"] = o.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.Kind != nil {
		toSerialize["kind"] = o.Kind
	}
	if o.SubjectKind != nil {
		toSerialize["subjectKind"] = o.SubjectKind
	}
	if o.SubjectRef != nil {
		toSerialize["subjectRef"] = o.SubjectRef
	}
	if o.SourceRef != nil {
		toSerialize["sourceRef"] = o.SourceRef
	}
	if o.SubjectName != nil {
		toSerialize["subjectName"] = o.SubjectName
	}
	if o.Phase != nil {
		toSerialize["phase"] = o.Phase
	}
	if o.Verdict != nil {
		toSerialize["verdict"] = o.Verdict
	}
	if o.ScenarioVersion != nil {
		toSerialize["scenarioVersion"] = o.ScenarioVersion
	}
	if o.TriggerKind != nil {
		toSerialize["triggerKind"] = o.TriggerKind
	}
	if o.TriggerRef != nil {
		toSerialize["triggerRef"] = o.TriggerRef
	}
	if o.Progress != nil {
		toSerialize["progress"] = o.Progress
	}
	if o.Conclusion != nil {
		toSerialize["conclusion"] = o.Conclusion
	}
	if o.Narrative != nil {
		toSerialize["narrative"] = o.Narrative
	}
	if o.Error != nil {
		toSerialize["error"] = o.Error
	}
	if o.InvestigatedAt != nil {
		if o.InvestigatedAt.Nanosecond() == 0 {
			toSerialize["investigatedAt"] = o.InvestigatedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["investigatedAt"] = o.InvestigatedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AgentTask) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		TaskId          *string                 `json:"taskId,omitempty"`
		OrgName         *string                 `json:"orgName,omitempty"`
		CreatedAt       *time.Time              `json:"createdAt,omitempty"`
		Kind            *AgentTaskKind          `json:"kind,omitempty"`
		SubjectKind     *AgentTaskSubjectKind   `json:"subjectKind,omitempty"`
		SubjectRef      *string                 `json:"subjectRef,omitempty"`
		SourceRef       *string                 `json:"sourceRef,omitempty"`
		SubjectName     *string                 `json:"subjectName,omitempty"`
		Phase           *AgentTaskPhase         `json:"phase,omitempty"`
		Verdict         *AgentTaskVerdict       `json:"verdict,omitempty"`
		ScenarioVersion *int32                  `json:"scenarioVersion,omitempty"`
		TriggerKind     *string                 `json:"triggerKind,omitempty"`
		TriggerRef      *string                 `json:"triggerRef,omitempty"`
		Progress        []AgentTaskProgressItem `json:"progress,omitempty"`
		Conclusion      *AgentTaskConclusion    `json:"conclusion,omitempty"`
		Narrative       *string                 `json:"narrative,omitempty"`
		Error           *string                 `json:"error,omitempty"`
		InvestigatedAt  *time.Time              `json:"investigatedAt,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"taskId", "orgName", "createdAt", "kind", "subjectKind", "subjectRef", "sourceRef", "subjectName", "phase", "verdict", "scenarioVersion", "triggerKind", "triggerRef", "progress", "conclusion", "narrative", "error", "investigatedAt"})
	} else {
		return err
	}

	hasInvalidField := false
	o.TaskId = all.TaskId
	o.OrgName = all.OrgName
	o.CreatedAt = all.CreatedAt
	if all.Kind != nil && !all.Kind.IsValid() {
		hasInvalidField = true
	} else {
		o.Kind = all.Kind
	}
	if all.SubjectKind != nil && !all.SubjectKind.IsValid() {
		hasInvalidField = true
	} else {
		o.SubjectKind = all.SubjectKind
	}
	o.SubjectRef = all.SubjectRef
	o.SourceRef = all.SourceRef
	o.SubjectName = all.SubjectName
	if all.Phase != nil && !all.Phase.IsValid() {
		hasInvalidField = true
	} else {
		o.Phase = all.Phase
	}
	if all.Verdict != nil && !all.Verdict.IsValid() {
		hasInvalidField = true
	} else {
		o.Verdict = all.Verdict
	}
	o.ScenarioVersion = all.ScenarioVersion
	o.TriggerKind = all.TriggerKind
	o.TriggerRef = all.TriggerRef
	o.Progress = all.Progress
	if all.Conclusion != nil && all.Conclusion.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Conclusion = all.Conclusion
	o.Narrative = all.Narrative
	o.Error = all.Error
	o.InvestigatedAt = all.InvestigatedAt

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
