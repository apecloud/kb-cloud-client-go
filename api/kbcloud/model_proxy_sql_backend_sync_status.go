// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type ProxySQLBackendSyncStatus string

// List of ProxySQLBackendSyncStatus.
const (
	ProxySQLBackendSyncStatusSynced    ProxySQLBackendSyncStatus = "Synced"
	ProxySQLBackendSyncStatusOutOfSync ProxySQLBackendSyncStatus = "OutOfSync"
	ProxySQLBackendSyncStatusUnknown   ProxySQLBackendSyncStatus = "Unknown"
)

var allowedProxySQLBackendSyncStatusEnumValues = []ProxySQLBackendSyncStatus{
	ProxySQLBackendSyncStatusSynced,
	ProxySQLBackendSyncStatusOutOfSync,
	ProxySQLBackendSyncStatusUnknown,
}

// GetAllowedValues returns the list of possible values.
func (v *ProxySQLBackendSyncStatus) GetAllowedValues() []ProxySQLBackendSyncStatus {
	return allowedProxySQLBackendSyncStatusEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ProxySQLBackendSyncStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := common.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ProxySQLBackendSyncStatus(value)
	return nil
}

// NewProxySQLBackendSyncStatusFromValue returns a pointer to a valid ProxySQLBackendSyncStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewProxySQLBackendSyncStatusFromValue(v string) (*ProxySQLBackendSyncStatus, error) {
	ev := ProxySQLBackendSyncStatus(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ProxySQLBackendSyncStatus: valid values are %v", v, allowedProxySQLBackendSyncStatusEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ProxySQLBackendSyncStatus) IsValid() bool {
	for _, existing := range allowedProxySQLBackendSyncStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ProxySQLBackendSyncStatus value.
func (v ProxySQLBackendSyncStatus) Ptr() *ProxySQLBackendSyncStatus {
	return &v
}
