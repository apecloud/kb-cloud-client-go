// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// EndpointNodePortUpdate NodePort update for one port of an exposed cluster service.
type EndpointNodePortUpdate struct {
	// Requested NodePort. It must be in the cluster NodePort range and must not be used by another Service in the cluster.
	NodePort int32 `json:"nodePort"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewEndpointNodePortUpdate instantiates a new EndpointNodePortUpdate object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewEndpointNodePortUpdate(nodePort int32) *EndpointNodePortUpdate {
	this := EndpointNodePortUpdate{}
	this.NodePort = nodePort
	return &this
}

// NewEndpointNodePortUpdateWithDefaults instantiates a new EndpointNodePortUpdate object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewEndpointNodePortUpdateWithDefaults() *EndpointNodePortUpdate {
	this := EndpointNodePortUpdate{}
	return &this
}

// GetNodePort returns the NodePort field value.
func (o *EndpointNodePortUpdate) GetNodePort() int32 {
	if o == nil {
		var ret int32
		return ret
	}
	return o.NodePort
}

// GetNodePortOk returns a tuple with the NodePort field value
// and a boolean to check if the value has been set.
func (o *EndpointNodePortUpdate) GetNodePortOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return &o.NodePort, true
}

// SetNodePort sets field value.
func (o *EndpointNodePortUpdate) SetNodePort(v int32) {
	o.NodePort = v
}

// MarshalJSON serializes the struct using spec logic.
func (o EndpointNodePortUpdate) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["nodePort"] = o.NodePort

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *EndpointNodePortUpdate) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		NodePort *int32 `json:"nodePort"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.NodePort == nil {
		return fmt.Errorf("required field nodePort missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"nodePort"})
	} else {
		return err
	}
	o.NodePort = *all.NodePort

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
