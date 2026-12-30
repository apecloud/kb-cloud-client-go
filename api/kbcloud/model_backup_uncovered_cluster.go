// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"time"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type BackupUncoveredCluster struct {
	ClusterId                 *string                `json:"clusterId,omitempty"`
	ClusterName               *string                `json:"clusterName,omitempty"`
	DisplayName               *string                `json:"displayName,omitempty"`
	OrgName                   *string                `json:"orgName,omitempty"`
	EnvironmentName           *string                `json:"environmentName,omitempty"`
	Engine                    *string                `json:"engine,omitempty"`
	ClusterStatus             *string                `json:"clusterStatus,omitempty"`
	ClusterType               *string                `json:"clusterType,omitempty"`
	ParentId                  *string                `json:"parentId,omitempty"`
	CreatorId                 common.NullableString  `json:"creatorId,omitempty"`
	Creator                   *string                `json:"creator,omitempty"`
	HasBackupPolicy           *bool                  `json:"hasBackupPolicy,omitempty"`
	BackupRepo                *string                `json:"backupRepo,omitempty"`
	Reason                    *BackupUncoveredReason `json:"reason,omitempty"`
	LatestBackupId            common.NullableString  `json:"latestBackupId,omitempty"`
	LatestBackupName          common.NullableString  `json:"latestBackupName,omitempty"`
	LatestBackupStatus        common.NullableString  `json:"latestBackupStatus,omitempty"`
	LatestBackupTime          common.NullableTime    `json:"latestBackupTime,omitempty"`
	LatestBackupExpiration    common.NullableTime    `json:"latestBackupExpiration,omitempty"`
	LatestBackupFailureReason common.NullableString  `json:"latestBackupFailureReason,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewBackupUncoveredCluster instantiates a new BackupUncoveredCluster object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewBackupUncoveredCluster() *BackupUncoveredCluster {
	this := BackupUncoveredCluster{}
	return &this
}

// NewBackupUncoveredClusterWithDefaults instantiates a new BackupUncoveredCluster object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewBackupUncoveredClusterWithDefaults() *BackupUncoveredCluster {
	this := BackupUncoveredCluster{}
	return &this
}

// GetClusterId returns the ClusterId field value if set, zero value otherwise.
func (o *BackupUncoveredCluster) GetClusterId() string {
	if o == nil || o.ClusterId == nil {
		var ret string
		return ret
	}
	return *o.ClusterId
}

// GetClusterIdOk returns a tuple with the ClusterId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BackupUncoveredCluster) GetClusterIdOk() (*string, bool) {
	if o == nil || o.ClusterId == nil {
		return nil, false
	}
	return o.ClusterId, true
}

// HasClusterId returns a boolean if a field has been set.
func (o *BackupUncoveredCluster) HasClusterId() bool {
	return o != nil && o.ClusterId != nil
}

// SetClusterId gets a reference to the given string and assigns it to the ClusterId field.
func (o *BackupUncoveredCluster) SetClusterId(v string) {
	o.ClusterId = &v
}

// GetClusterName returns the ClusterName field value if set, zero value otherwise.
func (o *BackupUncoveredCluster) GetClusterName() string {
	if o == nil || o.ClusterName == nil {
		var ret string
		return ret
	}
	return *o.ClusterName
}

// GetClusterNameOk returns a tuple with the ClusterName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BackupUncoveredCluster) GetClusterNameOk() (*string, bool) {
	if o == nil || o.ClusterName == nil {
		return nil, false
	}
	return o.ClusterName, true
}

// HasClusterName returns a boolean if a field has been set.
func (o *BackupUncoveredCluster) HasClusterName() bool {
	return o != nil && o.ClusterName != nil
}

// SetClusterName gets a reference to the given string and assigns it to the ClusterName field.
func (o *BackupUncoveredCluster) SetClusterName(v string) {
	o.ClusterName = &v
}

// GetDisplayName returns the DisplayName field value if set, zero value otherwise.
func (o *BackupUncoveredCluster) GetDisplayName() string {
	if o == nil || o.DisplayName == nil {
		var ret string
		return ret
	}
	return *o.DisplayName
}

// GetDisplayNameOk returns a tuple with the DisplayName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BackupUncoveredCluster) GetDisplayNameOk() (*string, bool) {
	if o == nil || o.DisplayName == nil {
		return nil, false
	}
	return o.DisplayName, true
}

// HasDisplayName returns a boolean if a field has been set.
func (o *BackupUncoveredCluster) HasDisplayName() bool {
	return o != nil && o.DisplayName != nil
}

// SetDisplayName gets a reference to the given string and assigns it to the DisplayName field.
func (o *BackupUncoveredCluster) SetDisplayName(v string) {
	o.DisplayName = &v
}

// GetOrgName returns the OrgName field value if set, zero value otherwise.
func (o *BackupUncoveredCluster) GetOrgName() string {
	if o == nil || o.OrgName == nil {
		var ret string
		return ret
	}
	return *o.OrgName
}

// GetOrgNameOk returns a tuple with the OrgName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BackupUncoveredCluster) GetOrgNameOk() (*string, bool) {
	if o == nil || o.OrgName == nil {
		return nil, false
	}
	return o.OrgName, true
}

// HasOrgName returns a boolean if a field has been set.
func (o *BackupUncoveredCluster) HasOrgName() bool {
	return o != nil && o.OrgName != nil
}

// SetOrgName gets a reference to the given string and assigns it to the OrgName field.
func (o *BackupUncoveredCluster) SetOrgName(v string) {
	o.OrgName = &v
}

// GetEnvironmentName returns the EnvironmentName field value if set, zero value otherwise.
func (o *BackupUncoveredCluster) GetEnvironmentName() string {
	if o == nil || o.EnvironmentName == nil {
		var ret string
		return ret
	}
	return *o.EnvironmentName
}

// GetEnvironmentNameOk returns a tuple with the EnvironmentName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BackupUncoveredCluster) GetEnvironmentNameOk() (*string, bool) {
	if o == nil || o.EnvironmentName == nil {
		return nil, false
	}
	return o.EnvironmentName, true
}

// HasEnvironmentName returns a boolean if a field has been set.
func (o *BackupUncoveredCluster) HasEnvironmentName() bool {
	return o != nil && o.EnvironmentName != nil
}

// SetEnvironmentName gets a reference to the given string and assigns it to the EnvironmentName field.
func (o *BackupUncoveredCluster) SetEnvironmentName(v string) {
	o.EnvironmentName = &v
}

// GetEngine returns the Engine field value if set, zero value otherwise.
func (o *BackupUncoveredCluster) GetEngine() string {
	if o == nil || o.Engine == nil {
		var ret string
		return ret
	}
	return *o.Engine
}

// GetEngineOk returns a tuple with the Engine field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BackupUncoveredCluster) GetEngineOk() (*string, bool) {
	if o == nil || o.Engine == nil {
		return nil, false
	}
	return o.Engine, true
}

// HasEngine returns a boolean if a field has been set.
func (o *BackupUncoveredCluster) HasEngine() bool {
	return o != nil && o.Engine != nil
}

// SetEngine gets a reference to the given string and assigns it to the Engine field.
func (o *BackupUncoveredCluster) SetEngine(v string) {
	o.Engine = &v
}

// GetClusterStatus returns the ClusterStatus field value if set, zero value otherwise.
func (o *BackupUncoveredCluster) GetClusterStatus() string {
	if o == nil || o.ClusterStatus == nil {
		var ret string
		return ret
	}
	return *o.ClusterStatus
}

// GetClusterStatusOk returns a tuple with the ClusterStatus field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BackupUncoveredCluster) GetClusterStatusOk() (*string, bool) {
	if o == nil || o.ClusterStatus == nil {
		return nil, false
	}
	return o.ClusterStatus, true
}

// HasClusterStatus returns a boolean if a field has been set.
func (o *BackupUncoveredCluster) HasClusterStatus() bool {
	return o != nil && o.ClusterStatus != nil
}

// SetClusterStatus gets a reference to the given string and assigns it to the ClusterStatus field.
func (o *BackupUncoveredCluster) SetClusterStatus(v string) {
	o.ClusterStatus = &v
}

// GetClusterType returns the ClusterType field value if set, zero value otherwise.
func (o *BackupUncoveredCluster) GetClusterType() string {
	if o == nil || o.ClusterType == nil {
		var ret string
		return ret
	}
	return *o.ClusterType
}

// GetClusterTypeOk returns a tuple with the ClusterType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BackupUncoveredCluster) GetClusterTypeOk() (*string, bool) {
	if o == nil || o.ClusterType == nil {
		return nil, false
	}
	return o.ClusterType, true
}

// HasClusterType returns a boolean if a field has been set.
func (o *BackupUncoveredCluster) HasClusterType() bool {
	return o != nil && o.ClusterType != nil
}

// SetClusterType gets a reference to the given string and assigns it to the ClusterType field.
func (o *BackupUncoveredCluster) SetClusterType(v string) {
	o.ClusterType = &v
}

// GetParentId returns the ParentId field value if set, zero value otherwise.
func (o *BackupUncoveredCluster) GetParentId() string {
	if o == nil || o.ParentId == nil {
		var ret string
		return ret
	}
	return *o.ParentId
}

// GetParentIdOk returns a tuple with the ParentId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BackupUncoveredCluster) GetParentIdOk() (*string, bool) {
	if o == nil || o.ParentId == nil {
		return nil, false
	}
	return o.ParentId, true
}

// HasParentId returns a boolean if a field has been set.
func (o *BackupUncoveredCluster) HasParentId() bool {
	return o != nil && o.ParentId != nil
}

// SetParentId gets a reference to the given string and assigns it to the ParentId field.
func (o *BackupUncoveredCluster) SetParentId(v string) {
	o.ParentId = &v
}

// GetCreatorId returns the CreatorId field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *BackupUncoveredCluster) GetCreatorId() string {
	if o == nil || o.CreatorId.Get() == nil {
		var ret string
		return ret
	}
	return *o.CreatorId.Get()
}

// GetCreatorIdOk returns a tuple with the CreatorId field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *BackupUncoveredCluster) GetCreatorIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.CreatorId.Get(), o.CreatorId.IsSet()
}

// HasCreatorId returns a boolean if a field has been set.
func (o *BackupUncoveredCluster) HasCreatorId() bool {
	return o != nil && o.CreatorId.IsSet()
}

// SetCreatorId gets a reference to the given common.NullableString and assigns it to the CreatorId field.
func (o *BackupUncoveredCluster) SetCreatorId(v string) {
	o.CreatorId.Set(&v)
}

// SetCreatorIdNil sets the value for CreatorId to be an explicit nil.
func (o *BackupUncoveredCluster) SetCreatorIdNil() {
	o.CreatorId.Set(nil)
}

// UnsetCreatorId ensures that no value is present for CreatorId, not even an explicit nil.
func (o *BackupUncoveredCluster) UnsetCreatorId() {
	o.CreatorId.Unset()
}

// GetCreator returns the Creator field value if set, zero value otherwise.
func (o *BackupUncoveredCluster) GetCreator() string {
	if o == nil || o.Creator == nil {
		var ret string
		return ret
	}
	return *o.Creator
}

// GetCreatorOk returns a tuple with the Creator field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BackupUncoveredCluster) GetCreatorOk() (*string, bool) {
	if o == nil || o.Creator == nil {
		return nil, false
	}
	return o.Creator, true
}

// HasCreator returns a boolean if a field has been set.
func (o *BackupUncoveredCluster) HasCreator() bool {
	return o != nil && o.Creator != nil
}

// SetCreator gets a reference to the given string and assigns it to the Creator field.
func (o *BackupUncoveredCluster) SetCreator(v string) {
	o.Creator = &v
}

// GetHasBackupPolicy returns the HasBackupPolicy field value if set, zero value otherwise.
func (o *BackupUncoveredCluster) GetHasBackupPolicy() bool {
	if o == nil || o.HasBackupPolicy == nil {
		var ret bool
		return ret
	}
	return *o.HasBackupPolicy
}

// GetHasBackupPolicyOk returns a tuple with the HasBackupPolicy field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BackupUncoveredCluster) GetHasBackupPolicyOk() (*bool, bool) {
	if o == nil || o.HasBackupPolicy == nil {
		return nil, false
	}
	return o.HasBackupPolicy, true
}

// HasHasBackupPolicy returns a boolean if a field has been set.
func (o *BackupUncoveredCluster) HasHasBackupPolicy() bool {
	return o != nil && o.HasBackupPolicy != nil
}

// SetHasBackupPolicy gets a reference to the given bool and assigns it to the HasBackupPolicy field.
func (o *BackupUncoveredCluster) SetHasBackupPolicy(v bool) {
	o.HasBackupPolicy = &v
}

// GetBackupRepo returns the BackupRepo field value if set, zero value otherwise.
func (o *BackupUncoveredCluster) GetBackupRepo() string {
	if o == nil || o.BackupRepo == nil {
		var ret string
		return ret
	}
	return *o.BackupRepo
}

// GetBackupRepoOk returns a tuple with the BackupRepo field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BackupUncoveredCluster) GetBackupRepoOk() (*string, bool) {
	if o == nil || o.BackupRepo == nil {
		return nil, false
	}
	return o.BackupRepo, true
}

// HasBackupRepo returns a boolean if a field has been set.
func (o *BackupUncoveredCluster) HasBackupRepo() bool {
	return o != nil && o.BackupRepo != nil
}

// SetBackupRepo gets a reference to the given string and assigns it to the BackupRepo field.
func (o *BackupUncoveredCluster) SetBackupRepo(v string) {
	o.BackupRepo = &v
}

// GetReason returns the Reason field value if set, zero value otherwise.
func (o *BackupUncoveredCluster) GetReason() BackupUncoveredReason {
	if o == nil || o.Reason == nil {
		var ret BackupUncoveredReason
		return ret
	}
	return *o.Reason
}

// GetReasonOk returns a tuple with the Reason field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BackupUncoveredCluster) GetReasonOk() (*BackupUncoveredReason, bool) {
	if o == nil || o.Reason == nil {
		return nil, false
	}
	return o.Reason, true
}

// HasReason returns a boolean if a field has been set.
func (o *BackupUncoveredCluster) HasReason() bool {
	return o != nil && o.Reason != nil
}

// SetReason gets a reference to the given BackupUncoveredReason and assigns it to the Reason field.
func (o *BackupUncoveredCluster) SetReason(v BackupUncoveredReason) {
	o.Reason = &v
}

// GetLatestBackupId returns the LatestBackupId field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *BackupUncoveredCluster) GetLatestBackupId() string {
	if o == nil || o.LatestBackupId.Get() == nil {
		var ret string
		return ret
	}
	return *o.LatestBackupId.Get()
}

// GetLatestBackupIdOk returns a tuple with the LatestBackupId field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *BackupUncoveredCluster) GetLatestBackupIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.LatestBackupId.Get(), o.LatestBackupId.IsSet()
}

// HasLatestBackupId returns a boolean if a field has been set.
func (o *BackupUncoveredCluster) HasLatestBackupId() bool {
	return o != nil && o.LatestBackupId.IsSet()
}

// SetLatestBackupId gets a reference to the given common.NullableString and assigns it to the LatestBackupId field.
func (o *BackupUncoveredCluster) SetLatestBackupId(v string) {
	o.LatestBackupId.Set(&v)
}

// SetLatestBackupIdNil sets the value for LatestBackupId to be an explicit nil.
func (o *BackupUncoveredCluster) SetLatestBackupIdNil() {
	o.LatestBackupId.Set(nil)
}

// UnsetLatestBackupId ensures that no value is present for LatestBackupId, not even an explicit nil.
func (o *BackupUncoveredCluster) UnsetLatestBackupId() {
	o.LatestBackupId.Unset()
}

// GetLatestBackupName returns the LatestBackupName field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *BackupUncoveredCluster) GetLatestBackupName() string {
	if o == nil || o.LatestBackupName.Get() == nil {
		var ret string
		return ret
	}
	return *o.LatestBackupName.Get()
}

// GetLatestBackupNameOk returns a tuple with the LatestBackupName field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *BackupUncoveredCluster) GetLatestBackupNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.LatestBackupName.Get(), o.LatestBackupName.IsSet()
}

// HasLatestBackupName returns a boolean if a field has been set.
func (o *BackupUncoveredCluster) HasLatestBackupName() bool {
	return o != nil && o.LatestBackupName.IsSet()
}

// SetLatestBackupName gets a reference to the given common.NullableString and assigns it to the LatestBackupName field.
func (o *BackupUncoveredCluster) SetLatestBackupName(v string) {
	o.LatestBackupName.Set(&v)
}

// SetLatestBackupNameNil sets the value for LatestBackupName to be an explicit nil.
func (o *BackupUncoveredCluster) SetLatestBackupNameNil() {
	o.LatestBackupName.Set(nil)
}

// UnsetLatestBackupName ensures that no value is present for LatestBackupName, not even an explicit nil.
func (o *BackupUncoveredCluster) UnsetLatestBackupName() {
	o.LatestBackupName.Unset()
}

// GetLatestBackupStatus returns the LatestBackupStatus field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *BackupUncoveredCluster) GetLatestBackupStatus() string {
	if o == nil || o.LatestBackupStatus.Get() == nil {
		var ret string
		return ret
	}
	return *o.LatestBackupStatus.Get()
}

// GetLatestBackupStatusOk returns a tuple with the LatestBackupStatus field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *BackupUncoveredCluster) GetLatestBackupStatusOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.LatestBackupStatus.Get(), o.LatestBackupStatus.IsSet()
}

// HasLatestBackupStatus returns a boolean if a field has been set.
func (o *BackupUncoveredCluster) HasLatestBackupStatus() bool {
	return o != nil && o.LatestBackupStatus.IsSet()
}

// SetLatestBackupStatus gets a reference to the given common.NullableString and assigns it to the LatestBackupStatus field.
func (o *BackupUncoveredCluster) SetLatestBackupStatus(v string) {
	o.LatestBackupStatus.Set(&v)
}

// SetLatestBackupStatusNil sets the value for LatestBackupStatus to be an explicit nil.
func (o *BackupUncoveredCluster) SetLatestBackupStatusNil() {
	o.LatestBackupStatus.Set(nil)
}

// UnsetLatestBackupStatus ensures that no value is present for LatestBackupStatus, not even an explicit nil.
func (o *BackupUncoveredCluster) UnsetLatestBackupStatus() {
	o.LatestBackupStatus.Unset()
}

// GetLatestBackupTime returns the LatestBackupTime field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *BackupUncoveredCluster) GetLatestBackupTime() time.Time {
	if o == nil || o.LatestBackupTime.Get() == nil {
		var ret time.Time
		return ret
	}
	return *o.LatestBackupTime.Get()
}

// GetLatestBackupTimeOk returns a tuple with the LatestBackupTime field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *BackupUncoveredCluster) GetLatestBackupTimeOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return o.LatestBackupTime.Get(), o.LatestBackupTime.IsSet()
}

// HasLatestBackupTime returns a boolean if a field has been set.
func (o *BackupUncoveredCluster) HasLatestBackupTime() bool {
	return o != nil && o.LatestBackupTime.IsSet()
}

// SetLatestBackupTime gets a reference to the given common.NullableTime and assigns it to the LatestBackupTime field.
func (o *BackupUncoveredCluster) SetLatestBackupTime(v time.Time) {
	o.LatestBackupTime.Set(&v)
}

// SetLatestBackupTimeNil sets the value for LatestBackupTime to be an explicit nil.
func (o *BackupUncoveredCluster) SetLatestBackupTimeNil() {
	o.LatestBackupTime.Set(nil)
}

// UnsetLatestBackupTime ensures that no value is present for LatestBackupTime, not even an explicit nil.
func (o *BackupUncoveredCluster) UnsetLatestBackupTime() {
	o.LatestBackupTime.Unset()
}

// GetLatestBackupExpiration returns the LatestBackupExpiration field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *BackupUncoveredCluster) GetLatestBackupExpiration() time.Time {
	if o == nil || o.LatestBackupExpiration.Get() == nil {
		var ret time.Time
		return ret
	}
	return *o.LatestBackupExpiration.Get()
}

// GetLatestBackupExpirationOk returns a tuple with the LatestBackupExpiration field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *BackupUncoveredCluster) GetLatestBackupExpirationOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return o.LatestBackupExpiration.Get(), o.LatestBackupExpiration.IsSet()
}

// HasLatestBackupExpiration returns a boolean if a field has been set.
func (o *BackupUncoveredCluster) HasLatestBackupExpiration() bool {
	return o != nil && o.LatestBackupExpiration.IsSet()
}

// SetLatestBackupExpiration gets a reference to the given common.NullableTime and assigns it to the LatestBackupExpiration field.
func (o *BackupUncoveredCluster) SetLatestBackupExpiration(v time.Time) {
	o.LatestBackupExpiration.Set(&v)
}

// SetLatestBackupExpirationNil sets the value for LatestBackupExpiration to be an explicit nil.
func (o *BackupUncoveredCluster) SetLatestBackupExpirationNil() {
	o.LatestBackupExpiration.Set(nil)
}

// UnsetLatestBackupExpiration ensures that no value is present for LatestBackupExpiration, not even an explicit nil.
func (o *BackupUncoveredCluster) UnsetLatestBackupExpiration() {
	o.LatestBackupExpiration.Unset()
}

// GetLatestBackupFailureReason returns the LatestBackupFailureReason field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *BackupUncoveredCluster) GetLatestBackupFailureReason() string {
	if o == nil || o.LatestBackupFailureReason.Get() == nil {
		var ret string
		return ret
	}
	return *o.LatestBackupFailureReason.Get()
}

// GetLatestBackupFailureReasonOk returns a tuple with the LatestBackupFailureReason field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *BackupUncoveredCluster) GetLatestBackupFailureReasonOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.LatestBackupFailureReason.Get(), o.LatestBackupFailureReason.IsSet()
}

// HasLatestBackupFailureReason returns a boolean if a field has been set.
func (o *BackupUncoveredCluster) HasLatestBackupFailureReason() bool {
	return o != nil && o.LatestBackupFailureReason.IsSet()
}

// SetLatestBackupFailureReason gets a reference to the given common.NullableString and assigns it to the LatestBackupFailureReason field.
func (o *BackupUncoveredCluster) SetLatestBackupFailureReason(v string) {
	o.LatestBackupFailureReason.Set(&v)
}

// SetLatestBackupFailureReasonNil sets the value for LatestBackupFailureReason to be an explicit nil.
func (o *BackupUncoveredCluster) SetLatestBackupFailureReasonNil() {
	o.LatestBackupFailureReason.Set(nil)
}

// UnsetLatestBackupFailureReason ensures that no value is present for LatestBackupFailureReason, not even an explicit nil.
func (o *BackupUncoveredCluster) UnsetLatestBackupFailureReason() {
	o.LatestBackupFailureReason.Unset()
}

// MarshalJSON serializes the struct using spec logic.
func (o BackupUncoveredCluster) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.ClusterId != nil {
		toSerialize["clusterId"] = o.ClusterId
	}
	if o.ClusterName != nil {
		toSerialize["clusterName"] = o.ClusterName
	}
	if o.DisplayName != nil {
		toSerialize["displayName"] = o.DisplayName
	}
	if o.OrgName != nil {
		toSerialize["orgName"] = o.OrgName
	}
	if o.EnvironmentName != nil {
		toSerialize["environmentName"] = o.EnvironmentName
	}
	if o.Engine != nil {
		toSerialize["engine"] = o.Engine
	}
	if o.ClusterStatus != nil {
		toSerialize["clusterStatus"] = o.ClusterStatus
	}
	if o.ClusterType != nil {
		toSerialize["clusterType"] = o.ClusterType
	}
	if o.ParentId != nil {
		toSerialize["parentId"] = o.ParentId
	}
	if o.CreatorId.IsSet() {
		toSerialize["creatorId"] = o.CreatorId.Get()
	}
	if o.Creator != nil {
		toSerialize["creator"] = o.Creator
	}
	if o.HasBackupPolicy != nil {
		toSerialize["hasBackupPolicy"] = o.HasBackupPolicy
	}
	if o.BackupRepo != nil {
		toSerialize["backupRepo"] = o.BackupRepo
	}
	if o.Reason != nil {
		toSerialize["reason"] = o.Reason
	}
	if o.LatestBackupId.IsSet() {
		toSerialize["latestBackupId"] = o.LatestBackupId.Get()
	}
	if o.LatestBackupName.IsSet() {
		toSerialize["latestBackupName"] = o.LatestBackupName.Get()
	}
	if o.LatestBackupStatus.IsSet() {
		toSerialize["latestBackupStatus"] = o.LatestBackupStatus.Get()
	}
	if o.LatestBackupTime.IsSet() {
		toSerialize["latestBackupTime"] = o.LatestBackupTime.Get()
	}
	if o.LatestBackupExpiration.IsSet() {
		toSerialize["latestBackupExpiration"] = o.LatestBackupExpiration.Get()
	}
	if o.LatestBackupFailureReason.IsSet() {
		toSerialize["latestBackupFailureReason"] = o.LatestBackupFailureReason.Get()
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *BackupUncoveredCluster) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ClusterId                 *string                `json:"clusterId,omitempty"`
		ClusterName               *string                `json:"clusterName,omitempty"`
		DisplayName               *string                `json:"displayName,omitempty"`
		OrgName                   *string                `json:"orgName,omitempty"`
		EnvironmentName           *string                `json:"environmentName,omitempty"`
		Engine                    *string                `json:"engine,omitempty"`
		ClusterStatus             *string                `json:"clusterStatus,omitempty"`
		ClusterType               *string                `json:"clusterType,omitempty"`
		ParentId                  *string                `json:"parentId,omitempty"`
		CreatorId                 common.NullableString  `json:"creatorId,omitempty"`
		Creator                   *string                `json:"creator,omitempty"`
		HasBackupPolicy           *bool                  `json:"hasBackupPolicy,omitempty"`
		BackupRepo                *string                `json:"backupRepo,omitempty"`
		Reason                    *BackupUncoveredReason `json:"reason,omitempty"`
		LatestBackupId            common.NullableString  `json:"latestBackupId,omitempty"`
		LatestBackupName          common.NullableString  `json:"latestBackupName,omitempty"`
		LatestBackupStatus        common.NullableString  `json:"latestBackupStatus,omitempty"`
		LatestBackupTime          common.NullableTime    `json:"latestBackupTime,omitempty"`
		LatestBackupExpiration    common.NullableTime    `json:"latestBackupExpiration,omitempty"`
		LatestBackupFailureReason common.NullableString  `json:"latestBackupFailureReason,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"clusterId", "clusterName", "displayName", "orgName", "environmentName", "engine", "clusterStatus", "clusterType", "parentId", "creatorId", "creator", "hasBackupPolicy", "backupRepo", "reason", "latestBackupId", "latestBackupName", "latestBackupStatus", "latestBackupTime", "latestBackupExpiration", "latestBackupFailureReason"})
	} else {
		return err
	}

	hasInvalidField := false
	o.ClusterId = all.ClusterId
	o.ClusterName = all.ClusterName
	o.DisplayName = all.DisplayName
	o.OrgName = all.OrgName
	o.EnvironmentName = all.EnvironmentName
	o.Engine = all.Engine
	o.ClusterStatus = all.ClusterStatus
	o.ClusterType = all.ClusterType
	o.ParentId = all.ParentId
	o.CreatorId = all.CreatorId
	o.Creator = all.Creator
	o.HasBackupPolicy = all.HasBackupPolicy
	o.BackupRepo = all.BackupRepo
	if all.Reason != nil && !all.Reason.IsValid() {
		hasInvalidField = true
	} else {
		o.Reason = all.Reason
	}
	o.LatestBackupId = all.LatestBackupId
	o.LatestBackupName = all.LatestBackupName
	o.LatestBackupStatus = all.LatestBackupStatus
	o.LatestBackupTime = all.LatestBackupTime
	o.LatestBackupExpiration = all.LatestBackupExpiration
	o.LatestBackupFailureReason = all.LatestBackupFailureReason

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
