// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type ScriptSlot struct {
	Key string `json:"key"`
	// Existing component volume mount that receives the selected script.
	VolumeName string `json:"volumeName"`
	// Defaults to default.
	Category *string              `json:"category,omitempty"`
	Title    LocalizedDescription `json:"title"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewScriptSlot instantiates a new ScriptSlot object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewScriptSlot(key string, volumeName string, title LocalizedDescription) *ScriptSlot {
	this := ScriptSlot{}
	this.Key = key
	this.VolumeName = volumeName
	this.Title = title
	return &this
}

// NewScriptSlotWithDefaults instantiates a new ScriptSlot object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewScriptSlotWithDefaults() *ScriptSlot {
	this := ScriptSlot{}
	return &this
}

// GetKey returns the Key field value.
func (o *ScriptSlot) GetKey() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Key
}

// GetKeyOk returns a tuple with the Key field value
// and a boolean to check if the value has been set.
func (o *ScriptSlot) GetKeyOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Key, true
}

// SetKey sets field value.
func (o *ScriptSlot) SetKey(v string) {
	o.Key = v
}

// GetVolumeName returns the VolumeName field value.
func (o *ScriptSlot) GetVolumeName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.VolumeName
}

// GetVolumeNameOk returns a tuple with the VolumeName field value
// and a boolean to check if the value has been set.
func (o *ScriptSlot) GetVolumeNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.VolumeName, true
}

// SetVolumeName sets field value.
func (o *ScriptSlot) SetVolumeName(v string) {
	o.VolumeName = v
}

// GetCategory returns the Category field value if set, zero value otherwise.
func (o *ScriptSlot) GetCategory() string {
	if o == nil || o.Category == nil {
		var ret string
		return ret
	}
	return *o.Category
}

// GetCategoryOk returns a tuple with the Category field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ScriptSlot) GetCategoryOk() (*string, bool) {
	if o == nil || o.Category == nil {
		return nil, false
	}
	return o.Category, true
}

// HasCategory returns a boolean if a field has been set.
func (o *ScriptSlot) HasCategory() bool {
	return o != nil && o.Category != nil
}

// SetCategory gets a reference to the given string and assigns it to the Category field.
func (o *ScriptSlot) SetCategory(v string) {
	o.Category = &v
}

// GetTitle returns the Title field value.
func (o *ScriptSlot) GetTitle() LocalizedDescription {
	if o == nil {
		var ret LocalizedDescription
		return ret
	}
	return o.Title
}

// GetTitleOk returns a tuple with the Title field value
// and a boolean to check if the value has been set.
func (o *ScriptSlot) GetTitleOk() (*LocalizedDescription, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Title, true
}

// SetTitle sets field value.
func (o *ScriptSlot) SetTitle(v LocalizedDescription) {
	o.Title = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ScriptSlot) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["key"] = o.Key
	toSerialize["volumeName"] = o.VolumeName
	if o.Category != nil {
		toSerialize["category"] = o.Category
	}
	toSerialize["title"] = o.Title

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ScriptSlot) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Key        *string               `json:"key"`
		VolumeName *string               `json:"volumeName"`
		Category   *string               `json:"category,omitempty"`
		Title      *LocalizedDescription `json:"title"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.Key == nil {
		return fmt.Errorf("required field key missing")
	}
	if all.VolumeName == nil {
		return fmt.Errorf("required field volumeName missing")
	}
	if all.Title == nil {
		return fmt.Errorf("required field title missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"key", "volumeName", "category", "title"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Key = *all.Key
	o.VolumeName = *all.VolumeName
	o.Category = all.Category
	if all.Title.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Title = *all.Title

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
