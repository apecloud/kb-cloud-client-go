// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// ServiceExternalTrafficPolicy External traffic policy of a Service.
type ServiceExternalTrafficPolicy string

// List of ServiceExternalTrafficPolicy.
const (
	ServiceExternalTrafficPolicyLocal   ServiceExternalTrafficPolicy = "Local"
	ServiceExternalTrafficPolicyCluster ServiceExternalTrafficPolicy = "Cluster"
)

var allowedServiceExternalTrafficPolicyEnumValues = []ServiceExternalTrafficPolicy{
	ServiceExternalTrafficPolicyLocal,
	ServiceExternalTrafficPolicyCluster,
}

// GetAllowedValues returns the list of possible values.
func (v *ServiceExternalTrafficPolicy) GetAllowedValues() []ServiceExternalTrafficPolicy {
	return allowedServiceExternalTrafficPolicyEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ServiceExternalTrafficPolicy) UnmarshalJSON(src []byte) error {
	var value string
	err := common.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ServiceExternalTrafficPolicy(value)
	return nil
}

// NewServiceExternalTrafficPolicyFromValue returns a pointer to a valid ServiceExternalTrafficPolicy
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewServiceExternalTrafficPolicyFromValue(v string) (*ServiceExternalTrafficPolicy, error) {
	ev := ServiceExternalTrafficPolicy(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ServiceExternalTrafficPolicy: valid values are %v", v, allowedServiceExternalTrafficPolicyEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ServiceExternalTrafficPolicy) IsValid() bool {
	for _, existing := range allowedServiceExternalTrafficPolicyEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ServiceExternalTrafficPolicy value.
func (v ServiceExternalTrafficPolicy) Ptr() *ServiceExternalTrafficPolicy {
	return &v
}
