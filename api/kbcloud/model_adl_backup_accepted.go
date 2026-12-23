// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type AdlBackupAccepted struct {
	BackupId string `json:"BackupId"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAdlBackupAccepted instantiates a new AdlBackupAccepted object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAdlBackupAccepted(backupId string) *AdlBackupAccepted {
	this := AdlBackupAccepted{}
	this.BackupId = backupId
	return &this
}

// NewAdlBackupAcceptedWithDefaults instantiates a new AdlBackupAccepted object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAdlBackupAcceptedWithDefaults() *AdlBackupAccepted {
	this := AdlBackupAccepted{}
	return &this
}

// GetBackupId returns the BackupId field value.
func (o *AdlBackupAccepted) GetBackupId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.BackupId
}

// GetBackupIdOk returns a tuple with the BackupId field value
// and a boolean to check if the value has been set.
func (o *AdlBackupAccepted) GetBackupIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.BackupId, true
}

// SetBackupId sets field value.
func (o *AdlBackupAccepted) SetBackupId(v string) {
	o.BackupId = v
}

// MarshalJSON serializes the struct using spec logic.
func (o AdlBackupAccepted) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["BackupId"] = o.BackupId

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AdlBackupAccepted) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		BackupId *string `json:"BackupId"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.BackupId == nil {
		return fmt.Errorf("required field BackupId missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"BackupId"})
	} else {
		return err
	}
	o.BackupId = *all.BackupId

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
