// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package admin

import "github.com/apecloud/kb-cloud-client-go/api/common"

// Register Register a Kubernetes environment using kubeconfig.
type Register struct {
	// The base64 encoded kubeconfig file contents to connect to this environment
	Kubeconfig *string `json:"kubeconfig,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRegister instantiates a new Register object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRegister() *Register {
	this := Register{}
	return &this
}

// NewRegisterWithDefaults instantiates a new Register object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRegisterWithDefaults() *Register {
	this := Register{}
	return &this
}

// GetKubeconfig returns the Kubeconfig field value if set, zero value otherwise.
func (o *Register) GetKubeconfig() string {
	if o == nil || o.Kubeconfig == nil {
		var ret string
		return ret
	}
	return *o.Kubeconfig
}

// GetKubeconfigOk returns a tuple with the Kubeconfig field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Register) GetKubeconfigOk() (*string, bool) {
	if o == nil || o.Kubeconfig == nil {
		return nil, false
	}
	return o.Kubeconfig, true
}

// HasKubeconfig returns a boolean if a field has been set.
func (o *Register) HasKubeconfig() bool {
	return o != nil && o.Kubeconfig != nil
}

// SetKubeconfig gets a reference to the given string and assigns it to the Kubeconfig field.
func (o *Register) SetKubeconfig(v string) {
	o.Kubeconfig = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o Register) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.Kubeconfig != nil {
		toSerialize["kubeconfig"] = o.Kubeconfig
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *Register) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Kubeconfig *string `json:"kubeconfig,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"kubeconfig"})
	} else {
		return err
	}
	o.Kubeconfig = all.Kubeconfig

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
