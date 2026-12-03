// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package admin

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// ParamTplCopy Copy a custom parameter template to one or more target organizations
type ParamTplCopy struct {
	// Target organization names to copy the parameter template to. Duplicates are removed in the order of first occurrence.
	TargetOrgNames []string `json:"targetOrgNames"`
	// Name of the copied parameter template. Must differ from the source template name and be unique within each target organization.
	Name string `json:"name"`
	// Description of the copied parameter template
	Description string `json:"description"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewParamTplCopy instantiates a new ParamTplCopy object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewParamTplCopy(targetOrgNames []string, name string, description string) *ParamTplCopy {
	this := ParamTplCopy{}
	this.TargetOrgNames = targetOrgNames
	this.Name = name
	this.Description = description
	return &this
}

// NewParamTplCopyWithDefaults instantiates a new ParamTplCopy object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewParamTplCopyWithDefaults() *ParamTplCopy {
	this := ParamTplCopy{}
	return &this
}

// GetTargetOrgNames returns the TargetOrgNames field value.
func (o *ParamTplCopy) GetTargetOrgNames() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.TargetOrgNames
}

// GetTargetOrgNamesOk returns a tuple with the TargetOrgNames field value
// and a boolean to check if the value has been set.
func (o *ParamTplCopy) GetTargetOrgNamesOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.TargetOrgNames, true
}

// SetTargetOrgNames sets field value.
func (o *ParamTplCopy) SetTargetOrgNames(v []string) {
	o.TargetOrgNames = v
}

// GetName returns the Name field value.
func (o *ParamTplCopy) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *ParamTplCopy) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *ParamTplCopy) SetName(v string) {
	o.Name = v
}

// GetDescription returns the Description field value.
func (o *ParamTplCopy) GetDescription() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Description
}

// GetDescriptionOk returns a tuple with the Description field value
// and a boolean to check if the value has been set.
func (o *ParamTplCopy) GetDescriptionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Description, true
}

// SetDescription sets field value.
func (o *ParamTplCopy) SetDescription(v string) {
	o.Description = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ParamTplCopy) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["targetOrgNames"] = o.TargetOrgNames
	toSerialize["name"] = o.Name
	toSerialize["description"] = o.Description

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ParamTplCopy) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		TargetOrgNames *[]string `json:"targetOrgNames"`
		Name           *string   `json:"name"`
		Description    *string   `json:"description"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.TargetOrgNames == nil {
		return fmt.Errorf("required field targetOrgNames missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.Description == nil {
		return fmt.Errorf("required field description missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"targetOrgNames", "name", "description"})
	} else {
		return err
	}
	o.TargetOrgNames = *all.TargetOrgNames
	o.Name = *all.Name
	o.Description = *all.Description

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
