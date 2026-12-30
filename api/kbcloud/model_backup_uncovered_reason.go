// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type BackupUncoveredReason string

// List of BackupUncoveredReason.
const (
	BackupUncoveredReasonNoBackupPolicy       BackupUncoveredReason = "NO_BACKUP_POLICY"
	BackupUncoveredReasonCredentialError      BackupUncoveredReason = "CREDENTIAL_ERROR"
	BackupUncoveredReasonCapacityInsufficient BackupUncoveredReason = "CAPACITY_INSUFFICIENT"
	BackupUncoveredReasonBackupFailed         BackupUncoveredReason = "BACKUP_FAILED"
	BackupUncoveredReasonBackupExpired        BackupUncoveredReason = "BACKUP_EXPIRED"
)

var allowedBackupUncoveredReasonEnumValues = []BackupUncoveredReason{
	BackupUncoveredReasonNoBackupPolicy,
	BackupUncoveredReasonCredentialError,
	BackupUncoveredReasonCapacityInsufficient,
	BackupUncoveredReasonBackupFailed,
	BackupUncoveredReasonBackupExpired,
}

// GetAllowedValues returns the list of possible values.
func (v *BackupUncoveredReason) GetAllowedValues() []BackupUncoveredReason {
	return allowedBackupUncoveredReasonEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *BackupUncoveredReason) UnmarshalJSON(src []byte) error {
	var value string
	err := common.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = BackupUncoveredReason(value)
	return nil
}

// NewBackupUncoveredReasonFromValue returns a pointer to a valid BackupUncoveredReason
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewBackupUncoveredReasonFromValue(v string) (*BackupUncoveredReason, error) {
	ev := BackupUncoveredReason(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for BackupUncoveredReason: valid values are %v", v, allowedBackupUncoveredReasonEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v BackupUncoveredReason) IsValid() bool {
	for _, existing := range allowedBackupUncoveredReasonEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to BackupUncoveredReason value.
func (v BackupUncoveredReason) Ptr() *BackupUncoveredReason {
	return &v
}
