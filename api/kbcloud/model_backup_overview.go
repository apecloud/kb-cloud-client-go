// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"
	"time"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type BackupOverview struct {
	OrgName      string                `json:"orgName"`
	CalculatedAt time.Time             `json:"calculatedAt"`
	Coverage     BackupCoverageSummary `json:"coverage"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewBackupOverview instantiates a new BackupOverview object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewBackupOverview(orgName string, calculatedAt time.Time, coverage BackupCoverageSummary) *BackupOverview {
	this := BackupOverview{}
	this.OrgName = orgName
	this.CalculatedAt = calculatedAt
	this.Coverage = coverage
	return &this
}

// NewBackupOverviewWithDefaults instantiates a new BackupOverview object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewBackupOverviewWithDefaults() *BackupOverview {
	this := BackupOverview{}
	return &this
}

// GetOrgName returns the OrgName field value.
func (o *BackupOverview) GetOrgName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.OrgName
}

// GetOrgNameOk returns a tuple with the OrgName field value
// and a boolean to check if the value has been set.
func (o *BackupOverview) GetOrgNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.OrgName, true
}

// SetOrgName sets field value.
func (o *BackupOverview) SetOrgName(v string) {
	o.OrgName = v
}

// GetCalculatedAt returns the CalculatedAt field value.
func (o *BackupOverview) GetCalculatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.CalculatedAt
}

// GetCalculatedAtOk returns a tuple with the CalculatedAt field value
// and a boolean to check if the value has been set.
func (o *BackupOverview) GetCalculatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CalculatedAt, true
}

// SetCalculatedAt sets field value.
func (o *BackupOverview) SetCalculatedAt(v time.Time) {
	o.CalculatedAt = v
}

// GetCoverage returns the Coverage field value.
func (o *BackupOverview) GetCoverage() BackupCoverageSummary {
	if o == nil {
		var ret BackupCoverageSummary
		return ret
	}
	return o.Coverage
}

// GetCoverageOk returns a tuple with the Coverage field value
// and a boolean to check if the value has been set.
func (o *BackupOverview) GetCoverageOk() (*BackupCoverageSummary, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Coverage, true
}

// SetCoverage sets field value.
func (o *BackupOverview) SetCoverage(v BackupCoverageSummary) {
	o.Coverage = v
}

// MarshalJSON serializes the struct using spec logic.
func (o BackupOverview) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["orgName"] = o.OrgName
	if o.CalculatedAt.Nanosecond() == 0 {
		toSerialize["calculatedAt"] = o.CalculatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["calculatedAt"] = o.CalculatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	toSerialize["coverage"] = o.Coverage

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *BackupOverview) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		OrgName      *string                `json:"orgName"`
		CalculatedAt *time.Time             `json:"calculatedAt"`
		Coverage     *BackupCoverageSummary `json:"coverage"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.OrgName == nil {
		return fmt.Errorf("required field orgName missing")
	}
	if all.CalculatedAt == nil {
		return fmt.Errorf("required field calculatedAt missing")
	}
	if all.Coverage == nil {
		return fmt.Errorf("required field coverage missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"orgName", "calculatedAt", "coverage"})
	} else {
		return err
	}

	hasInvalidField := false
	o.OrgName = *all.OrgName
	o.CalculatedAt = *all.CalculatedAt
	if all.Coverage.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Coverage = *all.Coverage

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
