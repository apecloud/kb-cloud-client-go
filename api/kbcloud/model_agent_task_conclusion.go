// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import "github.com/apecloud/kb-cloud-client-go/api/common"

// AgentTaskConclusion machine-readable attribution produced by the task, passed through verbatim. Evidence entries the engine emitted as plain strings surface as statement-only items.
type AgentTaskConclusion struct {
	RootCause *string `json:"rootCause,omitempty"`
	// investigation verdict of a succeeded task; empty when the phase carries no verdict
	Verdict     *AgentTaskVerdict       `json:"verdict,omitempty"`
	Evidence    []AgentTaskEvidenceItem `json:"evidence,omitempty"`
	Suggestions []string                `json:"suggestions,omitempty"`
	// confidence the engine declares in its conclusion
	Confidence *AgentTaskConfidence `json:"confidence,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAgentTaskConclusion instantiates a new AgentTaskConclusion object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAgentTaskConclusion() *AgentTaskConclusion {
	this := AgentTaskConclusion{}
	return &this
}

// NewAgentTaskConclusionWithDefaults instantiates a new AgentTaskConclusion object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAgentTaskConclusionWithDefaults() *AgentTaskConclusion {
	this := AgentTaskConclusion{}
	return &this
}

// GetRootCause returns the RootCause field value if set, zero value otherwise.
func (o *AgentTaskConclusion) GetRootCause() string {
	if o == nil || o.RootCause == nil {
		var ret string
		return ret
	}
	return *o.RootCause
}

// GetRootCauseOk returns a tuple with the RootCause field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentTaskConclusion) GetRootCauseOk() (*string, bool) {
	if o == nil || o.RootCause == nil {
		return nil, false
	}
	return o.RootCause, true
}

// HasRootCause returns a boolean if a field has been set.
func (o *AgentTaskConclusion) HasRootCause() bool {
	return o != nil && o.RootCause != nil
}

// SetRootCause gets a reference to the given string and assigns it to the RootCause field.
func (o *AgentTaskConclusion) SetRootCause(v string) {
	o.RootCause = &v
}

// GetVerdict returns the Verdict field value if set, zero value otherwise.
func (o *AgentTaskConclusion) GetVerdict() AgentTaskVerdict {
	if o == nil || o.Verdict == nil {
		var ret AgentTaskVerdict
		return ret
	}
	return *o.Verdict
}

// GetVerdictOk returns a tuple with the Verdict field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentTaskConclusion) GetVerdictOk() (*AgentTaskVerdict, bool) {
	if o == nil || o.Verdict == nil {
		return nil, false
	}
	return o.Verdict, true
}

// HasVerdict returns a boolean if a field has been set.
func (o *AgentTaskConclusion) HasVerdict() bool {
	return o != nil && o.Verdict != nil
}

// SetVerdict gets a reference to the given AgentTaskVerdict and assigns it to the Verdict field.
func (o *AgentTaskConclusion) SetVerdict(v AgentTaskVerdict) {
	o.Verdict = &v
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

// GetSuggestions returns the Suggestions field value if set, zero value otherwise.
func (o *AgentTaskConclusion) GetSuggestions() []string {
	if o == nil || o.Suggestions == nil {
		var ret []string
		return ret
	}
	return o.Suggestions
}

// GetSuggestionsOk returns a tuple with the Suggestions field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentTaskConclusion) GetSuggestionsOk() (*[]string, bool) {
	if o == nil || o.Suggestions == nil {
		return nil, false
	}
	return &o.Suggestions, true
}

// HasSuggestions returns a boolean if a field has been set.
func (o *AgentTaskConclusion) HasSuggestions() bool {
	return o != nil && o.Suggestions != nil
}

// SetSuggestions gets a reference to the given []string and assigns it to the Suggestions field.
func (o *AgentTaskConclusion) SetSuggestions(v []string) {
	o.Suggestions = v
}

// GetConfidence returns the Confidence field value if set, zero value otherwise.
func (o *AgentTaskConclusion) GetConfidence() AgentTaskConfidence {
	if o == nil || o.Confidence == nil {
		var ret AgentTaskConfidence
		return ret
	}
	return *o.Confidence
}

// GetConfidenceOk returns a tuple with the Confidence field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentTaskConclusion) GetConfidenceOk() (*AgentTaskConfidence, bool) {
	if o == nil || o.Confidence == nil {
		return nil, false
	}
	return o.Confidence, true
}

// HasConfidence returns a boolean if a field has been set.
func (o *AgentTaskConclusion) HasConfidence() bool {
	return o != nil && o.Confidence != nil
}

// SetConfidence gets a reference to the given AgentTaskConfidence and assigns it to the Confidence field.
func (o *AgentTaskConclusion) SetConfidence(v AgentTaskConfidence) {
	o.Confidence = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o AgentTaskConclusion) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.RootCause != nil {
		toSerialize["rootCause"] = o.RootCause
	}
	if o.Verdict != nil {
		toSerialize["verdict"] = o.Verdict
	}
	if o.Evidence != nil {
		toSerialize["evidence"] = o.Evidence
	}
	if o.Suggestions != nil {
		toSerialize["suggestions"] = o.Suggestions
	}
	if o.Confidence != nil {
		toSerialize["confidence"] = o.Confidence
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AgentTaskConclusion) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		RootCause   *string                 `json:"rootCause,omitempty"`
		Verdict     *AgentTaskVerdict       `json:"verdict,omitempty"`
		Evidence    []AgentTaskEvidenceItem `json:"evidence,omitempty"`
		Suggestions []string                `json:"suggestions,omitempty"`
		Confidence  *AgentTaskConfidence    `json:"confidence,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"rootCause", "verdict", "evidence", "suggestions", "confidence"})
	} else {
		return err
	}

	hasInvalidField := false
	o.RootCause = all.RootCause
	if all.Verdict != nil && !all.Verdict.IsValid() {
		hasInvalidField = true
	} else {
		o.Verdict = all.Verdict
	}
	o.Evidence = all.Evidence
	o.Suggestions = all.Suggestions
	if all.Confidence != nil && !all.Confidence.IsValid() {
		hasInvalidField = true
	} else {
		o.Confidence = all.Confidence
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
