// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"
	"time"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// BackupRepoCapacityPoint Bucket usage and cluster capacity at a given time.
type BackupRepoCapacityPoint struct {
	// Time of the sample.
	Time time.Time `json:"time"`
	// Total size of objects in the bucket in bytes.
	UsedSize string `json:"usedSize"`
	// MinIO cluster usable capacity in bytes.
	TotalCapacity string `json:"totalCapacity"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewBackupRepoCapacityPoint instantiates a new BackupRepoCapacityPoint object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewBackupRepoCapacityPoint(time time.Time, usedSize string, totalCapacity string) *BackupRepoCapacityPoint {
	this := BackupRepoCapacityPoint{}
	this.Time = time
	this.UsedSize = usedSize
	this.TotalCapacity = totalCapacity
	return &this
}

// NewBackupRepoCapacityPointWithDefaults instantiates a new BackupRepoCapacityPoint object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewBackupRepoCapacityPointWithDefaults() *BackupRepoCapacityPoint {
	this := BackupRepoCapacityPoint{}
	return &this
}

// GetTime returns the Time field value.
func (o *BackupRepoCapacityPoint) GetTime() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.Time
}

// GetTimeOk returns a tuple with the Time field value
// and a boolean to check if the value has been set.
func (o *BackupRepoCapacityPoint) GetTimeOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Time, true
}

// SetTime sets field value.
func (o *BackupRepoCapacityPoint) SetTime(v time.Time) {
	o.Time = v
}

// GetUsedSize returns the UsedSize field value.
func (o *BackupRepoCapacityPoint) GetUsedSize() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.UsedSize
}

// GetUsedSizeOk returns a tuple with the UsedSize field value
// and a boolean to check if the value has been set.
func (o *BackupRepoCapacityPoint) GetUsedSizeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.UsedSize, true
}

// SetUsedSize sets field value.
func (o *BackupRepoCapacityPoint) SetUsedSize(v string) {
	o.UsedSize = v
}

// GetTotalCapacity returns the TotalCapacity field value.
func (o *BackupRepoCapacityPoint) GetTotalCapacity() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.TotalCapacity
}

// GetTotalCapacityOk returns a tuple with the TotalCapacity field value
// and a boolean to check if the value has been set.
func (o *BackupRepoCapacityPoint) GetTotalCapacityOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.TotalCapacity, true
}

// SetTotalCapacity sets field value.
func (o *BackupRepoCapacityPoint) SetTotalCapacity(v string) {
	o.TotalCapacity = v
}

// MarshalJSON serializes the struct using spec logic.
func (o BackupRepoCapacityPoint) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.Time.Nanosecond() == 0 {
		toSerialize["time"] = o.Time.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["time"] = o.Time.Format("2006-01-02T15:04:05.000Z07:00")
	}
	toSerialize["usedSize"] = o.UsedSize
	toSerialize["totalCapacity"] = o.TotalCapacity

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *BackupRepoCapacityPoint) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Time          *time.Time `json:"time"`
		UsedSize      *string    `json:"usedSize"`
		TotalCapacity *string    `json:"totalCapacity"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.Time == nil {
		return fmt.Errorf("required field time missing")
	}
	if all.UsedSize == nil {
		return fmt.Errorf("required field usedSize missing")
	}
	if all.TotalCapacity == nil {
		return fmt.Errorf("required field totalCapacity missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"time", "usedSize", "totalCapacity"})
	} else {
		return err
	}
	o.Time = *all.Time
	o.UsedSize = *all.UsedSize
	o.TotalCapacity = *all.TotalCapacity

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
