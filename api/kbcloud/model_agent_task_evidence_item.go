// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import "github.com/apecloud/kb-cloud-client-go/api/common"

// AgentTaskEvidenceItem one verifiable fact backing the conclusion
type AgentTaskEvidenceItem struct {
	// the fact the investigation asserts
	Statement *string `json:"statement,omitempty"`
	// verifiable reference behind one evidence item
	Source *AgentTaskEvidenceSource `json:"source,omitempty"`
	// summary of what was actually observed at the source
	Observation *string `json:"observation,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAgentTaskEvidenceItem instantiates a new AgentTaskEvidenceItem object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAgentTaskEvidenceItem() *AgentTaskEvidenceItem {
	this := AgentTaskEvidenceItem{}
	return &this
}

// NewAgentTaskEvidenceItemWithDefaults instantiates a new AgentTaskEvidenceItem object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAgentTaskEvidenceItemWithDefaults() *AgentTaskEvidenceItem {
	this := AgentTaskEvidenceItem{}
	return &this
}

// GetStatement returns the Statement field value if set, zero value otherwise.
func (o *AgentTaskEvidenceItem) GetStatement() string {
	if o == nil || o.Statement == nil {
		var ret string
		return ret
	}
	return *o.Statement
}

// GetStatementOk returns a tuple with the Statement field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentTaskEvidenceItem) GetStatementOk() (*string, bool) {
	if o == nil || o.Statement == nil {
		return nil, false
	}
	return o.Statement, true
}

// HasStatement returns a boolean if a field has been set.
func (o *AgentTaskEvidenceItem) HasStatement() bool {
	return o != nil && o.Statement != nil
}

// SetStatement gets a reference to the given string and assigns it to the Statement field.
func (o *AgentTaskEvidenceItem) SetStatement(v string) {
	o.Statement = &v
}

// GetSource returns the Source field value if set, zero value otherwise.
func (o *AgentTaskEvidenceItem) GetSource() AgentTaskEvidenceSource {
	if o == nil || o.Source == nil {
		var ret AgentTaskEvidenceSource
		return ret
	}
	return *o.Source
}

// GetSourceOk returns a tuple with the Source field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentTaskEvidenceItem) GetSourceOk() (*AgentTaskEvidenceSource, bool) {
	if o == nil || o.Source == nil {
		return nil, false
	}
	return o.Source, true
}

// HasSource returns a boolean if a field has been set.
func (o *AgentTaskEvidenceItem) HasSource() bool {
	return o != nil && o.Source != nil
}

// SetSource gets a reference to the given AgentTaskEvidenceSource and assigns it to the Source field.
func (o *AgentTaskEvidenceItem) SetSource(v AgentTaskEvidenceSource) {
	o.Source = &v
}

// GetObservation returns the Observation field value if set, zero value otherwise.
func (o *AgentTaskEvidenceItem) GetObservation() string {
	if o == nil || o.Observation == nil {
		var ret string
		return ret
	}
	return *o.Observation
}

// GetObservationOk returns a tuple with the Observation field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentTaskEvidenceItem) GetObservationOk() (*string, bool) {
	if o == nil || o.Observation == nil {
		return nil, false
	}
	return o.Observation, true
}

// HasObservation returns a boolean if a field has been set.
func (o *AgentTaskEvidenceItem) HasObservation() bool {
	return o != nil && o.Observation != nil
}

// SetObservation gets a reference to the given string and assigns it to the Observation field.
func (o *AgentTaskEvidenceItem) SetObservation(v string) {
	o.Observation = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o AgentTaskEvidenceItem) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.Statement != nil {
		toSerialize["statement"] = o.Statement
	}
	if o.Source != nil {
		toSerialize["source"] = o.Source
	}
	if o.Observation != nil {
		toSerialize["observation"] = o.Observation
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AgentTaskEvidenceItem) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Statement   *string                  `json:"statement,omitempty"`
		Source      *AgentTaskEvidenceSource `json:"source,omitempty"`
		Observation *string                  `json:"observation,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"statement", "source", "observation"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Statement = all.Statement
	if all.Source != nil && all.Source.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Source = all.Source
	o.Observation = all.Observation

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
