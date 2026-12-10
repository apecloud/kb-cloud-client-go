// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package admin

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// ParamTplCopyFailureReason Machine-readable reason why copying to a target organization failed
type ParamTplCopyFailureReason string

// List of ParamTplCopyFailureReason.
const (
	ParamTplCopyFailureReasonAlreadyExists ParamTplCopyFailureReason = "AlreadyExists"
	ParamTplCopyFailureReasonNotFound      ParamTplCopyFailureReason = "NotFound"
	ParamTplCopyFailureReasonBadRequest    ParamTplCopyFailureReason = "BadRequest"
	ParamTplCopyFailureReasonInternalError ParamTplCopyFailureReason = "InternalError"
)

var allowedParamTplCopyFailureReasonEnumValues = []ParamTplCopyFailureReason{
	ParamTplCopyFailureReasonAlreadyExists,
	ParamTplCopyFailureReasonNotFound,
	ParamTplCopyFailureReasonBadRequest,
	ParamTplCopyFailureReasonInternalError,
}

// GetAllowedValues returns the list of possible values.
func (v *ParamTplCopyFailureReason) GetAllowedValues() []ParamTplCopyFailureReason {
	return allowedParamTplCopyFailureReasonEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ParamTplCopyFailureReason) UnmarshalJSON(src []byte) error {
	var value string
	err := common.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ParamTplCopyFailureReason(value)
	return nil
}

// NewParamTplCopyFailureReasonFromValue returns a pointer to a valid ParamTplCopyFailureReason
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewParamTplCopyFailureReasonFromValue(v string) (*ParamTplCopyFailureReason, error) {
	ev := ParamTplCopyFailureReason(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ParamTplCopyFailureReason: valid values are %v", v, allowedParamTplCopyFailureReasonEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ParamTplCopyFailureReason) IsValid() bool {
	for _, existing := range allowedParamTplCopyFailureReasonEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ParamTplCopyFailureReason value.
func (v ParamTplCopyFailureReason) Ptr() *ParamTplCopyFailureReason {
	return &v
}
