// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// AgentTaskConclusion validated conclusion of a successful investigation
type AgentTaskConclusion struct {
	RootCause string `json:"rootCause"`
	// investigation verdict, present only when the task succeeded
	Verdict     AgentTaskVerdict        `json:"verdict"`
	Evidence    []AgentTaskEvidenceItem `json:"evidence,omitempty"`
	Suggestions []string                `json:"suggestions"`
	// confidence the engine declares in its conclusion
	Confidence AgentTaskConfidence `json:"confidence"`
	// Selected inspection report ID. Present for inspection_report only.
	InspectionTaskId *string `json:"inspectionTaskId,omitempty"`
	// Related findings grouped by root cause for inspection_report.
	Themes []InspectionDiagnosisTheme `json:"themes,omitempty"`
	// Interpretation of the change since the previous successful inspection diagnosis.
	Comparison *string `json:"comparison,omitempty"`
	// Server-computed red checks by script ID. Without a previous successful diagnosis all current red checks are added.
	RedSnapshot *InspectionRedSnapshot `json:"redSnapshot,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAgentTaskConclusion instantiates a new AgentTaskConclusion object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAgentTaskConclusion(rootCause string, verdict AgentTaskVerdict, suggestions []string, confidence AgentTaskConfidence) *AgentTaskConclusion {
	this := AgentTaskConclusion{}
	this.RootCause = rootCause
	this.Verdict = verdict
	this.Suggestions = suggestions
	this.Confidence = confidence
	return &this
}

// NewAgentTaskConclusionWithDefaults instantiates a new AgentTaskConclusion object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAgentTaskConclusionWithDefaults() *AgentTaskConclusion {
	this := AgentTaskConclusion{}
	return &this
}

// GetRootCause returns the RootCause field value.
func (o *AgentTaskConclusion) GetRootCause() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.RootCause
}

// GetRootCauseOk returns a tuple with the RootCause field value
// and a boolean to check if the value has been set.
func (o *AgentTaskConclusion) GetRootCauseOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RootCause, true
}

// SetRootCause sets field value.
func (o *AgentTaskConclusion) SetRootCause(v string) {
	o.RootCause = v
}

// GetVerdict returns the Verdict field value.
func (o *AgentTaskConclusion) GetVerdict() AgentTaskVerdict {
	if o == nil {
		var ret AgentTaskVerdict
		return ret
	}
	return o.Verdict
}

// GetVerdictOk returns a tuple with the Verdict field value
// and a boolean to check if the value has been set.
func (o *AgentTaskConclusion) GetVerdictOk() (*AgentTaskVerdict, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Verdict, true
}

// SetVerdict sets field value.
func (o *AgentTaskConclusion) SetVerdict(v AgentTaskVerdict) {
	o.Verdict = v
}

// GetEvidence returns the Evidence field value if set, zero value otherwise.
func (o *AgentTaskConclusion) GetEvidence() []AgentTaskEvidenceItem {
	if o == nil || o.Evidence == nil {
		var ret []AgentTaskEvidenceItem
		return ret
	}
	return o.Evidence
}

// GetEvidenceOk returns a tuple with the Evidence field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentTaskConclusion) GetEvidenceOk() (*[]AgentTaskEvidenceItem, bool) {
	if o == nil || o.Evidence == nil {
		return nil, false
	}
	return &o.Evidence, true
}

// HasEvidence returns a boolean if a field has been set.
func (o *AgentTaskConclusion) HasEvidence() bool {
	return o != nil && o.Evidence != nil
}

// SetEvidence gets a reference to the given []AgentTaskEvidenceItem and assigns it to the Evidence field.
func (o *AgentTaskConclusion) SetEvidence(v []AgentTaskEvidenceItem) {
	o.Evidence = v
}

// GetSuggestions returns the Suggestions field value.
func (o *AgentTaskConclusion) GetSuggestions() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.Suggestions
}

// GetSuggestionsOk returns a tuple with the Suggestions field value
// and a boolean to check if the value has been set.
func (o *AgentTaskConclusion) GetSuggestionsOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Suggestions, true
}

// SetSuggestions sets field value.
func (o *AgentTaskConclusion) SetSuggestions(v []string) {
	o.Suggestions = v
}

// GetConfidence returns the Confidence field value.
func (o *AgentTaskConclusion) GetConfidence() AgentTaskConfidence {
	if o == nil {
		var ret AgentTaskConfidence
		return ret
	}
	return o.Confidence
}

// GetConfidenceOk returns a tuple with the Confidence field value
// and a boolean to check if the value has been set.
func (o *AgentTaskConclusion) GetConfidenceOk() (*AgentTaskConfidence, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Confidence, true
}

// SetConfidence sets field value.
func (o *AgentTaskConclusion) SetConfidence(v AgentTaskConfidence) {
	o.Confidence = v
}

// GetInspectionTaskId returns the InspectionTaskId field value if set, zero value otherwise.
func (o *AgentTaskConclusion) GetInspectionTaskId() string {
	if o == nil || o.InspectionTaskId == nil {
		var ret string
		return ret
	}
	return *o.InspectionTaskId
}

// GetInspectionTaskIdOk returns a tuple with the InspectionTaskId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentTaskConclusion) GetInspectionTaskIdOk() (*string, bool) {
	if o == nil || o.InspectionTaskId == nil {
		return nil, false
	}
	return o.InspectionTaskId, true
}

// HasInspectionTaskId returns a boolean if a field has been set.
func (o *AgentTaskConclusion) HasInspectionTaskId() bool {
	return o != nil && o.InspectionTaskId != nil
}

// SetInspectionTaskId gets a reference to the given string and assigns it to the InspectionTaskId field.
func (o *AgentTaskConclusion) SetInspectionTaskId(v string) {
	o.InspectionTaskId = &v
}

// GetThemes returns the Themes field value if set, zero value otherwise.
func (o *AgentTaskConclusion) GetThemes() []InspectionDiagnosisTheme {
	if o == nil || o.Themes == nil {
		var ret []InspectionDiagnosisTheme
		return ret
	}
	return o.Themes
}

// GetThemesOk returns a tuple with the Themes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentTaskConclusion) GetThemesOk() (*[]InspectionDiagnosisTheme, bool) {
	if o == nil || o.Themes == nil {
		return nil, false
	}
	return &o.Themes, true
}

// HasThemes returns a boolean if a field has been set.
func (o *AgentTaskConclusion) HasThemes() bool {
	return o != nil && o.Themes != nil
}

// SetThemes gets a reference to the given []InspectionDiagnosisTheme and assigns it to the Themes field.
func (o *AgentTaskConclusion) SetThemes(v []InspectionDiagnosisTheme) {
	o.Themes = v
}

// GetComparison returns the Comparison field value if set, zero value otherwise.
func (o *AgentTaskConclusion) GetComparison() string {
	if o == nil || o.Comparison == nil {
		var ret string
		return ret
	}
	return *o.Comparison
}

// GetComparisonOk returns a tuple with the Comparison field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentTaskConclusion) GetComparisonOk() (*string, bool) {
	if o == nil || o.Comparison == nil {
		return nil, false
	}
	return o.Comparison, true
}

// HasComparison returns a boolean if a field has been set.
func (o *AgentTaskConclusion) HasComparison() bool {
	return o != nil && o.Comparison != nil
}

// SetComparison gets a reference to the given string and assigns it to the Comparison field.
func (o *AgentTaskConclusion) SetComparison(v string) {
	o.Comparison = &v
}

// GetRedSnapshot returns the RedSnapshot field value if set, zero value otherwise.
func (o *AgentTaskConclusion) GetRedSnapshot() InspectionRedSnapshot {
	if o == nil || o.RedSnapshot == nil {
		var ret InspectionRedSnapshot
		return ret
	}
	return *o.RedSnapshot
}

// GetRedSnapshotOk returns a tuple with the RedSnapshot field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentTaskConclusion) GetRedSnapshotOk() (*InspectionRedSnapshot, bool) {
	if o == nil || o.RedSnapshot == nil {
		return nil, false
	}
	return o.RedSnapshot, true
}

// HasRedSnapshot returns a boolean if a field has been set.
func (o *AgentTaskConclusion) HasRedSnapshot() bool {
	return o != nil && o.RedSnapshot != nil
}

// SetRedSnapshot gets a reference to the given InspectionRedSnapshot and assigns it to the RedSnapshot field.
func (o *AgentTaskConclusion) SetRedSnapshot(v InspectionRedSnapshot) {
	o.RedSnapshot = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o AgentTaskConclusion) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["rootCause"] = o.RootCause
	toSerialize["verdict"] = o.Verdict
	if o.Evidence != nil {
		toSerialize["evidence"] = o.Evidence
	}
	toSerialize["suggestions"] = o.Suggestions
	toSerialize["confidence"] = o.Confidence
	if o.InspectionTaskId != nil {
		toSerialize["inspectionTaskId"] = o.InspectionTaskId
	}
	if o.Themes != nil {
		toSerialize["themes"] = o.Themes
	}
	if o.Comparison != nil {
		toSerialize["comparison"] = o.Comparison
	}
	if o.RedSnapshot != nil {
		toSerialize["redSnapshot"] = o.RedSnapshot
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AgentTaskConclusion) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		RootCause        *string                    `json:"rootCause"`
		Verdict          *AgentTaskVerdict          `json:"verdict"`
		Evidence         []AgentTaskEvidenceItem    `json:"evidence,omitempty"`
		Suggestions      *[]string                  `json:"suggestions"`
		Confidence       *AgentTaskConfidence       `json:"confidence"`
		InspectionTaskId *string                    `json:"inspectionTaskId,omitempty"`
		Themes           []InspectionDiagnosisTheme `json:"themes,omitempty"`
		Comparison       *string                    `json:"comparison,omitempty"`
		RedSnapshot      *InspectionRedSnapshot     `json:"redSnapshot,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.RootCause == nil {
		return fmt.Errorf("required field rootCause missing")
	}
	if all.Verdict == nil {
		return fmt.Errorf("required field verdict missing")
	}
	if all.Suggestions == nil {
		return fmt.Errorf("required field suggestions missing")
	}
	if all.Confidence == nil {
		return fmt.Errorf("required field confidence missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"rootCause", "verdict", "evidence", "suggestions", "confidence", "inspectionTaskId", "themes", "comparison", "redSnapshot"})
	} else {
		return err
	}

	hasInvalidField := false
	o.RootCause = *all.RootCause
	if !all.Verdict.IsValid() {
		hasInvalidField = true
	} else {
		o.Verdict = *all.Verdict
	}
	o.Evidence = all.Evidence
	o.Suggestions = *all.Suggestions
	if !all.Confidence.IsValid() {
		hasInvalidField = true
	} else {
		o.Confidence = *all.Confidence
	}
	o.InspectionTaskId = all.InspectionTaskId
	o.Themes = all.Themes
	o.Comparison = all.Comparison
	if all.RedSnapshot != nil && all.RedSnapshot.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.RedSnapshot = all.RedSnapshot

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
