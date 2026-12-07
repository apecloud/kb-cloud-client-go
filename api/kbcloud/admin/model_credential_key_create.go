// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package admin

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type CredentialKeyCreate struct {
	Name string `json:"name"`
	// Defaults to generated when omitted.
	Source *CredentialKeySource `json:"source,omitempty"`
	// Required for manual input. Standard padded Base64 encoding of exactly 32 bytes.
	CredentialKey *string `json:"credentialKey,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewCredentialKeyCreate instantiates a new CredentialKeyCreate object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewCredentialKeyCreate(name string) *CredentialKeyCreate {
	this := CredentialKeyCreate{}
	this.Name = name
	return &this
}

// NewCredentialKeyCreateWithDefaults instantiates a new CredentialKeyCreate object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewCredentialKeyCreateWithDefaults() *CredentialKeyCreate {
	this := CredentialKeyCreate{}
	return &this
}

// GetName returns the Name field value.
func (o *CredentialKeyCreate) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *CredentialKeyCreate) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *CredentialKeyCreate) SetName(v string) {
	o.Name = v
}

// GetSource returns the Source field value if set, zero value otherwise.
func (o *CredentialKeyCreate) GetSource() CredentialKeySource {
	if o == nil || o.Source == nil {
		var ret CredentialKeySource
		return ret
	}
	return *o.Source
}

// GetSourceOk returns a tuple with the Source field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CredentialKeyCreate) GetSourceOk() (*CredentialKeySource, bool) {
	if o == nil || o.Source == nil {
		return nil, false
	}
	return o.Source, true
}

// HasSource returns a boolean if a field has been set.
func (o *CredentialKeyCreate) HasSource() bool {
	return o != nil && o.Source != nil
}

// SetSource gets a reference to the given CredentialKeySource and assigns it to the Source field.
func (o *CredentialKeyCreate) SetSource(v CredentialKeySource) {
	o.Source = &v
}

// GetCredentialKey returns the CredentialKey field value if set, zero value otherwise.
func (o *CredentialKeyCreate) GetCredentialKey() string {
	if o == nil || o.CredentialKey == nil {
		var ret string
		return ret
	}
	return *o.CredentialKey
}

// GetCredentialKeyOk returns a tuple with the CredentialKey field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CredentialKeyCreate) GetCredentialKeyOk() (*string, bool) {
	if o == nil || o.CredentialKey == nil {
		return nil, false
	}
	return o.CredentialKey, true
}

// HasCredentialKey returns a boolean if a field has been set.
func (o *CredentialKeyCreate) HasCredentialKey() bool {
	return o != nil && o.CredentialKey != nil
}

// SetCredentialKey gets a reference to the given string and assigns it to the CredentialKey field.
func (o *CredentialKeyCreate) SetCredentialKey(v string) {
	o.CredentialKey = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o CredentialKeyCreate) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["name"] = o.Name
	if o.Source != nil {
		toSerialize["source"] = o.Source
	}
	if o.CredentialKey != nil {
		toSerialize["credentialKey"] = o.CredentialKey
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *CredentialKeyCreate) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Name          *string              `json:"name"`
		Source        *CredentialKeySource `json:"source,omitempty"`
		CredentialKey *string              `json:"credentialKey,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}

	hasInvalidField := false
	o.Name = *all.Name
	if all.Source != nil && !all.Source.IsValid() {
		hasInvalidField = true
	} else {
		o.Source = all.Source
	}
	o.CredentialKey = all.CredentialKey

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
