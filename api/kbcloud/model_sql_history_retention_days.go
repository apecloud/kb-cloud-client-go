// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// SQLHistoryRetentionDays SQL history retention in days. Defaults to 7 unless overridden.
type SQLHistoryRetentionDays int64

// List of SQLHistoryRetentionDays.
const (
	SQLHistoryRetentionDaysOneDay      SQLHistoryRetentionDays = 1
	SQLHistoryRetentionDaysSevenDays   SQLHistoryRetentionDays = 7
	SQLHistoryRetentionDaysFifteenDays SQLHistoryRetentionDays = 15
	SQLHistoryRetentionDaysThirtyDays  SQLHistoryRetentionDays = 30
)

var allowedSQLHistoryRetentionDaysEnumValues = []SQLHistoryRetentionDays{
	SQLHistoryRetentionDaysOneDay,
	SQLHistoryRetentionDaysSevenDays,
	SQLHistoryRetentionDaysFifteenDays,
	SQLHistoryRetentionDaysThirtyDays,
}

// GetAllowedValues returns the list of possible values.
func (v *SQLHistoryRetentionDays) GetAllowedValues() []SQLHistoryRetentionDays {
	return allowedSQLHistoryRetentionDaysEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SQLHistoryRetentionDays) UnmarshalJSON(src []byte) error {
	var value int64
	err := common.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SQLHistoryRetentionDays(value)
	return nil
}

// NewSQLHistoryRetentionDaysFromValue returns a pointer to a valid SQLHistoryRetentionDays
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSQLHistoryRetentionDaysFromValue(v int64) (*SQLHistoryRetentionDays, error) {
	ev := SQLHistoryRetentionDays(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SQLHistoryRetentionDays: valid values are %v", v, allowedSQLHistoryRetentionDaysEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SQLHistoryRetentionDays) IsValid() bool {
	for _, existing := range allowedSQLHistoryRetentionDaysEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SQLHistoryRetentionDays value.
func (v SQLHistoryRetentionDays) Ptr() *SQLHistoryRetentionDays {
	return &v
}
