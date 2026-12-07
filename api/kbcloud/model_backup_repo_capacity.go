// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import "github.com/apecloud/kb-cloud-client-go/api/common"

// BackupRepoCapacity Current and historical MinIO bucket object usage and cluster usable capacity in bytes.
type BackupRepoCapacity struct {
	// Current bucket object size in bytes, omitted when unavailable.
	UsedSize *string `json:"usedSize,omitempty"`
	// Current MinIO cluster usable capacity in bytes, omitted when unavailable.
	TotalCapacity *string `json:"totalCapacity,omitempty"`
	// Availability of historical backup repository capacity samples.
	HistoryStatus *BackupRepoCapacityHistoryStatus `json:"historyStatus,omitempty"`
	// Matching bucket and cluster samples; missing timestamps are omitted.
	History []BackupRepoCapacityPoint `json:"history,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewBackupRepoCapacity instantiates a new BackupRepoCapacity object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewBackupRepoCapacity() *BackupRepoCapacity {
	this := BackupRepoCapacity{}
	return &this
}

// NewBackupRepoCapacityWithDefaults instantiates a new BackupRepoCapacity object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewBackupRepoCapacityWithDefaults() *BackupRepoCapacity {
	this := BackupRepoCapacity{}
	return &this
}

// GetUsedSize returns the UsedSize field value if set, zero value otherwise.
func (o *BackupRepoCapacity) GetUsedSize() string {
	if o == nil || o.UsedSize == nil {
		var ret string
		return ret
	}
	return *o.UsedSize
}

// GetUsedSizeOk returns a tuple with the UsedSize field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BackupRepoCapacity) GetUsedSizeOk() (*string, bool) {
	if o == nil || o.UsedSize == nil {
		return nil, false
	}
	return o.UsedSize, true
}

// HasUsedSize returns a boolean if a field has been set.
func (o *BackupRepoCapacity) HasUsedSize() bool {
	return o != nil && o.UsedSize != nil
}

// SetUsedSize gets a reference to the given string and assigns it to the UsedSize field.
func (o *BackupRepoCapacity) SetUsedSize(v string) {
	o.UsedSize = &v
}

// GetTotalCapacity returns the TotalCapacity field value if set, zero value otherwise.
func (o *BackupRepoCapacity) GetTotalCapacity() string {
	if o == nil || o.TotalCapacity == nil {
		var ret string
		return ret
	}
	return *o.TotalCapacity
}

// GetTotalCapacityOk returns a tuple with the TotalCapacity field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BackupRepoCapacity) GetTotalCapacityOk() (*string, bool) {
	if o == nil || o.TotalCapacity == nil {
		return nil, false
	}
	return o.TotalCapacity, true
}

// HasTotalCapacity returns a boolean if a field has been set.
func (o *BackupRepoCapacity) HasTotalCapacity() bool {
	return o != nil && o.TotalCapacity != nil
}

// SetTotalCapacity gets a reference to the given string and assigns it to the TotalCapacity field.
func (o *BackupRepoCapacity) SetTotalCapacity(v string) {
	o.TotalCapacity = &v
}

// GetHistoryStatus returns the HistoryStatus field value if set, zero value otherwise.
func (o *BackupRepoCapacity) GetHistoryStatus() BackupRepoCapacityHistoryStatus {
	if o == nil || o.HistoryStatus == nil {
		var ret BackupRepoCapacityHistoryStatus
		return ret
	}
	return *o.HistoryStatus
}

// GetHistoryStatusOk returns a tuple with the HistoryStatus field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BackupRepoCapacity) GetHistoryStatusOk() (*BackupRepoCapacityHistoryStatus, bool) {
	if o == nil || o.HistoryStatus == nil {
		return nil, false
	}
	return o.HistoryStatus, true
}

// HasHistoryStatus returns a boolean if a field has been set.
func (o *BackupRepoCapacity) HasHistoryStatus() bool {
	return o != nil && o.HistoryStatus != nil
}

// SetHistoryStatus gets a reference to the given BackupRepoCapacityHistoryStatus and assigns it to the HistoryStatus field.
func (o *BackupRepoCapacity) SetHistoryStatus(v BackupRepoCapacityHistoryStatus) {
	o.HistoryStatus = &v
}

// GetHistory returns the History field value if set, zero value otherwise.
func (o *BackupRepoCapacity) GetHistory() []BackupRepoCapacityPoint {
	if o == nil || o.History == nil {
		var ret []BackupRepoCapacityPoint
		return ret
	}
	return o.History
}

// GetHistoryOk returns a tuple with the History field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BackupRepoCapacity) GetHistoryOk() (*[]BackupRepoCapacityPoint, bool) {
	if o == nil || o.History == nil {
		return nil, false
	}
	return &o.History, true
}

// HasHistory returns a boolean if a field has been set.
func (o *BackupRepoCapacity) HasHistory() bool {
	return o != nil && o.History != nil
}

// SetHistory gets a reference to the given []BackupRepoCapacityPoint and assigns it to the History field.
func (o *BackupRepoCapacity) SetHistory(v []BackupRepoCapacityPoint) {
	o.History = v
}

// MarshalJSON serializes the struct using spec logic.
func (o BackupRepoCapacity) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.UsedSize != nil {
		toSerialize["usedSize"] = o.UsedSize
	}
	if o.TotalCapacity != nil {
		toSerialize["totalCapacity"] = o.TotalCapacity
	}
	if o.HistoryStatus != nil {
		toSerialize["historyStatus"] = o.HistoryStatus
	}
	if o.History != nil {
		toSerialize["history"] = o.History
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *BackupRepoCapacity) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		UsedSize      *string                          `json:"usedSize,omitempty"`
		TotalCapacity *string                          `json:"totalCapacity,omitempty"`
		HistoryStatus *BackupRepoCapacityHistoryStatus `json:"historyStatus,omitempty"`
		History       []BackupRepoCapacityPoint        `json:"history,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"usedSize", "totalCapacity", "historyStatus", "history"})
	} else {
		return err
	}

	hasInvalidField := false
	o.UsedSize = all.UsedSize
	o.TotalCapacity = all.TotalCapacity
	if all.HistoryStatus != nil && !all.HistoryStatus.IsValid() {
		hasInvalidField = true
	} else {
		o.HistoryStatus = all.HistoryStatus
	}
	o.History = all.History

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
