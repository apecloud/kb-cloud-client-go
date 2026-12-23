// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import "github.com/apecloud/kb-cloud-client-go/api/common"

type BackupSpecifyRoleOption struct {
	// The instance role to back up.
	Role *string `json:"role,omitempty"`
	// The fallback instance role used when the selected role is unavailable.
	FallBackRole *string `json:"fallBackRole,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewBackupSpecifyRoleOption instantiates a new BackupSpecifyRoleOption object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewBackupSpecifyRoleOption() *BackupSpecifyRoleOption {
	this := BackupSpecifyRoleOption{}
	return &this
}

// NewBackupSpecifyRoleOptionWithDefaults instantiates a new BackupSpecifyRoleOption object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewBackupSpecifyRoleOptionWithDefaults() *BackupSpecifyRoleOption {
	this := BackupSpecifyRoleOption{}
	return &this
}

// GetRole returns the Role field value if set, zero value otherwise.
func (o *BackupSpecifyRoleOption) GetRole() string {
	if o == nil || o.Role == nil {
		var ret string
		return ret
	}
	return *o.Role
}

// GetRoleOk returns a tuple with the Role field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BackupSpecifyRoleOption) GetRoleOk() (*string, bool) {
	if o == nil || o.Role == nil {
		return nil, false
	}
	return o.Role, true
}

// HasRole returns a boolean if a field has been set.
func (o *BackupSpecifyRoleOption) HasRole() bool {
	return o != nil && o.Role != nil
}

// SetRole gets a reference to the given string and assigns it to the Role field.
func (o *BackupSpecifyRoleOption) SetRole(v string) {
	o.Role = &v
}

// GetFallBackRole returns the FallBackRole field value if set, zero value otherwise.
func (o *BackupSpecifyRoleOption) GetFallBackRole() string {
	if o == nil || o.FallBackRole == nil {
		var ret string
		return ret
	}
	return *o.FallBackRole
}

// GetFallBackRoleOk returns a tuple with the FallBackRole field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BackupSpecifyRoleOption) GetFallBackRoleOk() (*string, bool) {
	if o == nil || o.FallBackRole == nil {
		return nil, false
	}
	return o.FallBackRole, true
}

// HasFallBackRole returns a boolean if a field has been set.
func (o *BackupSpecifyRoleOption) HasFallBackRole() bool {
	return o != nil && o.FallBackRole != nil
}

// SetFallBackRole gets a reference to the given string and assigns it to the FallBackRole field.
func (o *BackupSpecifyRoleOption) SetFallBackRole(v string) {
	o.FallBackRole = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o BackupSpecifyRoleOption) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.Role != nil {
		toSerialize["role"] = o.Role
	}
	if o.FallBackRole != nil {
		toSerialize["fallBackRole"] = o.FallBackRole
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *BackupSpecifyRoleOption) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Role         *string `json:"role,omitempty"`
		FallBackRole *string `json:"fallBackRole,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"role", "fallBackRole"})
	} else {
		return err
	}
	o.Role = all.Role
	o.FallBackRole = all.FallBackRole

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
