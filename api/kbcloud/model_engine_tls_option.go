// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type EngineTlsOption struct {
	// Select the components and shardings to configure for TLS by logical engine component name.
	// An omitted or empty filter allows all components declared in this engine option. Service selection only affects certificate addresses.
	//
	ComponentFilter *EngineTlsComponentFilter `json:"componentFilter,omitempty"`
	// Component filters keyed by exact cluster service version, including any suffix.
	// A matching entry replaces componentFilter. Missing or unknown versions use componentFilter.
	// Use a restrictive default filter to limit new components to explicitly supported versions.
	//
	ComponentFilterByVersion map[string]EngineTlsComponentFilter `json:"componentFilterByVersion,omitempty"`
	// When true, all eligible components in the cluster share the same TLS certificate.
	// The secret name is cluster-scoped instead of per-component.
	// Example: set to true for Redis sentinel where sentinel and redis must use the same TLS.
	//
	ClusterScope *bool `json:"clusterScope,omitempty"`
	// Explicit opt-in: true means this engine supports TLS/SSL configuration; false means it does not.
	// If engineOption omits tls (or tls is null), TLS is not supported. Only engines with tls.supported === true advertise TLS.
	//
	Supported bool `json:"supported"`
	// Only applies when supported is true. Version patterns (regular expressions, RE2 / Go regexp) for versions
	// that still do not support TLS. If omitted or empty while supported is true, all versions are treated as TLS-capable.
	// Example: ^8\.1\.3($|[.\-]) matches 8.1.3 and 8.1.3.* but not 8.1.30.
	//
	ExcludedVersions common.NullableList[string] `json:"excludedVersions,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewEngineTlsOption instantiates a new EngineTlsOption object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewEngineTlsOption(supported bool) *EngineTlsOption {
	this := EngineTlsOption{}
	this.Supported = supported
	return &this
}

// NewEngineTlsOptionWithDefaults instantiates a new EngineTlsOption object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewEngineTlsOptionWithDefaults() *EngineTlsOption {
	this := EngineTlsOption{}
	return &this
}

// GetComponentFilter returns the ComponentFilter field value if set, zero value otherwise.
func (o *EngineTlsOption) GetComponentFilter() EngineTlsComponentFilter {
	if o == nil || o.ComponentFilter == nil {
		var ret EngineTlsComponentFilter
		return ret
	}
	return *o.ComponentFilter
}

// GetComponentFilterOk returns a tuple with the ComponentFilter field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EngineTlsOption) GetComponentFilterOk() (*EngineTlsComponentFilter, bool) {
	if o == nil || o.ComponentFilter == nil {
		return nil, false
	}
	return o.ComponentFilter, true
}

// HasComponentFilter returns a boolean if a field has been set.
func (o *EngineTlsOption) HasComponentFilter() bool {
	return o != nil && o.ComponentFilter != nil
}

// SetComponentFilter gets a reference to the given EngineTlsComponentFilter and assigns it to the ComponentFilter field.
func (o *EngineTlsOption) SetComponentFilter(v EngineTlsComponentFilter) {
	o.ComponentFilter = &v
}

// GetComponentFilterByVersion returns the ComponentFilterByVersion field value if set, zero value otherwise.
func (o *EngineTlsOption) GetComponentFilterByVersion() map[string]EngineTlsComponentFilter {
	if o == nil || o.ComponentFilterByVersion == nil {
		var ret map[string]EngineTlsComponentFilter
		return ret
	}
	return o.ComponentFilterByVersion
}

// GetComponentFilterByVersionOk returns a tuple with the ComponentFilterByVersion field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EngineTlsOption) GetComponentFilterByVersionOk() (*map[string]EngineTlsComponentFilter, bool) {
	if o == nil || o.ComponentFilterByVersion == nil {
		return nil, false
	}
	return &o.ComponentFilterByVersion, true
}

// HasComponentFilterByVersion returns a boolean if a field has been set.
func (o *EngineTlsOption) HasComponentFilterByVersion() bool {
	return o != nil && o.ComponentFilterByVersion != nil
}

// SetComponentFilterByVersion gets a reference to the given map[string]EngineTlsComponentFilter and assigns it to the ComponentFilterByVersion field.
func (o *EngineTlsOption) SetComponentFilterByVersion(v map[string]EngineTlsComponentFilter) {
	o.ComponentFilterByVersion = v
}

// GetClusterScope returns the ClusterScope field value if set, zero value otherwise.
func (o *EngineTlsOption) GetClusterScope() bool {
	if o == nil || o.ClusterScope == nil {
		var ret bool
		return ret
	}
	return *o.ClusterScope
}

// GetClusterScopeOk returns a tuple with the ClusterScope field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EngineTlsOption) GetClusterScopeOk() (*bool, bool) {
	if o == nil || o.ClusterScope == nil {
		return nil, false
	}
	return o.ClusterScope, true
}

// HasClusterScope returns a boolean if a field has been set.
func (o *EngineTlsOption) HasClusterScope() bool {
	return o != nil && o.ClusterScope != nil
}

// SetClusterScope gets a reference to the given bool and assigns it to the ClusterScope field.
func (o *EngineTlsOption) SetClusterScope(v bool) {
	o.ClusterScope = &v
}

// GetSupported returns the Supported field value.
func (o *EngineTlsOption) GetSupported() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.Supported
}

// GetSupportedOk returns a tuple with the Supported field value
// and a boolean to check if the value has been set.
func (o *EngineTlsOption) GetSupportedOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Supported, true
}

// SetSupported sets field value.
func (o *EngineTlsOption) SetSupported(v bool) {
	o.Supported = v
}

// GetExcludedVersions returns the ExcludedVersions field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *EngineTlsOption) GetExcludedVersions() []string {
	if o == nil || o.ExcludedVersions.Get() == nil {
		var ret []string
		return ret
	}
	return *o.ExcludedVersions.Get()
}

// GetExcludedVersionsOk returns a tuple with the ExcludedVersions field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *EngineTlsOption) GetExcludedVersionsOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return o.ExcludedVersions.Get(), o.ExcludedVersions.IsSet()
}

// HasExcludedVersions returns a boolean if a field has been set.
func (o *EngineTlsOption) HasExcludedVersions() bool {
	return o != nil && o.ExcludedVersions.IsSet()
}

// SetExcludedVersions gets a reference to the given common.NullableList[string] and assigns it to the ExcludedVersions field.
func (o *EngineTlsOption) SetExcludedVersions(v []string) {
	o.ExcludedVersions.Set(&v)
}

// SetExcludedVersionsNil sets the value for ExcludedVersions to be an explicit nil.
func (o *EngineTlsOption) SetExcludedVersionsNil() {
	o.ExcludedVersions.Set(nil)
}

// UnsetExcludedVersions ensures that no value is present for ExcludedVersions, not even an explicit nil.
func (o *EngineTlsOption) UnsetExcludedVersions() {
	o.ExcludedVersions.Unset()
}

// MarshalJSON serializes the struct using spec logic.
func (o EngineTlsOption) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.ComponentFilter != nil {
		toSerialize["componentFilter"] = o.ComponentFilter
	}
	if o.ComponentFilterByVersion != nil {
		toSerialize["componentFilterByVersion"] = o.ComponentFilterByVersion
	}
	if o.ClusterScope != nil {
		toSerialize["clusterScope"] = o.ClusterScope
	}
	toSerialize["supported"] = o.Supported
	if o.ExcludedVersions.IsSet() {
		toSerialize["excludedVersions"] = o.ExcludedVersions.Get()
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *EngineTlsOption) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ComponentFilter          *EngineTlsComponentFilter           `json:"componentFilter,omitempty"`
		ComponentFilterByVersion map[string]EngineTlsComponentFilter `json:"componentFilterByVersion,omitempty"`
		ClusterScope             *bool                               `json:"clusterScope,omitempty"`
		Supported                *bool                               `json:"supported"`
		ExcludedVersions         common.NullableList[string]         `json:"excludedVersions,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.Supported == nil {
		return fmt.Errorf("required field supported missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"componentFilter", "componentFilterByVersion", "clusterScope", "supported", "excludedVersions"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.ComponentFilter != nil && all.ComponentFilter.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.ComponentFilter = all.ComponentFilter
	o.ComponentFilterByVersion = all.ComponentFilterByVersion
	o.ClusterScope = all.ClusterScope
	o.Supported = *all.Supported
	o.ExcludedVersions = all.ExcludedVersions

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
