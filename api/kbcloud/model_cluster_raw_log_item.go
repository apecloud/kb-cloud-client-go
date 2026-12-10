// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import "github.com/apecloud/kb-cloud-client-go/api/common"

// ClusterRawLogItem Cluster raw log item represents a single log entry
type ClusterRawLogItem struct {
	Message   *string `json:"message,omitempty"`
	Timestamp *int64  `json:"timestamp,omitempty"`
	// Log entry timestamp in epoch nanoseconds
	AnchorTime *string `json:"anchorTime,omitempty"`
	// Instance name that produced the log entry
	InstanceName *string `json:"instanceName,omitempty"`
	// Component name that produced the log entry
	ComponentName *string `json:"componentName,omitempty"`
	// Source log filename
	Filename *string `json:"filename,omitempty"`
	// Normalized log level when recognized: FATAL, ERROR, WARNING, INFO, DEBUG
	Level *string `json:"level,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewClusterRawLogItem instantiates a new ClusterRawLogItem object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewClusterRawLogItem() *ClusterRawLogItem {
	this := ClusterRawLogItem{}
	return &this
}

// NewClusterRawLogItemWithDefaults instantiates a new ClusterRawLogItem object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewClusterRawLogItemWithDefaults() *ClusterRawLogItem {
	this := ClusterRawLogItem{}
	return &this
}

// GetMessage returns the Message field value if set, zero value otherwise.
func (o *ClusterRawLogItem) GetMessage() string {
	if o == nil || o.Message == nil {
		var ret string
		return ret
	}
	return *o.Message
}

// GetMessageOk returns a tuple with the Message field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterRawLogItem) GetMessageOk() (*string, bool) {
	if o == nil || o.Message == nil {
		return nil, false
	}
	return o.Message, true
}

// HasMessage returns a boolean if a field has been set.
func (o *ClusterRawLogItem) HasMessage() bool {
	return o != nil && o.Message != nil
}

// SetMessage gets a reference to the given string and assigns it to the Message field.
func (o *ClusterRawLogItem) SetMessage(v string) {
	o.Message = &v
}

// GetTimestamp returns the Timestamp field value if set, zero value otherwise.
func (o *ClusterRawLogItem) GetTimestamp() int64 {
	if o == nil || o.Timestamp == nil {
		var ret int64
		return ret
	}
	return *o.Timestamp
}

// GetTimestampOk returns a tuple with the Timestamp field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterRawLogItem) GetTimestampOk() (*int64, bool) {
	if o == nil || o.Timestamp == nil {
		return nil, false
	}
	return o.Timestamp, true
}

// HasTimestamp returns a boolean if a field has been set.
func (o *ClusterRawLogItem) HasTimestamp() bool {
	return o != nil && o.Timestamp != nil
}

// SetTimestamp gets a reference to the given int64 and assigns it to the Timestamp field.
func (o *ClusterRawLogItem) SetTimestamp(v int64) {
	o.Timestamp = &v
}

// GetAnchorTime returns the AnchorTime field value if set, zero value otherwise.
func (o *ClusterRawLogItem) GetAnchorTime() string {
	if o == nil || o.AnchorTime == nil {
		var ret string
		return ret
	}
	return *o.AnchorTime
}

// GetAnchorTimeOk returns a tuple with the AnchorTime field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterRawLogItem) GetAnchorTimeOk() (*string, bool) {
	if o == nil || o.AnchorTime == nil {
		return nil, false
	}
	return o.AnchorTime, true
}

// HasAnchorTime returns a boolean if a field has been set.
func (o *ClusterRawLogItem) HasAnchorTime() bool {
	return o != nil && o.AnchorTime != nil
}

// SetAnchorTime gets a reference to the given string and assigns it to the AnchorTime field.
func (o *ClusterRawLogItem) SetAnchorTime(v string) {
	o.AnchorTime = &v
}

// GetInstanceName returns the InstanceName field value if set, zero value otherwise.
func (o *ClusterRawLogItem) GetInstanceName() string {
	if o == nil || o.InstanceName == nil {
		var ret string
		return ret
	}
	return *o.InstanceName
}

// GetInstanceNameOk returns a tuple with the InstanceName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterRawLogItem) GetInstanceNameOk() (*string, bool) {
	if o == nil || o.InstanceName == nil {
		return nil, false
	}
	return o.InstanceName, true
}

// HasInstanceName returns a boolean if a field has been set.
func (o *ClusterRawLogItem) HasInstanceName() bool {
	return o != nil && o.InstanceName != nil
}

// SetInstanceName gets a reference to the given string and assigns it to the InstanceName field.
func (o *ClusterRawLogItem) SetInstanceName(v string) {
	o.InstanceName = &v
}

// GetComponentName returns the ComponentName field value if set, zero value otherwise.
func (o *ClusterRawLogItem) GetComponentName() string {
	if o == nil || o.ComponentName == nil {
		var ret string
		return ret
	}
	return *o.ComponentName
}

// GetComponentNameOk returns a tuple with the ComponentName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterRawLogItem) GetComponentNameOk() (*string, bool) {
	if o == nil || o.ComponentName == nil {
		return nil, false
	}
	return o.ComponentName, true
}

// HasComponentName returns a boolean if a field has been set.
func (o *ClusterRawLogItem) HasComponentName() bool {
	return o != nil && o.ComponentName != nil
}

// SetComponentName gets a reference to the given string and assigns it to the ComponentName field.
func (o *ClusterRawLogItem) SetComponentName(v string) {
	o.ComponentName = &v
}

// GetFilename returns the Filename field value if set, zero value otherwise.
func (o *ClusterRawLogItem) GetFilename() string {
	if o == nil || o.Filename == nil {
		var ret string
		return ret
	}
	return *o.Filename
}

// GetFilenameOk returns a tuple with the Filename field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterRawLogItem) GetFilenameOk() (*string, bool) {
	if o == nil || o.Filename == nil {
		return nil, false
	}
	return o.Filename, true
}

// HasFilename returns a boolean if a field has been set.
func (o *ClusterRawLogItem) HasFilename() bool {
	return o != nil && o.Filename != nil
}

// SetFilename gets a reference to the given string and assigns it to the Filename field.
func (o *ClusterRawLogItem) SetFilename(v string) {
	o.Filename = &v
}

// GetLevel returns the Level field value if set, zero value otherwise.
func (o *ClusterRawLogItem) GetLevel() string {
	if o == nil || o.Level == nil {
		var ret string
		return ret
	}
	return *o.Level
}

// GetLevelOk returns a tuple with the Level field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterRawLogItem) GetLevelOk() (*string, bool) {
	if o == nil || o.Level == nil {
		return nil, false
	}
	return o.Level, true
}

// HasLevel returns a boolean if a field has been set.
func (o *ClusterRawLogItem) HasLevel() bool {
	return o != nil && o.Level != nil
}

// SetLevel gets a reference to the given string and assigns it to the Level field.
func (o *ClusterRawLogItem) SetLevel(v string) {
	o.Level = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ClusterRawLogItem) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.Message != nil {
		toSerialize["message"] = o.Message
	}
	if o.Timestamp != nil {
		toSerialize["timestamp"] = o.Timestamp
	}
	if o.AnchorTime != nil {
		toSerialize["anchorTime"] = o.AnchorTime
	}
	if o.InstanceName != nil {
		toSerialize["instanceName"] = o.InstanceName
	}
	if o.ComponentName != nil {
		toSerialize["componentName"] = o.ComponentName
	}
	if o.Filename != nil {
		toSerialize["filename"] = o.Filename
	}
	if o.Level != nil {
		toSerialize["level"] = o.Level
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ClusterRawLogItem) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Message       *string `json:"message,omitempty"`
		Timestamp     *int64  `json:"timestamp,omitempty"`
		AnchorTime    *string `json:"anchorTime,omitempty"`
		InstanceName  *string `json:"instanceName,omitempty"`
		ComponentName *string `json:"componentName,omitempty"`
		Filename      *string `json:"filename,omitempty"`
		Level         *string `json:"level,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"message", "timestamp", "anchorTime", "instanceName", "componentName", "filename", "level"})
	} else {
		return err
	}
	o.Message = all.Message
	o.Timestamp = all.Timestamp
	o.AnchorTime = all.AnchorTime
	o.InstanceName = all.InstanceName
	o.ComponentName = all.ComponentName
	o.Filename = all.Filename
	o.Level = all.Level

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
