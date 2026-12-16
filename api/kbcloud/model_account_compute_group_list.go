// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type AccountComputeGroupList struct {
	Items []AccountComputeGroup `json:"items"`
	// Another host identity shares this username. Default changes are unavailable because the setting is username-wide.
	SharedUsername *bool `json:"sharedUsername,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAccountComputeGroupList instantiates a new AccountComputeGroupList object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAccountComputeGroupList(items []AccountComputeGroup) *AccountComputeGroupList {
	this := AccountComputeGroupList{}
	this.Items = items
	return &this
}

// NewAccountComputeGroupListWithDefaults instantiates a new AccountComputeGroupList object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAccountComputeGroupListWithDefaults() *AccountComputeGroupList {
	this := AccountComputeGroupList{}
	return &this
}

// GetItems returns the Items field value.
func (o *AccountComputeGroupList) GetItems() []AccountComputeGroup {
	if o == nil {
		var ret []AccountComputeGroup
		return ret
	}
	return o.Items
}

// GetItemsOk returns a tuple with the Items field value
// and a boolean to check if the value has been set.
func (o *AccountComputeGroupList) GetItemsOk() (*[]AccountComputeGroup, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Items, true
}

// SetItems sets field value.
func (o *AccountComputeGroupList) SetItems(v []AccountComputeGroup) {
	o.Items = v
}

// GetSharedUsername returns the SharedUsername field value if set, zero value otherwise.
func (o *AccountComputeGroupList) GetSharedUsername() bool {
	if o == nil || o.SharedUsername == nil {
		var ret bool
		return ret
	}
	return *o.SharedUsername
}

// GetSharedUsernameOk returns a tuple with the SharedUsername field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AccountComputeGroupList) GetSharedUsernameOk() (*bool, bool) {
	if o == nil || o.SharedUsername == nil {
		return nil, false
	}
	return o.SharedUsername, true
}

// HasSharedUsername returns a boolean if a field has been set.
func (o *AccountComputeGroupList) HasSharedUsername() bool {
	return o != nil && o.SharedUsername != nil
}

// SetSharedUsername gets a reference to the given bool and assigns it to the SharedUsername field.
func (o *AccountComputeGroupList) SetSharedUsername(v bool) {
	o.SharedUsername = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o AccountComputeGroupList) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["items"] = o.Items
	if o.SharedUsername != nil {
		toSerialize["sharedUsername"] = o.SharedUsername
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AccountComputeGroupList) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Items          *[]AccountComputeGroup `json:"items"`
		SharedUsername *bool                  `json:"sharedUsername,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.Items == nil {
		return fmt.Errorf("required field items missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"items", "sharedUsername"})
	} else {
		return err
	}
	o.Items = *all.Items
	o.SharedUsername = all.SharedUsername

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
