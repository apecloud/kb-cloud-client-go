// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"
	"time"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// AgentTaskProgressItem One recorded tool check, without tool names, arguments or output.
type AgentTaskProgressItem struct {
	// Stable check sequence within this execution, ordered by start. Gaps are allowed.
	Seq int64 `json:"seq"`
	// Time the check started, when observed.
	StartedAt  *time.Time              `json:"startedAt,omitempty"`
	Kind       AgentTaskProgressKind   `json:"kind"`
	Status     AgentTaskProgressStatus `json:"status"`
	DurationMs *int64                  `json:"durationMs,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAgentTaskProgressItem instantiates a new AgentTaskProgressItem object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAgentTaskProgressItem(seq int64, kind AgentTaskProgressKind, status AgentTaskProgressStatus) *AgentTaskProgressItem {
	this := AgentTaskProgressItem{}
	this.Seq = seq
	this.Kind = kind
	this.Status = status
	return &this
}

// NewAgentTaskProgressItemWithDefaults instantiates a new AgentTaskProgressItem object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAgentTaskProgressItemWithDefaults() *AgentTaskProgressItem {
	this := AgentTaskProgressItem{}
	return &this
}

// GetSeq returns the Seq field value.
func (o *AgentTaskProgressItem) GetSeq() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Seq
}

// GetSeqOk returns a tuple with the Seq field value
// and a boolean to check if the value has been set.
func (o *AgentTaskProgressItem) GetSeqOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Seq, true
}

// SetSeq sets field value.
func (o *AgentTaskProgressItem) SetSeq(v int64) {
	o.Seq = v
}

// GetStartedAt returns the StartedAt field value if set, zero value otherwise.
func (o *AgentTaskProgressItem) GetStartedAt() time.Time {
	if o == nil || o.StartedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.StartedAt
}

// GetStartedAtOk returns a tuple with the StartedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentTaskProgressItem) GetStartedAtOk() (*time.Time, bool) {
	if o == nil || o.StartedAt == nil {
		return nil, false
	}
	return o.StartedAt, true
}

// HasStartedAt returns a boolean if a field has been set.
func (o *AgentTaskProgressItem) HasStartedAt() bool {
	return o != nil && o.StartedAt != nil
}

// SetStartedAt gets a reference to the given time.Time and assigns it to the StartedAt field.
func (o *AgentTaskProgressItem) SetStartedAt(v time.Time) {
	o.StartedAt = &v
}

// GetKind returns the Kind field value.
func (o *AgentTaskProgressItem) GetKind() AgentTaskProgressKind {
	if o == nil {
		var ret AgentTaskProgressKind
		return ret
	}
	return o.Kind
}

// GetKindOk returns a tuple with the Kind field value
// and a boolean to check if the value has been set.
func (o *AgentTaskProgressItem) GetKindOk() (*AgentTaskProgressKind, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Kind, true
}

// SetKind sets field value.
func (o *AgentTaskProgressItem) SetKind(v AgentTaskProgressKind) {
	o.Kind = v
}

// GetStatus returns the Status field value.
func (o *AgentTaskProgressItem) GetStatus() AgentTaskProgressStatus {
	if o == nil {
		var ret AgentTaskProgressStatus
		return ret
	}
	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *AgentTaskProgressItem) GetStatusOk() (*AgentTaskProgressStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value.
func (o *AgentTaskProgressItem) SetStatus(v AgentTaskProgressStatus) {
	o.Status = v
}

// GetDurationMs returns the DurationMs field value if set, zero value otherwise.
func (o *AgentTaskProgressItem) GetDurationMs() int64 {
	if o == nil || o.DurationMs == nil {
		var ret int64
		return ret
	}
	return *o.DurationMs
}

// GetDurationMsOk returns a tuple with the DurationMs field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentTaskProgressItem) GetDurationMsOk() (*int64, bool) {
	if o == nil || o.DurationMs == nil {
		return nil, false
	}
	return o.DurationMs, true
}

// HasDurationMs returns a boolean if a field has been set.
func (o *AgentTaskProgressItem) HasDurationMs() bool {
	return o != nil && o.DurationMs != nil
}

// SetDurationMs gets a reference to the given int64 and assigns it to the DurationMs field.
func (o *AgentTaskProgressItem) SetDurationMs(v int64) {
	o.DurationMs = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o AgentTaskProgressItem) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["seq"] = o.Seq
	if o.StartedAt != nil {
		if o.StartedAt.Nanosecond() == 0 {
			toSerialize["startedAt"] = o.StartedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["startedAt"] = o.StartedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	toSerialize["kind"] = o.Kind
	toSerialize["status"] = o.Status
	if o.DurationMs != nil {
		toSerialize["durationMs"] = o.DurationMs
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AgentTaskProgressItem) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Seq        *int64                   `json:"seq"`
		StartedAt  *time.Time               `json:"startedAt,omitempty"`
		Kind       *AgentTaskProgressKind   `json:"kind"`
		Status     *AgentTaskProgressStatus `json:"status"`
		DurationMs *int64                   `json:"durationMs,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.Seq == nil {
		return fmt.Errorf("required field seq missing")
	}
	if all.Kind == nil {
		return fmt.Errorf("required field kind missing")
	}
	if all.Status == nil {
		return fmt.Errorf("required field status missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"seq", "startedAt", "kind", "status", "durationMs"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Seq = *all.Seq
	o.StartedAt = all.StartedAt
	if !all.Kind.IsValid() {
		hasInvalidField = true
	} else {
		o.Kind = *all.Kind
	}
	if !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = *all.Status
	}
	o.DurationMs = all.DurationMs

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
