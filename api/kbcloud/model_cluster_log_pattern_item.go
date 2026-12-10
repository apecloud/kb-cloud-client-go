// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import "github.com/apecloud/kb-cloud-client-go/api/common"

// ClusterLogPatternItem Aggregated error log pattern
type ClusterLogPatternItem struct {
	// Error template identifier
	TemplateId *string `json:"templateId,omitempty"`
	// Normalized error message template
	Pattern *string `json:"pattern,omitempty"`
	// Matching log count
	Count *int64 `json:"count,omitempty"`
	// Normalized severity level: FATAL or ERROR
	Level *string `json:"level,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewClusterLogPatternItem instantiates a new ClusterLogPatternItem object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewClusterLogPatternItem() *ClusterLogPatternItem {
	this := ClusterLogPatternItem{}
	return &this
}

// NewClusterLogPatternItemWithDefaults instantiates a new ClusterLogPatternItem object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewClusterLogPatternItemWithDefaults() *ClusterLogPatternItem {
	this := ClusterLogPatternItem{}
	return &this
}

// GetTemplateId returns the TemplateId field value if set, zero value otherwise.
func (o *ClusterLogPatternItem) GetTemplateId() string {
	if o == nil || o.TemplateId == nil {
		var ret string
		return ret
	}
	return *o.TemplateId
}

// GetTemplateIdOk returns a tuple with the TemplateId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterLogPatternItem) GetTemplateIdOk() (*string, bool) {
	if o == nil || o.TemplateId == nil {
		return nil, false
	}
	return o.TemplateId, true
}

// HasTemplateId returns a boolean if a field has been set.
func (o *ClusterLogPatternItem) HasTemplateId() bool {
	return o != nil && o.TemplateId != nil
}

// SetTemplateId gets a reference to the given string and assigns it to the TemplateId field.
func (o *ClusterLogPatternItem) SetTemplateId(v string) {
	o.TemplateId = &v
}

// GetPattern returns the Pattern field value if set, zero value otherwise.
func (o *ClusterLogPatternItem) GetPattern() string {
	if o == nil || o.Pattern == nil {
		var ret string
		return ret
	}
	return *o.Pattern
}

// GetPatternOk returns a tuple with the Pattern field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterLogPatternItem) GetPatternOk() (*string, bool) {
	if o == nil || o.Pattern == nil {
		return nil, false
	}
	return o.Pattern, true
}

// HasPattern returns a boolean if a field has been set.
func (o *ClusterLogPatternItem) HasPattern() bool {
	return o != nil && o.Pattern != nil
}

// SetPattern gets a reference to the given string and assigns it to the Pattern field.
func (o *ClusterLogPatternItem) SetPattern(v string) {
	o.Pattern = &v
}

// GetCount returns the Count field value if set, zero value otherwise.
func (o *ClusterLogPatternItem) GetCount() int64 {
	if o == nil || o.Count == nil {
		var ret int64
		return ret
	}
	return *o.Count
}

// GetCountOk returns a tuple with the Count field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterLogPatternItem) GetCountOk() (*int64, bool) {
	if o == nil || o.Count == nil {
		return nil, false
	}
	return o.Count, true
}

// HasCount returns a boolean if a field has been set.
func (o *ClusterLogPatternItem) HasCount() bool {
	return o != nil && o.Count != nil
}

// SetCount gets a reference to the given int64 and assigns it to the Count field.
func (o *ClusterLogPatternItem) SetCount(v int64) {
	o.Count = &v
}

// GetLevel returns the Level field value if set, zero value otherwise.
func (o *ClusterLogPatternItem) GetLevel() string {
	if o == nil || o.Level == nil {
		var ret string
		return ret
	}
	return *o.Level
}

// GetLevelOk returns a tuple with the Level field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterLogPatternItem) GetLevelOk() (*string, bool) {
	if o == nil || o.Level == nil {
		return nil, false
	}
	return o.Level, true
}

// HasLevel returns a boolean if a field has been set.
func (o *ClusterLogPatternItem) HasLevel() bool {
	return o != nil && o.Level != nil
}

// SetLevel gets a reference to the given string and assigns it to the Level field.
func (o *ClusterLogPatternItem) SetLevel(v string) {
	o.Level = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ClusterLogPatternItem) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.TemplateId != nil {
		toSerialize["templateId"] = o.TemplateId
	}
	if o.Pattern != nil {
		toSerialize["pattern"] = o.Pattern
	}
	if o.Count != nil {
		toSerialize["count"] = o.Count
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
func (o *ClusterLogPatternItem) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		TemplateId *string `json:"templateId,omitempty"`
		Pattern    *string `json:"pattern,omitempty"`
		Count      *int64  `json:"count,omitempty"`
		Level      *string `json:"level,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"templateId", "pattern", "count", "level"})
	} else {
		return err
	}
	o.TemplateId = all.TemplateId
	o.Pattern = all.Pattern
	o.Count = all.Count
	o.Level = all.Level

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
