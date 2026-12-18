// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type InspectionRedItem struct {
	ScriptId   string `json:"scriptId"`
	ScriptName string `json:"scriptName"`
	// SHA-256 of the recorded measurement definition, when available. Compare values only for matching digests.
	MeasurementDigest *string  `json:"measurementDigest,omitempty"`
	ValueNum          *float64 `json:"valueNum,omitempty"`
	// Stored scale of valueNum from the inspection evidence (ratio, unit, or raw). An absent scale is unknown.
	ValueScale *string `json:"valueScale,omitempty"`
	Unit       *string `json:"unit,omitempty"`
	Direction  *string `json:"direction,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewInspectionRedItem instantiates a new InspectionRedItem object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewInspectionRedItem(scriptId string, scriptName string) *InspectionRedItem {
	this := InspectionRedItem{}
	this.ScriptId = scriptId
	this.ScriptName = scriptName
	return &this
}

// NewInspectionRedItemWithDefaults instantiates a new InspectionRedItem object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewInspectionRedItemWithDefaults() *InspectionRedItem {
	this := InspectionRedItem{}
	return &this
}

// GetScriptId returns the ScriptId field value.
func (o *InspectionRedItem) GetScriptId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.ScriptId
}

// GetScriptIdOk returns a tuple with the ScriptId field value
// and a boolean to check if the value has been set.
func (o *InspectionRedItem) GetScriptIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ScriptId, true
}

// SetScriptId sets field value.
func (o *InspectionRedItem) SetScriptId(v string) {
	o.ScriptId = v
}

// GetScriptName returns the ScriptName field value.
func (o *InspectionRedItem) GetScriptName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.ScriptName
}

// GetScriptNameOk returns a tuple with the ScriptName field value
// and a boolean to check if the value has been set.
func (o *InspectionRedItem) GetScriptNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ScriptName, true
}

// SetScriptName sets field value.
func (o *InspectionRedItem) SetScriptName(v string) {
	o.ScriptName = v
}

// GetMeasurementDigest returns the MeasurementDigest field value if set, zero value otherwise.
func (o *InspectionRedItem) GetMeasurementDigest() string {
	if o == nil || o.MeasurementDigest == nil {
		var ret string
		return ret
	}
	return *o.MeasurementDigest
}

// GetMeasurementDigestOk returns a tuple with the MeasurementDigest field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *InspectionRedItem) GetMeasurementDigestOk() (*string, bool) {
	if o == nil || o.MeasurementDigest == nil {
		return nil, false
	}
	return o.MeasurementDigest, true
}

// HasMeasurementDigest returns a boolean if a field has been set.
func (o *InspectionRedItem) HasMeasurementDigest() bool {
	return o != nil && o.MeasurementDigest != nil
}

// SetMeasurementDigest gets a reference to the given string and assigns it to the MeasurementDigest field.
func (o *InspectionRedItem) SetMeasurementDigest(v string) {
	o.MeasurementDigest = &v
}

// GetValueNum returns the ValueNum field value if set, zero value otherwise.
func (o *InspectionRedItem) GetValueNum() float64 {
	if o == nil || o.ValueNum == nil {
		var ret float64
		return ret
	}
	return *o.ValueNum
}

// GetValueNumOk returns a tuple with the ValueNum field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *InspectionRedItem) GetValueNumOk() (*float64, bool) {
	if o == nil || o.ValueNum == nil {
		return nil, false
	}
	return o.ValueNum, true
}

// HasValueNum returns a boolean if a field has been set.
func (o *InspectionRedItem) HasValueNum() bool {
	return o != nil && o.ValueNum != nil
}

// SetValueNum gets a reference to the given float64 and assigns it to the ValueNum field.
func (o *InspectionRedItem) SetValueNum(v float64) {
	o.ValueNum = &v
}

// GetValueScale returns the ValueScale field value if set, zero value otherwise.
func (o *InspectionRedItem) GetValueScale() string {
	if o == nil || o.ValueScale == nil {
		var ret string
		return ret
	}
	return *o.ValueScale
}

// GetValueScaleOk returns a tuple with the ValueScale field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *InspectionRedItem) GetValueScaleOk() (*string, bool) {
	if o == nil || o.ValueScale == nil {
		return nil, false
	}
	return o.ValueScale, true
}

// HasValueScale returns a boolean if a field has been set.
func (o *InspectionRedItem) HasValueScale() bool {
	return o != nil && o.ValueScale != nil
}

// SetValueScale gets a reference to the given string and assigns it to the ValueScale field.
func (o *InspectionRedItem) SetValueScale(v string) {
	o.ValueScale = &v
}

// GetUnit returns the Unit field value if set, zero value otherwise.
func (o *InspectionRedItem) GetUnit() string {
	if o == nil || o.Unit == nil {
		var ret string
		return ret
	}
	return *o.Unit
}

// GetUnitOk returns a tuple with the Unit field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *InspectionRedItem) GetUnitOk() (*string, bool) {
	if o == nil || o.Unit == nil {
		return nil, false
	}
	return o.Unit, true
}

// HasUnit returns a boolean if a field has been set.
func (o *InspectionRedItem) HasUnit() bool {
	return o != nil && o.Unit != nil
}

// SetUnit gets a reference to the given string and assigns it to the Unit field.
func (o *InspectionRedItem) SetUnit(v string) {
	o.Unit = &v
}

// GetDirection returns the Direction field value if set, zero value otherwise.
func (o *InspectionRedItem) GetDirection() string {
	if o == nil || o.Direction == nil {
		var ret string
		return ret
	}
	return *o.Direction
}

// GetDirectionOk returns a tuple with the Direction field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *InspectionRedItem) GetDirectionOk() (*string, bool) {
	if o == nil || o.Direction == nil {
		return nil, false
	}
	return o.Direction, true
}

// HasDirection returns a boolean if a field has been set.
func (o *InspectionRedItem) HasDirection() bool {
	return o != nil && o.Direction != nil
}

// SetDirection gets a reference to the given string and assigns it to the Direction field.
func (o *InspectionRedItem) SetDirection(v string) {
	o.Direction = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o InspectionRedItem) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["scriptId"] = o.ScriptId
	toSerialize["scriptName"] = o.ScriptName
	if o.MeasurementDigest != nil {
		toSerialize["measurementDigest"] = o.MeasurementDigest
	}
	if o.ValueNum != nil {
		toSerialize["valueNum"] = o.ValueNum
	}
	if o.ValueScale != nil {
		toSerialize["valueScale"] = o.ValueScale
	}
	if o.Unit != nil {
		toSerialize["unit"] = o.Unit
	}
	if o.Direction != nil {
		toSerialize["direction"] = o.Direction
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *InspectionRedItem) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ScriptId          *string  `json:"scriptId"`
		ScriptName        *string  `json:"scriptName"`
		MeasurementDigest *string  `json:"measurementDigest,omitempty"`
		ValueNum          *float64 `json:"valueNum,omitempty"`
		ValueScale        *string  `json:"valueScale,omitempty"`
		Unit              *string  `json:"unit,omitempty"`
		Direction         *string  `json:"direction,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.ScriptId == nil {
		return fmt.Errorf("required field scriptId missing")
	}
	if all.ScriptName == nil {
		return fmt.Errorf("required field scriptName missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"scriptId", "scriptName", "measurementDigest", "valueNum", "valueScale", "unit", "direction"})
	} else {
		return err
	}
	o.ScriptId = *all.ScriptId
	o.ScriptName = *all.ScriptName
	o.MeasurementDigest = all.MeasurementDigest
	o.ValueNum = all.ValueNum
	o.ValueScale = all.ValueScale
	o.Unit = all.Unit
	o.Direction = all.Direction

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
