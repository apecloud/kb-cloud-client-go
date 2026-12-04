// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import "github.com/apecloud/kb-cloud-client-go/api/common"

// ParameterEditValue - Scalar configuration text or a list of elements of the type specified by the parameter catalog.
type ParameterEditValue struct {
	String            *string
	ParameterEditList *ParameterEditList

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// StringAsParameterEditValue is a convenience function that returns string wrapped in ParameterEditValue.
func StringAsParameterEditValue(v *string) ParameterEditValue {
	return ParameterEditValue{String: v}
}

// ParameterEditListAsParameterEditValue is a convenience function that returns ParameterEditList wrapped in ParameterEditValue.
func ParameterEditListAsParameterEditValue(v *ParameterEditList) ParameterEditValue {
	return ParameterEditValue{ParameterEditList: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *ParameterEditValue) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into String
	err = common.Unmarshal(data, &obj.String)
	if err == nil {
		if obj.String != nil {
			jsonString, _ := common.Marshal(obj.String)
			if string(jsonString) == "{}" { // empty struct
				obj.String = nil
			} else {
				match++
			}
		} else {
			obj.String = nil
		}
	} else {
		obj.String = nil
	}

	// try to unmarshal data into ParameterEditList
	err = common.Unmarshal(data, &obj.ParameterEditList)
	if err == nil {
		if obj.ParameterEditList != nil {
			jsonParameterEditList, _ := common.Marshal(obj.ParameterEditList)
			if string(jsonParameterEditList) == "{}" && string(data) != "{}" { // empty struct
				obj.ParameterEditList = nil
			} else {
				match++
			}
		} else {
			obj.ParameterEditList = nil
		}
	} else {
		obj.ParameterEditList = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.String = nil
		obj.ParameterEditList = nil
		return common.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj ParameterEditValue) MarshalJSON() ([]byte, error) {
	if obj.String != nil {
		return common.Marshal(&obj.String)
	}

	if obj.ParameterEditList != nil {
		return common.Marshal(&obj.ParameterEditList)
	}

	if obj.UnparsedObject != nil {
		return common.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *ParameterEditValue) GetActualInstance() interface{} {
	if obj.String != nil {
		return obj.String
	}

	if obj.ParameterEditList != nil {
		return obj.ParameterEditList
	}

	// all schemas are nil
	return nil
}
