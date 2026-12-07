// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package admin

import (
	"fmt"
	"time"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type CredentialKeyMetadata struct {
	Id        string `json:"id"`
	Name      string `json:"name"`
	IsCurrent bool   `json:"isCurrent"`
	// A live or recoverable cluster is bound to this key.
	InUse     bool      `json:"inUse"`
	CreatedAt time.Time `json:"createdAt"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewCredentialKeyMetadata instantiates a new CredentialKeyMetadata object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewCredentialKeyMetadata(id string, name string, isCurrent bool, inUse bool, createdAt time.Time) *CredentialKeyMetadata {
	this := CredentialKeyMetadata{}
	this.Id = id
	this.Name = name
	this.IsCurrent = isCurrent
	this.InUse = inUse
	this.CreatedAt = createdAt
	return &this
}

// NewCredentialKeyMetadataWithDefaults instantiates a new CredentialKeyMetadata object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewCredentialKeyMetadataWithDefaults() *CredentialKeyMetadata {
	this := CredentialKeyMetadata{}
	return &this
}

// GetId returns the Id field value.
func (o *CredentialKeyMetadata) GetId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *CredentialKeyMetadata) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *CredentialKeyMetadata) SetId(v string) {
	o.Id = v
}

// GetName returns the Name field value.
func (o *CredentialKeyMetadata) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *CredentialKeyMetadata) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *CredentialKeyMetadata) SetName(v string) {
	o.Name = v
}

// GetIsCurrent returns the IsCurrent field value.
func (o *CredentialKeyMetadata) GetIsCurrent() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.IsCurrent
}

// GetIsCurrentOk returns a tuple with the IsCurrent field value
// and a boolean to check if the value has been set.
func (o *CredentialKeyMetadata) GetIsCurrentOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.IsCurrent, true
}

// SetIsCurrent sets field value.
func (o *CredentialKeyMetadata) SetIsCurrent(v bool) {
	o.IsCurrent = v
}

// GetInUse returns the InUse field value.
func (o *CredentialKeyMetadata) GetInUse() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.InUse
}

// GetInUseOk returns a tuple with the InUse field value
// and a boolean to check if the value has been set.
func (o *CredentialKeyMetadata) GetInUseOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.InUse, true
}

// SetInUse sets field value.
func (o *CredentialKeyMetadata) SetInUse(v bool) {
	o.InUse = v
}

// GetCreatedAt returns the CreatedAt field value.
func (o *CredentialKeyMetadata) GetCreatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *CredentialKeyMetadata) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value.
func (o *CredentialKeyMetadata) SetCreatedAt(v time.Time) {
	o.CreatedAt = v
}

// MarshalJSON serializes the struct using spec logic.
func (o CredentialKeyMetadata) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["id"] = o.Id
	toSerialize["name"] = o.Name
	toSerialize["isCurrent"] = o.IsCurrent
	toSerialize["inUse"] = o.InUse
	if o.CreatedAt.Nanosecond() == 0 {
		toSerialize["createdAt"] = o.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["createdAt"] = o.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *CredentialKeyMetadata) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Id        *string    `json:"id"`
		Name      *string    `json:"name"`
		IsCurrent *bool      `json:"isCurrent"`
		InUse     *bool      `json:"inUse"`
		CreatedAt *time.Time `json:"createdAt"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.Id == nil {
		return fmt.Errorf("required field id missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.IsCurrent == nil {
		return fmt.Errorf("required field isCurrent missing")
	}
	if all.InUse == nil {
		return fmt.Errorf("required field inUse missing")
	}
	if all.CreatedAt == nil {
		return fmt.Errorf("required field createdAt missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"id", "name", "isCurrent", "inUse", "createdAt"})
	} else {
		return err
	}
	o.Id = *all.Id
	o.Name = *all.Name
	o.IsCurrent = *all.IsCurrent
	o.InUse = *all.InUse
	o.CreatedAt = *all.CreatedAt

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
