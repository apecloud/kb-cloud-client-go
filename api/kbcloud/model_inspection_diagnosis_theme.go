// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type InspectionDiagnosisTheme struct {
	RootCause   string                        `json:"rootCause"`
	Evidence    []InspectionDiagnosisEvidence `json:"evidence"`
	Suggestions []string                      `json:"suggestions"`
	// confidence the engine declares in its conclusion
	Confidence AgentTaskConfidence `json:"confidence"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewInspectionDiagnosisTheme instantiates a new InspectionDiagnosisTheme object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewInspectionDiagnosisTheme(rootCause string, evidence []InspectionDiagnosisEvidence, suggestions []string, confidence AgentTaskConfidence) *InspectionDiagnosisTheme {
	this := InspectionDiagnosisTheme{}
	this.RootCause = rootCause
	this.Evidence = evidence
	this.Suggestions = suggestions
	this.Confidence = confidence
	return &this
}

// NewInspectionDiagnosisThemeWithDefaults instantiates a new InspectionDiagnosisTheme object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewInspectionDiagnosisThemeWithDefaults() *InspectionDiagnosisTheme {
	this := InspectionDiagnosisTheme{}
	return &this
}

// GetRootCause returns the RootCause field value.
func (o *InspectionDiagnosisTheme) GetRootCause() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.RootCause
}

// GetRootCauseOk returns a tuple with the RootCause field value
// and a boolean to check if the value has been set.
func (o *InspectionDiagnosisTheme) GetRootCauseOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RootCause, true
}

// SetRootCause sets field value.
func (o *InspectionDiagnosisTheme) SetRootCause(v string) {
	o.RootCause = v
}

// GetEvidence returns the Evidence field value.
func (o *InspectionDiagnosisTheme) GetEvidence() []InspectionDiagnosisEvidence {
	if o == nil {
		var ret []InspectionDiagnosisEvidence
		return ret
	}
	return o.Evidence
}

// GetEvidenceOk returns a tuple with the Evidence field value
// and a boolean to check if the value has been set.
func (o *InspectionDiagnosisTheme) GetEvidenceOk() (*[]InspectionDiagnosisEvidence, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Evidence, true
}

// SetEvidence sets field value.
func (o *InspectionDiagnosisTheme) SetEvidence(v []InspectionDiagnosisEvidence) {
	o.Evidence = v
}

// GetSuggestions returns the Suggestions field value.
func (o *InspectionDiagnosisTheme) GetSuggestions() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.Suggestions
}

// GetSuggestionsOk returns a tuple with the Suggestions field value
// and a boolean to check if the value has been set.
func (o *InspectionDiagnosisTheme) GetSuggestionsOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Suggestions, true
}

// SetSuggestions sets field value.
func (o *InspectionDiagnosisTheme) SetSuggestions(v []string) {
	o.Suggestions = v
}

// GetConfidence returns the Confidence field value.
func (o *InspectionDiagnosisTheme) GetConfidence() AgentTaskConfidence {
	if o == nil {
		var ret AgentTaskConfidence
		return ret
	}
	return o.Confidence
}

// GetConfidenceOk returns a tuple with the Confidence field value
// and a boolean to check if the value has been set.
func (o *InspectionDiagnosisTheme) GetConfidenceOk() (*AgentTaskConfidence, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Confidence, true
}

// SetConfidence sets field value.
func (o *InspectionDiagnosisTheme) SetConfidence(v AgentTaskConfidence) {
	o.Confidence = v
}

// MarshalJSON serializes the struct using spec logic.
func (o InspectionDiagnosisTheme) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["rootCause"] = o.RootCause
	toSerialize["evidence"] = o.Evidence
	toSerialize["suggestions"] = o.Suggestions
	toSerialize["confidence"] = o.Confidence

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *InspectionDiagnosisTheme) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		RootCause   *string                        `json:"rootCause"`
		Evidence    *[]InspectionDiagnosisEvidence `json:"evidence"`
		Suggestions *[]string                      `json:"suggestions"`
		Confidence  *AgentTaskConfidence           `json:"confidence"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.RootCause == nil {
		return fmt.Errorf("required field rootCause missing")
	}
	if all.Evidence == nil {
		return fmt.Errorf("required field evidence missing")
	}
	if all.Suggestions == nil {
		return fmt.Errorf("required field suggestions missing")
	}
	if all.Confidence == nil {
		return fmt.Errorf("required field confidence missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"rootCause", "evidence", "suggestions", "confidence"})
	} else {
		return err
	}

	hasInvalidField := false
	o.RootCause = *all.RootCause
	o.Evidence = *all.Evidence
	o.Suggestions = *all.Suggestions
	if !all.Confidence.IsValid() {
		hasInvalidField = true
	} else {
		o.Confidence = *all.Confidence
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
