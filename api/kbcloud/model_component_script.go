// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// ComponentScript Immutable script identity captured when the cluster was created.
type ComponentScript struct {
	// Snowflake ID encoded as a decimal string.
	Id       string `json:"id"`
	Name     string `json:"name"`
	Filename string `json:"filename"`
	Category string `json:"category"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewComponentScript instantiates a new ComponentScript object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewComponentScript(id string, name string, filename string, category string) *ComponentScript {
	this := ComponentScript{}
	this.Id = id
	this.Name = name
	this.Filename = filename
	this.Category = category
	return &this
}

// NewComponentScriptWithDefaults instantiates a new ComponentScript object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewComponentScriptWithDefaults() *ComponentScript {
	this := ComponentScript{}
	return &this
}

// GetId returns the Id field value.
func (o *ComponentScript) GetId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *ComponentScript) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *ComponentScript) SetId(v string) {
	o.Id = v
}

// GetName returns the Name field value.
func (o *ComponentScript) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *ComponentScript) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *ComponentScript) SetName(v string) {
	o.Name = v
}

// GetFilename returns the Filename field value.
func (o *ComponentScript) GetFilename() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Filename
}

// GetFilenameOk returns a tuple with the Filename field value
// and a boolean to check if the value has been set.
func (o *ComponentScript) GetFilenameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Filename, true
}

// SetFilename sets field value.
func (o *ComponentScript) SetFilename(v string) {
	o.Filename = v
}

// GetCategory returns the Category field value.
func (o *ComponentScript) GetCategory() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Category
}

// GetCategoryOk returns a tuple with the Category field value
// and a boolean to check if the value has been set.
func (o *ComponentScript) GetCategoryOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Category, true
}

// SetCategory sets field value.
func (o *ComponentScript) SetCategory(v string) {
	o.Category = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ComponentScript) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["id"] = o.Id
	toSerialize["name"] = o.Name
	toSerialize["filename"] = o.Filename
	toSerialize["category"] = o.Category

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ComponentScript) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Id       *string `json:"id"`
		Name     *string `json:"name"`
		Filename *string `json:"filename"`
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
	if all.Filename == nil {
		return fmt.Errorf("required field filename missing")
	}
	if all.Category == nil {
		return fmt.Errorf("required field category missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"id", "name", "filename", "category"})
	} else {
		return err
	}
	o.Id = *all.Id
	o.Name = *all.Name
	o.Filename = *all.Filename
	o.Category = *all.Category

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
