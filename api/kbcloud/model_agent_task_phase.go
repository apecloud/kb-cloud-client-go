// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// AgentTaskPhase lifecycle phase of one agent task
type AgentTaskPhase string

// List of AgentTaskPhase.
const (
	AgentTaskPhasePending   AgentTaskPhase = "Pending"
	AgentTaskPhaseRunning   AgentTaskPhase = "Running"
	AgentTaskPhaseSucceeded AgentTaskPhase = "Succeeded"
	AgentTaskPhaseFailed    AgentTaskPhase = "Failed"
	AgentTaskPhaseTimedOut  AgentTaskPhase = "TimedOut"
	AgentTaskPhaseCancelled AgentTaskPhase = "Cancelled"
)

var allowedAgentTaskPhaseEnumValues = []AgentTaskPhase{
	AgentTaskPhasePending,
	AgentTaskPhaseRunning,
	AgentTaskPhaseSucceeded,
	AgentTaskPhaseFailed,
	AgentTaskPhaseTimedOut,
	AgentTaskPhaseCancelled,
}

// GetAllowedValues returns the list of possible values.
func (v *AgentTaskPhase) GetAllowedValues() []AgentTaskPhase {
	return allowedAgentTaskPhaseEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *AgentTaskPhase) UnmarshalJSON(src []byte) error {
	var value string
	err := common.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = AgentTaskPhase(value)
	return nil
}

// NewAgentTaskPhaseFromValue returns a pointer to a valid AgentTaskPhase
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewAgentTaskPhaseFromValue(v string) (*AgentTaskPhase, error) {
	ev := AgentTaskPhase(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for AgentTaskPhase: valid values are %v", v, allowedAgentTaskPhaseEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v AgentTaskPhase) IsValid() bool {
	for _, existing := range allowedAgentTaskPhaseEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to AgentTaskPhase value.
func (v AgentTaskPhase) Ptr() *AgentTaskPhase {
	return &v
}
