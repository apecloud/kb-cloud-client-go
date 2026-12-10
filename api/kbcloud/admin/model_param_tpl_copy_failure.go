// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package admin

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// ParamTplCopyFailure Failure detail when copying a parameter template to a target organization
type ParamTplCopyFailure struct {
	// Name of the target organization where copying failed
	OrgName string `json:"orgName"`
	// Machine-readable reason why copying to a target organization failed
	Reason ParamTplCopyFailureReason `json:"reason"`
	// User-facing error message describing why copying to this organization failed
	Message string `json:"message"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewParamTplCopyFailure instantiates a new ParamTplCopyFailure object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewParamTplCopyFailure(orgName string, reason ParamTplCopyFailureReason, message string) *ParamTplCopyFailure {
	this := ParamTplCopyFailure{}
	this.OrgName = orgName
	this.Reason = reason
	this.Message = message
	return &this
}

// NewParamTplCopyFailureWithDefaults instantiates a new ParamTplCopyFailure object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewParamTplCopyFailureWithDefaults() *ParamTplCopyFailure {
	this := ParamTplCopyFailure{}
	return &this
}

// GetOrgName returns the OrgName field value.
func (o *ParamTplCopyFailure) GetOrgName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.OrgName
}

// GetOrgNameOk returns a tuple with the OrgName field value
// and a boolean to check if the value has been set.
func (o *ParamTplCopyFailure) GetOrgNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.OrgName, true
}

// SetOrgName sets field value.
func (o *ParamTplCopyFailure) SetOrgName(v string) {
	o.OrgName = v
}

// GetReason returns the Reason field value.
func (o *ParamTplCopyFailure) GetReason() ParamTplCopyFailureReason {
	if o == nil {
		var ret ParamTplCopyFailureReason
		return ret
	}
	return o.Reason
}

// GetReasonOk returns a tuple with the Reason field value
// and a boolean to check if the value has been set.
func (o *ParamTplCopyFailure) GetReasonOk() (*ParamTplCopyFailureReason, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Reason, true
}

// SetReason sets field value.
func (o *ParamTplCopyFailure) SetReason(v ParamTplCopyFailureReason) {
	o.Reason = v
}

// GetMessage returns the Message field value.
func (o *ParamTplCopyFailure) GetMessage() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Message
}

// GetMessageOk returns a tuple with the Message field value
// and a boolean to check if the value has been set.
func (o *ParamTplCopyFailure) GetMessageOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Message, true
}

// SetMessage sets field value.
func (o *ParamTplCopyFailure) SetMessage(v string) {
	o.Message = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ParamTplCopyFailure) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["orgName"] = o.OrgName
	toSerialize["reason"] = o.Reason
	toSerialize["message"] = o.Message

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ParamTplCopyFailure) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		OrgName *string                    `json:"orgName"`
		Reason  *ParamTplCopyFailureReason `json:"reason"`
		Message *string                    `json:"message"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.OrgName == nil {
		return fmt.Errorf("required field orgName missing")
	}
	if all.Reason == nil {
		return fmt.Errorf("required field reason missing")
	}
	if all.Message == nil {
		return fmt.Errorf("required field message missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"orgName", "reason", "message"})
	} else {
		return err
	}

	hasInvalidField := false
	o.OrgName = *all.OrgName
	if !all.Reason.IsValid() {
		hasInvalidField = true
	} else {
		o.Reason = *all.Reason
	}
	o.Message = *all.Message

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
