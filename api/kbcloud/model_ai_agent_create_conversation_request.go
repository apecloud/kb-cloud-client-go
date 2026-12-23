// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import "github.com/apecloud/kb-cloud-client-go/api/common"

type AiAgentCreateConversationRequest struct {
	// A fixed diagnosis execution. Access is checked on creation, read and each turn.
	ReportRef        *AiAgentReportRef `json:"reportRef,omitempty"`
	Title            *string           `json:"title,omitempty"`
	Model            *string           `json:"model,omitempty"`
	EntryClusterName *string           `json:"entryClusterName,omitempty"`
	// Optional creation-time context. When entryClusterName is omitted, the
	// first clusterName here binds the conversation to cluster diagnosis.
	//
	Contexts []AiAgentScope `json:"contexts,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAiAgentCreateConversationRequest instantiates a new AiAgentCreateConversationRequest object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAiAgentCreateConversationRequest() *AiAgentCreateConversationRequest {
	this := AiAgentCreateConversationRequest{}
	return &this
}

// NewAiAgentCreateConversationRequestWithDefaults instantiates a new AiAgentCreateConversationRequest object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAiAgentCreateConversationRequestWithDefaults() *AiAgentCreateConversationRequest {
	this := AiAgentCreateConversationRequest{}
	return &this
}

// GetReportRef returns the ReportRef field value if set, zero value otherwise.
func (o *AiAgentCreateConversationRequest) GetReportRef() AiAgentReportRef {
	if o == nil || o.ReportRef == nil {
		var ret AiAgentReportRef
		return ret
	}
	return *o.ReportRef
}

// GetReportRefOk returns a tuple with the ReportRef field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiAgentCreateConversationRequest) GetReportRefOk() (*AiAgentReportRef, bool) {
	if o == nil || o.ReportRef == nil {
		return nil, false
	}
	return o.ReportRef, true
}

// HasReportRef returns a boolean if a field has been set.
func (o *AiAgentCreateConversationRequest) HasReportRef() bool {
	return o != nil && o.ReportRef != nil
}

// SetReportRef gets a reference to the given AiAgentReportRef and assigns it to the ReportRef field.
func (o *AiAgentCreateConversationRequest) SetReportRef(v AiAgentReportRef) {
	o.ReportRef = &v
}

// GetTitle returns the Title field value if set, zero value otherwise.
func (o *AiAgentCreateConversationRequest) GetTitle() string {
	if o == nil || o.Title == nil {
		var ret string
		return ret
	}
	return *o.Title
}

// GetTitleOk returns a tuple with the Title field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiAgentCreateConversationRequest) GetTitleOk() (*string, bool) {
	if o == nil || o.Title == nil {
		return nil, false
	}
	return o.Title, true
}

// HasTitle returns a boolean if a field has been set.
func (o *AiAgentCreateConversationRequest) HasTitle() bool {
	return o != nil && o.Title != nil
}

// SetTitle gets a reference to the given string and assigns it to the Title field.
func (o *AiAgentCreateConversationRequest) SetTitle(v string) {
	o.Title = &v
}

// GetModel returns the Model field value if set, zero value otherwise.
func (o *AiAgentCreateConversationRequest) GetModel() string {
	if o == nil || o.Model == nil {
		var ret string
		return ret
	}
	return *o.Model
}

// GetModelOk returns a tuple with the Model field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiAgentCreateConversationRequest) GetModelOk() (*string, bool) {
	if o == nil || o.Model == nil {
		return nil, false
	}
	return o.Model, true
}

// HasModel returns a boolean if a field has been set.
func (o *AiAgentCreateConversationRequest) HasModel() bool {
	return o != nil && o.Model != nil
}

// SetModel gets a reference to the given string and assigns it to the Model field.
func (o *AiAgentCreateConversationRequest) SetModel(v string) {
	o.Model = &v
}

// GetEntryClusterName returns the EntryClusterName field value if set, zero value otherwise.
func (o *AiAgentCreateConversationRequest) GetEntryClusterName() string {
	if o == nil || o.EntryClusterName == nil {
		var ret string
		return ret
	}
	return *o.EntryClusterName
}

// GetEntryClusterNameOk returns a tuple with the EntryClusterName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiAgentCreateConversationRequest) GetEntryClusterNameOk() (*string, bool) {
	if o == nil || o.EntryClusterName == nil {
		return nil, false
	}
	return o.EntryClusterName, true
}

// HasEntryClusterName returns a boolean if a field has been set.
func (o *AiAgentCreateConversationRequest) HasEntryClusterName() bool {
	return o != nil && o.EntryClusterName != nil
}

// SetEntryClusterName gets a reference to the given string and assigns it to the EntryClusterName field.
func (o *AiAgentCreateConversationRequest) SetEntryClusterName(v string) {
	o.EntryClusterName = &v
}

// GetContexts returns the Contexts field value if set, zero value otherwise.
func (o *AiAgentCreateConversationRequest) GetContexts() []AiAgentScope {
	if o == nil || o.Contexts == nil {
		var ret []AiAgentScope
		return ret
	}
	return o.Contexts
}

// GetContextsOk returns a tuple with the Contexts field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiAgentCreateConversationRequest) GetContextsOk() (*[]AiAgentScope, bool) {
	if o == nil || o.Contexts == nil {
		return nil, false
	}
	return &o.Contexts, true
}

// HasContexts returns a boolean if a field has been set.
func (o *AiAgentCreateConversationRequest) HasContexts() bool {
	return o != nil && o.Contexts != nil
}

// SetContexts gets a reference to the given []AiAgentScope and assigns it to the Contexts field.
func (o *AiAgentCreateConversationRequest) SetContexts(v []AiAgentScope) {
	o.Contexts = v
}

// MarshalJSON serializes the struct using spec logic.
func (o AiAgentCreateConversationRequest) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.ReportRef != nil {
		toSerialize["reportRef"] = o.ReportRef
	}
	if o.Title != nil {
		toSerialize["title"] = o.Title
	}
	if o.Model != nil {
		toSerialize["model"] = o.Model
	}
	if o.EntryClusterName != nil {
		toSerialize["entryClusterName"] = o.EntryClusterName
	}
	if o.Contexts != nil {
		toSerialize["contexts"] = o.Contexts
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AiAgentCreateConversationRequest) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ReportRef        *AiAgentReportRef `json:"reportRef,omitempty"`
		Title            *string           `json:"title,omitempty"`
		Model            *string           `json:"model,omitempty"`
		EntryClusterName *string           `json:"entryClusterName,omitempty"`
		Contexts         []AiAgentScope    `json:"contexts,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"reportRef", "title", "model", "entryClusterName", "contexts"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.ReportRef != nil && all.ReportRef.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.ReportRef = all.ReportRef
	o.Title = all.Title
	o.Model = all.Model
	o.EntryClusterName = all.EntryClusterName
	o.Contexts = all.Contexts

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
