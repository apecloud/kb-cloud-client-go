// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// AiAgentReportRef A fixed diagnosis execution. Access is checked on creation, read and each turn.
type AiAgentReportRef struct {
	TaskId  string `json:"taskId"`
	OrgName string `json:"orgName"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAiAgentReportRef instantiates a new AiAgentReportRef object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAiAgentReportRef(taskId string, orgName string) *AiAgentReportRef {
	this := AiAgentReportRef{}
	this.TaskId = taskId
	this.OrgName = orgName
	return &this
}

// NewAiAgentReportRefWithDefaults instantiates a new AiAgentReportRef object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAiAgentReportRefWithDefaults() *AiAgentReportRef {
	this := AiAgentReportRef{}
	return &this
}

// GetTaskId returns the TaskId field value.
func (o *AiAgentReportRef) GetTaskId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.TaskId
}

// GetTaskIdOk returns a tuple with the TaskId field value
// and a boolean to check if the value has been set.
func (o *AiAgentReportRef) GetTaskIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.TaskId, true
}

// SetTaskId sets field value.
func (o *AiAgentReportRef) SetTaskId(v string) {
	o.TaskId = v
}

// GetOrgName returns the OrgName field value.
func (o *AiAgentReportRef) GetOrgName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.OrgName
}

// GetOrgNameOk returns a tuple with the OrgName field value
// and a boolean to check if the value has been set.
func (o *AiAgentReportRef) GetOrgNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.OrgName, true
}

// SetOrgName sets field value.
func (o *AiAgentReportRef) SetOrgName(v string) {
	o.OrgName = v
}

// MarshalJSON serializes the struct using spec logic.
func (o AiAgentReportRef) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["taskId"] = o.TaskId
	toSerialize["orgName"] = o.OrgName

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AiAgentReportRef) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		TaskId  *string `json:"taskId"`
		OrgName *string `json:"orgName"`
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
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"taskId", "orgName"})
	} else {
		return err
	}
	o.TaskId = *all.TaskId
	o.OrgName = *all.OrgName

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
