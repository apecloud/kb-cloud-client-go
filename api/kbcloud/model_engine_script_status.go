// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// EngineScriptStatus New versions must be published before selection. Only new or withdrawn versions can be deleted.
type EngineScriptStatus string

// List of EngineScriptStatus.
const (
	EngineScriptStatusNew       EngineScriptStatus = "New"
	EngineScriptStatusPublished EngineScriptStatus = "Published"
	EngineScriptStatusWithdrawn EngineScriptStatus = "Withdrawn"
)

var allowedEngineScriptStatusEnumValues = []EngineScriptStatus{
	EngineScriptStatusNew,
	EngineScriptStatusPublished,
	EngineScriptStatusWithdrawn,
}

// GetAllowedValues returns the list of possible values.
func (v *EngineScriptStatus) GetAllowedValues() []EngineScriptStatus {
	return allowedEngineScriptStatusEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *EngineScriptStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := common.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = EngineScriptStatus(value)
	return nil
}

// NewEngineScriptStatusFromValue returns a pointer to a valid EngineScriptStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewEngineScriptStatusFromValue(v string) (*EngineScriptStatus, error) {
	ev := EngineScriptStatus(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for EngineScriptStatus: valid values are %v", v, allowedEngineScriptStatusEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v EngineScriptStatus) IsValid() bool {
	for _, existing := range allowedEngineScriptStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to EngineScriptStatus value.
func (v EngineScriptStatus) Ptr() *EngineScriptStatus {
	return &v
}
