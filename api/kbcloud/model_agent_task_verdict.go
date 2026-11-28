// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// AgentTaskVerdict investigation verdict of a succeeded task; empty when the phase carries no verdict
type AgentTaskVerdict string

// List of AgentTaskVerdict.
const (
	AgentTaskVerdictConclusive   AgentTaskVerdict = "conclusive"
	AgentTaskVerdictInconclusive AgentTaskVerdict = "inconclusive"
)

var allowedAgentTaskVerdictEnumValues = []AgentTaskVerdict{
	AgentTaskVerdictConclusive,
	AgentTaskVerdictInconclusive,
}

// GetAllowedValues returns the list of possible values.
func (v *AgentTaskVerdict) GetAllowedValues() []AgentTaskVerdict {
	return allowedAgentTaskVerdictEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *AgentTaskVerdict) UnmarshalJSON(src []byte) error {
	var value string
	err := common.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = AgentTaskVerdict(value)
	return nil
}

// NewAgentTaskVerdictFromValue returns a pointer to a valid AgentTaskVerdict
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewAgentTaskVerdictFromValue(v string) (*AgentTaskVerdict, error) {
	ev := AgentTaskVerdict(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for AgentTaskVerdict: valid values are %v", v, allowedAgentTaskVerdictEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v AgentTaskVerdict) IsValid() bool {
	for _, existing := range allowedAgentTaskVerdictEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to AgentTaskVerdict value.
func (v AgentTaskVerdict) Ptr() *AgentTaskVerdict {
	return &v
}
