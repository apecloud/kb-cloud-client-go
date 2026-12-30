// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type BackupCoverageDimension struct {
	Name              *string                `json:"name,omitempty"`
	TotalClusters     *int64                 `json:"totalClusters,omitempty"`
	CoveredClusters   *int64                 `json:"coveredClusters,omitempty"`
	UncoveredClusters *int64                 `json:"uncoveredClusters,omitempty"`
	CoverageRate      common.NullableFloat64 `json:"coverageRate,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewBackupCoverageDimension instantiates a new BackupCoverageDimension object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewBackupCoverageDimension() *BackupCoverageDimension {
	this := BackupCoverageDimension{}
	return &this
}

// NewBackupCoverageDimensionWithDefaults instantiates a new BackupCoverageDimension object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewBackupCoverageDimensionWithDefaults() *BackupCoverageDimension {
	this := BackupCoverageDimension{}
	return &this
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *BackupCoverageDimension) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BackupCoverageDimension) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *BackupCoverageDimension) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *BackupCoverageDimension) SetName(v string) {
	o.Name = &v
}

// GetTotalClusters returns the TotalClusters field value if set, zero value otherwise.
func (o *BackupCoverageDimension) GetTotalClusters() int64 {
	if o == nil || o.TotalClusters == nil {
		var ret int64
		return ret
	}
	return *o.TotalClusters
}

// GetTotalClustersOk returns a tuple with the TotalClusters field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BackupCoverageDimension) GetTotalClustersOk() (*int64, bool) {
	if o == nil || o.TotalClusters == nil {
		return nil, false
	}
	return o.TotalClusters, true
}

// HasTotalClusters returns a boolean if a field has been set.
func (o *BackupCoverageDimension) HasTotalClusters() bool {
	return o != nil && o.TotalClusters != nil
}

// SetTotalClusters gets a reference to the given int64 and assigns it to the TotalClusters field.
func (o *BackupCoverageDimension) SetTotalClusters(v int64) {
	o.TotalClusters = &v
}

// GetCoveredClusters returns the CoveredClusters field value if set, zero value otherwise.
func (o *BackupCoverageDimension) GetCoveredClusters() int64 {
	if o == nil || o.CoveredClusters == nil {
		var ret int64
		return ret
	}
	return *o.CoveredClusters
}

// GetCoveredClustersOk returns a tuple with the CoveredClusters field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BackupCoverageDimension) GetCoveredClustersOk() (*int64, bool) {
	if o == nil || o.CoveredClusters == nil {
		return nil, false
	}
	return o.CoveredClusters, true
}

// HasCoveredClusters returns a boolean if a field has been set.
func (o *BackupCoverageDimension) HasCoveredClusters() bool {
	return o != nil && o.CoveredClusters != nil
}

// SetCoveredClusters gets a reference to the given int64 and assigns it to the CoveredClusters field.
func (o *BackupCoverageDimension) SetCoveredClusters(v int64) {
	o.CoveredClusters = &v
}

// GetUncoveredClusters returns the UncoveredClusters field value if set, zero value otherwise.
func (o *BackupCoverageDimension) GetUncoveredClusters() int64 {
	if o == nil || o.UncoveredClusters == nil {
		var ret int64
		return ret
	}
	return *o.UncoveredClusters
}

// GetUncoveredClustersOk returns a tuple with the UncoveredClusters field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BackupCoverageDimension) GetUncoveredClustersOk() (*int64, bool) {
	if o == nil || o.UncoveredClusters == nil {
		return nil, false
	}
	return o.UncoveredClusters, true
}

// HasUncoveredClusters returns a boolean if a field has been set.
func (o *BackupCoverageDimension) HasUncoveredClusters() bool {
	return o != nil && o.UncoveredClusters != nil
}

// SetUncoveredClusters gets a reference to the given int64 and assigns it to the UncoveredClusters field.
func (o *BackupCoverageDimension) SetUncoveredClusters(v int64) {
	o.UncoveredClusters = &v
}

// GetCoverageRate returns the CoverageRate field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *BackupCoverageDimension) GetCoverageRate() float64 {
	if o == nil || o.CoverageRate.Get() == nil {
		var ret float64
		return ret
	}
	return *o.CoverageRate.Get()
}

// GetCoverageRateOk returns a tuple with the CoverageRate field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *BackupCoverageDimension) GetCoverageRateOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.CoverageRate.Get(), o.CoverageRate.IsSet()
}

// HasCoverageRate returns a boolean if a field has been set.
func (o *BackupCoverageDimension) HasCoverageRate() bool {
	return o != nil && o.CoverageRate.IsSet()
}

// SetCoverageRate gets a reference to the given common.NullableFloat64 and assigns it to the CoverageRate field.
func (o *BackupCoverageDimension) SetCoverageRate(v float64) {
	o.CoverageRate.Set(&v)
}

// SetCoverageRateNil sets the value for CoverageRate to be an explicit nil.
func (o *BackupCoverageDimension) SetCoverageRateNil() {
	o.CoverageRate.Set(nil)
}

// UnsetCoverageRate ensures that no value is present for CoverageRate, not even an explicit nil.
func (o *BackupCoverageDimension) UnsetCoverageRate() {
	o.CoverageRate.Unset()
}

// MarshalJSON serializes the struct using spec logic.
func (o BackupCoverageDimension) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.Name != nil {
		toSerialize["name"] = o.Name
	}
	if o.TotalClusters != nil {
		toSerialize["totalClusters"] = o.TotalClusters
	}
	if o.CoveredClusters != nil {
		toSerialize["coveredClusters"] = o.CoveredClusters
	}
	if o.UncoveredClusters != nil {
		toSerialize["uncoveredClusters"] = o.UncoveredClusters
	}
	if o.CoverageRate.IsSet() {
		toSerialize["coverageRate"] = o.CoverageRate.Get()
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *BackupCoverageDimension) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Name              *string                `json:"name,omitempty"`
		TotalClusters     *int64                 `json:"totalClusters,omitempty"`
		CoveredClusters   *int64                 `json:"coveredClusters,omitempty"`
		UncoveredClusters *int64                 `json:"uncoveredClusters,omitempty"`
		CoverageRate      common.NullableFloat64 `json:"coverageRate,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"name", "totalClusters", "coveredClusters", "uncoveredClusters", "coverageRate"})
	} else {
		return err
	}
	o.Name = all.Name
	o.TotalClusters = all.TotalClusters
	o.CoveredClusters = all.CoveredClusters
	o.UncoveredClusters = all.UncoveredClusters
	o.CoverageRate = all.CoverageRate

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
