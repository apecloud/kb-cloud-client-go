// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"
	"time"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type ScriptVersion struct {
	// Snowflake ID encoded as a decimal string.
	Id          string              `json:"id"`
	Name        string              `json:"name"`
	Version     string              `json:"version"`
	Category    string              `json:"category"`
	Status      ScriptVersionStatus `json:"status"`
	Description *string             `json:"description,omitempty"`
	Bytes       int64               `json:"bytes"`
	CreatedAt   time.Time           `json:"createdAt"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewScriptVersion instantiates a new ScriptVersion object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewScriptVersion(id string, name string, version string, category string, status ScriptVersionStatus, bytes int64, createdAt time.Time) *ScriptVersion {
	this := ScriptVersion{}
	this.Id = id
	this.Name = name
	this.Version = version
	this.Category = category
	this.Status = status
	this.Bytes = bytes
	this.CreatedAt = createdAt
	return &this
}

// NewScriptVersionWithDefaults instantiates a new ScriptVersion object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewScriptVersionWithDefaults() *ScriptVersion {
	this := ScriptVersion{}
	return &this
}

// GetId returns the Id field value.
func (o *ScriptVersion) GetId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *ScriptVersion) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *ScriptVersion) SetId(v string) {
	o.Id = v
}

// GetName returns the Name field value.
func (o *ScriptVersion) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *ScriptVersion) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *ScriptVersion) SetName(v string) {
	o.Name = v
}

// GetVersion returns the Version field value.
func (o *ScriptVersion) GetVersion() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Version
}

// GetVersionOk returns a tuple with the Version field value
// and a boolean to check if the value has been set.
func (o *ScriptVersion) GetVersionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Version, true
}

// SetVersion sets field value.
func (o *ScriptVersion) SetVersion(v string) {
	o.Version = v
}

// GetCategory returns the Category field value.
func (o *ScriptVersion) GetCategory() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Category
}

// GetCategoryOk returns a tuple with the Category field value
// and a boolean to check if the value has been set.
func (o *ScriptVersion) GetCategoryOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Category, true
}

// SetCategory sets field value.
func (o *ScriptVersion) SetCategory(v string) {
	o.Category = v
}

// GetStatus returns the Status field value.
func (o *ScriptVersion) GetStatus() ScriptVersionStatus {
	if o == nil {
		var ret ScriptVersionStatus
		return ret
	}
	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *ScriptVersion) GetStatusOk() (*ScriptVersionStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value.
func (o *ScriptVersion) SetStatus(v ScriptVersionStatus) {
	o.Status = v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *ScriptVersion) GetDescription() string {
	if o == nil || o.Description == nil {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ScriptVersion) GetDescriptionOk() (*string, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *ScriptVersion) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *ScriptVersion) SetDescription(v string) {
	o.Description = &v
}

// GetBytes returns the Bytes field value.
func (o *ScriptVersion) GetBytes() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Bytes
}

// GetBytesOk returns a tuple with the Bytes field value
// and a boolean to check if the value has been set.
func (o *ScriptVersion) GetBytesOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Bytes, true
}

// SetBytes sets field value.
func (o *ScriptVersion) SetBytes(v int64) {
	o.Bytes = v
}

// GetCreatedAt returns the CreatedAt field value.
func (o *ScriptVersion) GetCreatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *ScriptVersion) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value.
func (o *ScriptVersion) SetCreatedAt(v time.Time) {
	o.CreatedAt = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ScriptVersion) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["id"] = o.Id
	toSerialize["name"] = o.Name
	toSerialize["version"] = o.Version
	toSerialize["category"] = o.Category
	toSerialize["status"] = o.Status
	if o.Description != nil {
		toSerialize["description"] = o.Description
	}
	toSerialize["bytes"] = o.Bytes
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
func (o *ScriptVersion) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Id          *string              `json:"id"`
		Name        *string              `json:"name"`
		Version     *string              `json:"version"`
		Category    *string              `json:"category"`
		Status      *ScriptVersionStatus `json:"status"`
		Description *string              `json:"description,omitempty"`
		Bytes       *int64               `json:"bytes"`
		CreatedAt   *time.Time           `json:"createdAt"`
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
	if all.Version == nil {
		return fmt.Errorf("required field version missing")
	}
	if all.Category == nil {
		return fmt.Errorf("required field category missing")
	}
	if all.Status == nil {
		return fmt.Errorf("required field status missing")
	}
	if all.Bytes == nil {
		return fmt.Errorf("required field bytes missing")
	}
	if all.CreatedAt == nil {
		return fmt.Errorf("required field createdAt missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"id", "name", "version", "category", "status", "description", "bytes", "createdAt"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Id = *all.Id
	o.Name = *all.Name
	o.Version = *all.Version
	o.Category = *all.Category
	if !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = *all.Status
	}
	o.Description = all.Description
	o.Bytes = *all.Bytes
	o.CreatedAt = *all.CreatedAt

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
