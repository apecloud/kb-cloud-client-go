// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package admin

import "github.com/apecloud/kb-cloud-client-go/api/common"

// EngineScriptUpdate Change either the description or publication status of one script version.
type EngineScriptUpdate struct {
	// Replace the description in any state. Send an empty string to clear it.
	Description *string `json:"description,omitempty"`
	// Publish or withdraw this version without changing its ID or contents.
	Status *EngineScriptPublicationStatus `json:"status,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewEngineScriptUpdate instantiates a new EngineScriptUpdate object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewEngineScriptUpdate() *EngineScriptUpdate {
	this := EngineScriptUpdate{}
	return &this
}

// NewEngineScriptUpdateWithDefaults instantiates a new EngineScriptUpdate object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewEngineScriptUpdateWithDefaults() *EngineScriptUpdate {
	this := EngineScriptUpdate{}
	return &this
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *EngineScriptUpdate) GetDescription() string {
	if o == nil || o.Description == nil {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EngineScriptUpdate) GetDescriptionOk() (*string, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *EngineScriptUpdate) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *EngineScriptUpdate) SetDescription(v string) {
	o.Description = &v
}

// GetStatus returns the Status field value if set, zero value otherwise.
func (o *EngineScriptUpdate) GetStatus() EngineScriptPublicationStatus {
	if o == nil || o.Status == nil {
		var ret EngineScriptPublicationStatus
		return ret
	}
	return *o.Status
}

// GetStatusOk returns a tuple with the Status field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EngineScriptUpdate) GetStatusOk() (*EngineScriptPublicationStatus, bool) {
	if o == nil || o.Status == nil {
		return nil, false
	}
	return o.Status, true
}

// HasStatus returns a boolean if a field has been set.
func (o *EngineScriptUpdate) HasStatus() bool {
	return o != nil && o.Status != nil
}

// SetStatus gets a reference to the given EngineScriptPublicationStatus and assigns it to the Status field.
func (o *EngineScriptUpdate) SetStatus(v EngineScriptPublicationStatus) {
	o.Status = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o EngineScriptUpdate) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.Description != nil {
		toSerialize["description"] = o.Description
	}
	if o.Status != nil {
		toSerialize["status"] = o.Status
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *EngineScriptUpdate) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Description *string                        `json:"description,omitempty"`
		Status      *EngineScriptPublicationStatus `json:"status,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}

	hasInvalidField := false
	o.Description = all.Description
	if all.Status != nil && !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = all.Status
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
