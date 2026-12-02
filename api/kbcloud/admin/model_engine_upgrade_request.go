// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package admin

import "github.com/apecloud/kb-cloud-client-go/api/common"

type EngineUpgradeRequest struct {
	// engines to upgrade; omit to upgrade all enabled engines with newer versions
	Upgrades []EngineUpgradeSelection `json:"upgrades,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewEngineUpgradeRequest instantiates a new EngineUpgradeRequest object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewEngineUpgradeRequest() *EngineUpgradeRequest {
	this := EngineUpgradeRequest{}
	return &this
}

// NewEngineUpgradeRequestWithDefaults instantiates a new EngineUpgradeRequest object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewEngineUpgradeRequestWithDefaults() *EngineUpgradeRequest {
	this := EngineUpgradeRequest{}
	return &this
}

// GetUpgrades returns the Upgrades field value if set, zero value otherwise.
func (o *EngineUpgradeRequest) GetUpgrades() []EngineUpgradeSelection {
	if o == nil || o.Upgrades == nil {
		var ret []EngineUpgradeSelection
		return ret
	}
	return o.Upgrades
}

// GetUpgradesOk returns a tuple with the Upgrades field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EngineUpgradeRequest) GetUpgradesOk() (*[]EngineUpgradeSelection, bool) {
	if o == nil || o.Upgrades == nil {
		return nil, false
	}
	return &o.Upgrades, true
}

// HasUpgrades returns a boolean if a field has been set.
func (o *EngineUpgradeRequest) HasUpgrades() bool {
	return o != nil && o.Upgrades != nil
}

// SetUpgrades gets a reference to the given []EngineUpgradeSelection and assigns it to the Upgrades field.
func (o *EngineUpgradeRequest) SetUpgrades(v []EngineUpgradeSelection) {
	o.Upgrades = v
}

// MarshalJSON serializes the struct using spec logic.
func (o EngineUpgradeRequest) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.Upgrades != nil {
		toSerialize["upgrades"] = o.Upgrades
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *EngineUpgradeRequest) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Upgrades []EngineUpgradeSelection `json:"upgrades,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"upgrades"})
	} else {
		return err
	}
	o.Upgrades = all.Upgrades

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
