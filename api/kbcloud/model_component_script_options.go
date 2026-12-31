// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// ComponentScriptOptions Script selection settings for this component.
type ComponentScriptOptions struct {
	Description *LocalizedDescription `json:"description,omitempty"`
	// Ordered script mount positions.
	Slots []ScriptSlot `json:"slots"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewComponentScriptOptions instantiates a new ComponentScriptOptions object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewComponentScriptOptions(slots []ScriptSlot) *ComponentScriptOptions {
	this := ComponentScriptOptions{}
	this.Slots = slots
	return &this
}

// NewComponentScriptOptionsWithDefaults instantiates a new ComponentScriptOptions object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewComponentScriptOptionsWithDefaults() *ComponentScriptOptions {
	this := ComponentScriptOptions{}
	return &this
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *ComponentScriptOptions) GetDescription() LocalizedDescription {
	if o == nil || o.Description == nil {
		var ret LocalizedDescription
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ComponentScriptOptions) GetDescriptionOk() (*LocalizedDescription, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *ComponentScriptOptions) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given LocalizedDescription and assigns it to the Description field.
func (o *ComponentScriptOptions) SetDescription(v LocalizedDescription) {
	o.Description = &v
}

// GetSlots returns the Slots field value.
func (o *ComponentScriptOptions) GetSlots() []ScriptSlot {
	if o == nil {
		var ret []ScriptSlot
		return ret
	}
	return o.Slots
}

// GetSlotsOk returns a tuple with the Slots field value
// and a boolean to check if the value has been set.
func (o *ComponentScriptOptions) GetSlotsOk() (*[]ScriptSlot, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Slots, true
}

// SetSlots sets field value.
func (o *ComponentScriptOptions) SetSlots(v []ScriptSlot) {
	o.Slots = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ComponentScriptOptions) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.Description != nil {
		toSerialize["description"] = o.Description
	}
	toSerialize["slots"] = o.Slots

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ComponentScriptOptions) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Description *LocalizedDescription `json:"description,omitempty"`
		Slots       *[]ScriptSlot         `json:"slots"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.Slots == nil {
		return fmt.Errorf("required field slots missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"description", "slots"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Description != nil && all.Description.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Description = all.Description
	o.Slots = *all.Slots

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
