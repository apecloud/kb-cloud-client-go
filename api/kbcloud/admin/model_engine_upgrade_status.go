// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package admin

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// EngineUpgradeStatus status of one engine in a batch upgrade operation
type EngineUpgradeStatus string

// List of EngineUpgradeStatus.
const (
	EngineUpgradeStatusUpgrading EngineUpgradeStatus = "Upgrading"
	EngineUpgradeStatusFailed    EngineUpgradeStatus = "Failed"
)

var allowedEngineUpgradeStatusEnumValues = []EngineUpgradeStatus{
	EngineUpgradeStatusUpgrading,
	EngineUpgradeStatusFailed,
}

// GetAllowedValues returns the list of possible values.
func (v *EngineUpgradeStatus) GetAllowedValues() []EngineUpgradeStatus {
	return allowedEngineUpgradeStatusEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *EngineUpgradeStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := common.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = EngineUpgradeStatus(value)
	return nil
}

// NewEngineUpgradeStatusFromValue returns a pointer to a valid EngineUpgradeStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewEngineUpgradeStatusFromValue(v string) (*EngineUpgradeStatus, error) {
	ev := EngineUpgradeStatus(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for EngineUpgradeStatus: valid values are %v", v, allowedEngineUpgradeStatusEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v EngineUpgradeStatus) IsValid() bool {
	for _, existing := range allowedEngineUpgradeStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to EngineUpgradeStatus value.
func (v EngineUpgradeStatus) Ptr() *EngineUpgradeStatus {
	return &v
}
