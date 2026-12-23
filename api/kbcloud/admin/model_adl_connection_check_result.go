// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package admin

import (
	"fmt"
	"time"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type AdlConnectionCheckResult struct {
	CheckedAt time.Time `json:"checkedAt"`
	Available bool      `json:"available"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAdlConnectionCheckResult instantiates a new AdlConnectionCheckResult object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAdlConnectionCheckResult(checkedAt time.Time, available bool) *AdlConnectionCheckResult {
	this := AdlConnectionCheckResult{}
	this.CheckedAt = checkedAt
	this.Available = available
	return &this
}

// NewAdlConnectionCheckResultWithDefaults instantiates a new AdlConnectionCheckResult object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAdlConnectionCheckResultWithDefaults() *AdlConnectionCheckResult {
	this := AdlConnectionCheckResult{}
	return &this
}

// GetCheckedAt returns the CheckedAt field value.
func (o *AdlConnectionCheckResult) GetCheckedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.CheckedAt
}

// GetCheckedAtOk returns a tuple with the CheckedAt field value
// and a boolean to check if the value has been set.
func (o *AdlConnectionCheckResult) GetCheckedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CheckedAt, true
}

// SetCheckedAt sets field value.
func (o *AdlConnectionCheckResult) SetCheckedAt(v time.Time) {
	o.CheckedAt = v
}

// GetAvailable returns the Available field value.
func (o *AdlConnectionCheckResult) GetAvailable() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.Available
}

// GetAvailableOk returns a tuple with the Available field value
// and a boolean to check if the value has been set.
func (o *AdlConnectionCheckResult) GetAvailableOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Available, true
}

// SetAvailable sets field value.
func (o *AdlConnectionCheckResult) SetAvailable(v bool) {
	o.Available = v
}

// MarshalJSON serializes the struct using spec logic.
func (o AdlConnectionCheckResult) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.CheckedAt.Nanosecond() == 0 {
		toSerialize["checkedAt"] = o.CheckedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["checkedAt"] = o.CheckedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	toSerialize["available"] = o.Available

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AdlConnectionCheckResult) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CheckedAt *time.Time `json:"checkedAt"`
		Available *bool      `json:"available"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.CheckedAt == nil {
		return fmt.Errorf("required field checkedAt missing")
	}
	if all.Available == nil {
		return fmt.Errorf("required field available missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"checkedAt", "available"})
	} else {
		return err
	}
	o.CheckedAt = *all.CheckedAt
	o.Available = *all.Available

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
