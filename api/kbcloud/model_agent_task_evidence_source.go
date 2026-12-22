// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import "github.com/apecloud/kb-cloud-client-go/api/common"

// AgentTaskEvidenceSource verifiable reference behind one evidence item
type AgentTaskEvidenceSource struct {
	// kind of source an evidence item was observed in
	Type *AgentTaskEvidenceSourceType `json:"type,omitempty"`
	// Exact tool_call_id for tool_call or the decimal inspection task item ID from this execution for inspection_item.
	Ref *string `json:"ref,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAgentTaskEvidenceSource instantiates a new AgentTaskEvidenceSource object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAgentTaskEvidenceSource() *AgentTaskEvidenceSource {
	this := AgentTaskEvidenceSource{}
	return &this
}

// NewAgentTaskEvidenceSourceWithDefaults instantiates a new AgentTaskEvidenceSource object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAgentTaskEvidenceSourceWithDefaults() *AgentTaskEvidenceSource {
	this := AgentTaskEvidenceSource{}
	return &this
}

// GetType returns the Type field value if set, zero value otherwise.
func (o *AgentTaskEvidenceSource) GetType() AgentTaskEvidenceSourceType {
	if o == nil || o.Type == nil {
		var ret AgentTaskEvidenceSourceType
		return ret
	}
	return *o.Type
}

// GetTypeOk returns a tuple with the Type field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentTaskEvidenceSource) GetTypeOk() (*AgentTaskEvidenceSourceType, bool) {
	if o == nil || o.Type == nil {
		return nil, false
	}
	return o.Type, true
}

// HasType returns a boolean if a field has been set.
func (o *AgentTaskEvidenceSource) HasType() bool {
	return o != nil && o.Type != nil
}

// SetType gets a reference to the given AgentTaskEvidenceSourceType and assigns it to the Type field.
func (o *AgentTaskEvidenceSource) SetType(v AgentTaskEvidenceSourceType) {
	o.Type = &v
}

// GetRef returns the Ref field value if set, zero value otherwise.
func (o *AgentTaskEvidenceSource) GetRef() string {
	if o == nil || o.Ref == nil {
		var ret string
		return ret
	}
	return *o.Ref
}

// GetRefOk returns a tuple with the Ref field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentTaskEvidenceSource) GetRefOk() (*string, bool) {
	if o == nil || o.Ref == nil {
		return nil, false
	}
	return o.Ref, true
}

// HasRef returns a boolean if a field has been set.
func (o *AgentTaskEvidenceSource) HasRef() bool {
	return o != nil && o.Ref != nil
}

// SetRef gets a reference to the given string and assigns it to the Ref field.
func (o *AgentTaskEvidenceSource) SetRef(v string) {
	o.Ref = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o AgentTaskEvidenceSource) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.Type != nil {
		toSerialize["type"] = o.Type
	}
	if o.Ref != nil {
		toSerialize["ref"] = o.Ref
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AgentTaskEvidenceSource) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Type *AgentTaskEvidenceSourceType `json:"type,omitempty"`
		Ref  *string                      `json:"ref,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"type", "ref"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Type != nil && !all.Type.IsValid() {
		hasInvalidField = true
	} else {
		o.Type = all.Type
	}
	o.Ref = all.Ref

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
