// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import "github.com/apecloud/kb-cloud-client-go/api/common"

// AccountComputeGroup Effective and direct access of a single account to a registered compute group.
type AccountComputeGroup struct {
	Name *string `json:"name,omitempty"`
	// Whether new sessions for this account default to the group.
	IsDefault *bool `json:"isDefault,omitempty"`
	// At least one live, non-decommissioned backend is available.
	Available *bool `json:"available,omitempty"`
	// The account has a direct usage grant on this exact group.
	Direct *bool `json:"direct,omitempty"`
	// Usage is also granted through a role.
	Inherited *bool `json:"inherited,omitempty"`
	// A broader privilege allows use of this group.
	GlobalAccess *bool `json:"globalAccess,omitempty"`
	// Permitted transitions (grant, revoke, setDefault, clearDefault). Revalidated on write.
	AllowedActions []string `json:"allowedActions,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAccountComputeGroup instantiates a new AccountComputeGroup object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAccountComputeGroup() *AccountComputeGroup {
	this := AccountComputeGroup{}
	return &this
}

// NewAccountComputeGroupWithDefaults instantiates a new AccountComputeGroup object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAccountComputeGroupWithDefaults() *AccountComputeGroup {
	this := AccountComputeGroup{}
	return &this
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *AccountComputeGroup) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AccountComputeGroup) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *AccountComputeGroup) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *AccountComputeGroup) SetName(v string) {
	o.Name = &v
}

// GetIsDefault returns the IsDefault field value if set, zero value otherwise.
func (o *AccountComputeGroup) GetIsDefault() bool {
	if o == nil || o.IsDefault == nil {
		var ret bool
		return ret
	}
	return *o.IsDefault
}

// GetIsDefaultOk returns a tuple with the IsDefault field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AccountComputeGroup) GetIsDefaultOk() (*bool, bool) {
	if o == nil || o.IsDefault == nil {
		return nil, false
	}
	return o.IsDefault, true
}

// HasIsDefault returns a boolean if a field has been set.
func (o *AccountComputeGroup) HasIsDefault() bool {
	return o != nil && o.IsDefault != nil
}

// SetIsDefault gets a reference to the given bool and assigns it to the IsDefault field.
func (o *AccountComputeGroup) SetIsDefault(v bool) {
	o.IsDefault = &v
}

// GetAvailable returns the Available field value if set, zero value otherwise.
func (o *AccountComputeGroup) GetAvailable() bool {
	if o == nil || o.Available == nil {
		var ret bool
		return ret
	}
	return *o.Available
}

// GetAvailableOk returns a tuple with the Available field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AccountComputeGroup) GetAvailableOk() (*bool, bool) {
	if o == nil || o.Available == nil {
		return nil, false
	}
	return o.Available, true
}

// HasAvailable returns a boolean if a field has been set.
func (o *AccountComputeGroup) HasAvailable() bool {
	return o != nil && o.Available != nil
}

// SetAvailable gets a reference to the given bool and assigns it to the Available field.
func (o *AccountComputeGroup) SetAvailable(v bool) {
	o.Available = &v
}

// GetDirect returns the Direct field value if set, zero value otherwise.
func (o *AccountComputeGroup) GetDirect() bool {
	if o == nil || o.Direct == nil {
		var ret bool
		return ret
	}
	return *o.Direct
}

// GetDirectOk returns a tuple with the Direct field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AccountComputeGroup) GetDirectOk() (*bool, bool) {
	if o == nil || o.Direct == nil {
		return nil, false
	}
	return o.Direct, true
}

// HasDirect returns a boolean if a field has been set.
func (o *AccountComputeGroup) HasDirect() bool {
	return o != nil && o.Direct != nil
}

// SetDirect gets a reference to the given bool and assigns it to the Direct field.
func (o *AccountComputeGroup) SetDirect(v bool) {
	o.Direct = &v
}

// GetInherited returns the Inherited field value if set, zero value otherwise.
func (o *AccountComputeGroup) GetInherited() bool {
	if o == nil || o.Inherited == nil {
		var ret bool
		return ret
	}
	return *o.Inherited
}

// GetInheritedOk returns a tuple with the Inherited field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AccountComputeGroup) GetInheritedOk() (*bool, bool) {
	if o == nil || o.Inherited == nil {
		return nil, false
	}
	return o.Inherited, true
}

// HasInherited returns a boolean if a field has been set.
func (o *AccountComputeGroup) HasInherited() bool {
	return o != nil && o.Inherited != nil
}

// SetInherited gets a reference to the given bool and assigns it to the Inherited field.
func (o *AccountComputeGroup) SetInherited(v bool) {
	o.Inherited = &v
}

// GetGlobalAccess returns the GlobalAccess field value if set, zero value otherwise.
func (o *AccountComputeGroup) GetGlobalAccess() bool {
	if o == nil || o.GlobalAccess == nil {
		var ret bool
		return ret
	}
	return *o.GlobalAccess
}

// GetGlobalAccessOk returns a tuple with the GlobalAccess field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AccountComputeGroup) GetGlobalAccessOk() (*bool, bool) {
	if o == nil || o.GlobalAccess == nil {
		return nil, false
	}
	return o.GlobalAccess, true
}

// HasGlobalAccess returns a boolean if a field has been set.
func (o *AccountComputeGroup) HasGlobalAccess() bool {
	return o != nil && o.GlobalAccess != nil
}

// SetGlobalAccess gets a reference to the given bool and assigns it to the GlobalAccess field.
func (o *AccountComputeGroup) SetGlobalAccess(v bool) {
	o.GlobalAccess = &v
}

// GetAllowedActions returns the AllowedActions field value if set, zero value otherwise.
func (o *AccountComputeGroup) GetAllowedActions() []string {
	if o == nil || o.AllowedActions == nil {
		var ret []string
		return ret
	}
	return o.AllowedActions
}

// GetAllowedActionsOk returns a tuple with the AllowedActions field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AccountComputeGroup) GetAllowedActionsOk() (*[]string, bool) {
	if o == nil || o.AllowedActions == nil {
		return nil, false
	}
	return &o.AllowedActions, true
}

// HasAllowedActions returns a boolean if a field has been set.
func (o *AccountComputeGroup) HasAllowedActions() bool {
	return o != nil && o.AllowedActions != nil
}

// SetAllowedActions gets a reference to the given []string and assigns it to the AllowedActions field.
func (o *AccountComputeGroup) SetAllowedActions(v []string) {
	o.AllowedActions = v
}

// MarshalJSON serializes the struct using spec logic.
func (o AccountComputeGroup) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.Name != nil {
		toSerialize["name"] = o.Name
	}
	if o.IsDefault != nil {
		toSerialize["isDefault"] = o.IsDefault
	}
	if o.Available != nil {
		toSerialize["available"] = o.Available
	}
	if o.Direct != nil {
		toSerialize["direct"] = o.Direct
	}
	if o.Inherited != nil {
		toSerialize["inherited"] = o.Inherited
	}
	if o.GlobalAccess != nil {
		toSerialize["globalAccess"] = o.GlobalAccess
	}
	if o.AllowedActions != nil {
		toSerialize["allowedActions"] = o.AllowedActions
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AccountComputeGroup) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Name           *string  `json:"name,omitempty"`
		IsDefault      *bool    `json:"isDefault,omitempty"`
		Available      *bool    `json:"available,omitempty"`
		Direct         *bool    `json:"direct,omitempty"`
		Inherited      *bool    `json:"inherited,omitempty"`
		GlobalAccess   *bool    `json:"globalAccess,omitempty"`
		AllowedActions []string `json:"allowedActions,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"name", "isDefault", "available", "direct", "inherited", "globalAccess", "allowedActions"})
	} else {
		return err
	}
	o.Name = all.Name
	o.IsDefault = all.IsDefault
	o.Available = all.Available
	o.Direct = all.Direct
	o.Inherited = all.Inherited
	o.GlobalAccess = all.GlobalAccess
	o.AllowedActions = all.AllowedActions

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
