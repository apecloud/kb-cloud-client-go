// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"
	"time"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type AdlRestoreCreate struct {
	// Unique within the organization. Creating a KB cluster with this name during the restore prevents binding.
	TargetClusterName string         `json:"targetClusterName"`
	RestoreType       AdlRestoreType `json:"RestoreType"`
	BackupSetRef      *string        `json:"BackupSetRef,omitempty"`
	TargetTime        *time.Time     `json:"TargetTime,omitempty"`
	TargetLsn         *string        `json:"TargetLSN,omitempty"`
	TargetTimeline    *int32         `json:"TargetTimeline,omitempty"`
	Inclusive         *bool          `json:"Inclusive,omitempty"`
	Databases         *string        `json:"Databases,omitempty"`
	Tables            *string        `json:"Tables,omitempty"`
	DropExisting      *bool          `json:"DropExisting,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewAdlRestoreCreate instantiates a new AdlRestoreCreate object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAdlRestoreCreate(targetClusterName string, restoreType AdlRestoreType) *AdlRestoreCreate {
	this := AdlRestoreCreate{}
	this.TargetClusterName = targetClusterName
	this.RestoreType = restoreType
	return &this
}

// NewAdlRestoreCreateWithDefaults instantiates a new AdlRestoreCreate object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAdlRestoreCreateWithDefaults() *AdlRestoreCreate {
	this := AdlRestoreCreate{}
	return &this
}

// GetTargetClusterName returns the TargetClusterName field value.
func (o *AdlRestoreCreate) GetTargetClusterName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.TargetClusterName
}

// GetTargetClusterNameOk returns a tuple with the TargetClusterName field value
// and a boolean to check if the value has been set.
func (o *AdlRestoreCreate) GetTargetClusterNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.TargetClusterName, true
}

// SetTargetClusterName sets field value.
func (o *AdlRestoreCreate) SetTargetClusterName(v string) {
	o.TargetClusterName = v
}

// GetRestoreType returns the RestoreType field value.
func (o *AdlRestoreCreate) GetRestoreType() AdlRestoreType {
	if o == nil {
		var ret AdlRestoreType
		return ret
	}
	return o.RestoreType
}

// GetRestoreTypeOk returns a tuple with the RestoreType field value
// and a boolean to check if the value has been set.
func (o *AdlRestoreCreate) GetRestoreTypeOk() (*AdlRestoreType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RestoreType, true
}

// SetRestoreType sets field value.
func (o *AdlRestoreCreate) SetRestoreType(v AdlRestoreType) {
	o.RestoreType = v
}

// GetBackupSetRef returns the BackupSetRef field value if set, zero value otherwise.
func (o *AdlRestoreCreate) GetBackupSetRef() string {
	if o == nil || o.BackupSetRef == nil {
		var ret string
		return ret
	}
	return *o.BackupSetRef
}

// GetBackupSetRefOk returns a tuple with the BackupSetRef field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AdlRestoreCreate) GetBackupSetRefOk() (*string, bool) {
	if o == nil || o.BackupSetRef == nil {
		return nil, false
	}
	return o.BackupSetRef, true
}

// HasBackupSetRef returns a boolean if a field has been set.
func (o *AdlRestoreCreate) HasBackupSetRef() bool {
	return o != nil && o.BackupSetRef != nil
}

// SetBackupSetRef gets a reference to the given string and assigns it to the BackupSetRef field.
func (o *AdlRestoreCreate) SetBackupSetRef(v string) {
	o.BackupSetRef = &v
}

// GetTargetTime returns the TargetTime field value if set, zero value otherwise.
func (o *AdlRestoreCreate) GetTargetTime() time.Time {
	if o == nil || o.TargetTime == nil {
		var ret time.Time
		return ret
	}
	return *o.TargetTime
}

// GetTargetTimeOk returns a tuple with the TargetTime field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AdlRestoreCreate) GetTargetTimeOk() (*time.Time, bool) {
	if o == nil || o.TargetTime == nil {
		return nil, false
	}
	return o.TargetTime, true
}

// HasTargetTime returns a boolean if a field has been set.
func (o *AdlRestoreCreate) HasTargetTime() bool {
	return o != nil && o.TargetTime != nil
}

// SetTargetTime gets a reference to the given time.Time and assigns it to the TargetTime field.
func (o *AdlRestoreCreate) SetTargetTime(v time.Time) {
	o.TargetTime = &v
}

// GetTargetLsn returns the TargetLsn field value if set, zero value otherwise.
func (o *AdlRestoreCreate) GetTargetLsn() string {
	if o == nil || o.TargetLsn == nil {
		var ret string
		return ret
	}
	return *o.TargetLsn
}

// GetTargetLsnOk returns a tuple with the TargetLsn field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AdlRestoreCreate) GetTargetLsnOk() (*string, bool) {
	if o == nil || o.TargetLsn == nil {
		return nil, false
	}
	return o.TargetLsn, true
}

// HasTargetLsn returns a boolean if a field has been set.
func (o *AdlRestoreCreate) HasTargetLsn() bool {
	return o != nil && o.TargetLsn != nil
}

// SetTargetLsn gets a reference to the given string and assigns it to the TargetLsn field.
func (o *AdlRestoreCreate) SetTargetLsn(v string) {
	o.TargetLsn = &v
}

// GetTargetTimeline returns the TargetTimeline field value if set, zero value otherwise.
func (o *AdlRestoreCreate) GetTargetTimeline() int32 {
	if o == nil || o.TargetTimeline == nil {
		var ret int32
		return ret
	}
	return *o.TargetTimeline
}

// GetTargetTimelineOk returns a tuple with the TargetTimeline field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AdlRestoreCreate) GetTargetTimelineOk() (*int32, bool) {
	if o == nil || o.TargetTimeline == nil {
		return nil, false
	}
	return o.TargetTimeline, true
}

// HasTargetTimeline returns a boolean if a field has been set.
func (o *AdlRestoreCreate) HasTargetTimeline() bool {
	return o != nil && o.TargetTimeline != nil
}

// SetTargetTimeline gets a reference to the given int32 and assigns it to the TargetTimeline field.
func (o *AdlRestoreCreate) SetTargetTimeline(v int32) {
	o.TargetTimeline = &v
}

// GetInclusive returns the Inclusive field value if set, zero value otherwise.
func (o *AdlRestoreCreate) GetInclusive() bool {
	if o == nil || o.Inclusive == nil {
		var ret bool
		return ret
	}
	return *o.Inclusive
}

// GetInclusiveOk returns a tuple with the Inclusive field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AdlRestoreCreate) GetInclusiveOk() (*bool, bool) {
	if o == nil || o.Inclusive == nil {
		return nil, false
	}
	return o.Inclusive, true
}

// HasInclusive returns a boolean if a field has been set.
func (o *AdlRestoreCreate) HasInclusive() bool {
	return o != nil && o.Inclusive != nil
}

// SetInclusive gets a reference to the given bool and assigns it to the Inclusive field.
func (o *AdlRestoreCreate) SetInclusive(v bool) {
	o.Inclusive = &v
}

// GetDatabases returns the Databases field value if set, zero value otherwise.
func (o *AdlRestoreCreate) GetDatabases() string {
	if o == nil || o.Databases == nil {
		var ret string
		return ret
	}
	return *o.Databases
}

// GetDatabasesOk returns a tuple with the Databases field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AdlRestoreCreate) GetDatabasesOk() (*string, bool) {
	if o == nil || o.Databases == nil {
		return nil, false
	}
	return o.Databases, true
}

// HasDatabases returns a boolean if a field has been set.
func (o *AdlRestoreCreate) HasDatabases() bool {
	return o != nil && o.Databases != nil
}

// SetDatabases gets a reference to the given string and assigns it to the Databases field.
func (o *AdlRestoreCreate) SetDatabases(v string) {
	o.Databases = &v
}

// GetTables returns the Tables field value if set, zero value otherwise.
func (o *AdlRestoreCreate) GetTables() string {
	if o == nil || o.Tables == nil {
		var ret string
		return ret
	}
	return *o.Tables
}

// GetTablesOk returns a tuple with the Tables field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AdlRestoreCreate) GetTablesOk() (*string, bool) {
	if o == nil || o.Tables == nil {
		return nil, false
	}
	return o.Tables, true
}

// HasTables returns a boolean if a field has been set.
func (o *AdlRestoreCreate) HasTables() bool {
	return o != nil && o.Tables != nil
}

// SetTables gets a reference to the given string and assigns it to the Tables field.
func (o *AdlRestoreCreate) SetTables(v string) {
	o.Tables = &v
}

// GetDropExisting returns the DropExisting field value if set, zero value otherwise.
func (o *AdlRestoreCreate) GetDropExisting() bool {
	if o == nil || o.DropExisting == nil {
		var ret bool
		return ret
	}
	return *o.DropExisting
}

// GetDropExistingOk returns a tuple with the DropExisting field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AdlRestoreCreate) GetDropExistingOk() (*bool, bool) {
	if o == nil || o.DropExisting == nil {
		return nil, false
	}
	return o.DropExisting, true
}

// HasDropExisting returns a boolean if a field has been set.
func (o *AdlRestoreCreate) HasDropExisting() bool {
	return o != nil && o.DropExisting != nil
}

// SetDropExisting gets a reference to the given bool and assigns it to the DropExisting field.
func (o *AdlRestoreCreate) SetDropExisting(v bool) {
	o.DropExisting = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o AdlRestoreCreate) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["targetClusterName"] = o.TargetClusterName
	toSerialize["RestoreType"] = o.RestoreType
	if o.BackupSetRef != nil {
		toSerialize["BackupSetRef"] = o.BackupSetRef
	}
	if o.TargetTime != nil {
		if o.TargetTime.Nanosecond() == 0 {
			toSerialize["TargetTime"] = o.TargetTime.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["TargetTime"] = o.TargetTime.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.TargetLsn != nil {
		toSerialize["TargetLSN"] = o.TargetLsn
	}
	if o.TargetTimeline != nil {
		toSerialize["TargetTimeline"] = o.TargetTimeline
	}
	if o.Inclusive != nil {
		toSerialize["Inclusive"] = o.Inclusive
	}
	if o.Databases != nil {
		toSerialize["Databases"] = o.Databases
	}
	if o.Tables != nil {
		toSerialize["Tables"] = o.Tables
	}
	if o.DropExisting != nil {
		toSerialize["DropExisting"] = o.DropExisting
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AdlRestoreCreate) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		TargetClusterName *string         `json:"targetClusterName"`
		RestoreType       *AdlRestoreType `json:"RestoreType"`
		BackupSetRef      *string         `json:"BackupSetRef,omitempty"`
		TargetTime        *time.Time      `json:"TargetTime,omitempty"`
		TargetLsn         *string         `json:"TargetLSN,omitempty"`
		TargetTimeline    *int32          `json:"TargetTimeline,omitempty"`
		Inclusive         *bool           `json:"Inclusive,omitempty"`
		Databases         *string         `json:"Databases,omitempty"`
		Tables            *string         `json:"Tables,omitempty"`
		DropExisting      *bool           `json:"DropExisting,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.TargetClusterName == nil {
		return fmt.Errorf("required field targetClusterName missing")
	}
	if all.RestoreType == nil {
		return fmt.Errorf("required field RestoreType missing")
	}

	hasInvalidField := false
	o.TargetClusterName = *all.TargetClusterName
	if !all.RestoreType.IsValid() {
		hasInvalidField = true
	} else {
		o.RestoreType = *all.RestoreType
	}
	o.BackupSetRef = all.BackupSetRef
	o.TargetTime = all.TargetTime
	o.TargetLsn = all.TargetLsn
	o.TargetTimeline = all.TargetTimeline
	o.Inclusive = all.Inclusive
	o.Databases = all.Databases
	o.Tables = all.Tables
	o.DropExisting = all.DropExisting

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
