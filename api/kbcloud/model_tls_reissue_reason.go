// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type TlsReissueReason string

// List of TlsReissueReason.
const (
	TlsReissueReasonTaskInProgress               TlsReissueReason = "TaskInProgress"
	TlsReissueReasonUnsupportedKubeBlocksVersion TlsReissueReason = "UnsupportedKubeBlocksVersion"
	TlsReissueReasonTlsDisabled                  TlsReissueReason = "TLSDisabled"
	TlsReissueReasonClusterNotRunning            TlsReissueReason = "ClusterNotRunning"
	TlsReissueReasonUnsupportedEngine            TlsReissueReason = "UnsupportedEngine"
	TlsReissueReasonUnmanagedCa                  TlsReissueReason = "UnmanagedCA"
	TlsReissueReasonCaKeyError                   TlsReissueReason = "CAKeyError"
)

var allowedTlsReissueReasonEnumValues = []TlsReissueReason{
	TlsReissueReasonTaskInProgress,
	TlsReissueReasonUnsupportedKubeBlocksVersion,
	TlsReissueReasonTlsDisabled,
	TlsReissueReasonClusterNotRunning,
	TlsReissueReasonUnsupportedEngine,
	TlsReissueReasonUnmanagedCa,
	TlsReissueReasonCaKeyError,
}

// GetAllowedValues returns the list of possible values.
func (v *TlsReissueReason) GetAllowedValues() []TlsReissueReason {
	return allowedTlsReissueReasonEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *TlsReissueReason) UnmarshalJSON(src []byte) error {
	var value string
	err := common.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = TlsReissueReason(value)
	return nil
}

// NewTlsReissueReasonFromValue returns a pointer to a valid TlsReissueReason
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewTlsReissueReasonFromValue(v string) (*TlsReissueReason, error) {
	ev := TlsReissueReason(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for TlsReissueReason: valid values are %v", v, allowedTlsReissueReasonEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v TlsReissueReason) IsValid() bool {
	for _, existing := range allowedTlsReissueReasonEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to TlsReissueReason value.
func (v TlsReissueReason) Ptr() *TlsReissueReason {
	return &v
}
