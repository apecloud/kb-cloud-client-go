// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type AgentTaskSubjectKind string

// List of AgentTaskSubjectKind.
const (
	AgentTaskSubjectKindAlert   AgentTaskSubjectKind = "alert"
	AgentTaskSubjectKindCluster AgentTaskSubjectKind = "cluster"
)

var allowedAgentTaskSubjectKindEnumValues = []AgentTaskSubjectKind{
	AgentTaskSubjectKindAlert,
	AgentTaskSubjectKindCluster,
}

// GetAllowedValues returns the list of possible values.
func (v *AgentTaskSubjectKind) GetAllowedValues() []AgentTaskSubjectKind {
	return allowedAgentTaskSubjectKindEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *AgentTaskSubjectKind) UnmarshalJSON(src []byte) error {
	var value string
	err := common.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = AgentTaskSubjectKind(value)
	return nil
}

// NewAgentTaskSubjectKindFromValue returns a pointer to a valid AgentTaskSubjectKind
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewAgentTaskSubjectKindFromValue(v string) (*AgentTaskSubjectKind, error) {
	ev := AgentTaskSubjectKind(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for AgentTaskSubjectKind: valid values are %v", v, allowedAgentTaskSubjectKindEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v AgentTaskSubjectKind) IsValid() bool {
	for _, existing := range allowedAgentTaskSubjectKindEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to AgentTaskSubjectKind value.
func (v AgentTaskSubjectKind) Ptr() *AgentTaskSubjectKind {
	return &v
}
