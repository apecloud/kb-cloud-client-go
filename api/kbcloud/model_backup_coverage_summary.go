// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type BackupCoverageSummary struct {
	TotalClusters     int64                                `json:"totalClusters"`
	CoveredClusters   int64                                `json:"coveredClusters"`
	UncoveredClusters int64                                `json:"uncoveredClusters"`
	CoverageRate      common.NullableFloat64               `json:"coverageRate,omitempty"`
	ByEngine          []BackupCoverageDimension            `json:"byEngine"`
	ByEnvironment     []BackupCoverageEnvironmentDimension `json:"byEnvironment"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewBackupCoverageSummary instantiates a new BackupCoverageSummary object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewBackupCoverageSummary(totalClusters int64, coveredClusters int64, uncoveredClusters int64, byEngine []BackupCoverageDimension, byEnvironment []BackupCoverageEnvironmentDimension) *BackupCoverageSummary {
	this := BackupCoverageSummary{}
	this.TotalClusters = totalClusters
	this.CoveredClusters = coveredClusters
	this.UncoveredClusters = uncoveredClusters
	this.ByEngine = byEngine
	this.ByEnvironment = byEnvironment
	return &this
}

// NewBackupCoverageSummaryWithDefaults instantiates a new BackupCoverageSummary object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewBackupCoverageSummaryWithDefaults() *BackupCoverageSummary {
	this := BackupCoverageSummary{}
	return &this
}

// GetTotalClusters returns the TotalClusters field value.
func (o *BackupCoverageSummary) GetTotalClusters() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.TotalClusters
}

// GetTotalClustersOk returns a tuple with the TotalClusters field value
// and a boolean to check if the value has been set.
func (o *BackupCoverageSummary) GetTotalClustersOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.TotalClusters, true
}

// SetTotalClusters sets field value.
func (o *BackupCoverageSummary) SetTotalClusters(v int64) {
	o.TotalClusters = v
}

// GetCoveredClusters returns the CoveredClusters field value.
func (o *BackupCoverageSummary) GetCoveredClusters() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.CoveredClusters
}

// GetCoveredClustersOk returns a tuple with the CoveredClusters field value
// and a boolean to check if the value has been set.
func (o *BackupCoverageSummary) GetCoveredClustersOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CoveredClusters, true
}

// SetCoveredClusters sets field value.
func (o *BackupCoverageSummary) SetCoveredClusters(v int64) {
	o.CoveredClusters = v
}

// GetUncoveredClusters returns the UncoveredClusters field value.
func (o *BackupCoverageSummary) GetUncoveredClusters() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.UncoveredClusters
}

// GetUncoveredClustersOk returns a tuple with the UncoveredClusters field value
// and a boolean to check if the value has been set.
func (o *BackupCoverageSummary) GetUncoveredClustersOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.UncoveredClusters, true
}

// SetUncoveredClusters sets field value.
func (o *BackupCoverageSummary) SetUncoveredClusters(v int64) {
	o.UncoveredClusters = v
}

// GetCoverageRate returns the CoverageRate field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *BackupCoverageSummary) GetCoverageRate() float64 {
	if o == nil || o.CoverageRate.Get() == nil {
		var ret float64
		return ret
	}
	return *o.CoverageRate.Get()
}

// GetCoverageRateOk returns a tuple with the CoverageRate field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *BackupCoverageSummary) GetCoverageRateOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.CoverageRate.Get(), o.CoverageRate.IsSet()
}

// HasCoverageRate returns a boolean if a field has been set.
func (o *BackupCoverageSummary) HasCoverageRate() bool {
	return o != nil && o.CoverageRate.IsSet()
}

// SetCoverageRate gets a reference to the given common.NullableFloat64 and assigns it to the CoverageRate field.
func (o *BackupCoverageSummary) SetCoverageRate(v float64) {
	o.CoverageRate.Set(&v)
}

// SetCoverageRateNil sets the value for CoverageRate to be an explicit nil.
func (o *BackupCoverageSummary) SetCoverageRateNil() {
	o.CoverageRate.Set(nil)
}

// UnsetCoverageRate ensures that no value is present for CoverageRate, not even an explicit nil.
func (o *BackupCoverageSummary) UnsetCoverageRate() {
	o.CoverageRate.Unset()
}

// GetByEngine returns the ByEngine field value.
func (o *BackupCoverageSummary) GetByEngine() []BackupCoverageDimension {
	if o == nil {
		var ret []BackupCoverageDimension
		return ret
	}
	return o.ByEngine
}

// GetByEngineOk returns a tuple with the ByEngine field value
// and a boolean to check if the value has been set.
func (o *BackupCoverageSummary) GetByEngineOk() (*[]BackupCoverageDimension, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ByEngine, true
}

// SetByEngine sets field value.
func (o *BackupCoverageSummary) SetByEngine(v []BackupCoverageDimension) {
	o.ByEngine = v
}

// GetByEnvironment returns the ByEnvironment field value.
func (o *BackupCoverageSummary) GetByEnvironment() []BackupCoverageEnvironmentDimension {
	if o == nil {
		var ret []BackupCoverageEnvironmentDimension
		return ret
	}
	return o.ByEnvironment
}

// GetByEnvironmentOk returns a tuple with the ByEnvironment field value
// and a boolean to check if the value has been set.
func (o *BackupCoverageSummary) GetByEnvironmentOk() (*[]BackupCoverageEnvironmentDimension, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ByEnvironment, true
}

// SetByEnvironment sets field value.
func (o *BackupCoverageSummary) SetByEnvironment(v []BackupCoverageEnvironmentDimension) {
	o.ByEnvironment = v
}

// MarshalJSON serializes the struct using spec logic.
func (o BackupCoverageSummary) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["totalClusters"] = o.TotalClusters
	toSerialize["coveredClusters"] = o.CoveredClusters
	toSerialize["uncoveredClusters"] = o.UncoveredClusters
	if o.CoverageRate.IsSet() {
		toSerialize["coverageRate"] = o.CoverageRate.Get()
	}
	toSerialize["byEngine"] = o.ByEngine
	toSerialize["byEnvironment"] = o.ByEnvironment

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *BackupCoverageSummary) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		TotalClusters     *int64                                `json:"totalClusters"`
		CoveredClusters   *int64                                `json:"coveredClusters"`
		UncoveredClusters *int64                                `json:"uncoveredClusters"`
		CoverageRate      common.NullableFloat64                `json:"coverageRate,omitempty"`
		ByEngine          *[]BackupCoverageDimension            `json:"byEngine"`
		ByEnvironment     *[]BackupCoverageEnvironmentDimension `json:"byEnvironment"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.TotalClusters == nil {
		return fmt.Errorf("required field totalClusters missing")
	}
	if all.CoveredClusters == nil {
		return fmt.Errorf("required field coveredClusters missing")
	}
	if all.UncoveredClusters == nil {
		return fmt.Errorf("required field uncoveredClusters missing")
	}
	if all.ByEngine == nil {
		return fmt.Errorf("required field byEngine missing")
	}
	if all.ByEnvironment == nil {
		return fmt.Errorf("required field byEnvironment missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"totalClusters", "coveredClusters", "uncoveredClusters", "coverageRate", "byEngine", "byEnvironment"})
	} else {
		return err
	}
	o.TotalClusters = *all.TotalClusters
	o.CoveredClusters = *all.CoveredClusters
	o.UncoveredClusters = *all.UncoveredClusters
	o.CoverageRate = all.CoverageRate
	o.ByEngine = *all.ByEngine
	o.ByEnvironment = *all.ByEnvironment

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
