// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type AgentTaskProgressKind string

// List of AgentTaskProgressKind.
const (
	AgentTaskProgressKindEvents  AgentTaskProgressKind = "events"
	AgentTaskProgressKindLogs    AgentTaskProgressKind = "logs"
	AgentTaskProgressKindMetrics AgentTaskProgressKind = "metrics"
	AgentTaskProgressKindCluster AgentTaskProgressKind = "cluster"
	AgentTaskProgressKindCommand AgentTaskProgressKind = "command"
	AgentTaskProgressKindTool    AgentTaskProgressKind = "tool"
)

var allowedAgentTaskProgressKindEnumValues = []AgentTaskProgressKind{
	AgentTaskProgressKindEvents,
	AgentTaskProgressKindLogs,
	AgentTaskProgressKindMetrics,
	AgentTaskProgressKindCluster,
	AgentTaskProgressKindCommand,
	AgentTaskProgressKindTool,
}

// GetAllowedValues returns the list of possible values.
func (v *AgentTaskProgressKind) GetAllowedValues() []AgentTaskProgressKind {
	return allowedAgentTaskProgressKindEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *AgentTaskProgressKind) UnmarshalJSON(src []byte) error {
	var value string
	err := common.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = AgentTaskProgressKind(value)
	return nil
}

// NewAgentTaskProgressKindFromValue returns a pointer to a valid AgentTaskProgressKind
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewAgentTaskProgressKindFromValue(v string) (*AgentTaskProgressKind, error) {
	ev := AgentTaskProgressKind(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for AgentTaskProgressKind: valid values are %v", v, allowedAgentTaskProgressKindEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v AgentTaskProgressKind) IsValid() bool {
	for _, existing := range allowedAgentTaskProgressKindEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to AgentTaskProgressKind value.
func (v AgentTaskProgressKind) Ptr() *AgentTaskProgressKind {
	return &v
}
