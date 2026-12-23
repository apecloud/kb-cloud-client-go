// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import "github.com/apecloud/kb-cloud-client-go/api/common"

type AdlBackupCreate struct {
	BackupName        *string        `json:"BackupName,omitempty"`
	StorageProfileRef *string        `json:"StorageProfileRef,omitempty"`
	BackupType        *AdlBackupType `json:"BackupType,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewAdlBackupCreate instantiates a new AdlBackupCreate object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAdlBackupCreate() *AdlBackupCreate {
	this := AdlBackupCreate{}
	var backupType AdlBackupType = AdlBackupTypeFull
	this.BackupType = &backupType
	return &this
}

// NewAdlBackupCreateWithDefaults instantiates a new AdlBackupCreate object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAdlBackupCreateWithDefaults() *AdlBackupCreate {
	this := AdlBackupCreate{}
	var backupType AdlBackupType = AdlBackupTypeFull
	this.BackupType = &backupType
	return &this
}

// GetBackupName returns the BackupName field value if set, zero value otherwise.
func (o *AdlBackupCreate) GetBackupName() string {
	if o == nil || o.BackupName == nil {
		var ret string
		return ret
	}
	return *o.BackupName
}

// GetBackupNameOk returns a tuple with the BackupName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AdlBackupCreate) GetBackupNameOk() (*string, bool) {
	if o == nil || o.BackupName == nil {
		return nil, false
	}
	return o.BackupName, true
}

// HasBackupName returns a boolean if a field has been set.
func (o *AdlBackupCreate) HasBackupName() bool {
	return o != nil && o.BackupName != nil
}

// SetBackupName gets a reference to the given string and assigns it to the BackupName field.
func (o *AdlBackupCreate) SetBackupName(v string) {
	o.BackupName = &v
}

// GetStorageProfileRef returns the StorageProfileRef field value if set, zero value otherwise.
func (o *AdlBackupCreate) GetStorageProfileRef() string {
	if o == nil || o.StorageProfileRef == nil {
		var ret string
		return ret
	}
	return *o.StorageProfileRef
}

// GetStorageProfileRefOk returns a tuple with the StorageProfileRef field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AdlBackupCreate) GetStorageProfileRefOk() (*string, bool) {
	if o == nil || o.StorageProfileRef == nil {
		return nil, false
	}
	return o.StorageProfileRef, true
}

// HasStorageProfileRef returns a boolean if a field has been set.
func (o *AdlBackupCreate) HasStorageProfileRef() bool {
	return o != nil && o.StorageProfileRef != nil
}

// SetStorageProfileRef gets a reference to the given string and assigns it to the StorageProfileRef field.
func (o *AdlBackupCreate) SetStorageProfileRef(v string) {
	o.StorageProfileRef = &v
}

// GetBackupType returns the BackupType field value if set, zero value otherwise.
func (o *AdlBackupCreate) GetBackupType() AdlBackupType {
	if o == nil || o.BackupType == nil {
		var ret AdlBackupType
		return ret
	}
	return *o.BackupType
}

// GetBackupTypeOk returns a tuple with the BackupType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AdlBackupCreate) GetBackupTypeOk() (*AdlBackupType, bool) {
	if o == nil || o.BackupType == nil {
		return nil, false
	}
	return o.BackupType, true
}

// HasBackupType returns a boolean if a field has been set.
func (o *AdlBackupCreate) HasBackupType() bool {
	return o != nil && o.BackupType != nil
}

// SetBackupType gets a reference to the given AdlBackupType and assigns it to the BackupType field.
func (o *AdlBackupCreate) SetBackupType(v AdlBackupType) {
	o.BackupType = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o AdlBackupCreate) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.BackupName != nil {
		toSerialize["BackupName"] = o.BackupName
	}
	if o.StorageProfileRef != nil {
		toSerialize["StorageProfileRef"] = o.StorageProfileRef
	}
	if o.BackupType != nil {
		toSerialize["BackupType"] = o.BackupType
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AdlBackupCreate) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		BackupName        *string        `json:"BackupName,omitempty"`
		StorageProfileRef *string        `json:"StorageProfileRef,omitempty"`
		BackupType        *AdlBackupType `json:"BackupType,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}

	hasInvalidField := false
	o.BackupName = all.BackupName
	o.StorageProfileRef = all.StorageProfileRef
	if all.BackupType != nil && !all.BackupType.IsValid() {
		hasInvalidField = true
	} else {
		o.BackupType = all.BackupType
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
