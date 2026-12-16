// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type TlsReissueStatus struct {
	Supported  bool                  `json:"supported"`
	Reason     *TlsReissueReason     `json:"reason,omitempty"`
	TaskId     *string               `json:"taskId,omitempty"`
	Components []TlsReissueComponent `json:"components,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewTlsReissueStatus instantiates a new TlsReissueStatus object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewTlsReissueStatus(supported bool) *TlsReissueStatus {
	this := TlsReissueStatus{}
	this.Supported = supported
	return &this
}

// NewTlsReissueStatusWithDefaults instantiates a new TlsReissueStatus object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewTlsReissueStatusWithDefaults() *TlsReissueStatus {
	this := TlsReissueStatus{}
	return &this
}

// GetSupported returns the Supported field value.
func (o *TlsReissueStatus) GetSupported() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.Supported
}

// GetSupportedOk returns a tuple with the Supported field value
// and a boolean to check if the value has been set.
func (o *TlsReissueStatus) GetSupportedOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Supported, true
}

// SetSupported sets field value.
func (o *TlsReissueStatus) SetSupported(v bool) {
	o.Supported = v
}

// GetReason returns the Reason field value if set, zero value otherwise.
func (o *TlsReissueStatus) GetReason() TlsReissueReason {
	if o == nil || o.Reason == nil {
		var ret TlsReissueReason
		return ret
	}
	return *o.Reason
}

// GetReasonOk returns a tuple with the Reason field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TlsReissueStatus) GetReasonOk() (*TlsReissueReason, bool) {
	if o == nil || o.Reason == nil {
		return nil, false
	}
	return o.Reason, true
}

// HasReason returns a boolean if a field has been set.
func (o *TlsReissueStatus) HasReason() bool {
	return o != nil && o.Reason != nil
}

// SetReason gets a reference to the given TlsReissueReason and assigns it to the Reason field.
func (o *TlsReissueStatus) SetReason(v TlsReissueReason) {
	o.Reason = &v
}

// GetTaskId returns the TaskId field value if set, zero value otherwise.
func (o *TlsReissueStatus) GetTaskId() string {
	if o == nil || o.TaskId == nil {
		var ret string
		return ret
	}
	return *o.TaskId
}

// GetTaskIdOk returns a tuple with the TaskId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TlsReissueStatus) GetTaskIdOk() (*string, bool) {
	if o == nil || o.TaskId == nil {
		return nil, false
	}
	return o.TaskId, true
}

// HasTaskId returns a boolean if a field has been set.
func (o *TlsReissueStatus) HasTaskId() bool {
	return o != nil && o.TaskId != nil
}

// SetTaskId gets a reference to the given string and assigns it to the TaskId field.
func (o *TlsReissueStatus) SetTaskId(v string) {
	o.TaskId = &v
}

// GetComponents returns the Components field value if set, zero value otherwise.
func (o *TlsReissueStatus) GetComponents() []TlsReissueComponent {
	if o == nil || o.Components == nil {
		var ret []TlsReissueComponent
		return ret
	}
	return o.Components
}

// GetComponentsOk returns a tuple with the Components field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TlsReissueStatus) GetComponentsOk() (*[]TlsReissueComponent, bool) {
	if o == nil || o.Components == nil {
		return nil, false
	}
	return &o.Components, true
}

// HasComponents returns a boolean if a field has been set.
func (o *TlsReissueStatus) HasComponents() bool {
	return o != nil && o.Components != nil
}

// SetComponents gets a reference to the given []TlsReissueComponent and assigns it to the Components field.
func (o *TlsReissueStatus) SetComponents(v []TlsReissueComponent) {
	o.Components = v
}

// MarshalJSON serializes the struct using spec logic.
func (o TlsReissueStatus) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["supported"] = o.Supported
	if o.Reason != nil {
		toSerialize["reason"] = o.Reason
	}
	if o.TaskId != nil {
		toSerialize["taskId"] = o.TaskId
	}
	if o.Components != nil {
		toSerialize["components"] = o.Components
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *TlsReissueStatus) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Supported  *bool                 `json:"supported"`
		Reason     *TlsReissueReason     `json:"reason,omitempty"`
		TaskId     *string               `json:"taskId,omitempty"`
		Components []TlsReissueComponent `json:"components,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.Supported == nil {
		return fmt.Errorf("required field supported missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"supported", "reason", "taskId", "components"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Supported = *all.Supported
	if all.Reason != nil && !all.Reason.IsValid() {
		hasInvalidField = true
	} else {
		o.Reason = all.Reason
	}
	o.TaskId = all.TaskId
	o.Components = all.Components

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
