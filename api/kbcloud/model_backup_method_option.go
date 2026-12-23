// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type BackupMethodOption struct {
	Name string `json:"name"`
	// The compatible full backup method for incremental backup method
	CompatibleMethod *string `json:"compatibleMethod,omitempty"`
	// The actual path where the backup data is stored. If not set, use the backup.status.path.
	RealBackupPath *string `json:"realBackupPath,omitempty"`
	// Roles that can be specified for the full backup method. Roles must be unique within the list.
	SupportSpecifyRole []BackupSpecifyRoleOption        `json:"supportSpecifyRole,omitempty"`
	RestoreOption      *BackupMethodOptionRestoreOption `json:"restoreOption,omitempty"`
	// The cluster modes that this backup method does not support
	NotSupportedModes []string              `json:"notSupportedModes,omitempty"`
	Description       *LocalizedDescription `json:"description,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewBackupMethodOption instantiates a new BackupMethodOption object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewBackupMethodOption(name string) *BackupMethodOption {
	this := BackupMethodOption{}
	this.Name = name
	return &this
}

// NewBackupMethodOptionWithDefaults instantiates a new BackupMethodOption object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewBackupMethodOptionWithDefaults() *BackupMethodOption {
	this := BackupMethodOption{}
	return &this
}

// GetName returns the Name field value.
func (o *BackupMethodOption) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *BackupMethodOption) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *BackupMethodOption) SetName(v string) {
	o.Name = v
}

// GetCompatibleMethod returns the CompatibleMethod field value if set, zero value otherwise.
func (o *BackupMethodOption) GetCompatibleMethod() string {
	if o == nil || o.CompatibleMethod == nil {
		var ret string
		return ret
	}
	return *o.CompatibleMethod
}

// GetCompatibleMethodOk returns a tuple with the CompatibleMethod field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BackupMethodOption) GetCompatibleMethodOk() (*string, bool) {
	if o == nil || o.CompatibleMethod == nil {
		return nil, false
	}
	return o.CompatibleMethod, true
}

// HasCompatibleMethod returns a boolean if a field has been set.
func (o *BackupMethodOption) HasCompatibleMethod() bool {
	return o != nil && o.CompatibleMethod != nil
}

// SetCompatibleMethod gets a reference to the given string and assigns it to the CompatibleMethod field.
func (o *BackupMethodOption) SetCompatibleMethod(v string) {
	o.CompatibleMethod = &v
}

// GetRealBackupPath returns the RealBackupPath field value if set, zero value otherwise.
func (o *BackupMethodOption) GetRealBackupPath() string {
	if o == nil || o.RealBackupPath == nil {
		var ret string
		return ret
	}
	return *o.RealBackupPath
}

// GetRealBackupPathOk returns a tuple with the RealBackupPath field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BackupMethodOption) GetRealBackupPathOk() (*string, bool) {
	if o == nil || o.RealBackupPath == nil {
		return nil, false
	}
	return o.RealBackupPath, true
}

// HasRealBackupPath returns a boolean if a field has been set.
func (o *BackupMethodOption) HasRealBackupPath() bool {
	return o != nil && o.RealBackupPath != nil
}

// SetRealBackupPath gets a reference to the given string and assigns it to the RealBackupPath field.
func (o *BackupMethodOption) SetRealBackupPath(v string) {
	o.RealBackupPath = &v
}

// GetSupportSpecifyRole returns the SupportSpecifyRole field value if set, zero value otherwise.
func (o *BackupMethodOption) GetSupportSpecifyRole() []BackupSpecifyRoleOption {
	if o == nil || o.SupportSpecifyRole == nil {
		var ret []BackupSpecifyRoleOption
		return ret
	}
	return o.SupportSpecifyRole
}

// GetSupportSpecifyRoleOk returns a tuple with the SupportSpecifyRole field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BackupMethodOption) GetSupportSpecifyRoleOk() (*[]BackupSpecifyRoleOption, bool) {
	if o == nil || o.SupportSpecifyRole == nil {
		return nil, false
	}
	return &o.SupportSpecifyRole, true
}

// HasSupportSpecifyRole returns a boolean if a field has been set.
func (o *BackupMethodOption) HasSupportSpecifyRole() bool {
	return o != nil && o.SupportSpecifyRole != nil
}

// SetSupportSpecifyRole gets a reference to the given []BackupSpecifyRoleOption and assigns it to the SupportSpecifyRole field.
func (o *BackupMethodOption) SetSupportSpecifyRole(v []BackupSpecifyRoleOption) {
	o.SupportSpecifyRole = v
}

// GetRestoreOption returns the RestoreOption field value if set, zero value otherwise.
func (o *BackupMethodOption) GetRestoreOption() BackupMethodOptionRestoreOption {
	if o == nil || o.RestoreOption == nil {
		var ret BackupMethodOptionRestoreOption
		return ret
	}
	return *o.RestoreOption
}

// GetRestoreOptionOk returns a tuple with the RestoreOption field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BackupMethodOption) GetRestoreOptionOk() (*BackupMethodOptionRestoreOption, bool) {
	if o == nil || o.RestoreOption == nil {
		return nil, false
	}
	return o.RestoreOption, true
}

// HasRestoreOption returns a boolean if a field has been set.
func (o *BackupMethodOption) HasRestoreOption() bool {
	return o != nil && o.RestoreOption != nil
}

// SetRestoreOption gets a reference to the given BackupMethodOptionRestoreOption and assigns it to the RestoreOption field.
func (o *BackupMethodOption) SetRestoreOption(v BackupMethodOptionRestoreOption) {
	o.RestoreOption = &v
}

// GetNotSupportedModes returns the NotSupportedModes field value if set, zero value otherwise.
func (o *BackupMethodOption) GetNotSupportedModes() []string {
	if o == nil || o.NotSupportedModes == nil {
		var ret []string
		return ret
	}
	return o.NotSupportedModes
}

// GetNotSupportedModesOk returns a tuple with the NotSupportedModes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BackupMethodOption) GetNotSupportedModesOk() (*[]string, bool) {
	if o == nil || o.NotSupportedModes == nil {
		return nil, false
	}
	return &o.NotSupportedModes, true
}

// HasNotSupportedModes returns a boolean if a field has been set.
func (o *BackupMethodOption) HasNotSupportedModes() bool {
	return o != nil && o.NotSupportedModes != nil
}

// SetNotSupportedModes gets a reference to the given []string and assigns it to the NotSupportedModes field.
func (o *BackupMethodOption) SetNotSupportedModes(v []string) {
	o.NotSupportedModes = v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *BackupMethodOption) GetDescription() LocalizedDescription {
	if o == nil || o.Description == nil {
		var ret LocalizedDescription
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BackupMethodOption) GetDescriptionOk() (*LocalizedDescription, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *BackupMethodOption) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given LocalizedDescription and assigns it to the Description field.
func (o *BackupMethodOption) SetDescription(v LocalizedDescription) {
	o.Description = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o BackupMethodOption) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["name"] = o.Name
	if o.CompatibleMethod != nil {
		toSerialize["compatibleMethod"] = o.CompatibleMethod
	}
	if o.RealBackupPath != nil {
		toSerialize["realBackupPath"] = o.RealBackupPath
	}
	if o.SupportSpecifyRole != nil {
		toSerialize["supportSpecifyRole"] = o.SupportSpecifyRole
	}
	if o.RestoreOption != nil {
		toSerialize["restoreOption"] = o.RestoreOption
	}
	if o.NotSupportedModes != nil {
		toSerialize["notSupportedModes"] = o.NotSupportedModes
	}
	if o.Description != nil {
		toSerialize["description"] = o.Description
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *BackupMethodOption) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Name               *string                          `json:"name"`
		CompatibleMethod   *string                          `json:"compatibleMethod,omitempty"`
		RealBackupPath     *string                          `json:"realBackupPath,omitempty"`
		SupportSpecifyRole []BackupSpecifyRoleOption        `json:"supportSpecifyRole,omitempty"`
		RestoreOption      *BackupMethodOptionRestoreOption `json:"restoreOption,omitempty"`
		NotSupportedModes  []string                         `json:"notSupportedModes,omitempty"`
		Description        *LocalizedDescription            `json:"description,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"name", "compatibleMethod", "realBackupPath", "supportSpecifyRole", "restoreOption", "notSupportedModes", "description"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Name = *all.Name
	o.CompatibleMethod = all.CompatibleMethod
	o.RealBackupPath = all.RealBackupPath
	o.SupportSpecifyRole = all.SupportSpecifyRole
	if all.RestoreOption != nil && all.RestoreOption.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.RestoreOption = all.RestoreOption
	o.NotSupportedModes = all.NotSupportedModes
	if all.Description != nil && all.Description.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Description = all.Description

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
