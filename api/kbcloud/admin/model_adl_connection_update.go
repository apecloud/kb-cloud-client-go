// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package admin

import (
	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// AdlConnectionUpdate Omitted connection settings are retained. Changing either endpoint requires resubmitting the password.
type AdlConnectionUpdate struct {
	AuthEndpoint    common.NullableString `json:"authEndpoint,omitempty"`
	PolarDbEndpoint common.NullableString `json:"polarDBEndpoint,omitempty"`
	Username        common.NullableString `json:"username,omitempty"`
	Password        common.NullableString `json:"password,omitempty"`
	TenantId        common.NullableInt64  `json:"tenantId,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAdlConnectionUpdate instantiates a new AdlConnectionUpdate object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAdlConnectionUpdate() *AdlConnectionUpdate {
	this := AdlConnectionUpdate{}
	return &this
}

// NewAdlConnectionUpdateWithDefaults instantiates a new AdlConnectionUpdate object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAdlConnectionUpdateWithDefaults() *AdlConnectionUpdate {
	this := AdlConnectionUpdate{}
	return &this
}

// GetAuthEndpoint returns the AuthEndpoint field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *AdlConnectionUpdate) GetAuthEndpoint() string {
	if o == nil || o.AuthEndpoint.Get() == nil {
		var ret string
		return ret
	}
	return *o.AuthEndpoint.Get()
}

// GetAuthEndpointOk returns a tuple with the AuthEndpoint field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *AdlConnectionUpdate) GetAuthEndpointOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.AuthEndpoint.Get(), o.AuthEndpoint.IsSet()
}

// HasAuthEndpoint returns a boolean if a field has been set.
func (o *AdlConnectionUpdate) HasAuthEndpoint() bool {
	return o != nil && o.AuthEndpoint.IsSet()
}

// SetAuthEndpoint gets a reference to the given common.NullableString and assigns it to the AuthEndpoint field.
func (o *AdlConnectionUpdate) SetAuthEndpoint(v string) {
	o.AuthEndpoint.Set(&v)
}

// SetAuthEndpointNil sets the value for AuthEndpoint to be an explicit nil.
func (o *AdlConnectionUpdate) SetAuthEndpointNil() {
	o.AuthEndpoint.Set(nil)
}

// UnsetAuthEndpoint ensures that no value is present for AuthEndpoint, not even an explicit nil.
func (o *AdlConnectionUpdate) UnsetAuthEndpoint() {
	o.AuthEndpoint.Unset()
}

// GetPolarDbEndpoint returns the PolarDbEndpoint field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *AdlConnectionUpdate) GetPolarDbEndpoint() string {
	if o == nil || o.PolarDbEndpoint.Get() == nil {
		var ret string
		return ret
	}
	return *o.PolarDbEndpoint.Get()
}

// GetPolarDbEndpointOk returns a tuple with the PolarDbEndpoint field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *AdlConnectionUpdate) GetPolarDbEndpointOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.PolarDbEndpoint.Get(), o.PolarDbEndpoint.IsSet()
}

// HasPolarDbEndpoint returns a boolean if a field has been set.
func (o *AdlConnectionUpdate) HasPolarDbEndpoint() bool {
	return o != nil && o.PolarDbEndpoint.IsSet()
}

// SetPolarDbEndpoint gets a reference to the given common.NullableString and assigns it to the PolarDbEndpoint field.
func (o *AdlConnectionUpdate) SetPolarDbEndpoint(v string) {
	o.PolarDbEndpoint.Set(&v)
}

// SetPolarDbEndpointNil sets the value for PolarDbEndpoint to be an explicit nil.
func (o *AdlConnectionUpdate) SetPolarDbEndpointNil() {
	o.PolarDbEndpoint.Set(nil)
}

// UnsetPolarDbEndpoint ensures that no value is present for PolarDbEndpoint, not even an explicit nil.
func (o *AdlConnectionUpdate) UnsetPolarDbEndpoint() {
	o.PolarDbEndpoint.Unset()
}

// GetUsername returns the Username field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *AdlConnectionUpdate) GetUsername() string {
	if o == nil || o.Username.Get() == nil {
		var ret string
		return ret
	}
	return *o.Username.Get()
}

// GetUsernameOk returns a tuple with the Username field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *AdlConnectionUpdate) GetUsernameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Username.Get(), o.Username.IsSet()
}

// HasUsername returns a boolean if a field has been set.
func (o *AdlConnectionUpdate) HasUsername() bool {
	return o != nil && o.Username.IsSet()
}

// SetUsername gets a reference to the given common.NullableString and assigns it to the Username field.
func (o *AdlConnectionUpdate) SetUsername(v string) {
	o.Username.Set(&v)
}

// SetUsernameNil sets the value for Username to be an explicit nil.
func (o *AdlConnectionUpdate) SetUsernameNil() {
	o.Username.Set(nil)
}

// UnsetUsername ensures that no value is present for Username, not even an explicit nil.
func (o *AdlConnectionUpdate) UnsetUsername() {
	o.Username.Unset()
}

// GetPassword returns the Password field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *AdlConnectionUpdate) GetPassword() string {
	if o == nil || o.Password.Get() == nil {
		var ret string
		return ret
	}
	return *o.Password.Get()
}

// GetPasswordOk returns a tuple with the Password field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *AdlConnectionUpdate) GetPasswordOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Password.Get(), o.Password.IsSet()
}

// HasPassword returns a boolean if a field has been set.
func (o *AdlConnectionUpdate) HasPassword() bool {
	return o != nil && o.Password.IsSet()
}

// SetPassword gets a reference to the given common.NullableString and assigns it to the Password field.
func (o *AdlConnectionUpdate) SetPassword(v string) {
	o.Password.Set(&v)
}

// SetPasswordNil sets the value for Password to be an explicit nil.
func (o *AdlConnectionUpdate) SetPasswordNil() {
	o.Password.Set(nil)
}

// UnsetPassword ensures that no value is present for Password, not even an explicit nil.
func (o *AdlConnectionUpdate) UnsetPassword() {
	o.Password.Unset()
}

// GetTenantId returns the TenantId field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *AdlConnectionUpdate) GetTenantId() int64 {
	if o == nil || o.TenantId.Get() == nil {
		var ret int64
		return ret
	}
	return *o.TenantId.Get()
}

// GetTenantIdOk returns a tuple with the TenantId field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *AdlConnectionUpdate) GetTenantIdOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return o.TenantId.Get(), o.TenantId.IsSet()
}

// HasTenantId returns a boolean if a field has been set.
func (o *AdlConnectionUpdate) HasTenantId() bool {
	return o != nil && o.TenantId.IsSet()
}

// SetTenantId gets a reference to the given common.NullableInt64 and assigns it to the TenantId field.
func (o *AdlConnectionUpdate) SetTenantId(v int64) {
	o.TenantId.Set(&v)
}

// SetTenantIdNil sets the value for TenantId to be an explicit nil.
func (o *AdlConnectionUpdate) SetTenantIdNil() {
	o.TenantId.Set(nil)
}

// UnsetTenantId ensures that no value is present for TenantId, not even an explicit nil.
func (o *AdlConnectionUpdate) UnsetTenantId() {
	o.TenantId.Unset()
}

// MarshalJSON serializes the struct using spec logic.
func (o AdlConnectionUpdate) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.AuthEndpoint.IsSet() {
		toSerialize["authEndpoint"] = o.AuthEndpoint.Get()
	}
	if o.PolarDbEndpoint.IsSet() {
		toSerialize["polarDBEndpoint"] = o.PolarDbEndpoint.Get()
	}
	if o.Username.IsSet() {
		toSerialize["username"] = o.Username.Get()
	}
	if o.Password.IsSet() {
		toSerialize["password"] = o.Password.Get()
	}
	if o.TenantId.IsSet() {
		toSerialize["tenantId"] = o.TenantId.Get()
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AdlConnectionUpdate) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AuthEndpoint    common.NullableString `json:"authEndpoint,omitempty"`
		PolarDbEndpoint common.NullableString `json:"polarDBEndpoint,omitempty"`
		Username        common.NullableString `json:"username,omitempty"`
		Password        common.NullableString `json:"password,omitempty"`
		TenantId        common.NullableInt64  `json:"tenantId,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"authEndpoint", "polarDBEndpoint", "username", "password", "tenantId"})
	} else {
		return err
	}
	o.AuthEndpoint = all.AuthEndpoint
	o.PolarDbEndpoint = all.PolarDbEndpoint
	o.Username = all.Username
	o.Password = all.Password
	o.TenantId = all.TenantId

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
