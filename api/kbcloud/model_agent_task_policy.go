// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// AgentTaskPolicy per-organization diagnosis access and intervention policy. PUT replaces the whole policy; organizations without a persisted policy use the service defaults. Diagnosis is disabled by default until runtime target and read-only restrictions are enforced.
type AgentTaskPolicy struct {
	// master switch for both automatic and manual diagnosis. Defaults to false.
	Enabled bool `json:"enabled"`
	// additional kill switch for automatically triggered diagnoses. Manual diagnoses remain available when false and enabled is true.
	AutoEnabled bool `json:"autoEnabled"`
	// maximum simultaneously Running automatic tasks in the organization. 0 means unlimited.
	MaxConcurrent int32 `json:"maxConcurrent"`
	// maximum automatic admissions considering all accepted executions within the trailing hour, including manual executions. 0 means unlimited.
	MaxPerHour int32 `json:"maxPerHour"`
	// maximum automatic admissions considering all accepted executions within the trailing 24 hours, including manual executions. 0 means unlimited.
	MaxPerDay int32 `json:"maxPerDay"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAgentTaskPolicy instantiates a new AgentTaskPolicy object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAgentTaskPolicy(enabled bool, autoEnabled bool, maxConcurrent int32, maxPerHour int32, maxPerDay int32) *AgentTaskPolicy {
	this := AgentTaskPolicy{}
	this.Enabled = enabled
	this.AutoEnabled = autoEnabled
	this.MaxConcurrent = maxConcurrent
	this.MaxPerHour = maxPerHour
	this.MaxPerDay = maxPerDay
	return &this
}

// NewAgentTaskPolicyWithDefaults instantiates a new AgentTaskPolicy object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAgentTaskPolicyWithDefaults() *AgentTaskPolicy {
	this := AgentTaskPolicy{}
	return &this
}

// GetEnabled returns the Enabled field value.
func (o *AgentTaskPolicy) GetEnabled() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.Enabled
}

// GetEnabledOk returns a tuple with the Enabled field value
// and a boolean to check if the value has been set.
func (o *AgentTaskPolicy) GetEnabledOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Enabled, true
}

// SetEnabled sets field value.
func (o *AgentTaskPolicy) SetEnabled(v bool) {
	o.Enabled = v
}

// GetAutoEnabled returns the AutoEnabled field value.
func (o *AgentTaskPolicy) GetAutoEnabled() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.AutoEnabled
}

// GetAutoEnabledOk returns a tuple with the AutoEnabled field value
// and a boolean to check if the value has been set.
func (o *AgentTaskPolicy) GetAutoEnabledOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AutoEnabled, true
}

// SetAutoEnabled sets field value.
func (o *AgentTaskPolicy) SetAutoEnabled(v bool) {
	o.AutoEnabled = v
}

// GetMaxConcurrent returns the MaxConcurrent field value.
func (o *AgentTaskPolicy) GetMaxConcurrent() int32 {
	if o == nil {
		var ret int32
		return ret
	}
	return o.MaxConcurrent
}

// GetMaxConcurrentOk returns a tuple with the MaxConcurrent field value
// and a boolean to check if the value has been set.
func (o *AgentTaskPolicy) GetMaxConcurrentOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return &o.MaxConcurrent, true
}

// SetMaxConcurrent sets field value.
func (o *AgentTaskPolicy) SetMaxConcurrent(v int32) {
	o.MaxConcurrent = v
}

// GetMaxPerHour returns the MaxPerHour field value.
func (o *AgentTaskPolicy) GetMaxPerHour() int32 {
	if o == nil {
		var ret int32
		return ret
	}
	return o.MaxPerHour
}

// GetMaxPerHourOk returns a tuple with the MaxPerHour field value
// and a boolean to check if the value has been set.
func (o *AgentTaskPolicy) GetMaxPerHourOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return &o.MaxPerHour, true
}

// SetMaxPerHour sets field value.
func (o *AgentTaskPolicy) SetMaxPerHour(v int32) {
	o.MaxPerHour = v
}

// GetMaxPerDay returns the MaxPerDay field value.
func (o *AgentTaskPolicy) GetMaxPerDay() int32 {
	if o == nil {
		var ret int32
		return ret
	}
	return o.MaxPerDay
}

// GetMaxPerDayOk returns a tuple with the MaxPerDay field value
// and a boolean to check if the value has been set.
func (o *AgentTaskPolicy) GetMaxPerDayOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return &o.MaxPerDay, true
}

// SetMaxPerDay sets field value.
func (o *AgentTaskPolicy) SetMaxPerDay(v int32) {
	o.MaxPerDay = v
}

// MarshalJSON serializes the struct using spec logic.
func (o AgentTaskPolicy) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["enabled"] = o.Enabled
	toSerialize["autoEnabled"] = o.AutoEnabled
	toSerialize["maxConcurrent"] = o.MaxConcurrent
	toSerialize["maxPerHour"] = o.MaxPerHour
	toSerialize["maxPerDay"] = o.MaxPerDay

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AgentTaskPolicy) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Enabled       *bool  `json:"enabled"`
		AutoEnabled   *bool  `json:"autoEnabled"`
		MaxConcurrent *int32 `json:"maxConcurrent"`
		MaxPerHour    *int32 `json:"maxPerHour"`
		MaxPerDay     *int32 `json:"maxPerDay"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.Enabled == nil {
		return fmt.Errorf("required field enabled missing")
	}
	if all.AutoEnabled == nil {
		return fmt.Errorf("required field autoEnabled missing")
	}
	if all.MaxConcurrent == nil {
		return fmt.Errorf("required field maxConcurrent missing")
	}
	if all.MaxPerHour == nil {
		return fmt.Errorf("required field maxPerHour missing")
	}
	if all.MaxPerDay == nil {
		return fmt.Errorf("required field maxPerDay missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"enabled", "autoEnabled", "maxConcurrent", "maxPerHour", "maxPerDay"})
	} else {
		return err
	}
	o.Enabled = *all.Enabled
	o.AutoEnabled = *all.AutoEnabled
	o.MaxConcurrent = *all.MaxConcurrent
	o.MaxPerHour = *all.MaxPerHour
	o.MaxPerDay = *all.MaxPerDay

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
