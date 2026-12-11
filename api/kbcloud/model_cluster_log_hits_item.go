// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import "github.com/apecloud/kb-cloud-client-go/api/common"

// ClusterLogHitsItem A single time bucket in the log hits histogram
type ClusterLogHitsItem struct {
	Timestamp *int64 `json:"timestamp,omitempty"`
	Count     *int64 `json:"count,omitempty"`
	// Average slow log execution time in seconds for this time bucket. Only returned for slow logs.
	AvgExecutionTime *float64 `json:"avgExecutionTime,omitempty"`
	// Log counts grouped by level in this time bucket when groupBy=level
	LevelCounts map[string]int64 `json:"levelCounts,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewClusterLogHitsItem instantiates a new ClusterLogHitsItem object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewClusterLogHitsItem() *ClusterLogHitsItem {
	this := ClusterLogHitsItem{}
	return &this
}

// NewClusterLogHitsItemWithDefaults instantiates a new ClusterLogHitsItem object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewClusterLogHitsItemWithDefaults() *ClusterLogHitsItem {
	this := ClusterLogHitsItem{}
	return &this
}

// GetTimestamp returns the Timestamp field value if set, zero value otherwise.
func (o *ClusterLogHitsItem) GetTimestamp() int64 {
	if o == nil || o.Timestamp == nil {
		var ret int64
		return ret
	}
	return *o.Timestamp
}

// GetTimestampOk returns a tuple with the Timestamp field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterLogHitsItem) GetTimestampOk() (*int64, bool) {
	if o == nil || o.Timestamp == nil {
		return nil, false
	}
	return o.Timestamp, true
}

// HasTimestamp returns a boolean if a field has been set.
func (o *ClusterLogHitsItem) HasTimestamp() bool {
	return o != nil && o.Timestamp != nil
}

// SetTimestamp gets a reference to the given int64 and assigns it to the Timestamp field.
func (o *ClusterLogHitsItem) SetTimestamp(v int64) {
	o.Timestamp = &v
}

// GetCount returns the Count field value if set, zero value otherwise.
func (o *ClusterLogHitsItem) GetCount() int64 {
	if o == nil || o.Count == nil {
		var ret int64
		return ret
	}
	return *o.Count
}

// GetCountOk returns a tuple with the Count field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterLogHitsItem) GetCountOk() (*int64, bool) {
	if o == nil || o.Count == nil {
		return nil, false
	}
	return o.Count, true
}

// HasCount returns a boolean if a field has been set.
func (o *ClusterLogHitsItem) HasCount() bool {
	return o != nil && o.Count != nil
}

// SetCount gets a reference to the given int64 and assigns it to the Count field.
func (o *ClusterLogHitsItem) SetCount(v int64) {
	o.Count = &v
}

// GetAvgExecutionTime returns the AvgExecutionTime field value if set, zero value otherwise.
func (o *ClusterLogHitsItem) GetAvgExecutionTime() float64 {
	if o == nil || o.AvgExecutionTime == nil {
		var ret float64
		return ret
	}
	return *o.AvgExecutionTime
}

// GetAvgExecutionTimeOk returns a tuple with the AvgExecutionTime field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterLogHitsItem) GetAvgExecutionTimeOk() (*float64, bool) {
	if o == nil || o.AvgExecutionTime == nil {
		return nil, false
	}
	return o.AvgExecutionTime, true
}

// HasAvgExecutionTime returns a boolean if a field has been set.
func (o *ClusterLogHitsItem) HasAvgExecutionTime() bool {
	return o != nil && o.AvgExecutionTime != nil
}

// SetAvgExecutionTime gets a reference to the given float64 and assigns it to the AvgExecutionTime field.
func (o *ClusterLogHitsItem) SetAvgExecutionTime(v float64) {
	o.AvgExecutionTime = &v
}

// GetLevelCounts returns the LevelCounts field value if set, zero value otherwise.
func (o *ClusterLogHitsItem) GetLevelCounts() map[string]int64 {
	if o == nil || o.LevelCounts == nil {
		var ret map[string]int64
		return ret
	}
	return o.LevelCounts
}

// GetLevelCountsOk returns a tuple with the LevelCounts field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterLogHitsItem) GetLevelCountsOk() (*map[string]int64, bool) {
	if o == nil || o.LevelCounts == nil {
		return nil, false
	}
	return &o.LevelCounts, true
}

// HasLevelCounts returns a boolean if a field has been set.
func (o *ClusterLogHitsItem) HasLevelCounts() bool {
	return o != nil && o.LevelCounts != nil
}

// SetLevelCounts gets a reference to the given map[string]int64 and assigns it to the LevelCounts field.
func (o *ClusterLogHitsItem) SetLevelCounts(v map[string]int64) {
	o.LevelCounts = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ClusterLogHitsItem) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.Timestamp != nil {
		toSerialize["timestamp"] = o.Timestamp
	}
	if o.Count != nil {
		toSerialize["count"] = o.Count
	}
	if o.AvgExecutionTime != nil {
		toSerialize["avgExecutionTime"] = o.AvgExecutionTime
	}
	if o.LevelCounts != nil {
		toSerialize["levelCounts"] = o.LevelCounts
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ClusterLogHitsItem) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Timestamp        *int64           `json:"timestamp,omitempty"`
		Count            *int64           `json:"count,omitempty"`
		AvgExecutionTime *float64         `json:"avgExecutionTime,omitempty"`
		LevelCounts      map[string]int64 `json:"levelCounts,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"timestamp", "count", "avgExecutionTime", "levelCounts"})
	} else {
		return err
	}
	o.Timestamp = all.Timestamp
	o.Count = all.Count
	o.AvgExecutionTime = all.AvgExecutionTime
	o.LevelCounts = all.LevelCounts

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
