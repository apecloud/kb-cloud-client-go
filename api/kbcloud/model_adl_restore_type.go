// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type AdlRestoreType string

// List of AdlRestoreType.
const (
	AdlRestoreTypeFull    AdlRestoreType = "Full"
	AdlRestoreTypePitr    AdlRestoreType = "PITR"
	AdlRestoreTypeLogical AdlRestoreType = "Logical"
)

var allowedAdlRestoreTypeEnumValues = []AdlRestoreType{
	AdlRestoreTypeFull,
	AdlRestoreTypePitr,
	AdlRestoreTypeLogical,
}

// GetAllowedValues returns the list of possible values.
func (v *AdlRestoreType) GetAllowedValues() []AdlRestoreType {
	return allowedAdlRestoreTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *AdlRestoreType) UnmarshalJSON(src []byte) error {
	var value string
	err := common.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = AdlRestoreType(value)
	return nil
}

// NewAdlRestoreTypeFromValue returns a pointer to a valid AdlRestoreType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewAdlRestoreTypeFromValue(v string) (*AdlRestoreType, error) {
	ev := AdlRestoreType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for AdlRestoreType: valid values are %v", v, allowedAdlRestoreTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v AdlRestoreType) IsValid() bool {
	for _, existing := range allowedAdlRestoreTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to AdlRestoreType value.
func (v AdlRestoreType) Ptr() *AdlRestoreType {
	return &v
}
