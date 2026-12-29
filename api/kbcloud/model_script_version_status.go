// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type ScriptVersionStatus string

// List of ScriptVersionStatus.
const (
	ScriptVersionStatusNew       ScriptVersionStatus = "New"
	ScriptVersionStatusPublished ScriptVersionStatus = "Published"
	ScriptVersionStatusWithdrawn ScriptVersionStatus = "Withdrawn"
)

var allowedScriptVersionStatusEnumValues = []ScriptVersionStatus{
	ScriptVersionStatusNew,
	ScriptVersionStatusPublished,
	ScriptVersionStatusWithdrawn,
}

// GetAllowedValues returns the list of possible values.
func (v *ScriptVersionStatus) GetAllowedValues() []ScriptVersionStatus {
	return allowedScriptVersionStatusEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ScriptVersionStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := common.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ScriptVersionStatus(value)
	return nil
}

// NewScriptVersionStatusFromValue returns a pointer to a valid ScriptVersionStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewScriptVersionStatusFromValue(v string) (*ScriptVersionStatus, error) {
	ev := ScriptVersionStatus(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ScriptVersionStatus: valid values are %v", v, allowedScriptVersionStatusEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ScriptVersionStatus) IsValid() bool {
	for _, existing := range allowedScriptVersionStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ScriptVersionStatus value.
func (v ScriptVersionStatus) Ptr() *ScriptVersionStatus {
	return &v
}
