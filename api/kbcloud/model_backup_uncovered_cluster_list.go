// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type BackupUncoveredClusterList struct {
	Items []BackupUncoveredCluster `json:"items"`
	// Pagination information
	Pagination PaginationResult `json:"pagination"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewBackupUncoveredClusterList instantiates a new BackupUncoveredClusterList object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewBackupUncoveredClusterList(items []BackupUncoveredCluster, pagination PaginationResult) *BackupUncoveredClusterList {
	this := BackupUncoveredClusterList{}
	this.Items = items
	this.Pagination = pagination
	return &this
}

// NewBackupUncoveredClusterListWithDefaults instantiates a new BackupUncoveredClusterList object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewBackupUncoveredClusterListWithDefaults() *BackupUncoveredClusterList {
	this := BackupUncoveredClusterList{}
	return &this
}

// GetItems returns the Items field value.
func (o *BackupUncoveredClusterList) GetItems() []BackupUncoveredCluster {
	if o == nil {
		var ret []BackupUncoveredCluster
		return ret
	}
	return o.Items
}

// GetItemsOk returns a tuple with the Items field value
// and a boolean to check if the value has been set.
func (o *BackupUncoveredClusterList) GetItemsOk() (*[]BackupUncoveredCluster, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Items, true
}

// SetItems sets field value.
func (o *BackupUncoveredClusterList) SetItems(v []BackupUncoveredCluster) {
	o.Items = v
}

// GetPagination returns the Pagination field value.
func (o *BackupUncoveredClusterList) GetPagination() PaginationResult {
	if o == nil {
		var ret PaginationResult
		return ret
	}
	return o.Pagination
}

// GetPaginationOk returns a tuple with the Pagination field value
// and a boolean to check if the value has been set.
func (o *BackupUncoveredClusterList) GetPaginationOk() (*PaginationResult, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Pagination, true
}

// SetPagination sets field value.
func (o *BackupUncoveredClusterList) SetPagination(v PaginationResult) {
	o.Pagination = v
}

// MarshalJSON serializes the struct using spec logic.
func (o BackupUncoveredClusterList) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["items"] = o.Items
	toSerialize["pagination"] = o.Pagination

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *BackupUncoveredClusterList) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Items      *[]BackupUncoveredCluster `json:"items"`
		Pagination *PaginationResult         `json:"pagination"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.Items == nil {
		return fmt.Errorf("required field items missing")
	}
	if all.Pagination == nil {
		return fmt.Errorf("required field pagination missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"items", "pagination"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Items = *all.Items
	if all.Pagination.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Pagination = *all.Pagination

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
