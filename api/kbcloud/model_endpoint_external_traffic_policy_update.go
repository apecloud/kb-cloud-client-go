// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// EndpointExternalTrafficPolicyUpdate External traffic policy update for an exposed cluster service.
type EndpointExternalTrafficPolicyUpdate struct {
	// External traffic policy of a Service.
	ExternalTrafficPolicy ServiceExternalTrafficPolicy `json:"externalTrafficPolicy"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewEndpointExternalTrafficPolicyUpdate instantiates a new EndpointExternalTrafficPolicyUpdate object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewEndpointExternalTrafficPolicyUpdate(externalTrafficPolicy ServiceExternalTrafficPolicy) *EndpointExternalTrafficPolicyUpdate {
	this := EndpointExternalTrafficPolicyUpdate{}
	this.ExternalTrafficPolicy = externalTrafficPolicy
	return &this
}

// NewEndpointExternalTrafficPolicyUpdateWithDefaults instantiates a new EndpointExternalTrafficPolicyUpdate object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewEndpointExternalTrafficPolicyUpdateWithDefaults() *EndpointExternalTrafficPolicyUpdate {
	this := EndpointExternalTrafficPolicyUpdate{}
	return &this
}

// GetExternalTrafficPolicy returns the ExternalTrafficPolicy field value.
func (o *EndpointExternalTrafficPolicyUpdate) GetExternalTrafficPolicy() ServiceExternalTrafficPolicy {
	if o == nil {
		var ret ServiceExternalTrafficPolicy
		return ret
	}
	return o.ExternalTrafficPolicy
}

// GetExternalTrafficPolicyOk returns a tuple with the ExternalTrafficPolicy field value
// and a boolean to check if the value has been set.
func (o *EndpointExternalTrafficPolicyUpdate) GetExternalTrafficPolicyOk() (*ServiceExternalTrafficPolicy, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ExternalTrafficPolicy, true
}

// SetExternalTrafficPolicy sets field value.
func (o *EndpointExternalTrafficPolicyUpdate) SetExternalTrafficPolicy(v ServiceExternalTrafficPolicy) {
	o.ExternalTrafficPolicy = v
}

// MarshalJSON serializes the struct using spec logic.
func (o EndpointExternalTrafficPolicyUpdate) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["externalTrafficPolicy"] = o.ExternalTrafficPolicy

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *EndpointExternalTrafficPolicyUpdate) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ExternalTrafficPolicy *ServiceExternalTrafficPolicy `json:"externalTrafficPolicy"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.ExternalTrafficPolicy == nil {
		return fmt.Errorf("required field externalTrafficPolicy missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"externalTrafficPolicy"})
	} else {
		return err
	}

	hasInvalidField := false
	if !all.ExternalTrafficPolicy.IsValid() {
		hasInvalidField = true
	} else {
		o.ExternalTrafficPolicy = *all.ExternalTrafficPolicy
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
