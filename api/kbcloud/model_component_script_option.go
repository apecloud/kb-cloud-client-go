// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type ComponentScriptOption struct {
	// Name of the ConfigMap volume mounted by the component's addon.
	VolumeName string `json:"volumeName"`
	// Published script category. An omitted or empty category selects default.
	Category    *string               `json:"category,omitempty"`
	Title       *LocalizedDescription `json:"title,omitempty"`
	Description *LocalizedDescription `json:"description,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewComponentScriptOption instantiates a new ComponentScriptOption object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewComponentScriptOption(volumeName string) *ComponentScriptOption {
	this := ComponentScriptOption{}
	this.VolumeName = volumeName
	return &this
}

// NewComponentScriptOptionWithDefaults instantiates a new ComponentScriptOption object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewComponentScriptOptionWithDefaults() *ComponentScriptOption {
	this := ComponentScriptOption{}
	return &this
}

// GetVolumeName returns the VolumeName field value.
func (o *ComponentScriptOption) GetVolumeName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.VolumeName
}

// GetVolumeNameOk returns a tuple with the VolumeName field value
// and a boolean to check if the value has been set.
func (o *ComponentScriptOption) GetVolumeNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.VolumeName, true
}

// SetVolumeName sets field value.
func (o *ComponentScriptOption) SetVolumeName(v string) {
	o.VolumeName = v
}

// GetCategory returns the Category field value if set, zero value otherwise.
func (o *ComponentScriptOption) GetCategory() string {
	if o == nil || o.Category == nil {
		var ret string
		return ret
	}
	return *o.Category
}

// GetCategoryOk returns a tuple with the Category field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ComponentScriptOption) GetCategoryOk() (*string, bool) {
	if o == nil || o.Category == nil {
		return nil, false
	}
	return o.Category, true
}

// HasCategory returns a boolean if a field has been set.
func (o *ComponentScriptOption) HasCategory() bool {
	return o != nil && o.Category != nil
}

// SetCategory gets a reference to the given string and assigns it to the Category field.
func (o *ComponentScriptOption) SetCategory(v string) {
	o.Category = &v
}

// GetTitle returns the Title field value if set, zero value otherwise.
func (o *ComponentScriptOption) GetTitle() LocalizedDescription {
	if o == nil || o.Title == nil {
		var ret LocalizedDescription
		return ret
	}
	return *o.Title
}

// GetTitleOk returns a tuple with the Title field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ComponentScriptOption) GetTitleOk() (*LocalizedDescription, bool) {
	if o == nil || o.Title == nil {
		return nil, false
	}
	return o.Title, true
}

// HasTitle returns a boolean if a field has been set.
func (o *ComponentScriptOption) HasTitle() bool {
	return o != nil && o.Title != nil
}

// SetTitle gets a reference to the given LocalizedDescription and assigns it to the Title field.
func (o *ComponentScriptOption) SetTitle(v LocalizedDescription) {
	o.Title = &v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *ComponentScriptOption) GetDescription() LocalizedDescription {
	if o == nil || o.Description == nil {
		var ret LocalizedDescription
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ComponentScriptOption) GetDescriptionOk() (*LocalizedDescription, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *ComponentScriptOption) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given LocalizedDescription and assigns it to the Description field.
func (o *ComponentScriptOption) SetDescription(v LocalizedDescription) {
	o.Description = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ComponentScriptOption) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["volumeName"] = o.VolumeName
	if o.Category != nil {
		toSerialize["category"] = o.Category
	}
	if o.Title != nil {
		toSerialize["title"] = o.Title
	}
	if o.Description != nil {
		toSerialize["description"] = o.Description
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ComponentScriptOption) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		VolumeName  *string               `json:"volumeName"`
		Category    *string               `json:"category,omitempty"`
		Title       *LocalizedDescription `json:"title,omitempty"`
		Description *LocalizedDescription `json:"description,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.VolumeName == nil {
		return fmt.Errorf("required field volumeName missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"volumeName", "category", "title", "description"})
	} else {
		return err
	}

	hasInvalidField := false
	o.VolumeName = *all.VolumeName
	o.Category = all.Category
	if all.Title != nil && all.Title.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Title = all.Title
	if all.Description != nil && all.Description.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Description = all.Description

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
