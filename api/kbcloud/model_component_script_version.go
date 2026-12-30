// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// ComponentScriptVersion Immutable script identity captured when the cluster was created.
type ComponentScriptVersion struct {
	// Snowflake ID encoded as a decimal string.
	Id       string `json:"id"`
	Name     string `json:"name"`
	Version  string `json:"version"`
	Category string `json:"category"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewComponentScriptVersion instantiates a new ComponentScriptVersion object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewComponentScriptVersion(id string, name string, version string, category string) *ComponentScriptVersion {
	this := ComponentScriptVersion{}
	this.Id = id
	this.Name = name
	this.Version = version
	this.Category = category
	return &this
}

// NewComponentScriptVersionWithDefaults instantiates a new ComponentScriptVersion object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewComponentScriptVersionWithDefaults() *ComponentScriptVersion {
	this := ComponentScriptVersion{}
	return &this
}

// GetId returns the Id field value.
func (o *ComponentScriptVersion) GetId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *ComponentScriptVersion) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *ComponentScriptVersion) SetId(v string) {
	o.Id = v
}

// GetName returns the Name field value.
func (o *ComponentScriptVersion) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *ComponentScriptVersion) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *ComponentScriptVersion) SetName(v string) {
	o.Name = v
}

// GetVersion returns the Version field value.
func (o *ComponentScriptVersion) GetVersion() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Version
}

// GetVersionOk returns a tuple with the Version field value
// and a boolean to check if the value has been set.
func (o *ComponentScriptVersion) GetVersionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Version, true
}

// SetVersion sets field value.
func (o *ComponentScriptVersion) SetVersion(v string) {
	o.Version = v
}

// GetCategory returns the Category field value.
func (o *ComponentScriptVersion) GetCategory() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Category
}

// GetCategoryOk returns a tuple with the Category field value
// and a boolean to check if the value has been set.
func (o *ComponentScriptVersion) GetCategoryOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Category, true
}

// SetCategory sets field value.
func (o *ComponentScriptVersion) SetCategory(v string) {
	o.Category = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ComponentScriptVersion) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["id"] = o.Id
	toSerialize["name"] = o.Name
	toSerialize["version"] = o.Version
	toSerialize["category"] = o.Category

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ComponentScriptVersion) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Id       *string `json:"id"`
		Name     *string `json:"name"`
		Version  *string `json:"version"`
		Category *string `json:"category"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.Id == nil {
		return fmt.Errorf("required field id missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.Version == nil {
		return fmt.Errorf("required field version missing")
	}
	if all.Category == nil {
		return fmt.Errorf("required field category missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"id", "name", "version", "category"})
	} else {
		return err
	}
	o.Id = *all.Id
	o.Name = *all.Name
	o.Version = *all.Version
	o.Category = *all.Category

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
