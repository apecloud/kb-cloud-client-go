// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package admin

import (
	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type AdlEnvironmentUpdate struct {
	DisplayName common.NullableString `json:"displayName,omitempty"`
	Description common.NullableString `json:"description,omitempty"`
	// Omitted connection settings are retained. Changing either endpoint requires resubmitting the password.
	Adl *AdlConnectionUpdate `json:"adl,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewAdlEnvironmentUpdate instantiates a new AdlEnvironmentUpdate object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAdlEnvironmentUpdate() *AdlEnvironmentUpdate {
	this := AdlEnvironmentUpdate{}
	return &this
}

// NewAdlEnvironmentUpdateWithDefaults instantiates a new AdlEnvironmentUpdate object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAdlEnvironmentUpdateWithDefaults() *AdlEnvironmentUpdate {
	this := AdlEnvironmentUpdate{}
	return &this
}

// GetDisplayName returns the DisplayName field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *AdlEnvironmentUpdate) GetDisplayName() string {
	if o == nil || o.DisplayName.Get() == nil {
		var ret string
		return ret
	}
	return *o.DisplayName.Get()
}

// GetDisplayNameOk returns a tuple with the DisplayName field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *AdlEnvironmentUpdate) GetDisplayNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.DisplayName.Get(), o.DisplayName.IsSet()
}

// HasDisplayName returns a boolean if a field has been set.
func (o *AdlEnvironmentUpdate) HasDisplayName() bool {
	return o != nil && o.DisplayName.IsSet()
}

// SetDisplayName gets a reference to the given common.NullableString and assigns it to the DisplayName field.
func (o *AdlEnvironmentUpdate) SetDisplayName(v string) {
	o.DisplayName.Set(&v)
}

// SetDisplayNameNil sets the value for DisplayName to be an explicit nil.
func (o *AdlEnvironmentUpdate) SetDisplayNameNil() {
	o.DisplayName.Set(nil)
}

// UnsetDisplayName ensures that no value is present for DisplayName, not even an explicit nil.
func (o *AdlEnvironmentUpdate) UnsetDisplayName() {
	o.DisplayName.Unset()
}

// GetDescription returns the Description field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *AdlEnvironmentUpdate) GetDescription() string {
	if o == nil || o.Description.Get() == nil {
		var ret string
		return ret
	}
	return *o.Description.Get()
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *AdlEnvironmentUpdate) GetDescriptionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Description.Get(), o.Description.IsSet()
}

// HasDescription returns a boolean if a field has been set.
func (o *AdlEnvironmentUpdate) HasDescription() bool {
	return o != nil && o.Description.IsSet()
}

// SetDescription gets a reference to the given common.NullableString and assigns it to the Description field.
func (o *AdlEnvironmentUpdate) SetDescription(v string) {
	o.Description.Set(&v)
}

// SetDescriptionNil sets the value for Description to be an explicit nil.
func (o *AdlEnvironmentUpdate) SetDescriptionNil() {
	o.Description.Set(nil)
}

// UnsetDescription ensures that no value is present for Description, not even an explicit nil.
func (o *AdlEnvironmentUpdate) UnsetDescription() {
	o.Description.Unset()
}

// GetAdl returns the Adl field value if set, zero value otherwise.
func (o *AdlEnvironmentUpdate) GetAdl() AdlConnectionUpdate {
	if o == nil || o.Adl == nil {
		var ret AdlConnectionUpdate
		return ret
	}
	return *o.Adl
}

// GetAdlOk returns a tuple with the Adl field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AdlEnvironmentUpdate) GetAdlOk() (*AdlConnectionUpdate, bool) {
	if o == nil || o.Adl == nil {
		return nil, false
	}
	return o.Adl, true
}

// HasAdl returns a boolean if a field has been set.
func (o *AdlEnvironmentUpdate) HasAdl() bool {
	return o != nil && o.Adl != nil
}

// SetAdl gets a reference to the given AdlConnectionUpdate and assigns it to the Adl field.
func (o *AdlEnvironmentUpdate) SetAdl(v AdlConnectionUpdate) {
	o.Adl = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o AdlEnvironmentUpdate) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.DisplayName.IsSet() {
		toSerialize["displayName"] = o.DisplayName.Get()
	}
	if o.Description.IsSet() {
		toSerialize["description"] = o.Description.Get()
	}
	if o.Adl != nil {
		toSerialize["adl"] = o.Adl
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AdlEnvironmentUpdate) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		DisplayName common.NullableString `json:"displayName,omitempty"`
		Description common.NullableString `json:"description,omitempty"`
		Adl         *AdlConnectionUpdate  `json:"adl,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}

	hasInvalidField := false
	o.DisplayName = all.DisplayName
	o.Description = all.Description
	if all.Adl != nil && all.Adl.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Adl = all.Adl

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
