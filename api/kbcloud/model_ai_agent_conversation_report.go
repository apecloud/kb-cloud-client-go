// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"
	"time"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type AiAgentConversationReport struct {
	// A fixed diagnosis execution. Access is checked on creation, read and each turn.
	ReportRef   AiAgentReportRef     `json:"reportRef"`
	Kind        AgentTaskKind        `json:"kind"`
	SubjectKind AgentTaskSubjectKind `json:"subjectKind"`
	// Platform cluster ID.
	SubjectRef string `json:"subjectRef"`
	// Cluster name at diagnosis time.
	SubjectName string `json:"subjectName"`
	// Alert fingerprint or inspection execution ID.
	SourceRef      string    `json:"sourceRef"`
	InvestigatedAt time.Time `json:"investigatedAt"`
	// validated conclusion of a successful investigation
	Conclusion AgentTaskConclusion `json:"conclusion"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAiAgentConversationReport instantiates a new AiAgentConversationReport object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAiAgentConversationReport(reportRef AiAgentReportRef, kind AgentTaskKind, subjectKind AgentTaskSubjectKind, subjectRef string, subjectName string, sourceRef string, investigatedAt time.Time, conclusion AgentTaskConclusion) *AiAgentConversationReport {
	this := AiAgentConversationReport{}
	this.ReportRef = reportRef
	this.Kind = kind
	this.SubjectKind = subjectKind
	this.SubjectRef = subjectRef
	this.SubjectName = subjectName
	this.SourceRef = sourceRef
	this.InvestigatedAt = investigatedAt
	this.Conclusion = conclusion
	return &this
}

// NewAiAgentConversationReportWithDefaults instantiates a new AiAgentConversationReport object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAiAgentConversationReportWithDefaults() *AiAgentConversationReport {
	this := AiAgentConversationReport{}
	return &this
}

// GetReportRef returns the ReportRef field value.
func (o *AiAgentConversationReport) GetReportRef() AiAgentReportRef {
	if o == nil {
		var ret AiAgentReportRef
		return ret
	}
	return o.ReportRef
}

// GetReportRefOk returns a tuple with the ReportRef field value
// and a boolean to check if the value has been set.
func (o *AiAgentConversationReport) GetReportRefOk() (*AiAgentReportRef, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ReportRef, true
}

// SetReportRef sets field value.
func (o *AiAgentConversationReport) SetReportRef(v AiAgentReportRef) {
	o.ReportRef = v
}

// GetKind returns the Kind field value.
func (o *AiAgentConversationReport) GetKind() AgentTaskKind {
	if o == nil {
		var ret AgentTaskKind
		return ret
	}
	return o.Kind
}

// GetKindOk returns a tuple with the Kind field value
// and a boolean to check if the value has been set.
func (o *AiAgentConversationReport) GetKindOk() (*AgentTaskKind, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Kind, true
}

// SetKind sets field value.
func (o *AiAgentConversationReport) SetKind(v AgentTaskKind) {
	o.Kind = v
}

// GetSubjectKind returns the SubjectKind field value.
func (o *AiAgentConversationReport) GetSubjectKind() AgentTaskSubjectKind {
	if o == nil {
		var ret AgentTaskSubjectKind
		return ret
	}
	return o.SubjectKind
}

// GetSubjectKindOk returns a tuple with the SubjectKind field value
// and a boolean to check if the value has been set.
func (o *AiAgentConversationReport) GetSubjectKindOk() (*AgentTaskSubjectKind, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SubjectKind, true
}

// SetSubjectKind sets field value.
func (o *AiAgentConversationReport) SetSubjectKind(v AgentTaskSubjectKind) {
	o.SubjectKind = v
}

// GetSubjectRef returns the SubjectRef field value.
func (o *AiAgentConversationReport) GetSubjectRef() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.SubjectRef
}

// GetSubjectRefOk returns a tuple with the SubjectRef field value
// and a boolean to check if the value has been set.
func (o *AiAgentConversationReport) GetSubjectRefOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SubjectRef, true
}

// SetSubjectRef sets field value.
func (o *AiAgentConversationReport) SetSubjectRef(v string) {
	o.SubjectRef = v
}

// GetSubjectName returns the SubjectName field value.
func (o *AiAgentConversationReport) GetSubjectName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.SubjectName
}

// GetSubjectNameOk returns a tuple with the SubjectName field value
// and a boolean to check if the value has been set.
func (o *AiAgentConversationReport) GetSubjectNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SubjectName, true
}

// SetSubjectName sets field value.
func (o *AiAgentConversationReport) SetSubjectName(v string) {
	o.SubjectName = v
}

// GetSourceRef returns the SourceRef field value.
func (o *AiAgentConversationReport) GetSourceRef() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.SourceRef
}

// GetSourceRefOk returns a tuple with the SourceRef field value
// and a boolean to check if the value has been set.
func (o *AiAgentConversationReport) GetSourceRefOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SourceRef, true
}

// SetSourceRef sets field value.
func (o *AiAgentConversationReport) SetSourceRef(v string) {
	o.SourceRef = v
}

// GetInvestigatedAt returns the InvestigatedAt field value.
func (o *AiAgentConversationReport) GetInvestigatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.InvestigatedAt
}

// GetInvestigatedAtOk returns a tuple with the InvestigatedAt field value
// and a boolean to check if the value has been set.
func (o *AiAgentConversationReport) GetInvestigatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.InvestigatedAt, true
}

// SetInvestigatedAt sets field value.
func (o *AiAgentConversationReport) SetInvestigatedAt(v time.Time) {
	o.InvestigatedAt = v
}

// GetConclusion returns the Conclusion field value.
func (o *AiAgentConversationReport) GetConclusion() AgentTaskConclusion {
	if o == nil {
		var ret AgentTaskConclusion
		return ret
	}
	return o.Conclusion
}

// GetConclusionOk returns a tuple with the Conclusion field value
// and a boolean to check if the value has been set.
func (o *AiAgentConversationReport) GetConclusionOk() (*AgentTaskConclusion, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Conclusion, true
}

// SetConclusion sets field value.
func (o *AiAgentConversationReport) SetConclusion(v AgentTaskConclusion) {
	o.Conclusion = v
}

// MarshalJSON serializes the struct using spec logic.
func (o AiAgentConversationReport) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["reportRef"] = o.ReportRef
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
	toSerialize["conclusion"] = o.Conclusion

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AiAgentConversationReport) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ReportRef      *AiAgentReportRef     `json:"reportRef"`
		Kind           *AgentTaskKind        `json:"kind"`
		SubjectKind    *AgentTaskSubjectKind `json:"subjectKind"`
		SubjectRef     *string               `json:"subjectRef"`
		SubjectName    *string               `json:"subjectName"`
		SourceRef      *string               `json:"sourceRef"`
		InvestigatedAt *time.Time            `json:"investigatedAt"`
		Conclusion     *AgentTaskConclusion  `json:"conclusion"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.ReportRef == nil {
		return fmt.Errorf("required field reportRef missing")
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
	if all.Conclusion == nil {
		return fmt.Errorf("required field conclusion missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"reportRef", "kind", "subjectKind", "subjectRef", "subjectName", "sourceRef", "investigatedAt", "conclusion"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.ReportRef.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.ReportRef = *all.ReportRef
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
	if all.Conclusion.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Conclusion = *all.Conclusion

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
