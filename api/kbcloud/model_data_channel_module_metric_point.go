// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type DataChannelModuleMetricPoint struct {
	// Query evaluation time in Unix milliseconds, used to align charts.
	Timestamp int64 `json:"timestamp"`
	// Original sample time in Unix milliseconds. Omit when unknown or when the
	// result has no single source sample. Do not substitute the evaluation time.
	//
	SampledAt *int64 `json:"sampledAt,omitempty"`
	// Finite numeric metric value. For CDC, timestamp is the source event time in
	// Unix milliseconds, and extractRps and sinkRps are measured in records per second.
	//
	Value float64 `json:"value"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewDataChannelModuleMetricPoint instantiates a new DataChannelModuleMetricPoint object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewDataChannelModuleMetricPoint(timestamp int64, value float64) *DataChannelModuleMetricPoint {
	this := DataChannelModuleMetricPoint{}
	this.Timestamp = timestamp
	this.Value = value
	return &this
}

// NewDataChannelModuleMetricPointWithDefaults instantiates a new DataChannelModuleMetricPoint object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewDataChannelModuleMetricPointWithDefaults() *DataChannelModuleMetricPoint {
	this := DataChannelModuleMetricPoint{}
	return &this
}

// GetTimestamp returns the Timestamp field value.
func (o *DataChannelModuleMetricPoint) GetTimestamp() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Timestamp
}

// GetTimestampOk returns a tuple with the Timestamp field value
// and a boolean to check if the value has been set.
func (o *DataChannelModuleMetricPoint) GetTimestampOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Timestamp, true
}

// SetTimestamp sets field value.
func (o *DataChannelModuleMetricPoint) SetTimestamp(v int64) {
	o.Timestamp = v
}

// GetSampledAt returns the SampledAt field value if set, zero value otherwise.
func (o *DataChannelModuleMetricPoint) GetSampledAt() int64 {
	if o == nil || o.SampledAt == nil {
		var ret int64
		return ret
	}
	return *o.SampledAt
}

// GetSampledAtOk returns a tuple with the SampledAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DataChannelModuleMetricPoint) GetSampledAtOk() (*int64, bool) {
	if o == nil || o.SampledAt == nil {
		return nil, false
	}
	return o.SampledAt, true
}

// HasSampledAt returns a boolean if a field has been set.
func (o *DataChannelModuleMetricPoint) HasSampledAt() bool {
	return o != nil && o.SampledAt != nil
}

// SetSampledAt gets a reference to the given int64 and assigns it to the SampledAt field.
func (o *DataChannelModuleMetricPoint) SetSampledAt(v int64) {
	o.SampledAt = &v
}

// GetValue returns the Value field value.
func (o *DataChannelModuleMetricPoint) GetValue() float64 {
	if o == nil {
		var ret float64
		return ret
	}
	return o.Value
}

// GetValueOk returns a tuple with the Value field value
// and a boolean to check if the value has been set.
func (o *DataChannelModuleMetricPoint) GetValueOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Value, true
}

// SetValue sets field value.
func (o *DataChannelModuleMetricPoint) SetValue(v float64) {
	o.Value = v
}

// MarshalJSON serializes the struct using spec logic.
func (o DataChannelModuleMetricPoint) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["timestamp"] = o.Timestamp
	if o.SampledAt != nil {
		toSerialize["sampledAt"] = o.SampledAt
	}
	toSerialize["value"] = o.Value

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *DataChannelModuleMetricPoint) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Timestamp *int64   `json:"timestamp"`
		SampledAt *int64   `json:"sampledAt,omitempty"`
		Value     *float64 `json:"value"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.Timestamp == nil {
		return fmt.Errorf("required field timestamp missing")
	}
	if all.Value == nil {
		return fmt.Errorf("required field value missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"timestamp", "sampledAt", "value"})
	} else {
		return err
	}
	o.Timestamp = *all.Timestamp
	o.SampledAt = all.SampledAt
	o.Value = *all.Value

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
