// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// CreateAgentTaskRequest subject of the agent task to start
type CreateAgentTaskRequest struct {
	Kind        AgentTaskKind        `json:"kind"`
	SubjectKind AgentTaskSubjectKind `json:"subjectKind"`
	// Alert fingerprint for diagnose_alert or decimal platform cluster ID for inspection_report.
	SubjectRef string `json:"subjectRef"`
	// Optional for inspection_report only. Defaults to the latest Completed cluster inspection by creation time. Only reports containing exclusively system rules are eligible.
	InspectionTaskId *string `json:"inspectionTaskId,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewCreateAgentTaskRequest instantiates a new CreateAgentTaskRequest object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewCreateAgentTaskRequest(kind AgentTaskKind, subjectKind AgentTaskSubjectKind, subjectRef string) *CreateAgentTaskRequest {
	this := CreateAgentTaskRequest{}
	this.Kind = kind
	this.SubjectKind = subjectKind
	this.SubjectRef = subjectRef
	return &this
}

// NewCreateAgentTaskRequestWithDefaults instantiates a new CreateAgentTaskRequest object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewCreateAgentTaskRequestWithDefaults() *CreateAgentTaskRequest {
	this := CreateAgentTaskRequest{}
	return &this
}

// GetKind returns the Kind field value.
func (o *CreateAgentTaskRequest) GetKind() AgentTaskKind {
	if o == nil {
		var ret AgentTaskKind
		return ret
	}
	return o.Kind
}

// GetKindOk returns a tuple with the Kind field value
// and a boolean to check if the value has been set.
func (o *CreateAgentTaskRequest) GetKindOk() (*AgentTaskKind, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Kind, true
}

// SetKind sets field value.
func (o *CreateAgentTaskRequest) SetKind(v AgentTaskKind) {
	o.Kind = v
}

// GetSubjectKind returns the SubjectKind field value.
func (o *CreateAgentTaskRequest) GetSubjectKind() AgentTaskSubjectKind {
	if o == nil {
		var ret AgentTaskSubjectKind
		return ret
	}
	return o.SubjectKind
}

// GetSubjectKindOk returns a tuple with the SubjectKind field value
// and a boolean to check if the value has been set.
func (o *CreateAgentTaskRequest) GetSubjectKindOk() (*AgentTaskSubjectKind, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SubjectKind, true
}

// SetSubjectKind sets field value.
func (o *CreateAgentTaskRequest) SetSubjectKind(v AgentTaskSubjectKind) {
	o.SubjectKind = v
}

// GetSubjectRef returns the SubjectRef field value.
func (o *CreateAgentTaskRequest) GetSubjectRef() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.SubjectRef
}

// GetSubjectRefOk returns a tuple with the SubjectRef field value
// and a boolean to check if the value has been set.
func (o *CreateAgentTaskRequest) GetSubjectRefOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SubjectRef, true
}

// SetSubjectRef sets field value.
func (o *CreateAgentTaskRequest) SetSubjectRef(v string) {
	o.SubjectRef = v
}

// GetInspectionTaskId returns the InspectionTaskId field value if set, zero value otherwise.
func (o *CreateAgentTaskRequest) GetInspectionTaskId() string {
	if o == nil || o.InspectionTaskId == nil {
		var ret string
		return ret
	}
	return *o.InspectionTaskId
}

// GetInspectionTaskIdOk returns a tuple with the InspectionTaskId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateAgentTaskRequest) GetInspectionTaskIdOk() (*string, bool) {
	if o == nil || o.InspectionTaskId == nil {
		return nil, false
	}
	return o.InspectionTaskId, true
}

// HasInspectionTaskId returns a boolean if a field has been set.
func (o *CreateAgentTaskRequest) HasInspectionTaskId() bool {
	return o != nil && o.InspectionTaskId != nil
}

// SetInspectionTaskId gets a reference to the given string and assigns it to the InspectionTaskId field.
func (o *CreateAgentTaskRequest) SetInspectionTaskId(v string) {
	o.InspectionTaskId = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o CreateAgentTaskRequest) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["kind"] = o.Kind
	toSerialize["subjectKind"] = o.SubjectKind
	toSerialize["subjectRef"] = o.SubjectRef
	if o.InspectionTaskId != nil {
		toSerialize["inspectionTaskId"] = o.InspectionTaskId
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *CreateAgentTaskRequest) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Kind             *AgentTaskKind        `json:"kind"`
		SubjectKind      *AgentTaskSubjectKind `json:"subjectKind"`
		SubjectRef       *string               `json:"subjectRef"`
		InspectionTaskId *string               `json:"inspectionTaskId,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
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
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"kind", "subjectKind", "subjectRef", "inspectionTaskId"})
	} else {
		return err
	}

	hasInvalidField := false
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
	o.InspectionTaskId = all.InspectionTaskId

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
