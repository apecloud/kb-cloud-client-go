// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"
	"time"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type AiAgentConversation struct {
	// A fixed diagnosis execution. Access is checked on creation, read and each turn.
	ReportRef      *AiAgentReportRef `json:"reportRef,omitempty"`
	ConversationId string            `json:"conversationId"`
	// Identifies the active turn for conditional force deletion.
	ActiveTurnId     *string              `json:"activeTurnId,omitempty"`
	EntryClusterName *string              `json:"entryClusterName,omitempty"`
	AgentMode        *AiAgentMode         `json:"agentMode,omitempty"`
	AgentProfile     *AiAgentProfile      `json:"agent_profile,omitempty"`
	ContextState     *AiAgentContextState `json:"contextState,omitempty"`
	// Safe display label for the conversation scope. It does not expose profile paths, skills paths, credentials, or endpoints.
	ScopeLabel    *string                   `json:"scopeLabel,omitempty"`
	Title         *string                   `json:"title,omitempty"`
	Status        AiAgentConversationStatus `json:"status"`
	RuntimeStatus *AiAgentRuntimeStatusCode `json:"runtimeStatus,omitempty"`
	Model         *string                   `json:"model,omitempty"`
	CreatedAt     time.Time                 `json:"createdAt"`
	UpdatedAt     time.Time                 `json:"updatedAt"`
	LastMessage   *AiAgentMessage           `json:"lastMessage,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAiAgentConversation instantiates a new AiAgentConversation object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAiAgentConversation(conversationId string, status AiAgentConversationStatus, createdAt time.Time, updatedAt time.Time) *AiAgentConversation {
	this := AiAgentConversation{}
	this.ConversationId = conversationId
	this.Status = status
	this.CreatedAt = createdAt
	this.UpdatedAt = updatedAt
	return &this
}

// NewAiAgentConversationWithDefaults instantiates a new AiAgentConversation object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAiAgentConversationWithDefaults() *AiAgentConversation {
	this := AiAgentConversation{}
	return &this
}

// GetReportRef returns the ReportRef field value if set, zero value otherwise.
func (o *AiAgentConversation) GetReportRef() AiAgentReportRef {
	if o == nil || o.ReportRef == nil {
		var ret AiAgentReportRef
		return ret
	}
	return *o.ReportRef
}

// GetReportRefOk returns a tuple with the ReportRef field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiAgentConversation) GetReportRefOk() (*AiAgentReportRef, bool) {
	if o == nil || o.ReportRef == nil {
		return nil, false
	}
	return o.ReportRef, true
}

// HasReportRef returns a boolean if a field has been set.
func (o *AiAgentConversation) HasReportRef() bool {
	return o != nil && o.ReportRef != nil
}

// SetReportRef gets a reference to the given AiAgentReportRef and assigns it to the ReportRef field.
func (o *AiAgentConversation) SetReportRef(v AiAgentReportRef) {
	o.ReportRef = &v
}

// GetConversationId returns the ConversationId field value.
func (o *AiAgentConversation) GetConversationId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.ConversationId
}

// GetConversationIdOk returns a tuple with the ConversationId field value
// and a boolean to check if the value has been set.
func (o *AiAgentConversation) GetConversationIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ConversationId, true
}

// SetConversationId sets field value.
func (o *AiAgentConversation) SetConversationId(v string) {
	o.ConversationId = v
}

// GetActiveTurnId returns the ActiveTurnId field value if set, zero value otherwise.
func (o *AiAgentConversation) GetActiveTurnId() string {
	if o == nil || o.ActiveTurnId == nil {
		var ret string
		return ret
	}
	return *o.ActiveTurnId
}

// GetActiveTurnIdOk returns a tuple with the ActiveTurnId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiAgentConversation) GetActiveTurnIdOk() (*string, bool) {
	if o == nil || o.ActiveTurnId == nil {
		return nil, false
	}
	return o.ActiveTurnId, true
}

// HasActiveTurnId returns a boolean if a field has been set.
func (o *AiAgentConversation) HasActiveTurnId() bool {
	return o != nil && o.ActiveTurnId != nil
}

// SetActiveTurnId gets a reference to the given string and assigns it to the ActiveTurnId field.
func (o *AiAgentConversation) SetActiveTurnId(v string) {
	o.ActiveTurnId = &v
}

// GetEntryClusterName returns the EntryClusterName field value if set, zero value otherwise.
func (o *AiAgentConversation) GetEntryClusterName() string {
	if o == nil || o.EntryClusterName == nil {
		var ret string
		return ret
	}
	return *o.EntryClusterName
}

// GetEntryClusterNameOk returns a tuple with the EntryClusterName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiAgentConversation) GetEntryClusterNameOk() (*string, bool) {
	if o == nil || o.EntryClusterName == nil {
		return nil, false
	}
	return o.EntryClusterName, true
}

// HasEntryClusterName returns a boolean if a field has been set.
func (o *AiAgentConversation) HasEntryClusterName() bool {
	return o != nil && o.EntryClusterName != nil
}

// SetEntryClusterName gets a reference to the given string and assigns it to the EntryClusterName field.
func (o *AiAgentConversation) SetEntryClusterName(v string) {
	o.EntryClusterName = &v
}

// GetAgentMode returns the AgentMode field value if set, zero value otherwise.
func (o *AiAgentConversation) GetAgentMode() AiAgentMode {
	if o == nil || o.AgentMode == nil {
		var ret AiAgentMode
		return ret
	}
	return *o.AgentMode
}

// GetAgentModeOk returns a tuple with the AgentMode field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiAgentConversation) GetAgentModeOk() (*AiAgentMode, bool) {
	if o == nil || o.AgentMode == nil {
		return nil, false
	}
	return o.AgentMode, true
}

// HasAgentMode returns a boolean if a field has been set.
func (o *AiAgentConversation) HasAgentMode() bool {
	return o != nil && o.AgentMode != nil
}

// SetAgentMode gets a reference to the given AiAgentMode and assigns it to the AgentMode field.
func (o *AiAgentConversation) SetAgentMode(v AiAgentMode) {
	o.AgentMode = &v
}

// GetAgentProfile returns the AgentProfile field value if set, zero value otherwise.
func (o *AiAgentConversation) GetAgentProfile() AiAgentProfile {
	if o == nil || o.AgentProfile == nil {
		var ret AiAgentProfile
		return ret
	}
	return *o.AgentProfile
}

// GetAgentProfileOk returns a tuple with the AgentProfile field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiAgentConversation) GetAgentProfileOk() (*AiAgentProfile, bool) {
	if o == nil || o.AgentProfile == nil {
		return nil, false
	}
	return o.AgentProfile, true
}

// HasAgentProfile returns a boolean if a field has been set.
func (o *AiAgentConversation) HasAgentProfile() bool {
	return o != nil && o.AgentProfile != nil
}

// SetAgentProfile gets a reference to the given AiAgentProfile and assigns it to the AgentProfile field.
func (o *AiAgentConversation) SetAgentProfile(v AiAgentProfile) {
	o.AgentProfile = &v
}

// GetContextState returns the ContextState field value if set, zero value otherwise.
func (o *AiAgentConversation) GetContextState() AiAgentContextState {
	if o == nil || o.ContextState == nil {
		var ret AiAgentContextState
		return ret
	}
	return *o.ContextState
}

// GetContextStateOk returns a tuple with the ContextState field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiAgentConversation) GetContextStateOk() (*AiAgentContextState, bool) {
	if o == nil || o.ContextState == nil {
		return nil, false
	}
	return o.ContextState, true
}

// HasContextState returns a boolean if a field has been set.
func (o *AiAgentConversation) HasContextState() bool {
	return o != nil && o.ContextState != nil
}

// SetContextState gets a reference to the given AiAgentContextState and assigns it to the ContextState field.
func (o *AiAgentConversation) SetContextState(v AiAgentContextState) {
	o.ContextState = &v
}

// GetScopeLabel returns the ScopeLabel field value if set, zero value otherwise.
func (o *AiAgentConversation) GetScopeLabel() string {
	if o == nil || o.ScopeLabel == nil {
		var ret string
		return ret
	}
	return *o.ScopeLabel
}

// GetScopeLabelOk returns a tuple with the ScopeLabel field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiAgentConversation) GetScopeLabelOk() (*string, bool) {
	if o == nil || o.ScopeLabel == nil {
		return nil, false
	}
	return o.ScopeLabel, true
}

// HasScopeLabel returns a boolean if a field has been set.
func (o *AiAgentConversation) HasScopeLabel() bool {
	return o != nil && o.ScopeLabel != nil
}

// SetScopeLabel gets a reference to the given string and assigns it to the ScopeLabel field.
func (o *AiAgentConversation) SetScopeLabel(v string) {
	o.ScopeLabel = &v
}

// GetTitle returns the Title field value if set, zero value otherwise.
func (o *AiAgentConversation) GetTitle() string {
	if o == nil || o.Title == nil {
		var ret string
		return ret
	}
	return *o.Title
}

// GetTitleOk returns a tuple with the Title field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiAgentConversation) GetTitleOk() (*string, bool) {
	if o == nil || o.Title == nil {
		return nil, false
	}
	return o.Title, true
}

// HasTitle returns a boolean if a field has been set.
func (o *AiAgentConversation) HasTitle() bool {
	return o != nil && o.Title != nil
}

// SetTitle gets a reference to the given string and assigns it to the Title field.
func (o *AiAgentConversation) SetTitle(v string) {
	o.Title = &v
}

// GetStatus returns the Status field value.
func (o *AiAgentConversation) GetStatus() AiAgentConversationStatus {
	if o == nil {
		var ret AiAgentConversationStatus
		return ret
	}
	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *AiAgentConversation) GetStatusOk() (*AiAgentConversationStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value.
func (o *AiAgentConversation) SetStatus(v AiAgentConversationStatus) {
	o.Status = v
}

// GetRuntimeStatus returns the RuntimeStatus field value if set, zero value otherwise.
func (o *AiAgentConversation) GetRuntimeStatus() AiAgentRuntimeStatusCode {
	if o == nil || o.RuntimeStatus == nil {
		var ret AiAgentRuntimeStatusCode
		return ret
	}
	return *o.RuntimeStatus
}

// GetRuntimeStatusOk returns a tuple with the RuntimeStatus field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiAgentConversation) GetRuntimeStatusOk() (*AiAgentRuntimeStatusCode, bool) {
	if o == nil || o.RuntimeStatus == nil {
		return nil, false
	}
	return o.RuntimeStatus, true
}

// HasRuntimeStatus returns a boolean if a field has been set.
func (o *AiAgentConversation) HasRuntimeStatus() bool {
	return o != nil && o.RuntimeStatus != nil
}

// SetRuntimeStatus gets a reference to the given AiAgentRuntimeStatusCode and assigns it to the RuntimeStatus field.
func (o *AiAgentConversation) SetRuntimeStatus(v AiAgentRuntimeStatusCode) {
	o.RuntimeStatus = &v
}

// GetModel returns the Model field value if set, zero value otherwise.
func (o *AiAgentConversation) GetModel() string {
	if o == nil || o.Model == nil {
		var ret string
		return ret
	}
	return *o.Model
}

// GetModelOk returns a tuple with the Model field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiAgentConversation) GetModelOk() (*string, bool) {
	if o == nil || o.Model == nil {
		return nil, false
	}
	return o.Model, true
}

// HasModel returns a boolean if a field has been set.
func (o *AiAgentConversation) HasModel() bool {
	return o != nil && o.Model != nil
}

// SetModel gets a reference to the given string and assigns it to the Model field.
func (o *AiAgentConversation) SetModel(v string) {
	o.Model = &v
}

// GetCreatedAt returns the CreatedAt field value.
func (o *AiAgentConversation) GetCreatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *AiAgentConversation) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value.
func (o *AiAgentConversation) SetCreatedAt(v time.Time) {
	o.CreatedAt = v
}

// GetUpdatedAt returns the UpdatedAt field value.
func (o *AiAgentConversation) GetUpdatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.UpdatedAt
}

// GetUpdatedAtOk returns a tuple with the UpdatedAt field value
// and a boolean to check if the value has been set.
func (o *AiAgentConversation) GetUpdatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.UpdatedAt, true
}

// SetUpdatedAt sets field value.
func (o *AiAgentConversation) SetUpdatedAt(v time.Time) {
	o.UpdatedAt = v
}

// GetLastMessage returns the LastMessage field value if set, zero value otherwise.
func (o *AiAgentConversation) GetLastMessage() AiAgentMessage {
	if o == nil || o.LastMessage == nil {
		var ret AiAgentMessage
		return ret
	}
	return *o.LastMessage
}

// GetLastMessageOk returns a tuple with the LastMessage field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiAgentConversation) GetLastMessageOk() (*AiAgentMessage, bool) {
	if o == nil || o.LastMessage == nil {
		return nil, false
	}
	return o.LastMessage, true
}

// HasLastMessage returns a boolean if a field has been set.
func (o *AiAgentConversation) HasLastMessage() bool {
	return o != nil && o.LastMessage != nil
}

// SetLastMessage gets a reference to the given AiAgentMessage and assigns it to the LastMessage field.
func (o *AiAgentConversation) SetLastMessage(v AiAgentMessage) {
	o.LastMessage = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o AiAgentConversation) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.ReportRef != nil {
		toSerialize["reportRef"] = o.ReportRef
	}
	toSerialize["conversationId"] = o.ConversationId
	if o.ActiveTurnId != nil {
		toSerialize["activeTurnId"] = o.ActiveTurnId
	}
	if o.EntryClusterName != nil {
		toSerialize["entryClusterName"] = o.EntryClusterName
	}
	if o.AgentMode != nil {
		toSerialize["agentMode"] = o.AgentMode
	}
	if o.AgentProfile != nil {
		toSerialize["agent_profile"] = o.AgentProfile
	}
	if o.ContextState != nil {
		toSerialize["contextState"] = o.ContextState
	}
	if o.ScopeLabel != nil {
		toSerialize["scopeLabel"] = o.ScopeLabel
	}
	if o.Title != nil {
		toSerialize["title"] = o.Title
	}
	toSerialize["status"] = o.Status
	if o.RuntimeStatus != nil {
		toSerialize["runtimeStatus"] = o.RuntimeStatus
	}
	if o.Model != nil {
		toSerialize["model"] = o.Model
	}
	if o.CreatedAt.Nanosecond() == 0 {
		toSerialize["createdAt"] = o.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["createdAt"] = o.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	if o.UpdatedAt.Nanosecond() == 0 {
		toSerialize["updatedAt"] = o.UpdatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["updatedAt"] = o.UpdatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	if o.LastMessage != nil {
		toSerialize["lastMessage"] = o.LastMessage
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AiAgentConversation) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ReportRef        *AiAgentReportRef          `json:"reportRef,omitempty"`
		ConversationId   *string                    `json:"conversationId"`
		ActiveTurnId     *string                    `json:"activeTurnId,omitempty"`
		EntryClusterName *string                    `json:"entryClusterName,omitempty"`
		AgentMode        *AiAgentMode               `json:"agentMode,omitempty"`
		AgentProfile     *AiAgentProfile            `json:"agent_profile,omitempty"`
		ContextState     *AiAgentContextState       `json:"contextState,omitempty"`
		ScopeLabel       *string                    `json:"scopeLabel,omitempty"`
		Title            *string                    `json:"title,omitempty"`
		Status           *AiAgentConversationStatus `json:"status"`
		RuntimeStatus    *AiAgentRuntimeStatusCode  `json:"runtimeStatus,omitempty"`
		Model            *string                    `json:"model,omitempty"`
		CreatedAt        *time.Time                 `json:"createdAt"`
		UpdatedAt        *time.Time                 `json:"updatedAt"`
		LastMessage      *AiAgentMessage            `json:"lastMessage,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.ConversationId == nil {
		return fmt.Errorf("required field conversationId missing")
	}
	if all.Status == nil {
		return fmt.Errorf("required field status missing")
	}
	if all.CreatedAt == nil {
		return fmt.Errorf("required field createdAt missing")
	}
	if all.UpdatedAt == nil {
		return fmt.Errorf("required field updatedAt missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"reportRef", "conversationId", "activeTurnId", "entryClusterName", "agentMode", "agent_profile", "contextState", "scopeLabel", "title", "status", "runtimeStatus", "model", "createdAt", "updatedAt", "lastMessage"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.ReportRef != nil && all.ReportRef.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.ReportRef = all.ReportRef
	o.ConversationId = *all.ConversationId
	o.ActiveTurnId = all.ActiveTurnId
	o.EntryClusterName = all.EntryClusterName
	if all.AgentMode != nil && !all.AgentMode.IsValid() {
		hasInvalidField = true
	} else {
		o.AgentMode = all.AgentMode
	}
	if all.AgentProfile != nil && !all.AgentProfile.IsValid() {
		hasInvalidField = true
	} else {
		o.AgentProfile = all.AgentProfile
	}
	if all.ContextState != nil && !all.ContextState.IsValid() {
		hasInvalidField = true
	} else {
		o.ContextState = all.ContextState
	}
	o.ScopeLabel = all.ScopeLabel
	o.Title = all.Title
	if !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = *all.Status
	}
	if all.RuntimeStatus != nil && !all.RuntimeStatus.IsValid() {
		hasInvalidField = true
	} else {
		o.RuntimeStatus = all.RuntimeStatus
	}
	o.Model = all.Model
	o.CreatedAt = *all.CreatedAt
	o.UpdatedAt = *all.UpdatedAt
	if all.LastMessage != nil && all.LastMessage.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.LastMessage = all.LastMessage

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
