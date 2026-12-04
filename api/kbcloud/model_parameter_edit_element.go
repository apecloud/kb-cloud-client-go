// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import "github.com/apecloud/kb-cloud-client-go/api/common"

// ParameterEditElement - A list element of the type specified by the parameter catalog.
type ParameterEditElement struct {
	String *string
	Int64  *int64

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// StringAsParameterEditElement is a convenience function that returns string wrapped in ParameterEditElement.
func StringAsParameterEditElement(v *string) ParameterEditElement {
	return ParameterEditElement{String: v}
}

// Int64AsParameterEditElement is a convenience function that returns int64 wrapped in ParameterEditElement.
func Int64AsParameterEditElement(v *int64) ParameterEditElement {
	return ParameterEditElement{Int64: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *ParameterEditElement) UnmarshalJSON(data []byte) error {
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

	// try to unmarshal data into Int64
	err = common.Unmarshal(data, &obj.Int64)
	if err == nil {
		if obj.Int64 != nil {
			jsonInt64, _ := common.Marshal(obj.Int64)
			if string(jsonInt64) == "{}" { // empty struct
				obj.Int64 = nil
			} else {
				match++
			}
		} else {
			obj.Int64 = nil
		}
	} else {
		obj.Int64 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.String = nil
		obj.Int64 = nil
		return common.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj ParameterEditElement) MarshalJSON() ([]byte, error) {
	if obj.String != nil {
		return common.Marshal(&obj.String)
	}

	if obj.Int64 != nil {
		return common.Marshal(&obj.Int64)
	}

	if obj.UnparsedObject != nil {
		return common.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *ParameterEditElement) GetActualInstance() interface{} {
	if obj.String != nil {
		return obj.String
	}

	if obj.Int64 != nil {
		return obj.Int64
	}

	// all schemas are nil
	return nil
}
