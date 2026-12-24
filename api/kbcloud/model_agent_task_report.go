// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"
	"time"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// AgentTaskReport Bounded, redacted historical report of a successful diagnosis. Includes at most four suggestions and four evidence items.
type AgentTaskReport struct {
	TaskId         string               `json:"taskId"`
	OrgName        string               `json:"orgName"`
	Kind           AgentTaskKind        `json:"kind"`
	SubjectKind    AgentTaskSubjectKind `json:"subjectKind"`
	SubjectRef     string               `json:"subjectRef"`
	SubjectName    string               `json:"subjectName"`
	SourceRef      string               `json:"sourceRef"`
	InvestigatedAt time.Time            `json:"investigatedAt"`
	// investigation verdict, present only when the task succeeded
	Verdict   AgentTaskVerdict `json:"verdict"`
	Narrative string           `json:"narrative"`
	// validated conclusion of a successful investigation
	Conclusion AgentTaskConclusion `json:"conclusion"`
	// True when the current logical cluster identified by subjectRef is live and its platform UID matches the Kubernetes object UID. This does not establish that the physical instance is unchanged since diagnosis. Historical findings remain readable when verification fails.
	SourceAvailable bool `json:"sourceAvailable"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAgentTaskReport instantiates a new AgentTaskReport object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAgentTaskReport(taskId string, orgName string, kind AgentTaskKind, subjectKind AgentTaskSubjectKind, subjectRef string, subjectName string, sourceRef string, investigatedAt time.Time, verdict AgentTaskVerdict, narrative string, conclusion AgentTaskConclusion, sourceAvailable bool) *AgentTaskReport {
	this := AgentTaskReport{}
	this.TaskId = taskId
	this.OrgName = orgName
	this.Kind = kind
	this.SubjectKind = subjectKind
	this.SubjectRef = subjectRef
	this.SubjectName = subjectName
	this.SourceRef = sourceRef
	this.InvestigatedAt = investigatedAt
	this.Verdict = verdict
	this.Narrative = narrative
	this.Conclusion = conclusion
	this.SourceAvailable = sourceAvailable
	return &this
}

// NewAgentTaskReportWithDefaults instantiates a new AgentTaskReport object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAgentTaskReportWithDefaults() *AgentTaskReport {
	this := AgentTaskReport{}
	return &this
}

// GetTaskId returns the TaskId field value.
func (o *AgentTaskReport) GetTaskId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.TaskId
}

// GetTaskIdOk returns a tuple with the TaskId field value
// and a boolean to check if the value has been set.
func (o *AgentTaskReport) GetTaskIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.TaskId, true
}

// SetTaskId sets field value.
func (o *AgentTaskReport) SetTaskId(v string) {
	o.TaskId = v
}

// GetOrgName returns the OrgName field value.
func (o *AgentTaskReport) GetOrgName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.OrgName
}

// GetOrgNameOk returns a tuple with the OrgName field value
// and a boolean to check if the value has been set.
func (o *AgentTaskReport) GetOrgNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.OrgName, true
}

// SetOrgName sets field value.
func (o *AgentTaskReport) SetOrgName(v string) {
	o.OrgName = v
}

// GetKind returns the Kind field value.
func (o *AgentTaskReport) GetKind() AgentTaskKind {
	if o == nil {
		var ret AgentTaskKind
		return ret
	}
	return o.Kind
}

// GetKindOk returns a tuple with the Kind field value
// and a boolean to check if the value has been set.
func (o *AgentTaskReport) GetKindOk() (*AgentTaskKind, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Kind, true
}

// SetKind sets field value.
func (o *AgentTaskReport) SetKind(v AgentTaskKind) {
	o.Kind = v
}

// GetSubjectKind returns the SubjectKind field value.
func (o *AgentTaskReport) GetSubjectKind() AgentTaskSubjectKind {
	if o == nil {
		var ret AgentTaskSubjectKind
		return ret
	}
	return o.SubjectKind
}

// GetSubjectKindOk returns a tuple with the SubjectKind field value
// and a boolean to check if the value has been set.
func (o *AgentTaskReport) GetSubjectKindOk() (*AgentTaskSubjectKind, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SubjectKind, true
}

// SetSubjectKind sets field value.
func (o *AgentTaskReport) SetSubjectKind(v AgentTaskSubjectKind) {
	o.SubjectKind = v
}

// GetSubjectRef returns the SubjectRef field value.
func (o *AgentTaskReport) GetSubjectRef() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.SubjectRef
}

// GetSubjectRefOk returns a tuple with the SubjectRef field value
// and a boolean to check if the value has been set.
func (o *AgentTaskReport) GetSubjectRefOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SubjectRef, true
}

// SetSubjectRef sets field value.
func (o *AgentTaskReport) SetSubjectRef(v string) {
	o.SubjectRef = v
}

// GetSubjectName returns the SubjectName field value.
func (o *AgentTaskReport) GetSubjectName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.SubjectName
}

// GetSubjectNameOk returns a tuple with the SubjectName field value
// and a boolean to check if the value has been set.
func (o *AgentTaskReport) GetSubjectNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SubjectName, true
}

// SetSubjectName sets field value.
func (o *AgentTaskReport) SetSubjectName(v string) {
	o.SubjectName = v
}

// GetSourceRef returns the SourceRef field value.
func (o *AgentTaskReport) GetSourceRef() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.SourceRef
}

// GetSourceRefOk returns a tuple with the SourceRef field value
// and a boolean to check if the value has been set.
func (o *AgentTaskReport) GetSourceRefOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SourceRef, true
}

// SetSourceRef sets field value.
func (o *AgentTaskReport) SetSourceRef(v string) {
	o.SourceRef = v
}

// GetInvestigatedAt returns the InvestigatedAt field value.
func (o *AgentTaskReport) GetInvestigatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.InvestigatedAt
}

// GetInvestigatedAtOk returns a tuple with the InvestigatedAt field value
// and a boolean to check if the value has been set.
func (o *AgentTaskReport) GetInvestigatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.InvestigatedAt, true
}

// SetInvestigatedAt sets field value.
func (o *AgentTaskReport) SetInvestigatedAt(v time.Time) {
	o.InvestigatedAt = v
}

// GetVerdict returns the Verdict field value.
func (o *AgentTaskReport) GetVerdict() AgentTaskVerdict {
	if o == nil {
		var ret AgentTaskVerdict
		return ret
	}
	return o.Verdict
}

// GetVerdictOk returns a tuple with the Verdict field value
// and a boolean to check if the value has been set.
func (o *AgentTaskReport) GetVerdictOk() (*AgentTaskVerdict, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Verdict, true
}

// SetVerdict sets field value.
func (o *AgentTaskReport) SetVerdict(v AgentTaskVerdict) {
	o.Verdict = v
}

// GetNarrative returns the Narrative field value.
func (o *AgentTaskReport) GetNarrative() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Narrative
}

// GetNarrativeOk returns a tuple with the Narrative field value
// and a boolean to check if the value has been set.
func (o *AgentTaskReport) GetNarrativeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Narrative, true
}

// SetNarrative sets field value.
func (o *AgentTaskReport) SetNarrative(v string) {
	o.Narrative = v
}

// GetConclusion returns the Conclusion field value.
func (o *AgentTaskReport) GetConclusion() AgentTaskConclusion {
	if o == nil {
		var ret AgentTaskConclusion
		return ret
	}
	return o.Conclusion
}

// GetConclusionOk returns a tuple with the Conclusion field value
// and a boolean to check if the value has been set.
func (o *AgentTaskReport) GetConclusionOk() (*AgentTaskConclusion, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Conclusion, true
}

// SetConclusion sets field value.
func (o *AgentTaskReport) SetConclusion(v AgentTaskConclusion) {
	o.Conclusion = v
}

// GetSourceAvailable returns the SourceAvailable field value.
func (o *AgentTaskReport) GetSourceAvailable() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.SourceAvailable
}

// GetSourceAvailableOk returns a tuple with the SourceAvailable field value
// and a boolean to check if the value has been set.
func (o *AgentTaskReport) GetSourceAvailableOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SourceAvailable, true
}

// SetSourceAvailable sets field value.
func (o *AgentTaskReport) SetSourceAvailable(v bool) {
	o.SourceAvailable = v
}

// MarshalJSON serializes the struct using spec logic.
func (o AgentTaskReport) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["taskId"] = o.TaskId
	toSerialize["orgName"] = o.OrgName
	toSerialize["kind"] = o.Kind
	toSerialize["subjectKind"] = o.SubjectKind
	toSerialize["subjectRef"] = o.SubjectRef
	toSerialize["subjectName"] = o.SubjectName
	toSerialize["sourceRef"] = o.SourceRef
	if o.InvestigatedAt.Nanosecond() == 0 {
		toSerialize["investigatedAt"] = o.InvestigatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["investigatedAt"] = o.InvestigatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	toSerialize["verdict"] = o.Verdict
	toSerialize["narrative"] = o.Narrative
	toSerialize["conclusion"] = o.Conclusion
	toSerialize["sourceAvailable"] = o.SourceAvailable

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AgentTaskReport) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		TaskId          *string               `json:"taskId"`
		OrgName         *string               `json:"orgName"`
		Kind            *AgentTaskKind        `json:"kind"`
		SubjectKind     *AgentTaskSubjectKind `json:"subjectKind"`
		SubjectRef      *string               `json:"subjectRef"`
		SubjectName     *string               `json:"subjectName"`
		SourceRef       *string               `json:"sourceRef"`
		InvestigatedAt  *time.Time            `json:"investigatedAt"`
		Verdict         *AgentTaskVerdict     `json:"verdict"`
		Narrative       *string               `json:"narrative"`
		Conclusion      *AgentTaskConclusion  `json:"conclusion"`
		SourceAvailable *bool                 `json:"sourceAvailable"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.TaskId == nil {
		return fmt.Errorf("required field taskId missing")
	}
	if all.OrgName == nil {
		return fmt.Errorf("required field orgName missing")
	}
	if all.Kind == nil {
		return fmt.Errorf("required field kind missing")
	}
	if all.SubjectKind == nil {
		return fmt.Errorf("required field subjectKind missing")
	}
	if all.SubjectRef == nil {
		return fmt.Errorf("required field subjectRef missing")
	}
	if all.SubjectName == nil {
		return fmt.Errorf("required field subjectName missing")
	}
	if all.SourceRef == nil {
		return fmt.Errorf("required field sourceRef missing")
	}
	if all.InvestigatedAt == nil {
		return fmt.Errorf("required field investigatedAt missing")
	}
	if all.Verdict == nil {
		return fmt.Errorf("required field verdict missing")
	}
	if all.Narrative == nil {
		return fmt.Errorf("required field narrative missing")
	}
	if all.Conclusion == nil {
		return fmt.Errorf("required field conclusion missing")
	}
	if all.SourceAvailable == nil {
		return fmt.Errorf("required field sourceAvailable missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"taskId", "orgName", "kind", "subjectKind", "subjectRef", "subjectName", "sourceRef", "investigatedAt", "verdict", "narrative", "conclusion", "sourceAvailable"})
	} else {
		return err
	}

	hasInvalidField := false
	o.TaskId = *all.TaskId
	o.OrgName = *all.OrgName
	if !all.Kind.IsValid() {
		hasInvalidField = true
	} else {
		o.Kind = *all.Kind
	}
	if !all.SubjectKind.IsValid() {
		hasInvalidField = true
	} else {
		o.SubjectKind = *all.SubjectKind
	}
	o.SubjectRef = *all.SubjectRef
	o.SubjectName = *all.SubjectName
	o.SourceRef = *all.SourceRef
	o.InvestigatedAt = *all.InvestigatedAt
	if !all.Verdict.IsValid() {
		hasInvalidField = true
	} else {
		o.Verdict = *all.Verdict
	}
	o.Narrative = *all.Narrative
	if all.Conclusion.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Conclusion = *all.Conclusion
	o.SourceAvailable = *all.SourceAvailable

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
