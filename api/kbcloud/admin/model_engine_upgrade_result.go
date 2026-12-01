// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package admin

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type EngineUpgradeResult struct {
	// engine name
	EngineName string `json:"engineName"`
	// the engine version before upgrade
	PreviousVersion *string `json:"previousVersion,omitempty"`
	// the target version the engine is upgrading to
	TargetVersion *string `json:"targetVersion,omitempty"`
	// status of one engine in a batch upgrade operation
	Status EngineUpgradeStatus `json:"status"`
	// failure detail when the upgrade failed to start, or the bookkeeping error when the upgrade started but its history could not be recorded
	Message *string `json:"message,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewEngineUpgradeResult instantiates a new EngineUpgradeResult object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewEngineUpgradeResult(engineName string, status EngineUpgradeStatus) *EngineUpgradeResult {
	this := EngineUpgradeResult{}
	this.EngineName = engineName
	this.Status = status
	return &this
}

// NewEngineUpgradeResultWithDefaults instantiates a new EngineUpgradeResult object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewEngineUpgradeResultWithDefaults() *EngineUpgradeResult {
	this := EngineUpgradeResult{}
	return &this
}

// GetEngineName returns the EngineName field value.
func (o *EngineUpgradeResult) GetEngineName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.EngineName
}

// GetEngineNameOk returns a tuple with the EngineName field value
// and a boolean to check if the value has been set.
func (o *EngineUpgradeResult) GetEngineNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.EngineName, true
}

// SetEngineName sets field value.
func (o *EngineUpgradeResult) SetEngineName(v string) {
	o.EngineName = v
}

// GetPreviousVersion returns the PreviousVersion field value if set, zero value otherwise.
func (o *EngineUpgradeResult) GetPreviousVersion() string {
	if o == nil || o.PreviousVersion == nil {
		var ret string
		return ret
	}
	return *o.PreviousVersion
}

// GetPreviousVersionOk returns a tuple with the PreviousVersion field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EngineUpgradeResult) GetPreviousVersionOk() (*string, bool) {
	if o == nil || o.PreviousVersion == nil {
		return nil, false
	}
	return o.PreviousVersion, true
}

// HasPreviousVersion returns a boolean if a field has been set.
func (o *EngineUpgradeResult) HasPreviousVersion() bool {
	return o != nil && o.PreviousVersion != nil
}

// SetPreviousVersion gets a reference to the given string and assigns it to the PreviousVersion field.
func (o *EngineUpgradeResult) SetPreviousVersion(v string) {
	o.PreviousVersion = &v
}

// GetTargetVersion returns the TargetVersion field value if set, zero value otherwise.
func (o *EngineUpgradeResult) GetTargetVersion() string {
	if o == nil || o.TargetVersion == nil {
		var ret string
		return ret
	}
	return *o.TargetVersion
}

// GetTargetVersionOk returns a tuple with the TargetVersion field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EngineUpgradeResult) GetTargetVersionOk() (*string, bool) {
	if o == nil || o.TargetVersion == nil {
		return nil, false
	}
	return o.TargetVersion, true
}

// HasTargetVersion returns a boolean if a field has been set.
func (o *EngineUpgradeResult) HasTargetVersion() bool {
	return o != nil && o.TargetVersion != nil
}

// SetTargetVersion gets a reference to the given string and assigns it to the TargetVersion field.
func (o *EngineUpgradeResult) SetTargetVersion(v string) {
	o.TargetVersion = &v
}

// GetStatus returns the Status field value.
func (o *EngineUpgradeResult) GetStatus() EngineUpgradeStatus {
	if o == nil {
		var ret EngineUpgradeStatus
		return ret
	}
	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *EngineUpgradeResult) GetStatusOk() (*EngineUpgradeStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value.
func (o *EngineUpgradeResult) SetStatus(v EngineUpgradeStatus) {
	o.Status = v
}

// GetMessage returns the Message field value if set, zero value otherwise.
func (o *EngineUpgradeResult) GetMessage() string {
	if o == nil || o.Message == nil {
		var ret string
		return ret
	}
	return *o.Message
}

// GetMessageOk returns a tuple with the Message field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EngineUpgradeResult) GetMessageOk() (*string, bool) {
	if o == nil || o.Message == nil {
		return nil, false
	}
	return o.Message, true
}

// HasMessage returns a boolean if a field has been set.
func (o *EngineUpgradeResult) HasMessage() bool {
	return o != nil && o.Message != nil
}

// SetMessage gets a reference to the given string and assigns it to the Message field.
func (o *EngineUpgradeResult) SetMessage(v string) {
	o.Message = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o EngineUpgradeResult) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["engineName"] = o.EngineName
	if o.PreviousVersion != nil {
		toSerialize["previousVersion"] = o.PreviousVersion
	}
	if o.TargetVersion != nil {
		toSerialize["targetVersion"] = o.TargetVersion
	}
	toSerialize["status"] = o.Status
	if o.Message != nil {
		toSerialize["message"] = o.Message
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *EngineUpgradeResult) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		EngineName      *string              `json:"engineName"`
		PreviousVersion *string              `json:"previousVersion,omitempty"`
		TargetVersion   *string              `json:"targetVersion,omitempty"`
		Status          *EngineUpgradeStatus `json:"status"`
		Message         *string              `json:"message,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.EngineName == nil {
		return fmt.Errorf("required field engineName missing")
	}
	if all.Status == nil {
		return fmt.Errorf("required field status missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"engineName", "previousVersion", "targetVersion", "status", "message"})
	} else {
		return err
	}

	hasInvalidField := false
	o.EngineName = *all.EngineName
	o.PreviousVersion = all.PreviousVersion
	o.TargetVersion = all.TargetVersion
	if !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = *all.Status
	}
	o.Message = all.Message

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
