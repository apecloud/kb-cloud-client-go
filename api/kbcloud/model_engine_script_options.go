// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type EngineScriptOptions struct {
	// Categories available for script uploads and component slots in this engine.
	Categories []ScriptCategory `json:"categories"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewEngineScriptOptions instantiates a new EngineScriptOptions object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewEngineScriptOptions(categories []ScriptCategory) *EngineScriptOptions {
	this := EngineScriptOptions{}
	this.Categories = categories
	return &this
}

// NewEngineScriptOptionsWithDefaults instantiates a new EngineScriptOptions object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewEngineScriptOptionsWithDefaults() *EngineScriptOptions {
	this := EngineScriptOptions{}
	return &this
}

// GetCategories returns the Categories field value.
func (o *EngineScriptOptions) GetCategories() []ScriptCategory {
	if o == nil {
		var ret []ScriptCategory
		return ret
	}
	return o.Categories
}

// GetCategoriesOk returns a tuple with the Categories field value
// and a boolean to check if the value has been set.
func (o *EngineScriptOptions) GetCategoriesOk() (*[]ScriptCategory, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Categories, true
}

// SetCategories sets field value.
func (o *EngineScriptOptions) SetCategories(v []ScriptCategory) {
	o.Categories = v
}

// MarshalJSON serializes the struct using spec logic.
func (o EngineScriptOptions) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["categories"] = o.Categories

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *EngineScriptOptions) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Categories *[]ScriptCategory `json:"categories"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.Categories == nil {
		return fmt.Errorf("required field categories missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"categories"})
	} else {
		return err
	}
	o.Categories = *all.Categories

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
