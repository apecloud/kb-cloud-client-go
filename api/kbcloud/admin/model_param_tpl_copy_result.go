// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package admin

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// ParamTplCopyResult Result of copying a parameter template to target organizations. HTTP 200 indicates the batch was processed; items may be empty when every target organization fails.
type ParamTplCopyResult struct {
	// Parameter templates successfully created in target organizations
	Items []ParamTplListItem `json:"items"`
	// Target organizations where copying failed
	Failures []ParamTplCopyFailure `json:"failures"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewParamTplCopyResult instantiates a new ParamTplCopyResult object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewParamTplCopyResult(items []ParamTplListItem, failures []ParamTplCopyFailure) *ParamTplCopyResult {
	this := ParamTplCopyResult{}
	this.Items = items
	this.Failures = failures
	return &this
}

// NewParamTplCopyResultWithDefaults instantiates a new ParamTplCopyResult object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewParamTplCopyResultWithDefaults() *ParamTplCopyResult {
	this := ParamTplCopyResult{}
	return &this
}

// GetItems returns the Items field value.
func (o *ParamTplCopyResult) GetItems() []ParamTplListItem {
	if o == nil {
		var ret []ParamTplListItem
		return ret
	}
	return o.Items
}

// GetItemsOk returns a tuple with the Items field value
// and a boolean to check if the value has been set.
func (o *ParamTplCopyResult) GetItemsOk() (*[]ParamTplListItem, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Items, true
}

// SetItems sets field value.
func (o *ParamTplCopyResult) SetItems(v []ParamTplListItem) {
	o.Items = v
}

// GetFailures returns the Failures field value.
func (o *ParamTplCopyResult) GetFailures() []ParamTplCopyFailure {
	if o == nil {
		var ret []ParamTplCopyFailure
		return ret
	}
	return o.Failures
}

// GetFailuresOk returns a tuple with the Failures field value
// and a boolean to check if the value has been set.
func (o *ParamTplCopyResult) GetFailuresOk() (*[]ParamTplCopyFailure, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Failures, true
}

// SetFailures sets field value.
func (o *ParamTplCopyResult) SetFailures(v []ParamTplCopyFailure) {
	o.Failures = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ParamTplCopyResult) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["items"] = o.Items
	toSerialize["failures"] = o.Failures

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ParamTplCopyResult) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Items    *[]ParamTplListItem    `json:"items"`
		Failures *[]ParamTplCopyFailure `json:"failures"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.Items == nil {
		return fmt.Errorf("required field items missing")
	}
	if all.Failures == nil {
		return fmt.Errorf("required field failures missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"items", "failures"})
	} else {
		return err
	}
	o.Items = *all.Items
	o.Failures = *all.Failures

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
