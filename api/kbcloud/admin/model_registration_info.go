// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package admin

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type RegistrationInfo struct {
	// Registration method for this environment
	Type EnvironmentRegisterType `json:"type"`
	// Connection metadata visible to administrators.
	Adl        *AdlConnection `json:"adl,omitempty"`
	Kubeconfig *string        `json:"kubeconfig,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRegistrationInfo instantiates a new RegistrationInfo object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRegistrationInfo(typeVar EnvironmentRegisterType) *RegistrationInfo {
	this := RegistrationInfo{}
	this.Type = typeVar
	return &this
}

// NewRegistrationInfoWithDefaults instantiates a new RegistrationInfo object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRegistrationInfoWithDefaults() *RegistrationInfo {
	this := RegistrationInfo{}
	return &this
}

// GetType returns the Type field value.
func (o *RegistrationInfo) GetType() EnvironmentRegisterType {
	if o == nil {
		var ret EnvironmentRegisterType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *RegistrationInfo) GetTypeOk() (*EnvironmentRegisterType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *RegistrationInfo) SetType(v EnvironmentRegisterType) {
	o.Type = v
}

// GetAdl returns the Adl field value if set, zero value otherwise.
func (o *RegistrationInfo) GetAdl() AdlConnection {
	if o == nil || o.Adl == nil {
		var ret AdlConnection
		return ret
	}
	return *o.Adl
}

// GetAdlOk returns a tuple with the Adl field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RegistrationInfo) GetAdlOk() (*AdlConnection, bool) {
	if o == nil || o.Adl == nil {
		return nil, false
	}
	return o.Adl, true
}

// HasAdl returns a boolean if a field has been set.
func (o *RegistrationInfo) HasAdl() bool {
	return o != nil && o.Adl != nil
}

// SetAdl gets a reference to the given AdlConnection and assigns it to the Adl field.
func (o *RegistrationInfo) SetAdl(v AdlConnection) {
	o.Adl = &v
}

// GetKubeconfig returns the Kubeconfig field value if set, zero value otherwise.
func (o *RegistrationInfo) GetKubeconfig() string {
	if o == nil || o.Kubeconfig == nil {
		var ret string
		return ret
	}
	return *o.Kubeconfig
}

// GetKubeconfigOk returns a tuple with the Kubeconfig field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RegistrationInfo) GetKubeconfigOk() (*string, bool) {
	if o == nil || o.Kubeconfig == nil {
		return nil, false
	}
	return o.Kubeconfig, true
}

// HasKubeconfig returns a boolean if a field has been set.
func (o *RegistrationInfo) HasKubeconfig() bool {
	return o != nil && o.Kubeconfig != nil
}

// SetKubeconfig gets a reference to the given string and assigns it to the Kubeconfig field.
func (o *RegistrationInfo) SetKubeconfig(v string) {
	o.Kubeconfig = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o RegistrationInfo) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["type"] = o.Type
	if o.Adl != nil {
		toSerialize["adl"] = o.Adl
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
func (o *RegistrationInfo) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Type       *EnvironmentRegisterType `json:"type"`
		Adl        *AdlConnection           `json:"adl,omitempty"`
		Kubeconfig *string                  `json:"kubeconfig,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"type", "adl", "kubeconfig"})
	} else {
		return err
	}

	hasInvalidField := false
	if !all.Type.IsValid() {
		hasInvalidField = true
	} else {
		o.Type = *all.Type
	}
	if all.Adl != nil && all.Adl.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Adl = all.Adl
	o.Kubeconfig = all.Kubeconfig

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
