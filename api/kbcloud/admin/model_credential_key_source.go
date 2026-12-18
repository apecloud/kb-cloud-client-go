// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package admin

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// CredentialKeySource Defaults to generated when omitted.
type CredentialKeySource string

// List of CredentialKeySource.
const (
	CredentialKeySourceGenerated CredentialKeySource = "generated"
	CredentialKeySourceManual    CredentialKeySource = "manual"
)

var allowedCredentialKeySourceEnumValues = []CredentialKeySource{
	CredentialKeySourceGenerated,
	CredentialKeySourceManual,
}

// GetAllowedValues returns the list of possible values.
func (v *CredentialKeySource) GetAllowedValues() []CredentialKeySource {
	return allowedCredentialKeySourceEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *CredentialKeySource) UnmarshalJSON(src []byte) error {
	var value string
	err := common.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = CredentialKeySource(value)
	return nil
}

// NewCredentialKeySourceFromValue returns a pointer to a valid CredentialKeySource
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewCredentialKeySourceFromValue(v string) (*CredentialKeySource, error) {
	ev := CredentialKeySource(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for CredentialKeySource: valid values are %v", v, allowedCredentialKeySourceEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v CredentialKeySource) IsValid() bool {
	for _, existing := range allowedCredentialKeySourceEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to CredentialKeySource value.
func (v CredentialKeySource) Ptr() *CredentialKeySource {
	return &v
}
