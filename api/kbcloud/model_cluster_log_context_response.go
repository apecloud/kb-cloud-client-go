// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import "github.com/apecloud/kb-cloud-client-go/api/common"

// ClusterLogContextResponse Log entries surrounding an anchor entry on an instance
type ClusterLogContextResponse struct {
	// Preceding log entries
	Before []ClusterRawLogItem `json:"before,omitempty"`
	// Cluster raw log item represents a single log entry
	Anchor *ClusterRawLogItem `json:"anchor,omitempty"`
	// Following log entries
	After []ClusterRawLogItem `json:"after,omitempty"`
	// Whether earlier entries exist
	HasMoreBefore *bool `json:"hasMoreBefore,omitempty"`
	// Whether later entries exist
	HasMoreAfter *bool `json:"hasMoreAfter,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewClusterLogContextResponse instantiates a new ClusterLogContextResponse object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewClusterLogContextResponse() *ClusterLogContextResponse {
	this := ClusterLogContextResponse{}
	return &this
}

// NewClusterLogContextResponseWithDefaults instantiates a new ClusterLogContextResponse object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewClusterLogContextResponseWithDefaults() *ClusterLogContextResponse {
	this := ClusterLogContextResponse{}
	return &this
}

// GetBefore returns the Before field value if set, zero value otherwise.
func (o *ClusterLogContextResponse) GetBefore() []ClusterRawLogItem {
	if o == nil || o.Before == nil {
		var ret []ClusterRawLogItem
		return ret
	}
	return o.Before
}

// GetBeforeOk returns a tuple with the Before field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterLogContextResponse) GetBeforeOk() (*[]ClusterRawLogItem, bool) {
	if o == nil || o.Before == nil {
		return nil, false
	}
	return &o.Before, true
}

// HasBefore returns a boolean if a field has been set.
func (o *ClusterLogContextResponse) HasBefore() bool {
	return o != nil && o.Before != nil
}

// SetBefore gets a reference to the given []ClusterRawLogItem and assigns it to the Before field.
func (o *ClusterLogContextResponse) SetBefore(v []ClusterRawLogItem) {
	o.Before = v
}

// GetAnchor returns the Anchor field value if set, zero value otherwise.
func (o *ClusterLogContextResponse) GetAnchor() ClusterRawLogItem {
	if o == nil || o.Anchor == nil {
		var ret ClusterRawLogItem
		return ret
	}
	return *o.Anchor
}

// GetAnchorOk returns a tuple with the Anchor field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterLogContextResponse) GetAnchorOk() (*ClusterRawLogItem, bool) {
	if o == nil || o.Anchor == nil {
		return nil, false
	}
	return o.Anchor, true
}

// HasAnchor returns a boolean if a field has been set.
func (o *ClusterLogContextResponse) HasAnchor() bool {
	return o != nil && o.Anchor != nil
}

// SetAnchor gets a reference to the given ClusterRawLogItem and assigns it to the Anchor field.
func (o *ClusterLogContextResponse) SetAnchor(v ClusterRawLogItem) {
	o.Anchor = &v
}

// GetAfter returns the After field value if set, zero value otherwise.
func (o *ClusterLogContextResponse) GetAfter() []ClusterRawLogItem {
	if o == nil || o.After == nil {
		var ret []ClusterRawLogItem
		return ret
	}
	return o.After
}

// GetAfterOk returns a tuple with the After field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterLogContextResponse) GetAfterOk() (*[]ClusterRawLogItem, bool) {
	if o == nil || o.After == nil {
		return nil, false
	}
	return &o.After, true
}

// HasAfter returns a boolean if a field has been set.
func (o *ClusterLogContextResponse) HasAfter() bool {
	return o != nil && o.After != nil
}

// SetAfter gets a reference to the given []ClusterRawLogItem and assigns it to the After field.
func (o *ClusterLogContextResponse) SetAfter(v []ClusterRawLogItem) {
	o.After = v
}

// GetHasMoreBefore returns the HasMoreBefore field value if set, zero value otherwise.
func (o *ClusterLogContextResponse) GetHasMoreBefore() bool {
	if o == nil || o.HasMoreBefore == nil {
		var ret bool
		return ret
	}
	return *o.HasMoreBefore
}

// GetHasMoreBeforeOk returns a tuple with the HasMoreBefore field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterLogContextResponse) GetHasMoreBeforeOk() (*bool, bool) {
	if o == nil || o.HasMoreBefore == nil {
		return nil, false
	}
	return o.HasMoreBefore, true
}

// HasHasMoreBefore returns a boolean if a field has been set.
func (o *ClusterLogContextResponse) HasHasMoreBefore() bool {
	return o != nil && o.HasMoreBefore != nil
}

// SetHasMoreBefore gets a reference to the given bool and assigns it to the HasMoreBefore field.
func (o *ClusterLogContextResponse) SetHasMoreBefore(v bool) {
	o.HasMoreBefore = &v
}

// GetHasMoreAfter returns the HasMoreAfter field value if set, zero value otherwise.
func (o *ClusterLogContextResponse) GetHasMoreAfter() bool {
	if o == nil || o.HasMoreAfter == nil {
		var ret bool
		return ret
	}
	return *o.HasMoreAfter
}

// GetHasMoreAfterOk returns a tuple with the HasMoreAfter field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterLogContextResponse) GetHasMoreAfterOk() (*bool, bool) {
	if o == nil || o.HasMoreAfter == nil {
		return nil, false
	}
	return o.HasMoreAfter, true
}

// HasHasMoreAfter returns a boolean if a field has been set.
func (o *ClusterLogContextResponse) HasHasMoreAfter() bool {
	return o != nil && o.HasMoreAfter != nil
}

// SetHasMoreAfter gets a reference to the given bool and assigns it to the HasMoreAfter field.
func (o *ClusterLogContextResponse) SetHasMoreAfter(v bool) {
	o.HasMoreAfter = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ClusterLogContextResponse) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.Before != nil {
		toSerialize["before"] = o.Before
	}
	if o.Anchor != nil {
		toSerialize["anchor"] = o.Anchor
	}
	if o.After != nil {
		toSerialize["after"] = o.After
	}
	if o.HasMoreBefore != nil {
		toSerialize["hasMoreBefore"] = o.HasMoreBefore
	}
	if o.HasMoreAfter != nil {
		toSerialize["hasMoreAfter"] = o.HasMoreAfter
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ClusterLogContextResponse) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Before        []ClusterRawLogItem `json:"before,omitempty"`
		Anchor        *ClusterRawLogItem  `json:"anchor,omitempty"`
		After         []ClusterRawLogItem `json:"after,omitempty"`
		HasMoreBefore *bool               `json:"hasMoreBefore,omitempty"`
		HasMoreAfter  *bool               `json:"hasMoreAfter,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"before", "anchor", "after", "hasMoreBefore", "hasMoreAfter"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Before = all.Before
	if all.Anchor != nil && all.Anchor.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Anchor = all.Anchor
	o.After = all.After
	o.HasMoreBefore = all.HasMoreBefore
	o.HasMoreAfter = all.HasMoreAfter

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
