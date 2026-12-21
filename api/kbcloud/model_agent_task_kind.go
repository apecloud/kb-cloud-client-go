// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type AgentTaskKind string

// List of AgentTaskKind.
const (
	AgentTaskKindDiagnoseAlert      AgentTaskKind = "diagnose_alert"
	AgentTaskKindDiagnoseInspection AgentTaskKind = "diagnose_inspection"
)

var allowedAgentTaskKindEnumValues = []AgentTaskKind{
	AgentTaskKindDiagnoseAlert,
	AgentTaskKindDiagnoseInspection,
}

// GetAllowedValues returns the list of possible values.
func (v *AgentTaskKind) GetAllowedValues() []AgentTaskKind {
	return allowedAgentTaskKindEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *AgentTaskKind) UnmarshalJSON(src []byte) error {
	var value string
	err := common.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = AgentTaskKind(value)
	return nil
}

// NewAgentTaskKindFromValue returns a pointer to a valid AgentTaskKind
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewAgentTaskKindFromValue(v string) (*AgentTaskKind, error) {
	ev := AgentTaskKind(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for AgentTaskKind: valid values are %v", v, allowedAgentTaskKindEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v AgentTaskKind) IsValid() bool {
	for _, existing := range allowedAgentTaskKindEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to AgentTaskKind value.
func (v AgentTaskKind) Ptr() *AgentTaskKind {
	return &v
}
