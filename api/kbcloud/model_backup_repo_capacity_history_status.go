// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// BackupRepoCapacityHistoryStatus Availability of historical backup repository capacity samples.
type BackupRepoCapacityHistoryStatus string

// List of BackupRepoCapacityHistoryStatus.
const (
	BackupRepoCapacityHistoryStatusAvailable   BackupRepoCapacityHistoryStatus = "available"
	BackupRepoCapacityHistoryStatusNoData      BackupRepoCapacityHistoryStatus = "no_data"
	BackupRepoCapacityHistoryStatusUnavailable BackupRepoCapacityHistoryStatus = "unavailable"
)

var allowedBackupRepoCapacityHistoryStatusEnumValues = []BackupRepoCapacityHistoryStatus{
	BackupRepoCapacityHistoryStatusAvailable,
	BackupRepoCapacityHistoryStatusNoData,
	BackupRepoCapacityHistoryStatusUnavailable,
}

// GetAllowedValues returns the list of possible values.
func (v *BackupRepoCapacityHistoryStatus) GetAllowedValues() []BackupRepoCapacityHistoryStatus {
	return allowedBackupRepoCapacityHistoryStatusEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *BackupRepoCapacityHistoryStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := common.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = BackupRepoCapacityHistoryStatus(value)
	return nil
}

// NewBackupRepoCapacityHistoryStatusFromValue returns a pointer to a valid BackupRepoCapacityHistoryStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewBackupRepoCapacityHistoryStatusFromValue(v string) (*BackupRepoCapacityHistoryStatus, error) {
	ev := BackupRepoCapacityHistoryStatus(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for BackupRepoCapacityHistoryStatus: valid values are %v", v, allowedBackupRepoCapacityHistoryStatusEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v BackupRepoCapacityHistoryStatus) IsValid() bool {
	for _, existing := range allowedBackupRepoCapacityHistoryStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to BackupRepoCapacityHistoryStatus value.
func (v BackupRepoCapacityHistoryStatus) Ptr() *BackupRepoCapacityHistoryStatus {
	return &v
}
