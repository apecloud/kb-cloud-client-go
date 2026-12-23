// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package admin

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// AdlRegistration Registration settings for an ADL environment.
type AdlRegistration struct {
	// Login origin without a path, query or fragment.
	AuthEndpoint string `json:"authEndpoint"`
	// PolarDB RPC origin without a path, query or fragment.
	PolarDbEndpoint string `json:"polarDBEndpoint"`
	Username        string `json:"username"`
	Password        string `json:"password"`
	TenantId        int64  `json:"tenantId"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAdlRegistration instantiates a new AdlRegistration object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAdlRegistration(authEndpoint string, polarDbEndpoint string, username string, password string, tenantId int64) *AdlRegistration {
	this := AdlRegistration{}
	this.AuthEndpoint = authEndpoint
	this.PolarDbEndpoint = polarDbEndpoint
	this.Username = username
	this.Password = password
	this.TenantId = tenantId
	return &this
}

// NewAdlRegistrationWithDefaults instantiates a new AdlRegistration object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAdlRegistrationWithDefaults() *AdlRegistration {
	this := AdlRegistration{}
	return &this
}

// GetAuthEndpoint returns the AuthEndpoint field value.
func (o *AdlRegistration) GetAuthEndpoint() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.AuthEndpoint
}

// GetAuthEndpointOk returns a tuple with the AuthEndpoint field value
// and a boolean to check if the value has been set.
func (o *AdlRegistration) GetAuthEndpointOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AuthEndpoint, true
}

// SetAuthEndpoint sets field value.
func (o *AdlRegistration) SetAuthEndpoint(v string) {
	o.AuthEndpoint = v
}

// GetPolarDbEndpoint returns the PolarDbEndpoint field value.
func (o *AdlRegistration) GetPolarDbEndpoint() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.PolarDbEndpoint
}

// GetPolarDbEndpointOk returns a tuple with the PolarDbEndpoint field value
// and a boolean to check if the value has been set.
func (o *AdlRegistration) GetPolarDbEndpointOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.PolarDbEndpoint, true
}

// SetPolarDbEndpoint sets field value.
func (o *AdlRegistration) SetPolarDbEndpoint(v string) {
	o.PolarDbEndpoint = v
}

// GetUsername returns the Username field value.
func (o *AdlRegistration) GetUsername() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Username
}

// GetUsernameOk returns a tuple with the Username field value
// and a boolean to check if the value has been set.
func (o *AdlRegistration) GetUsernameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Username, true
}

// SetUsername sets field value.
func (o *AdlRegistration) SetUsername(v string) {
	o.Username = v
}

// GetPassword returns the Password field value.
func (o *AdlRegistration) GetPassword() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Password
}

// GetPasswordOk returns a tuple with the Password field value
// and a boolean to check if the value has been set.
func (o *AdlRegistration) GetPasswordOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Password, true
}

// SetPassword sets field value.
func (o *AdlRegistration) SetPassword(v string) {
	o.Password = v
}

// GetTenantId returns the TenantId field value.
func (o *AdlRegistration) GetTenantId() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.TenantId
}

// GetTenantIdOk returns a tuple with the TenantId field value
// and a boolean to check if the value has been set.
func (o *AdlRegistration) GetTenantIdOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.TenantId, true
}

// SetTenantId sets field value.
func (o *AdlRegistration) SetTenantId(v int64) {
	o.TenantId = v
}

// MarshalJSON serializes the struct using spec logic.
func (o AdlRegistration) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["authEndpoint"] = o.AuthEndpoint
	toSerialize["polarDBEndpoint"] = o.PolarDbEndpoint
	toSerialize["username"] = o.Username
	toSerialize["password"] = o.Password
	toSerialize["tenantId"] = o.TenantId

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AdlRegistration) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AuthEndpoint    *string `json:"authEndpoint"`
		PolarDbEndpoint *string `json:"polarDBEndpoint"`
		Username        *string `json:"username"`
		Password        *string `json:"password"`
		TenantId        *int64  `json:"tenantId"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.AuthEndpoint == nil {
		return fmt.Errorf("required field authEndpoint missing")
	}
	if all.PolarDbEndpoint == nil {
		return fmt.Errorf("required field polarDBEndpoint missing")
	}
	if all.Username == nil {
		return fmt.Errorf("required field username missing")
	}
	if all.Password == nil {
		return fmt.Errorf("required field password missing")
	}
	if all.TenantId == nil {
		return fmt.Errorf("required field tenantId missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"authEndpoint", "polarDBEndpoint", "username", "password", "tenantId"})
	} else {
		return err
	}
	o.AuthEndpoint = *all.AuthEndpoint
	o.PolarDbEndpoint = *all.PolarDbEndpoint
	o.Username = *all.Username
	o.Password = *all.Password
	o.TenantId = *all.TenantId

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
