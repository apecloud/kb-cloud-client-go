// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import "github.com/apecloud/kb-cloud-client-go/api/common"

type TlsReissueRequest struct {
	// Services to include in certificate SANs. Defaults to all non-headless services.
	ServiceName []string `json:"serviceName,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewTlsReissueRequest instantiates a new TlsReissueRequest object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewTlsReissueRequest() *TlsReissueRequest {
	this := TlsReissueRequest{}
	return &this
}

// NewTlsReissueRequestWithDefaults instantiates a new TlsReissueRequest object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewTlsReissueRequestWithDefaults() *TlsReissueRequest {
	this := TlsReissueRequest{}
	return &this
}

// GetServiceName returns the ServiceName field value if set, zero value otherwise.
func (o *TlsReissueRequest) GetServiceName() []string {
	if o == nil || o.ServiceName == nil {
		var ret []string
		return ret
	}
	return o.ServiceName
}

// GetServiceNameOk returns a tuple with the ServiceName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TlsReissueRequest) GetServiceNameOk() (*[]string, bool) {
	if o == nil || o.ServiceName == nil {
		return nil, false
	}
	return &o.ServiceName, true
}

// HasServiceName returns a boolean if a field has been set.
func (o *TlsReissueRequest) HasServiceName() bool {
	return o != nil && o.ServiceName != nil
}

// SetServiceName gets a reference to the given []string and assigns it to the ServiceName field.
func (o *TlsReissueRequest) SetServiceName(v []string) {
	o.ServiceName = v
}

// MarshalJSON serializes the struct using spec logic.
func (o TlsReissueRequest) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.ServiceName != nil {
		toSerialize["serviceName"] = o.ServiceName
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *TlsReissueRequest) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ServiceName []string `json:"serviceName,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"serviceName"})
	} else {
		return err
	}
	o.ServiceName = all.ServiceName

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
