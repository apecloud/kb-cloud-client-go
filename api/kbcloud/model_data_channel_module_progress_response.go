// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type DataChannelModuleProgressResponse struct {
	ModuleName string `json:"moduleName"`
	// Inclusive start of the query window in Unix milliseconds.
	Start int64 `json:"start"`
	// Inclusive end of the query window in Unix milliseconds.
	End     int64                           `json:"end"`
	Metrics []DataChannelModuleMetricSeries `json:"metrics"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewDataChannelModuleProgressResponse instantiates a new DataChannelModuleProgressResponse object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewDataChannelModuleProgressResponse(moduleName string, start int64, end int64, metrics []DataChannelModuleMetricSeries) *DataChannelModuleProgressResponse {
	this := DataChannelModuleProgressResponse{}
	this.ModuleName = moduleName
	this.Start = start
	this.End = end
	this.Metrics = metrics
	return &this
}

// NewDataChannelModuleProgressResponseWithDefaults instantiates a new DataChannelModuleProgressResponse object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewDataChannelModuleProgressResponseWithDefaults() *DataChannelModuleProgressResponse {
	this := DataChannelModuleProgressResponse{}
	return &this
}

// GetModuleName returns the ModuleName field value.
func (o *DataChannelModuleProgressResponse) GetModuleName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.ModuleName
}

// GetModuleNameOk returns a tuple with the ModuleName field value
// and a boolean to check if the value has been set.
func (o *DataChannelModuleProgressResponse) GetModuleNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ModuleName, true
}

// SetModuleName sets field value.
func (o *DataChannelModuleProgressResponse) SetModuleName(v string) {
	o.ModuleName = v
}

// GetStart returns the Start field value.
func (o *DataChannelModuleProgressResponse) GetStart() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Start
}

// GetStartOk returns a tuple with the Start field value
// and a boolean to check if the value has been set.
func (o *DataChannelModuleProgressResponse) GetStartOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Start, true
}

// SetStart sets field value.
func (o *DataChannelModuleProgressResponse) SetStart(v int64) {
	o.Start = v
}

// GetEnd returns the End field value.
func (o *DataChannelModuleProgressResponse) GetEnd() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.End
}

// GetEndOk returns a tuple with the End field value
// and a boolean to check if the value has been set.
func (o *DataChannelModuleProgressResponse) GetEndOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.End, true
}

// SetEnd sets field value.
func (o *DataChannelModuleProgressResponse) SetEnd(v int64) {
	o.End = v
}

// GetMetrics returns the Metrics field value.
func (o *DataChannelModuleProgressResponse) GetMetrics() []DataChannelModuleMetricSeries {
	if o == nil {
		var ret []DataChannelModuleMetricSeries
		return ret
	}
	return o.Metrics
}

// GetMetricsOk returns a tuple with the Metrics field value
// and a boolean to check if the value has been set.
func (o *DataChannelModuleProgressResponse) GetMetricsOk() (*[]DataChannelModuleMetricSeries, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Metrics, true
}

// SetMetrics sets field value.
func (o *DataChannelModuleProgressResponse) SetMetrics(v []DataChannelModuleMetricSeries) {
	o.Metrics = v
}

// MarshalJSON serializes the struct using spec logic.
func (o DataChannelModuleProgressResponse) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["moduleName"] = o.ModuleName
	toSerialize["start"] = o.Start
	toSerialize["end"] = o.End
	toSerialize["metrics"] = o.Metrics

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *DataChannelModuleProgressResponse) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ModuleName *string                          `json:"moduleName"`
		Start      *int64                           `json:"start"`
		End        *int64                           `json:"end"`
		Metrics    *[]DataChannelModuleMetricSeries `json:"metrics"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.ModuleName == nil {
		return fmt.Errorf("required field moduleName missing")
	}
	if all.Start == nil {
		return fmt.Errorf("required field start missing")
	}
	if all.End == nil {
		return fmt.Errorf("required field end missing")
	}
	if all.Metrics == nil {
		return fmt.Errorf("required field metrics missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"moduleName", "start", "end", "metrics"})
	} else {
		return err
	}
	o.ModuleName = *all.ModuleName
	o.Start = *all.Start
	o.End = *all.End
	o.Metrics = *all.Metrics

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
