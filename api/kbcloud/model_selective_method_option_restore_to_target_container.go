// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import "github.com/apecloud/kb-cloud-client-go/api/common"

// SelectiveMethodOptionRestoreToTargetContainer Configuration for restoring selective objects into target containers, for example mapping source databases to target databases.
type SelectiveMethodOptionRestoreToTargetContainer struct {
	// Whether restoring to a target container is enabled for this selective method.
	Enable *bool `json:"enable,omitempty"`
	// The container type to map, e.g. "schema" or "database".
	Type *string `json:"type,omitempty"`
	// The restore parameter that receives source:target mappings, e.g. "databasePairs".
	Parameter *string               `json:"parameter,omitempty"`
	Title     *LocalizedDescription `json:"title,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSelectiveMethodOptionRestoreToTargetContainer instantiates a new SelectiveMethodOptionRestoreToTargetContainer object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSelectiveMethodOptionRestoreToTargetContainer() *SelectiveMethodOptionRestoreToTargetContainer {
	this := SelectiveMethodOptionRestoreToTargetContainer{}
	return &this
}

// NewSelectiveMethodOptionRestoreToTargetContainerWithDefaults instantiates a new SelectiveMethodOptionRestoreToTargetContainer object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSelectiveMethodOptionRestoreToTargetContainerWithDefaults() *SelectiveMethodOptionRestoreToTargetContainer {
	this := SelectiveMethodOptionRestoreToTargetContainer{}
	return &this
}

// GetEnable returns the Enable field value if set, zero value otherwise.
func (o *SelectiveMethodOptionRestoreToTargetContainer) GetEnable() bool {
	if o == nil || o.Enable == nil {
		var ret bool
		return ret
	}
	return *o.Enable
}

// GetEnableOk returns a tuple with the Enable field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SelectiveMethodOptionRestoreToTargetContainer) GetEnableOk() (*bool, bool) {
	if o == nil || o.Enable == nil {
		return nil, false
	}
	return o.Enable, true
}

// HasEnable returns a boolean if a field has been set.
func (o *SelectiveMethodOptionRestoreToTargetContainer) HasEnable() bool {
	return o != nil && o.Enable != nil
}

// SetEnable gets a reference to the given bool and assigns it to the Enable field.
func (o *SelectiveMethodOptionRestoreToTargetContainer) SetEnable(v bool) {
	o.Enable = &v
}

// GetType returns the Type field value if set, zero value otherwise.
func (o *SelectiveMethodOptionRestoreToTargetContainer) GetType() string {
	if o == nil || o.Type == nil {
		var ret string
		return ret
	}
	return *o.Type
}

// GetTypeOk returns a tuple with the Type field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SelectiveMethodOptionRestoreToTargetContainer) GetTypeOk() (*string, bool) {
	if o == nil || o.Type == nil {
		return nil, false
	}
	return o.Type, true
}

// HasType returns a boolean if a field has been set.
func (o *SelectiveMethodOptionRestoreToTargetContainer) HasType() bool {
	return o != nil && o.Type != nil
}

// SetType gets a reference to the given string and assigns it to the Type field.
func (o *SelectiveMethodOptionRestoreToTargetContainer) SetType(v string) {
	o.Type = &v
}

// GetParameter returns the Parameter field value if set, zero value otherwise.
func (o *SelectiveMethodOptionRestoreToTargetContainer) GetParameter() string {
	if o == nil || o.Parameter == nil {
		var ret string
		return ret
	}
	return *o.Parameter
}

// GetParameterOk returns a tuple with the Parameter field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SelectiveMethodOptionRestoreToTargetContainer) GetParameterOk() (*string, bool) {
	if o == nil || o.Parameter == nil {
		return nil, false
	}
	return o.Parameter, true
}

// HasParameter returns a boolean if a field has been set.
func (o *SelectiveMethodOptionRestoreToTargetContainer) HasParameter() bool {
	return o != nil && o.Parameter != nil
}

// SetParameter gets a reference to the given string and assigns it to the Parameter field.
func (o *SelectiveMethodOptionRestoreToTargetContainer) SetParameter(v string) {
	o.Parameter = &v
}

// GetTitle returns the Title field value if set, zero value otherwise.
func (o *SelectiveMethodOptionRestoreToTargetContainer) GetTitle() LocalizedDescription {
	if o == nil || o.Title == nil {
		var ret LocalizedDescription
		return ret
	}
	return *o.Title
}

// GetTitleOk returns a tuple with the Title field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SelectiveMethodOptionRestoreToTargetContainer) GetTitleOk() (*LocalizedDescription, bool) {
	if o == nil || o.Title == nil {
		return nil, false
	}
	return o.Title, true
}

// HasTitle returns a boolean if a field has been set.
func (o *SelectiveMethodOptionRestoreToTargetContainer) HasTitle() bool {
	return o != nil && o.Title != nil
}

// SetTitle gets a reference to the given LocalizedDescription and assigns it to the Title field.
func (o *SelectiveMethodOptionRestoreToTargetContainer) SetTitle(v LocalizedDescription) {
	o.Title = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o SelectiveMethodOptionRestoreToTargetContainer) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.Enable != nil {
		toSerialize["enable"] = o.Enable
	}
	if o.Type != nil {
		toSerialize["type"] = o.Type
	}
	if o.Parameter != nil {
		toSerialize["parameter"] = o.Parameter
	}
	if o.Title != nil {
		toSerialize["title"] = o.Title
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SelectiveMethodOptionRestoreToTargetContainer) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Enable    *bool                 `json:"enable,omitempty"`
		Type      *string               `json:"type,omitempty"`
		Parameter *string               `json:"parameter,omitempty"`
		Title     *LocalizedDescription `json:"title,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"enable", "type", "parameter", "title"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Enable = all.Enable
	o.Type = all.Type
	o.Parameter = all.Parameter
	if all.Title != nil && all.Title.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Title = all.Title

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
