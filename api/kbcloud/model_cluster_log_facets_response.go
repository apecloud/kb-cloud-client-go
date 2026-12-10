// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import "github.com/apecloud/kb-cloud-client-go/api/common"

// ClusterLogFacetsResponse Instance log count distribution
type ClusterLogFacetsResponse struct {
	Instances []ClusterLogFacetItem `json:"instances,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewClusterLogFacetsResponse instantiates a new ClusterLogFacetsResponse object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewClusterLogFacetsResponse() *ClusterLogFacetsResponse {
	this := ClusterLogFacetsResponse{}
	return &this
}

// NewClusterLogFacetsResponseWithDefaults instantiates a new ClusterLogFacetsResponse object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewClusterLogFacetsResponseWithDefaults() *ClusterLogFacetsResponse {
	this := ClusterLogFacetsResponse{}
	return &this
}

// GetInstances returns the Instances field value if set, zero value otherwise.
func (o *ClusterLogFacetsResponse) GetInstances() []ClusterLogFacetItem {
	if o == nil || o.Instances == nil {
		var ret []ClusterLogFacetItem
		return ret
	}
	return o.Instances
}

// GetInstancesOk returns a tuple with the Instances field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterLogFacetsResponse) GetInstancesOk() (*[]ClusterLogFacetItem, bool) {
	if o == nil || o.Instances == nil {
		return nil, false
	}
	return &o.Instances, true
}

// HasInstances returns a boolean if a field has been set.
func (o *ClusterLogFacetsResponse) HasInstances() bool {
	return o != nil && o.Instances != nil
}

// SetInstances gets a reference to the given []ClusterLogFacetItem and assigns it to the Instances field.
func (o *ClusterLogFacetsResponse) SetInstances(v []ClusterLogFacetItem) {
	o.Instances = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ClusterLogFacetsResponse) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.Instances != nil {
		toSerialize["instances"] = o.Instances
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ClusterLogFacetsResponse) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Instances []ClusterLogFacetItem `json:"instances,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"instances"})
	} else {
		return err
	}
	o.Instances = all.Instances

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
