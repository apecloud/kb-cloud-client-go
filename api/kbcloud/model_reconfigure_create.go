// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// ReconfigureCreate ReconfigureCreate is the payload to reconfigure a KubeBlocks cluster
type ReconfigureCreate struct {
	// component type
	Component string `json:"component"`
	// config file name
	ConfigFileName *string `json:"configFileName,omitempty"`
	// Parameter edits by name. Use native arrays for list parameters. The parameter catalog defines the element type and allowed values.
	Parameters map[string]ParameterEditValue `json:"parameters,omitempty"`
	// The raw content of the configuration file
	RawContent *string       `json:"rawContent,omitempty"`
	Schedule   *TaskSchedule `json:"schedule,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewReconfigureCreate instantiates a new ReconfigureCreate object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewReconfigureCreate(component string) *ReconfigureCreate {
	this := ReconfigureCreate{}
	this.Component = component
	return &this
}

// NewReconfigureCreateWithDefaults instantiates a new ReconfigureCreate object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewReconfigureCreateWithDefaults() *ReconfigureCreate {
	this := ReconfigureCreate{}
	return &this
}

// GetComponent returns the Component field value.
func (o *ReconfigureCreate) GetComponent() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Component
}

// GetComponentOk returns a tuple with the Component field value
// and a boolean to check if the value has been set.
func (o *ReconfigureCreate) GetComponentOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Component, true
}

// SetComponent sets field value.
func (o *ReconfigureCreate) SetComponent(v string) {
	o.Component = v
}

// GetConfigFileName returns the ConfigFileName field value if set, zero value otherwise.
func (o *ReconfigureCreate) GetConfigFileName() string {
	if o == nil || o.ConfigFileName == nil {
		var ret string
		return ret
	}
	return *o.ConfigFileName
}

// GetConfigFileNameOk returns a tuple with the ConfigFileName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ReconfigureCreate) GetConfigFileNameOk() (*string, bool) {
	if o == nil || o.ConfigFileName == nil {
		return nil, false
	}
	return o.ConfigFileName, true
}

// HasConfigFileName returns a boolean if a field has been set.
func (o *ReconfigureCreate) HasConfigFileName() bool {
	return o != nil && o.ConfigFileName != nil
}

// SetConfigFileName gets a reference to the given string and assigns it to the ConfigFileName field.
func (o *ReconfigureCreate) SetConfigFileName(v string) {
	o.ConfigFileName = &v
}

// GetParameters returns the Parameters field value if set, zero value otherwise.
func (o *ReconfigureCreate) GetParameters() map[string]ParameterEditValue {
	if o == nil || o.Parameters == nil {
		var ret map[string]ParameterEditValue
		return ret
	}
	return o.Parameters
}

// GetParametersOk returns a tuple with the Parameters field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ReconfigureCreate) GetParametersOk() (*map[string]ParameterEditValue, bool) {
	if o == nil || o.Parameters == nil {
		return nil, false
	}
	return &o.Parameters, true
}

// HasParameters returns a boolean if a field has been set.
func (o *ReconfigureCreate) HasParameters() bool {
	return o != nil && o.Parameters != nil
}

// SetParameters gets a reference to the given map[string]ParameterEditValue and assigns it to the Parameters field.
func (o *ReconfigureCreate) SetParameters(v map[string]ParameterEditValue) {
	o.Parameters = v
}

// GetRawContent returns the RawContent field value if set, zero value otherwise.
func (o *ReconfigureCreate) GetRawContent() string {
	if o == nil || o.RawContent == nil {
		var ret string
		return ret
	}
	return *o.RawContent
}

// GetRawContentOk returns a tuple with the RawContent field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ReconfigureCreate) GetRawContentOk() (*string, bool) {
	if o == nil || o.RawContent == nil {
		return nil, false
	}
	return o.RawContent, true
}

// HasRawContent returns a boolean if a field has been set.
func (o *ReconfigureCreate) HasRawContent() bool {
	return o != nil && o.RawContent != nil
}

// SetRawContent gets a reference to the given string and assigns it to the RawContent field.
func (o *ReconfigureCreate) SetRawContent(v string) {
	o.RawContent = &v
}

// GetSchedule returns the Schedule field value if set, zero value otherwise.
func (o *ReconfigureCreate) GetSchedule() TaskSchedule {
	if o == nil || o.Schedule == nil {
		var ret TaskSchedule
		return ret
	}
	return *o.Schedule
}

// GetScheduleOk returns a tuple with the Schedule field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ReconfigureCreate) GetScheduleOk() (*TaskSchedule, bool) {
	if o == nil || o.Schedule == nil {
		return nil, false
	}
	return o.Schedule, true
}

// HasSchedule returns a boolean if a field has been set.
func (o *ReconfigureCreate) HasSchedule() bool {
	return o != nil && o.Schedule != nil
}

// SetSchedule gets a reference to the given TaskSchedule and assigns it to the Schedule field.
func (o *ReconfigureCreate) SetSchedule(v TaskSchedule) {
	o.Schedule = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ReconfigureCreate) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["component"] = o.Component
	if o.ConfigFileName != nil {
		toSerialize["configFileName"] = o.ConfigFileName
	}
	if o.Parameters != nil {
		toSerialize["parameters"] = o.Parameters
	}
	if o.RawContent != nil {
		toSerialize["rawContent"] = o.RawContent
	}
	if o.Schedule != nil {
		toSerialize["schedule"] = o.Schedule
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ReconfigureCreate) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Component      *string                       `json:"component"`
		ConfigFileName *string                       `json:"configFileName,omitempty"`
		Parameters     map[string]ParameterEditValue `json:"parameters,omitempty"`
		RawContent     *string                       `json:"rawContent,omitempty"`
		Schedule       *TaskSchedule                 `json:"schedule,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.Component == nil {
		return fmt.Errorf("required field component missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"component", "configFileName", "parameters", "rawContent", "schedule"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Component = *all.Component
	o.ConfigFileName = all.ConfigFileName
	o.Parameters = all.Parameters
	o.RawContent = all.RawContent
	if all.Schedule != nil && all.Schedule.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Schedule = all.Schedule

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
