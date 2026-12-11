// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type ProxySQLProtocol string

// List of ProxySQLProtocol.
const (
	ProxySQLProtocolMysql ProxySQLProtocol = "mysql"
	ProxySQLProtocolPgsql ProxySQLProtocol = "pgsql"
)

var allowedProxySQLProtocolEnumValues = []ProxySQLProtocol{
	ProxySQLProtocolMysql,
	ProxySQLProtocolPgsql,
}

// GetAllowedValues returns the list of possible values.
func (v *ProxySQLProtocol) GetAllowedValues() []ProxySQLProtocol {
	return allowedProxySQLProtocolEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ProxySQLProtocol) UnmarshalJSON(src []byte) error {
	var value string
	err := common.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ProxySQLProtocol(value)
	return nil
}

// NewProxySQLProtocolFromValue returns a pointer to a valid ProxySQLProtocol
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewProxySQLProtocolFromValue(v string) (*ProxySQLProtocol, error) {
	ev := ProxySQLProtocol(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ProxySQLProtocol: valid values are %v", v, allowedProxySQLProtocolEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ProxySQLProtocol) IsValid() bool {
	for _, existing := range allowedProxySQLProtocolEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ProxySQLProtocol value.
func (v ProxySQLProtocol) Ptr() *ProxySQLProtocol {
	return &v
}
