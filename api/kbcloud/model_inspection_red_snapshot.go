// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// InspectionRedSnapshot Server-computed red checks by script ID. Without a previous successful diagnosis all current red checks are added.
type InspectionRedSnapshot struct {
	// Report used by the previous successful diagnosis of this cluster, in execution order.
	PreviousInspectionTaskId *string             `json:"previousInspectionTaskId,omitempty"`
	Current                  []InspectionRedItem `json:"current"`
	Added                    []string            `json:"added"`
	// Still red without a measurable deterioration.
	Persisting []string `json:"persisting"`
	// Still red with a worse numeric value under the same recorded measurement definition, unit and threshold direction.
	Worsened []string `json:"worsened"`
	// Absent from the current red set. A missing check does not prove recovery.
	Disappeared []string `json:"disappeared"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewInspectionRedSnapshot instantiates a new InspectionRedSnapshot object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewInspectionRedSnapshot(current []InspectionRedItem, added []string, persisting []string, worsened []string, disappeared []string) *InspectionRedSnapshot {
	this := InspectionRedSnapshot{}
	this.Current = current
	this.Added = added
	this.Persisting = persisting
	this.Worsened = worsened
	this.Disappeared = disappeared
	return &this
}

// NewInspectionRedSnapshotWithDefaults instantiates a new InspectionRedSnapshot object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewInspectionRedSnapshotWithDefaults() *InspectionRedSnapshot {
	this := InspectionRedSnapshot{}
	return &this
}

// GetPreviousInspectionTaskId returns the PreviousInspectionTaskId field value if set, zero value otherwise.
func (o *InspectionRedSnapshot) GetPreviousInspectionTaskId() string {
	if o == nil || o.PreviousInspectionTaskId == nil {
		var ret string
		return ret
	}
	return *o.PreviousInspectionTaskId
}

// GetPreviousInspectionTaskIdOk returns a tuple with the PreviousInspectionTaskId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *InspectionRedSnapshot) GetPreviousInspectionTaskIdOk() (*string, bool) {
	if o == nil || o.PreviousInspectionTaskId == nil {
		return nil, false
	}
	return o.PreviousInspectionTaskId, true
}

// HasPreviousInspectionTaskId returns a boolean if a field has been set.
func (o *InspectionRedSnapshot) HasPreviousInspectionTaskId() bool {
	return o != nil && o.PreviousInspectionTaskId != nil
}

// SetPreviousInspectionTaskId gets a reference to the given string and assigns it to the PreviousInspectionTaskId field.
func (o *InspectionRedSnapshot) SetPreviousInspectionTaskId(v string) {
	o.PreviousInspectionTaskId = &v
}

// GetCurrent returns the Current field value.
func (o *InspectionRedSnapshot) GetCurrent() []InspectionRedItem {
	if o == nil {
		var ret []InspectionRedItem
		return ret
	}
	return o.Current
}

// GetCurrentOk returns a tuple with the Current field value
// and a boolean to check if the value has been set.
func (o *InspectionRedSnapshot) GetCurrentOk() (*[]InspectionRedItem, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Current, true
}

// SetCurrent sets field value.
func (o *InspectionRedSnapshot) SetCurrent(v []InspectionRedItem) {
	o.Current = v
}

// GetAdded returns the Added field value.
func (o *InspectionRedSnapshot) GetAdded() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.Added
}

// GetAddedOk returns a tuple with the Added field value
// and a boolean to check if the value has been set.
func (o *InspectionRedSnapshot) GetAddedOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Added, true
}

// SetAdded sets field value.
func (o *InspectionRedSnapshot) SetAdded(v []string) {
	o.Added = v
}

// GetPersisting returns the Persisting field value.
func (o *InspectionRedSnapshot) GetPersisting() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.Persisting
}

// GetPersistingOk returns a tuple with the Persisting field value
// and a boolean to check if the value has been set.
func (o *InspectionRedSnapshot) GetPersistingOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Persisting, true
}

// SetPersisting sets field value.
func (o *InspectionRedSnapshot) SetPersisting(v []string) {
	o.Persisting = v
}

// GetWorsened returns the Worsened field value.
func (o *InspectionRedSnapshot) GetWorsened() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.Worsened
}

// GetWorsenedOk returns a tuple with the Worsened field value
// and a boolean to check if the value has been set.
func (o *InspectionRedSnapshot) GetWorsenedOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Worsened, true
}

// SetWorsened sets field value.
func (o *InspectionRedSnapshot) SetWorsened(v []string) {
	o.Worsened = v
}

// GetDisappeared returns the Disappeared field value.
func (o *InspectionRedSnapshot) GetDisappeared() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.Disappeared
}

// GetDisappearedOk returns a tuple with the Disappeared field value
// and a boolean to check if the value has been set.
func (o *InspectionRedSnapshot) GetDisappearedOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Disappeared, true
}

// SetDisappeared sets field value.
func (o *InspectionRedSnapshot) SetDisappeared(v []string) {
	o.Disappeared = v
}

// MarshalJSON serializes the struct using spec logic.
func (o InspectionRedSnapshot) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.PreviousInspectionTaskId != nil {
		toSerialize["previousInspectionTaskId"] = o.PreviousInspectionTaskId
	}
	toSerialize["current"] = o.Current
	toSerialize["added"] = o.Added
	toSerialize["persisting"] = o.Persisting
	toSerialize["worsened"] = o.Worsened
	toSerialize["disappeared"] = o.Disappeared

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *InspectionRedSnapshot) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		PreviousInspectionTaskId *string              `json:"previousInspectionTaskId,omitempty"`
		Current                  *[]InspectionRedItem `json:"current"`
		Added                    *[]string            `json:"added"`
		Persisting               *[]string            `json:"persisting"`
		Worsened                 *[]string            `json:"worsened"`
		Disappeared              *[]string            `json:"disappeared"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.Current == nil {
		return fmt.Errorf("required field current missing")
	}
	if all.Added == nil {
		return fmt.Errorf("required field added missing")
	}
	if all.Persisting == nil {
		return fmt.Errorf("required field persisting missing")
	}
	if all.Worsened == nil {
		return fmt.Errorf("required field worsened missing")
	}
	if all.Disappeared == nil {
		return fmt.Errorf("required field disappeared missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"previousInspectionTaskId", "current", "added", "persisting", "worsened", "disappeared"})
	} else {
		return err
	}
	o.PreviousInspectionTaskId = all.PreviousInspectionTaskId
	o.Current = *all.Current
	o.Added = *all.Added
	o.Persisting = *all.Persisting
	o.Worsened = *all.Worsened
	o.Disappeared = *all.Disappeared

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
