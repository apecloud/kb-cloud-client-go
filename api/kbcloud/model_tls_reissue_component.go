// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type TlsReissueComponent struct {
	ComponentName string `json:"componentName"`
	Managed       bool   `json:"managed"`
	// SHA-256 of the DER-encoded managed CA certificate, in lowercase hexadecimal
	CaFingerprint *string `json:"caFingerprint,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewTlsReissueComponent instantiates a new TlsReissueComponent object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewTlsReissueComponent(componentName string, managed bool) *TlsReissueComponent {
	this := TlsReissueComponent{}
	this.ComponentName = componentName
	this.Managed = managed
	return &this
}

// NewTlsReissueComponentWithDefaults instantiates a new TlsReissueComponent object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewTlsReissueComponentWithDefaults() *TlsReissueComponent {
	this := TlsReissueComponent{}
	return &this
}

// GetComponentName returns the ComponentName field value.
func (o *TlsReissueComponent) GetComponentName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.ComponentName
}

// GetComponentNameOk returns a tuple with the ComponentName field value
// and a boolean to check if the value has been set.
func (o *TlsReissueComponent) GetComponentNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ComponentName, true
}

// SetComponentName sets field value.
func (o *TlsReissueComponent) SetComponentName(v string) {
	o.ComponentName = v
}

// GetManaged returns the Managed field value.
func (o *TlsReissueComponent) GetManaged() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.Managed
}

// GetManagedOk returns a tuple with the Managed field value
// and a boolean to check if the value has been set.
func (o *TlsReissueComponent) GetManagedOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Managed, true
}

// SetManaged sets field value.
func (o *TlsReissueComponent) SetManaged(v bool) {
	o.Managed = v
}

// GetCaFingerprint returns the CaFingerprint field value if set, zero value otherwise.
func (o *TlsReissueComponent) GetCaFingerprint() string {
	if o == nil || o.CaFingerprint == nil {
		var ret string
		return ret
	}
	return *o.CaFingerprint
}

// GetCaFingerprintOk returns a tuple with the CaFingerprint field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TlsReissueComponent) GetCaFingerprintOk() (*string, bool) {
	if o == nil || o.CaFingerprint == nil {
		return nil, false
	}
	return o.CaFingerprint, true
}

// HasCaFingerprint returns a boolean if a field has been set.
func (o *TlsReissueComponent) HasCaFingerprint() bool {
	return o != nil && o.CaFingerprint != nil
}

// SetCaFingerprint gets a reference to the given string and assigns it to the CaFingerprint field.
func (o *TlsReissueComponent) SetCaFingerprint(v string) {
	o.CaFingerprint = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o TlsReissueComponent) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["componentName"] = o.ComponentName
	toSerialize["managed"] = o.Managed
	if o.CaFingerprint != nil {
		toSerialize["caFingerprint"] = o.CaFingerprint
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *TlsReissueComponent) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ComponentName *string `json:"componentName"`
		Managed       *bool   `json:"managed"`
		CaFingerprint *string `json:"caFingerprint,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.ComponentName == nil {
		return fmt.Errorf("required field componentName missing")
	}
	if all.Managed == nil {
		return fmt.Errorf("required field managed missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"componentName", "managed", "caFingerprint"})
	} else {
		return err
	}
	o.ComponentName = *all.ComponentName
	o.Managed = *all.Managed
	o.CaFingerprint = all.CaFingerprint

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
