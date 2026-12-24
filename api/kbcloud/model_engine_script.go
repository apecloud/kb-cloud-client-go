// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type EngineScript struct {
	Id uuid.UUID `json:"id"`
	// Script category within this engine.
	Category string `json:"category"`
	Name     string `json:"name"`
	// Version label scoped to the category and filename. Defaults to v1.
	Version     *string `json:"version,omitempty"`
	Description *string `json:"description,omitempty"`
	// New versions must be published before selection. Only new or withdrawn versions can be deleted.
	Status EngineScriptStatus `json:"status"`
	// UTF-8 byte count
	Size int64 `json:"size"`
	// Time this script version was added to the catalog.
	CreatedAt common.NullableTime `json:"createdAt,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewEngineScript instantiates a new EngineScript object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewEngineScript(id uuid.UUID, category string, name string, status EngineScriptStatus, size int64) *EngineScript {
	this := EngineScript{}
	this.Id = id
	this.Category = category
	this.Name = name
	var version string = "v1"
	this.Version = &version
	this.Status = status
	this.Size = size
	return &this
}

// NewEngineScriptWithDefaults instantiates a new EngineScript object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewEngineScriptWithDefaults() *EngineScript {
	this := EngineScript{}
	var version string = "v1"
	this.Version = &version
	return &this
}

// GetId returns the Id field value.
func (o *EngineScript) GetId() uuid.UUID {
	if o == nil {
		var ret uuid.UUID
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *EngineScript) GetIdOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *EngineScript) SetId(v uuid.UUID) {
	o.Id = v
}

// GetCategory returns the Category field value.
func (o *EngineScript) GetCategory() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Category
}

// GetCategoryOk returns a tuple with the Category field value
// and a boolean to check if the value has been set.
func (o *EngineScript) GetCategoryOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Category, true
}

// SetCategory sets field value.
func (o *EngineScript) SetCategory(v string) {
	o.Category = v
}

// GetName returns the Name field value.
func (o *EngineScript) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *EngineScript) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *EngineScript) SetName(v string) {
	o.Name = v
}

// GetVersion returns the Version field value if set, zero value otherwise.
func (o *EngineScript) GetVersion() string {
	if o == nil || o.Version == nil {
		var ret string
		return ret
	}
	return *o.Version
}

// GetVersionOk returns a tuple with the Version field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EngineScript) GetVersionOk() (*string, bool) {
	if o == nil || o.Version == nil {
		return nil, false
	}
	return o.Version, true
}

// HasVersion returns a boolean if a field has been set.
func (o *EngineScript) HasVersion() bool {
	return o != nil && o.Version != nil
}

// SetVersion gets a reference to the given string and assigns it to the Version field.
func (o *EngineScript) SetVersion(v string) {
	o.Version = &v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *EngineScript) GetDescription() string {
	if o == nil || o.Description == nil {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EngineScript) GetDescriptionOk() (*string, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *EngineScript) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *EngineScript) SetDescription(v string) {
	o.Description = &v
}

// GetStatus returns the Status field value.
func (o *EngineScript) GetStatus() EngineScriptStatus {
	if o == nil {
		var ret EngineScriptStatus
		return ret
	}
	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *EngineScript) GetStatusOk() (*EngineScriptStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value.
func (o *EngineScript) SetStatus(v EngineScriptStatus) {
	o.Status = v
}

// GetSize returns the Size field value.
func (o *EngineScript) GetSize() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Size
}

// GetSizeOk returns a tuple with the Size field value
// and a boolean to check if the value has been set.
func (o *EngineScript) GetSizeOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Size, true
}

// SetSize sets field value.
func (o *EngineScript) SetSize(v int64) {
	o.Size = v
}

// GetCreatedAt returns the CreatedAt field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *EngineScript) GetCreatedAt() time.Time {
	if o == nil || o.CreatedAt.Get() == nil {
		var ret time.Time
		return ret
	}
	return *o.CreatedAt.Get()
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *EngineScript) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return o.CreatedAt.Get(), o.CreatedAt.IsSet()
}

// HasCreatedAt returns a boolean if a field has been set.
func (o *EngineScript) HasCreatedAt() bool {
	return o != nil && o.CreatedAt.IsSet()
}

// SetCreatedAt gets a reference to the given common.NullableTime and assigns it to the CreatedAt field.
func (o *EngineScript) SetCreatedAt(v time.Time) {
	o.CreatedAt.Set(&v)
}

// SetCreatedAtNil sets the value for CreatedAt to be an explicit nil.
func (o *EngineScript) SetCreatedAtNil() {
	o.CreatedAt.Set(nil)
}

// UnsetCreatedAt ensures that no value is present for CreatedAt, not even an explicit nil.
func (o *EngineScript) UnsetCreatedAt() {
	o.CreatedAt.Unset()
}

// MarshalJSON serializes the struct using spec logic.
func (o EngineScript) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["id"] = o.Id
	toSerialize["category"] = o.Category
	toSerialize["name"] = o.Name
	if o.Version != nil {
		toSerialize["version"] = o.Version
	}
	if o.Description != nil {
		toSerialize["description"] = o.Description
	}
	toSerialize["status"] = o.Status
	toSerialize["size"] = o.Size
	if o.CreatedAt.IsSet() {
		toSerialize["createdAt"] = o.CreatedAt.Get()
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *EngineScript) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Id          *uuid.UUID          `json:"id"`
		Category    *string             `json:"category"`
		Name        *string             `json:"name"`
		Version     *string             `json:"version,omitempty"`
		Description *string             `json:"description,omitempty"`
		Status      *EngineScriptStatus `json:"status"`
		Size        *int64              `json:"size"`
		CreatedAt   common.NullableTime `json:"createdAt,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.Id == nil {
		return fmt.Errorf("required field id missing")
	}
	if all.Category == nil {
		return fmt.Errorf("required field category missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.Status == nil {
		return fmt.Errorf("required field status missing")
	}
	if all.Size == nil {
		return fmt.Errorf("required field size missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"id", "category", "name", "version", "description", "status", "size", "createdAt"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Id = *all.Id
	o.Category = *all.Category
	o.Name = *all.Name
	o.Version = all.Version
	o.Description = all.Description
	if !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = *all.Status
	}
	o.Size = *all.Size
	o.CreatedAt = all.CreatedAt

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
