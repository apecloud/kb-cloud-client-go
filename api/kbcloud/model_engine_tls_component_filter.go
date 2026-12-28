// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// EngineTlsComponentFilter Select the components and shardings to configure for TLS by logical engine component name.
// An omitted or empty filter allows all components declared in this engine option. Service selection only affects certificate addresses.
type EngineTlsComponentFilter struct {
	// Only allow these components. An omitted or empty list allows all components.
	Include common.NullableList[string] `json:"include,omitempty"`
	// Exclude these components even if they are also included.
	Exclude common.NullableList[string] `json:"exclude,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewEngineTlsComponentFilter instantiates a new EngineTlsComponentFilter object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewEngineTlsComponentFilter() *EngineTlsComponentFilter {
	this := EngineTlsComponentFilter{}
	return &this
}

// NewEngineTlsComponentFilterWithDefaults instantiates a new EngineTlsComponentFilter object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewEngineTlsComponentFilterWithDefaults() *EngineTlsComponentFilter {
	this := EngineTlsComponentFilter{}
	return &this
}

// GetInclude returns the Include field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *EngineTlsComponentFilter) GetInclude() []string {
	if o == nil || o.Include.Get() == nil {
		var ret []string
		return ret
	}
	return *o.Include.Get()
}

// GetIncludeOk returns a tuple with the Include field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *EngineTlsComponentFilter) GetIncludeOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Include.Get(), o.Include.IsSet()
}

// HasInclude returns a boolean if a field has been set.
func (o *EngineTlsComponentFilter) HasInclude() bool {
	return o != nil && o.Include.IsSet()
}

// SetInclude gets a reference to the given common.NullableList[string] and assigns it to the Include field.
func (o *EngineTlsComponentFilter) SetInclude(v []string) {
	o.Include.Set(&v)
}

// SetIncludeNil sets the value for Include to be an explicit nil.
func (o *EngineTlsComponentFilter) SetIncludeNil() {
	o.Include.Set(nil)
}

// UnsetInclude ensures that no value is present for Include, not even an explicit nil.
func (o *EngineTlsComponentFilter) UnsetInclude() {
	o.Include.Unset()
}

// GetExclude returns the Exclude field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *EngineTlsComponentFilter) GetExclude() []string {
	if o == nil || o.Exclude.Get() == nil {
		var ret []string
		return ret
	}
	return *o.Exclude.Get()
}

// GetExcludeOk returns a tuple with the Exclude field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *EngineTlsComponentFilter) GetExcludeOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Exclude.Get(), o.Exclude.IsSet()
}

// HasExclude returns a boolean if a field has been set.
func (o *EngineTlsComponentFilter) HasExclude() bool {
	return o != nil && o.Exclude.IsSet()
}

// SetExclude gets a reference to the given common.NullableList[string] and assigns it to the Exclude field.
func (o *EngineTlsComponentFilter) SetExclude(v []string) {
	o.Exclude.Set(&v)
}

// SetExcludeNil sets the value for Exclude to be an explicit nil.
func (o *EngineTlsComponentFilter) SetExcludeNil() {
	o.Exclude.Set(nil)
}

// UnsetExclude ensures that no value is present for Exclude, not even an explicit nil.
func (o *EngineTlsComponentFilter) UnsetExclude() {
	o.Exclude.Unset()
}

// MarshalJSON serializes the struct using spec logic.
func (o EngineTlsComponentFilter) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.Include.IsSet() {
		toSerialize["include"] = o.Include.Get()
	}
	if o.Exclude.IsSet() {
		toSerialize["exclude"] = o.Exclude.Get()
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *EngineTlsComponentFilter) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Include common.NullableList[string] `json:"include,omitempty"`
		Exclude common.NullableList[string] `json:"exclude,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"include", "exclude"})
	} else {
		return err
	}
	o.Include = all.Include
	o.Exclude = all.Exclude

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
