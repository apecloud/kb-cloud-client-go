// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type InspectionDiagnosisEvidence struct {
	// Item ID in the selected inspection report.
	ItemId      string `json:"itemId"`
	Observation string `json:"observation"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewInspectionDiagnosisEvidence instantiates a new InspectionDiagnosisEvidence object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewInspectionDiagnosisEvidence(itemId string, observation string) *InspectionDiagnosisEvidence {
	this := InspectionDiagnosisEvidence{}
	this.ItemId = itemId
	this.Observation = observation
	return &this
}

// NewInspectionDiagnosisEvidenceWithDefaults instantiates a new InspectionDiagnosisEvidence object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewInspectionDiagnosisEvidenceWithDefaults() *InspectionDiagnosisEvidence {
	this := InspectionDiagnosisEvidence{}
	return &this
}

// GetItemId returns the ItemId field value.
func (o *InspectionDiagnosisEvidence) GetItemId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.ItemId
}

// GetItemIdOk returns a tuple with the ItemId field value
// and a boolean to check if the value has been set.
func (o *InspectionDiagnosisEvidence) GetItemIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ItemId, true
}

// SetItemId sets field value.
func (o *InspectionDiagnosisEvidence) SetItemId(v string) {
	o.ItemId = v
}

// GetObservation returns the Observation field value.
func (o *InspectionDiagnosisEvidence) GetObservation() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Observation
}

// GetObservationOk returns a tuple with the Observation field value
// and a boolean to check if the value has been set.
func (o *InspectionDiagnosisEvidence) GetObservationOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Observation, true
}

// SetObservation sets field value.
func (o *InspectionDiagnosisEvidence) SetObservation(v string) {
	o.Observation = v
}

// MarshalJSON serializes the struct using spec logic.
func (o InspectionDiagnosisEvidence) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["itemId"] = o.ItemId
	toSerialize["observation"] = o.Observation

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *InspectionDiagnosisEvidence) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ItemId      *string `json:"itemId"`
		Observation *string `json:"observation"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.ItemId == nil {
		return fmt.Errorf("required field itemId missing")
	}
	if all.Observation == nil {
		return fmt.Errorf("required field observation missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"itemId", "observation"})
	} else {
		return err
	}
	o.ItemId = *all.ItemId
	o.Observation = *all.Observation

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
