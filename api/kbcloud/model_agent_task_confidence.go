// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// AgentTaskConfidence confidence the engine declares in its conclusion
type AgentTaskConfidence string

// List of AgentTaskConfidence.
const (
	AgentTaskConfidenceHigh   AgentTaskConfidence = "high"
	AgentTaskConfidenceMedium AgentTaskConfidence = "medium"
	AgentTaskConfidenceLow    AgentTaskConfidence = "low"
)

var allowedAgentTaskConfidenceEnumValues = []AgentTaskConfidence{
	AgentTaskConfidenceHigh,
	AgentTaskConfidenceMedium,
	AgentTaskConfidenceLow,
}

// GetAllowedValues returns the list of possible values.
func (v *AgentTaskConfidence) GetAllowedValues() []AgentTaskConfidence {
	return allowedAgentTaskConfidenceEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *AgentTaskConfidence) UnmarshalJSON(src []byte) error {
	var value string
	err := common.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = AgentTaskConfidence(value)
	return nil
}

// NewAgentTaskConfidenceFromValue returns a pointer to a valid AgentTaskConfidence
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewAgentTaskConfidenceFromValue(v string) (*AgentTaskConfidence, error) {
	ev := AgentTaskConfidence(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for AgentTaskConfidence: valid values are %v", v, allowedAgentTaskConfidenceEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v AgentTaskConfidence) IsValid() bool {
	for _, existing := range allowedAgentTaskConfidenceEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to AgentTaskConfidence value.
func (v AgentTaskConfidence) Ptr() *AgentTaskConfidence {
	return &v
}
