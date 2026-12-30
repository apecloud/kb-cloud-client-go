// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"
	"time"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type EngineScript struct {
	// Snowflake ID encoded as a decimal string.
	Id          string             `json:"id"`
	Name        string             `json:"name"`
	Filename    string             `json:"filename"`
	Category    string             `json:"category"`
	Status      EngineScriptStatus `json:"status"`
	Description *string            `json:"description,omitempty"`
	Bytes       int64              `json:"bytes"`
	CreatedAt   time.Time          `json:"createdAt"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewEngineScript instantiates a new EngineScript object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewEngineScript(id string, name string, filename string, category string, status EngineScriptStatus, bytes int64, createdAt time.Time) *EngineScript {
	this := EngineScript{}
	this.Id = id
	this.Name = name
	this.Filename = filename
	this.Category = category
	this.Status = status
	this.Bytes = bytes
	this.CreatedAt = createdAt
	return &this
}

// NewEngineScriptWithDefaults instantiates a new EngineScript object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewEngineScriptWithDefaults() *EngineScript {
	this := EngineScript{}
	return &this
}

// GetId returns the Id field value.
func (o *EngineScript) GetId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *EngineScript) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *EngineScript) SetId(v string) {
	o.Id = v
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

// GetFilename returns the Filename field value.
func (o *EngineScript) GetFilename() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Filename
}

// GetFilenameOk returns a tuple with the Filename field value
// and a boolean to check if the value has been set.
func (o *EngineScript) GetFilenameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Filename, true
}

// SetFilename sets field value.
func (o *EngineScript) SetFilename(v string) {
	o.Filename = v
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

// GetBytes returns the Bytes field value.
func (o *EngineScript) GetBytes() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Bytes
}

// GetBytesOk returns a tuple with the Bytes field value
// and a boolean to check if the value has been set.
func (o *EngineScript) GetBytesOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Bytes, true
}

// SetBytes sets field value.
func (o *EngineScript) SetBytes(v int64) {
	o.Bytes = v
}

// GetCreatedAt returns the CreatedAt field value.
func (o *EngineScript) GetCreatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *EngineScript) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value.
func (o *EngineScript) SetCreatedAt(v time.Time) {
	o.CreatedAt = v
}

// MarshalJSON serializes the struct using spec logic.
func (o EngineScript) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["id"] = o.Id
	toSerialize["name"] = o.Name
	toSerialize["filename"] = o.Filename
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
func (o *EngineScript) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Id          *string             `json:"id"`
		Name        *string             `json:"name"`
		Filename    *string             `json:"filename"`
		Category    *string             `json:"category"`
		Status      *EngineScriptStatus `json:"status"`
		Description *string             `json:"description,omitempty"`
		Bytes       *int64              `json:"bytes"`
		CreatedAt   *time.Time          `json:"createdAt"`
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
	if all.Filename == nil {
		return fmt.Errorf("required field filename missing")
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
		common.DeleteKeys(additionalProperties, &[]string{"id", "name", "filename", "category", "status", "description", "bytes", "createdAt"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Id = *all.Id
	o.Name = *all.Name
	o.Filename = *all.Filename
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
