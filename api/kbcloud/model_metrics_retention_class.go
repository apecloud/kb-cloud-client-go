// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// MetricsRetentionClass Metrics retention class for KubeBlocks 1.x workloads. Use default to restore the default storage policy.
type MetricsRetentionClass string

// List of MetricsRetentionClass.
const (
	MetricsRetentionClassDefault MetricsRetentionClass = "default"
	MetricsRetentionClassShort   MetricsRetentionClass = "short"
	MetricsRetentionClassLong    MetricsRetentionClass = "long"
)

var allowedMetricsRetentionClassEnumValues = []MetricsRetentionClass{
	MetricsRetentionClassDefault,
	MetricsRetentionClassShort,
	MetricsRetentionClassLong,
}

// GetAllowedValues returns the list of possible values.
func (v *MetricsRetentionClass) GetAllowedValues() []MetricsRetentionClass {
	return allowedMetricsRetentionClassEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *MetricsRetentionClass) UnmarshalJSON(src []byte) error {
	var value string
	err := common.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = MetricsRetentionClass(value)
	return nil
}

// NewMetricsRetentionClassFromValue returns a pointer to a valid MetricsRetentionClass
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewMetricsRetentionClassFromValue(v string) (*MetricsRetentionClass, error) {
	ev := MetricsRetentionClass(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for MetricsRetentionClass: valid values are %v", v, allowedMetricsRetentionClassEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v MetricsRetentionClass) IsValid() bool {
	for _, existing := range allowedMetricsRetentionClassEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to MetricsRetentionClass value.
func (v MetricsRetentionClass) Ptr() *MetricsRetentionClass {
	return &v
}
