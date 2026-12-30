// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import "github.com/apecloud/kb-cloud-client-go/api/common"

type ModuleProgressMetric struct {
	Name         *string             `json:"name,omitempty"`
	Title        *InternationalDesc  `json:"title,omitempty"`
	Description  *InternationalDesc  `json:"description,omitempty"`
	MetricSource *MetricsOptionQuery `json:"metricSource,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewModuleProgressMetric instantiates a new ModuleProgressMetric object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewModuleProgressMetric() *ModuleProgressMetric {
	this := ModuleProgressMetric{}
	return &this
}

// NewModuleProgressMetricWithDefaults instantiates a new ModuleProgressMetric object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewModuleProgressMetricWithDefaults() *ModuleProgressMetric {
	this := ModuleProgressMetric{}
	return &this
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *ModuleProgressMetric) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ModuleProgressMetric) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *ModuleProgressMetric) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *ModuleProgressMetric) SetName(v string) {
	o.Name = &v
}

// GetTitle returns the Title field value if set, zero value otherwise.
func (o *ModuleProgressMetric) GetTitle() InternationalDesc {
	if o == nil || o.Title == nil {
		var ret InternationalDesc
		return ret
	}
	return *o.Title
}

// GetTitleOk returns a tuple with the Title field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ModuleProgressMetric) GetTitleOk() (*InternationalDesc, bool) {
	if o == nil || o.Title == nil {
		return nil, false
	}
	return o.Title, true
}

// HasTitle returns a boolean if a field has been set.
func (o *ModuleProgressMetric) HasTitle() bool {
	return o != nil && o.Title != nil
}

// SetTitle gets a reference to the given InternationalDesc and assigns it to the Title field.
func (o *ModuleProgressMetric) SetTitle(v InternationalDesc) {
	o.Title = &v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *ModuleProgressMetric) GetDescription() InternationalDesc {
	if o == nil || o.Description == nil {
		var ret InternationalDesc
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ModuleProgressMetric) GetDescriptionOk() (*InternationalDesc, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *ModuleProgressMetric) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given InternationalDesc and assigns it to the Description field.
func (o *ModuleProgressMetric) SetDescription(v InternationalDesc) {
	o.Description = &v
}

// GetMetricSource returns the MetricSource field value if set, zero value otherwise.
func (o *ModuleProgressMetric) GetMetricSource() MetricsOptionQuery {
	if o == nil || o.MetricSource == nil {
		var ret MetricsOptionQuery
		return ret
	}
	return *o.MetricSource
}

// GetMetricSourceOk returns a tuple with the MetricSource field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ModuleProgressMetric) GetMetricSourceOk() (*MetricsOptionQuery, bool) {
	if o == nil || o.MetricSource == nil {
		return nil, false
	}
	return o.MetricSource, true
}

// HasMetricSource returns a boolean if a field has been set.
func (o *ModuleProgressMetric) HasMetricSource() bool {
	return o != nil && o.MetricSource != nil
}

// SetMetricSource gets a reference to the given MetricsOptionQuery and assigns it to the MetricSource field.
func (o *ModuleProgressMetric) SetMetricSource(v MetricsOptionQuery) {
	o.MetricSource = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ModuleProgressMetric) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.Name != nil {
		toSerialize["name"] = o.Name
	}
	if o.Title != nil {
		toSerialize["title"] = o.Title
	}
	if o.Description != nil {
		toSerialize["description"] = o.Description
	}
	if o.MetricSource != nil {
		toSerialize["metricSource"] = o.MetricSource
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ModuleProgressMetric) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Name         *string             `json:"name,omitempty"`
		Title        *InternationalDesc  `json:"title,omitempty"`
		Description  *InternationalDesc  `json:"description,omitempty"`
		MetricSource *MetricsOptionQuery `json:"metricSource,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"name", "title", "description", "metricSource"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Name = all.Name
	if all.Title != nil && all.Title.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Title = all.Title
	if all.Description != nil && all.Description.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Description = all.Description
	if all.MetricSource != nil && all.MetricSource.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.MetricSource = all.MetricSource

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
