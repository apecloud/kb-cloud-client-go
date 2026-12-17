// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package admin

import (
	"fmt"
	"time"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type AgentTaskExecution struct {
	// Unique identifier of this execution
	TaskId    string    `json:"taskId"`
	OrgName   string    `json:"orgName"`
	CreatedAt time.Time `json:"createdAt"`
	// one execution of an agent task
	Task AgentTask `json:"task"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAgentTaskExecution instantiates a new AgentTaskExecution object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAgentTaskExecution(taskId string, orgName string, createdAt time.Time, task AgentTask) *AgentTaskExecution {
	this := AgentTaskExecution{}
	this.TaskId = taskId
	this.OrgName = orgName
	this.CreatedAt = createdAt
	this.Task = task
	return &this
}

// NewAgentTaskExecutionWithDefaults instantiates a new AgentTaskExecution object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAgentTaskExecutionWithDefaults() *AgentTaskExecution {
	this := AgentTaskExecution{}
	return &this
}

// GetTaskId returns the TaskId field value.
func (o *AgentTaskExecution) GetTaskId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.TaskId
}

// GetTaskIdOk returns a tuple with the TaskId field value
// and a boolean to check if the value has been set.
func (o *AgentTaskExecution) GetTaskIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.TaskId, true
}

// SetTaskId sets field value.
func (o *AgentTaskExecution) SetTaskId(v string) {
	o.TaskId = v
}

// GetOrgName returns the OrgName field value.
func (o *AgentTaskExecution) GetOrgName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.OrgName
}

// GetOrgNameOk returns a tuple with the OrgName field value
// and a boolean to check if the value has been set.
func (o *AgentTaskExecution) GetOrgNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.OrgName, true
}

// SetOrgName sets field value.
func (o *AgentTaskExecution) SetOrgName(v string) {
	o.OrgName = v
}

// GetCreatedAt returns the CreatedAt field value.
func (o *AgentTaskExecution) GetCreatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *AgentTaskExecution) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value.
func (o *AgentTaskExecution) SetCreatedAt(v time.Time) {
	o.CreatedAt = v
}

// GetTask returns the Task field value.
func (o *AgentTaskExecution) GetTask() AgentTask {
	if o == nil {
		var ret AgentTask
		return ret
	}
	return o.Task
}

// GetTaskOk returns a tuple with the Task field value
// and a boolean to check if the value has been set.
func (o *AgentTaskExecution) GetTaskOk() (*AgentTask, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Task, true
}

// SetTask sets field value.
func (o *AgentTaskExecution) SetTask(v AgentTask) {
	o.Task = v
}

// MarshalJSON serializes the struct using spec logic.
func (o AgentTaskExecution) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["taskId"] = o.TaskId
	toSerialize["orgName"] = o.OrgName
	if o.CreatedAt.Nanosecond() == 0 {
		toSerialize["createdAt"] = o.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["createdAt"] = o.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	toSerialize["task"] = o.Task

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AgentTaskExecution) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		TaskId    *string    `json:"taskId"`
		OrgName   *string    `json:"orgName"`
		CreatedAt *time.Time `json:"createdAt"`
		Task      *AgentTask `json:"task"`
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
	if all.CreatedAt == nil {
		return fmt.Errorf("required field createdAt missing")
	}
	if all.Task == nil {
		return fmt.Errorf("required field task missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"taskId", "orgName", "createdAt", "task"})
	} else {
		return err
	}

	hasInvalidField := false
	o.TaskId = *all.TaskId
	o.OrgName = *all.OrgName
	o.CreatedAt = *all.CreatedAt
	if all.Task.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Task = *all.Task

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
