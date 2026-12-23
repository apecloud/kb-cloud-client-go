// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type DataChannelModuleMetricSeries struct {
	// Matches moduleDefinition.progressMetrics[].name for localized display metadata.
	Name string `json:"name"`
	// Points in ascending evaluation time order. The last point is the latest available value.
	// Return an empty array when no samples are available. Preserve zero values.
	//
	Points []DataChannelModuleMetricPoint `json:"points"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewDataChannelModuleMetricSeries instantiates a new DataChannelModuleMetricSeries object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewDataChannelModuleMetricSeries(name string, points []DataChannelModuleMetricPoint) *DataChannelModuleMetricSeries {
	this := DataChannelModuleMetricSeries{}
	this.Name = name
	this.Points = points
	return &this
}

// NewDataChannelModuleMetricSeriesWithDefaults instantiates a new DataChannelModuleMetricSeries object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewDataChannelModuleMetricSeriesWithDefaults() *DataChannelModuleMetricSeries {
	this := DataChannelModuleMetricSeries{}
	return &this
}

// GetName returns the Name field value.
func (o *DataChannelModuleMetricSeries) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *DataChannelModuleMetricSeries) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *DataChannelModuleMetricSeries) SetName(v string) {
	o.Name = v
}

// GetPoints returns the Points field value.
func (o *DataChannelModuleMetricSeries) GetPoints() []DataChannelModuleMetricPoint {
	if o == nil {
		var ret []DataChannelModuleMetricPoint
		return ret
	}
	return o.Points
}

// GetPointsOk returns a tuple with the Points field value
// and a boolean to check if the value has been set.
func (o *DataChannelModuleMetricSeries) GetPointsOk() (*[]DataChannelModuleMetricPoint, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Points, true
}

// SetPoints sets field value.
func (o *DataChannelModuleMetricSeries) SetPoints(v []DataChannelModuleMetricPoint) {
	o.Points = v
}

// MarshalJSON serializes the struct using spec logic.
func (o DataChannelModuleMetricSeries) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["name"] = o.Name
	toSerialize["points"] = o.Points

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *DataChannelModuleMetricSeries) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Name   *string                         `json:"name"`
		Points *[]DataChannelModuleMetricPoint `json:"points"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.Points == nil {
		return fmt.Errorf("required field points missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"name", "points"})
	} else {
		return err
	}
	o.Name = *all.Name
	o.Points = *all.Points

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
