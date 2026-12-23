// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// AgentTaskEvidenceSourceType kind of source an evidence item was observed in
type AgentTaskEvidenceSourceType string

// List of AgentTaskEvidenceSourceType.
const (
	AgentTaskEvidenceSourceTypeToolCall       AgentTaskEvidenceSourceType = "tool_call"
	AgentTaskEvidenceSourceTypeInspectionItem AgentTaskEvidenceSourceType = "inspection_item"
)

var allowedAgentTaskEvidenceSourceTypeEnumValues = []AgentTaskEvidenceSourceType{
	AgentTaskEvidenceSourceTypeToolCall,
	AgentTaskEvidenceSourceTypeInspectionItem,
}

// GetAllowedValues returns the list of possible values.
func (v *AgentTaskEvidenceSourceType) GetAllowedValues() []AgentTaskEvidenceSourceType {
	return allowedAgentTaskEvidenceSourceTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *AgentTaskEvidenceSourceType) UnmarshalJSON(src []byte) error {
	var value string
	err := common.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = AgentTaskEvidenceSourceType(value)
	return nil
}

// NewAgentTaskEvidenceSourceTypeFromValue returns a pointer to a valid AgentTaskEvidenceSourceType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewAgentTaskEvidenceSourceTypeFromValue(v string) (*AgentTaskEvidenceSourceType, error) {
	ev := AgentTaskEvidenceSourceType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for AgentTaskEvidenceSourceType: valid values are %v", v, allowedAgentTaskEvidenceSourceTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v AgentTaskEvidenceSourceType) IsValid() bool {
	for _, existing := range allowedAgentTaskEvidenceSourceTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to AgentTaskEvidenceSourceType value.
func (v AgentTaskEvidenceSourceType) Ptr() *AgentTaskEvidenceSourceType {
	return &v
}
