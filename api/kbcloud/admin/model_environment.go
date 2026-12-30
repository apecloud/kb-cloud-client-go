// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package admin

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// Environment Environment info
type Environment struct {
	// Installation task ID, returned when environment creation starts a task.
	TaskId *string `json:"taskId,omitempty"`
	// Log query backend configured for this environment.
	LogBackend *LogBackendType `json:"logBackend,omitempty"`
	// Cloud Provider
	Provider string `json:"provider"`
	// Cloud Region
	Region string `json:"region"`
	// Availability Zones
	AvailabilityZones []string `json:"availabilityZones"`
	// Configuration of resource scheduling for this environment
	SchedulingConfig *SchedulingConfig `json:"schedulingConfig,omitempty"`
	// Configuration of networking for this environment
	NetworkConfig *NetworkConfig `json:"networkConfig,omitempty"`
	// The description of the organization
	Description *string `json:"description,omitempty"`
	// The display name of the context
	DisplayName string    `json:"displayName"`
	Id          uuid.UUID `json:"id"`
	// The full, unique name of this Object in the format contexts/{name}, set during creation. name must be a valid RFC 1123 compliant DNS label
	Name string `json:"name"`
	// Organizations that have access for this environment
	Organizations []string `json:"organizations"`
	// The native VM cluster is deployed in environment or not.
	MetricsMonitorEnabled *bool `json:"metricsMonitorEnabled,omitempty"`
	// Output only. State of the Environment resource
	State EnvironmentState `json:"state"`
	// Language-independent diagnostic code, when provided by the state event. Older events may have a stateReason without a code.
	//
	StateReasonCode *string `json:"stateReasonCode,omitempty"`
	// Reason from the latest recorded state event for an UNREACHABLE or WARNING environment. Localized using the Locale header (zh-CN or en-US, default en-US) when possible, otherwise the original diagnostic is returned. Omitted if the event is missing, invalid or inconsistent with the current state. Absence does not imply a healthy environment.
	//
	StateReason *string `json:"stateReason,omitempty"`
	// Event end time when stateReason was recorded, present only with stateReason. Neither this timestamp nor updatedAt indicates the last health check.
	//
	StateReasonRecordedAt common.NullableTime `json:"stateReasonRecordedAt,omitempty"`
	// Type of this environment
	Type EnvironmentType `json:"type"`
	// Configuration to provision infrastructure for this environment
	ProvisionConfig ProvisionConfig `json:"provisionConfig"`
	// cluster instance autohealing process config
	AutohealingConfig *AutohealingConfig `json:"autohealingConfig,omitempty"`
	// CreatedAt is a timestamp representing the server time when this object was created. It is not guaranteed to be set in happens-before order across separate operations. Clients may not set this value. It is represented in RFC3339 form and is in UTC. Populated by the system. Read-only. Null for lists
	CreatedAt time.Time `json:"createdAt"`
	// UpdatedAt is a timestamp representing the server time when this object was created. It is not guaranteed to be set in happens-before order across separate operations. Clients may not set this value. It is represented in RFC3339 form and is in UTC. Populated by the system. Read-only. Null for lists
	UpdatedAt time.Time `json:"updatedAt"`
	// Extra info for environment
	ExtraInfo *string `json:"extraInfo,omitempty"`
	// Environment delete policy to protect environment from false delete
	DeletePolicy *EnvironmentDeletePolicy `json:"deletePolicy,omitempty"`
	// Cluster operation validation policy, such as create, hscale, vscale, etc.
	ClusterValidationPolicy *ClusterValidationPolicy `json:"clusterValidationPolicy,omitempty"`
	// Architecture of the environment data plane nodes (arm64, amd64, or multiarch for multiple architectures)
	Architecture *EnvironmentArchitecture `json:"architecture,omitempty"`
	Dns          *Dns                     `json:"dns,omitempty"`
	// whether to enable calculate the cluster SLA for the environment
	SlaEnabled *bool `json:"slaEnabled,omitempty"`
	// Whether this environment has Koordinator installed and can use Koordinator scheduler and reservations.
	KoordinatorEnabled *bool `json:"koordinatorEnabled,omitempty"`
	// KBE Pod IP pool providers enabled for discovery and explicit pool selection.
	IpPoolProviders []IpPoolProvider `json:"ipPoolProviders"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewEnvironment instantiates a new Environment object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewEnvironment(provider string, region string, availabilityZones []string, displayName string, id uuid.UUID, name string, organizations []string, state EnvironmentState, typeVar EnvironmentType, provisionConfig ProvisionConfig, createdAt time.Time, updatedAt time.Time, ipPoolProviders []IpPoolProvider) *Environment {
	this := Environment{}
	this.Provider = provider
	this.Region = region
	this.AvailabilityZones = availabilityZones
	this.DisplayName = displayName
	this.Id = id
	this.Name = name
	this.Organizations = organizations
	this.State = state
	this.Type = typeVar
	this.ProvisionConfig = provisionConfig
	this.CreatedAt = createdAt
	this.UpdatedAt = updatedAt
	var deletePolicy EnvironmentDeletePolicy = EnvironmentDeletePolicyDoNotDelete
	this.DeletePolicy = &deletePolicy
	var clusterValidationPolicy ClusterValidationPolicy = ClusterValidationPolicyValidateOnly
	this.ClusterValidationPolicy = &clusterValidationPolicy
	var slaEnabled bool = false
	this.SlaEnabled = &slaEnabled
	var koordinatorEnabled bool = false
	this.KoordinatorEnabled = &koordinatorEnabled
	this.IpPoolProviders = ipPoolProviders
	return &this
}

// NewEnvironmentWithDefaults instantiates a new Environment object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewEnvironmentWithDefaults() *Environment {
	this := Environment{}
	var typeVar EnvironmentType = EnvironmentTypePublic
	this.Type = typeVar
	var deletePolicy EnvironmentDeletePolicy = EnvironmentDeletePolicyDoNotDelete
	this.DeletePolicy = &deletePolicy
	var clusterValidationPolicy ClusterValidationPolicy = ClusterValidationPolicyValidateOnly
	this.ClusterValidationPolicy = &clusterValidationPolicy
	var slaEnabled bool = false
	this.SlaEnabled = &slaEnabled
	var koordinatorEnabled bool = false
	this.KoordinatorEnabled = &koordinatorEnabled
	return &this
}

// GetTaskId returns the TaskId field value if set, zero value otherwise.
func (o *Environment) GetTaskId() string {
	if o == nil || o.TaskId == nil {
		var ret string
		return ret
	}
	return *o.TaskId
}

// GetTaskIdOk returns a tuple with the TaskId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Environment) GetTaskIdOk() (*string, bool) {
	if o == nil || o.TaskId == nil {
		return nil, false
	}
	return o.TaskId, true
}

// HasTaskId returns a boolean if a field has been set.
func (o *Environment) HasTaskId() bool {
	return o != nil && o.TaskId != nil
}

// SetTaskId gets a reference to the given string and assigns it to the TaskId field.
func (o *Environment) SetTaskId(v string) {
	o.TaskId = &v
}

// GetLogBackend returns the LogBackend field value if set, zero value otherwise.
func (o *Environment) GetLogBackend() LogBackendType {
	if o == nil || o.LogBackend == nil {
		var ret LogBackendType
		return ret
	}
	return *o.LogBackend
}

// GetLogBackendOk returns a tuple with the LogBackend field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Environment) GetLogBackendOk() (*LogBackendType, bool) {
	if o == nil || o.LogBackend == nil {
		return nil, false
	}
	return o.LogBackend, true
}

// HasLogBackend returns a boolean if a field has been set.
func (o *Environment) HasLogBackend() bool {
	return o != nil && o.LogBackend != nil
}

// SetLogBackend gets a reference to the given LogBackendType and assigns it to the LogBackend field.
func (o *Environment) SetLogBackend(v LogBackendType) {
	o.LogBackend = &v
}

// GetProvider returns the Provider field value.
func (o *Environment) GetProvider() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Provider
}

// GetProviderOk returns a tuple with the Provider field value
// and a boolean to check if the value has been set.
func (o *Environment) GetProviderOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Provider, true
}

// SetProvider sets field value.
func (o *Environment) SetProvider(v string) {
	o.Provider = v
}

// GetRegion returns the Region field value.
func (o *Environment) GetRegion() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Region
}

// GetRegionOk returns a tuple with the Region field value
// and a boolean to check if the value has been set.
func (o *Environment) GetRegionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Region, true
}

// SetRegion sets field value.
func (o *Environment) SetRegion(v string) {
	o.Region = v
}

// GetAvailabilityZones returns the AvailabilityZones field value.
func (o *Environment) GetAvailabilityZones() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.AvailabilityZones
}

// GetAvailabilityZonesOk returns a tuple with the AvailabilityZones field value
// and a boolean to check if the value has been set.
func (o *Environment) GetAvailabilityZonesOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AvailabilityZones, true
}

// SetAvailabilityZones sets field value.
func (o *Environment) SetAvailabilityZones(v []string) {
	o.AvailabilityZones = v
}

// GetSchedulingConfig returns the SchedulingConfig field value if set, zero value otherwise.
func (o *Environment) GetSchedulingConfig() SchedulingConfig {
	if o == nil || o.SchedulingConfig == nil {
		var ret SchedulingConfig
		return ret
	}
	return *o.SchedulingConfig
}

// GetSchedulingConfigOk returns a tuple with the SchedulingConfig field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Environment) GetSchedulingConfigOk() (*SchedulingConfig, bool) {
	if o == nil || o.SchedulingConfig == nil {
		return nil, false
	}
	return o.SchedulingConfig, true
}

// HasSchedulingConfig returns a boolean if a field has been set.
func (o *Environment) HasSchedulingConfig() bool {
	return o != nil && o.SchedulingConfig != nil
}

// SetSchedulingConfig gets a reference to the given SchedulingConfig and assigns it to the SchedulingConfig field.
func (o *Environment) SetSchedulingConfig(v SchedulingConfig) {
	o.SchedulingConfig = &v
}

// GetNetworkConfig returns the NetworkConfig field value if set, zero value otherwise.
func (o *Environment) GetNetworkConfig() NetworkConfig {
	if o == nil || o.NetworkConfig == nil {
		var ret NetworkConfig
		return ret
	}
	return *o.NetworkConfig
}

// GetNetworkConfigOk returns a tuple with the NetworkConfig field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Environment) GetNetworkConfigOk() (*NetworkConfig, bool) {
	if o == nil || o.NetworkConfig == nil {
		return nil, false
	}
	return o.NetworkConfig, true
}

// HasNetworkConfig returns a boolean if a field has been set.
func (o *Environment) HasNetworkConfig() bool {
	return o != nil && o.NetworkConfig != nil
}

// SetNetworkConfig gets a reference to the given NetworkConfig and assigns it to the NetworkConfig field.
func (o *Environment) SetNetworkConfig(v NetworkConfig) {
	o.NetworkConfig = &v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *Environment) GetDescription() string {
	if o == nil || o.Description == nil {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Environment) GetDescriptionOk() (*string, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *Environment) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *Environment) SetDescription(v string) {
	o.Description = &v
}

// GetDisplayName returns the DisplayName field value.
func (o *Environment) GetDisplayName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.DisplayName
}

// GetDisplayNameOk returns a tuple with the DisplayName field value
// and a boolean to check if the value has been set.
func (o *Environment) GetDisplayNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DisplayName, true
}

// SetDisplayName sets field value.
func (o *Environment) SetDisplayName(v string) {
	o.DisplayName = v
}

// GetId returns the Id field value.
func (o *Environment) GetId() uuid.UUID {
	if o == nil {
		var ret uuid.UUID
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *Environment) GetIdOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *Environment) SetId(v uuid.UUID) {
	o.Id = v
}

// GetName returns the Name field value.
func (o *Environment) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *Environment) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *Environment) SetName(v string) {
	o.Name = v
}

// GetOrganizations returns the Organizations field value.
func (o *Environment) GetOrganizations() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.Organizations
}

// GetOrganizationsOk returns a tuple with the Organizations field value
// and a boolean to check if the value has been set.
func (o *Environment) GetOrganizationsOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Organizations, true
}

// SetOrganizations sets field value.
func (o *Environment) SetOrganizations(v []string) {
	o.Organizations = v
}

// GetMetricsMonitorEnabled returns the MetricsMonitorEnabled field value if set, zero value otherwise.
func (o *Environment) GetMetricsMonitorEnabled() bool {
	if o == nil || o.MetricsMonitorEnabled == nil {
		var ret bool
		return ret
	}
	return *o.MetricsMonitorEnabled
}

// GetMetricsMonitorEnabledOk returns a tuple with the MetricsMonitorEnabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Environment) GetMetricsMonitorEnabledOk() (*bool, bool) {
	if o == nil || o.MetricsMonitorEnabled == nil {
		return nil, false
	}
	return o.MetricsMonitorEnabled, true
}

// HasMetricsMonitorEnabled returns a boolean if a field has been set.
func (o *Environment) HasMetricsMonitorEnabled() bool {
	return o != nil && o.MetricsMonitorEnabled != nil
}

// SetMetricsMonitorEnabled gets a reference to the given bool and assigns it to the MetricsMonitorEnabled field.
func (o *Environment) SetMetricsMonitorEnabled(v bool) {
	o.MetricsMonitorEnabled = &v
}

// GetState returns the State field value.
func (o *Environment) GetState() EnvironmentState {
	if o == nil {
		var ret EnvironmentState
		return ret
	}
	return o.State
}

// GetStateOk returns a tuple with the State field value
// and a boolean to check if the value has been set.
func (o *Environment) GetStateOk() (*EnvironmentState, bool) {
	if o == nil {
		return nil, false
	}
	return &o.State, true
}

// SetState sets field value.
func (o *Environment) SetState(v EnvironmentState) {
	o.State = v
}

// GetStateReasonCode returns the StateReasonCode field value if set, zero value otherwise.
func (o *Environment) GetStateReasonCode() string {
	if o == nil || o.StateReasonCode == nil {
		var ret string
		return ret
	}
	return *o.StateReasonCode
}

// GetStateReasonCodeOk returns a tuple with the StateReasonCode field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Environment) GetStateReasonCodeOk() (*string, bool) {
	if o == nil || o.StateReasonCode == nil {
		return nil, false
	}
	return o.StateReasonCode, true
}

// HasStateReasonCode returns a boolean if a field has been set.
func (o *Environment) HasStateReasonCode() bool {
	return o != nil && o.StateReasonCode != nil
}

// SetStateReasonCode gets a reference to the given string and assigns it to the StateReasonCode field.
func (o *Environment) SetStateReasonCode(v string) {
	o.StateReasonCode = &v
}

// GetStateReason returns the StateReason field value if set, zero value otherwise.
func (o *Environment) GetStateReason() string {
	if o == nil || o.StateReason == nil {
		var ret string
		return ret
	}
	return *o.StateReason
}

// GetStateReasonOk returns a tuple with the StateReason field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Environment) GetStateReasonOk() (*string, bool) {
	if o == nil || o.StateReason == nil {
		return nil, false
	}
	return o.StateReason, true
}

// HasStateReason returns a boolean if a field has been set.
func (o *Environment) HasStateReason() bool {
	return o != nil && o.StateReason != nil
}

// SetStateReason gets a reference to the given string and assigns it to the StateReason field.
func (o *Environment) SetStateReason(v string) {
	o.StateReason = &v
}

// GetStateReasonRecordedAt returns the StateReasonRecordedAt field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *Environment) GetStateReasonRecordedAt() time.Time {
	if o == nil || o.StateReasonRecordedAt.Get() == nil {
		var ret time.Time
		return ret
	}
	return *o.StateReasonRecordedAt.Get()
}

// GetStateReasonRecordedAtOk returns a tuple with the StateReasonRecordedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *Environment) GetStateReasonRecordedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return o.StateReasonRecordedAt.Get(), o.StateReasonRecordedAt.IsSet()
}

// HasStateReasonRecordedAt returns a boolean if a field has been set.
func (o *Environment) HasStateReasonRecordedAt() bool {
	return o != nil && o.StateReasonRecordedAt.IsSet()
}

// SetStateReasonRecordedAt gets a reference to the given common.NullableTime and assigns it to the StateReasonRecordedAt field.
func (o *Environment) SetStateReasonRecordedAt(v time.Time) {
	o.StateReasonRecordedAt.Set(&v)
}

// SetStateReasonRecordedAtNil sets the value for StateReasonRecordedAt to be an explicit nil.
func (o *Environment) SetStateReasonRecordedAtNil() {
	o.StateReasonRecordedAt.Set(nil)
}

// UnsetStateReasonRecordedAt ensures that no value is present for StateReasonRecordedAt, not even an explicit nil.
func (o *Environment) UnsetStateReasonRecordedAt() {
	o.StateReasonRecordedAt.Unset()
}

// GetType returns the Type field value.
func (o *Environment) GetType() EnvironmentType {
	if o == nil {
		var ret EnvironmentType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *Environment) GetTypeOk() (*EnvironmentType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *Environment) SetType(v EnvironmentType) {
	o.Type = v
}

// GetProvisionConfig returns the ProvisionConfig field value.
func (o *Environment) GetProvisionConfig() ProvisionConfig {
	if o == nil {
		var ret ProvisionConfig
		return ret
	}
	return o.ProvisionConfig
}

// GetProvisionConfigOk returns a tuple with the ProvisionConfig field value
// and a boolean to check if the value has been set.
func (o *Environment) GetProvisionConfigOk() (*ProvisionConfig, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ProvisionConfig, true
}

// SetProvisionConfig sets field value.
func (o *Environment) SetProvisionConfig(v ProvisionConfig) {
	o.ProvisionConfig = v
}

// GetAutohealingConfig returns the AutohealingConfig field value if set, zero value otherwise.
func (o *Environment) GetAutohealingConfig() AutohealingConfig {
	if o == nil || o.AutohealingConfig == nil {
		var ret AutohealingConfig
		return ret
	}
	return *o.AutohealingConfig
}

// GetAutohealingConfigOk returns a tuple with the AutohealingConfig field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Environment) GetAutohealingConfigOk() (*AutohealingConfig, bool) {
	if o == nil || o.AutohealingConfig == nil {
		return nil, false
	}
	return o.AutohealingConfig, true
}

// HasAutohealingConfig returns a boolean if a field has been set.
func (o *Environment) HasAutohealingConfig() bool {
	return o != nil && o.AutohealingConfig != nil
}

// SetAutohealingConfig gets a reference to the given AutohealingConfig and assigns it to the AutohealingConfig field.
func (o *Environment) SetAutohealingConfig(v AutohealingConfig) {
	o.AutohealingConfig = &v
}

// GetCreatedAt returns the CreatedAt field value.
func (o *Environment) GetCreatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *Environment) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value.
func (o *Environment) SetCreatedAt(v time.Time) {
	o.CreatedAt = v
}

// GetUpdatedAt returns the UpdatedAt field value.
func (o *Environment) GetUpdatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.UpdatedAt
}

// GetUpdatedAtOk returns a tuple with the UpdatedAt field value
// and a boolean to check if the value has been set.
func (o *Environment) GetUpdatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.UpdatedAt, true
}

// SetUpdatedAt sets field value.
func (o *Environment) SetUpdatedAt(v time.Time) {
	o.UpdatedAt = v
}

// GetExtraInfo returns the ExtraInfo field value if set, zero value otherwise.
func (o *Environment) GetExtraInfo() string {
	if o == nil || o.ExtraInfo == nil {
		var ret string
		return ret
	}
	return *o.ExtraInfo
}

// GetExtraInfoOk returns a tuple with the ExtraInfo field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Environment) GetExtraInfoOk() (*string, bool) {
	if o == nil || o.ExtraInfo == nil {
		return nil, false
	}
	return o.ExtraInfo, true
}

// HasExtraInfo returns a boolean if a field has been set.
func (o *Environment) HasExtraInfo() bool {
	return o != nil && o.ExtraInfo != nil
}

// SetExtraInfo gets a reference to the given string and assigns it to the ExtraInfo field.
func (o *Environment) SetExtraInfo(v string) {
	o.ExtraInfo = &v
}

// GetDeletePolicy returns the DeletePolicy field value if set, zero value otherwise.
func (o *Environment) GetDeletePolicy() EnvironmentDeletePolicy {
	if o == nil || o.DeletePolicy == nil {
		var ret EnvironmentDeletePolicy
		return ret
	}
	return *o.DeletePolicy
}

// GetDeletePolicyOk returns a tuple with the DeletePolicy field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Environment) GetDeletePolicyOk() (*EnvironmentDeletePolicy, bool) {
	if o == nil || o.DeletePolicy == nil {
		return nil, false
	}
	return o.DeletePolicy, true
}

// HasDeletePolicy returns a boolean if a field has been set.
func (o *Environment) HasDeletePolicy() bool {
	return o != nil && o.DeletePolicy != nil
}

// SetDeletePolicy gets a reference to the given EnvironmentDeletePolicy and assigns it to the DeletePolicy field.
func (o *Environment) SetDeletePolicy(v EnvironmentDeletePolicy) {
	o.DeletePolicy = &v
}

// GetClusterValidationPolicy returns the ClusterValidationPolicy field value if set, zero value otherwise.
func (o *Environment) GetClusterValidationPolicy() ClusterValidationPolicy {
	if o == nil || o.ClusterValidationPolicy == nil {
		var ret ClusterValidationPolicy
		return ret
	}
	return *o.ClusterValidationPolicy
}

// GetClusterValidationPolicyOk returns a tuple with the ClusterValidationPolicy field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Environment) GetClusterValidationPolicyOk() (*ClusterValidationPolicy, bool) {
	if o == nil || o.ClusterValidationPolicy == nil {
		return nil, false
	}
	return o.ClusterValidationPolicy, true
}

// HasClusterValidationPolicy returns a boolean if a field has been set.
func (o *Environment) HasClusterValidationPolicy() bool {
	return o != nil && o.ClusterValidationPolicy != nil
}

// SetClusterValidationPolicy gets a reference to the given ClusterValidationPolicy and assigns it to the ClusterValidationPolicy field.
func (o *Environment) SetClusterValidationPolicy(v ClusterValidationPolicy) {
	o.ClusterValidationPolicy = &v
}

// GetArchitecture returns the Architecture field value if set, zero value otherwise.
func (o *Environment) GetArchitecture() EnvironmentArchitecture {
	if o == nil || o.Architecture == nil {
		var ret EnvironmentArchitecture
		return ret
	}
	return *o.Architecture
}

// GetArchitectureOk returns a tuple with the Architecture field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Environment) GetArchitectureOk() (*EnvironmentArchitecture, bool) {
	if o == nil || o.Architecture == nil {
		return nil, false
	}
	return o.Architecture, true
}

// HasArchitecture returns a boolean if a field has been set.
func (o *Environment) HasArchitecture() bool {
	return o != nil && o.Architecture != nil
}

// SetArchitecture gets a reference to the given EnvironmentArchitecture and assigns it to the Architecture field.
func (o *Environment) SetArchitecture(v EnvironmentArchitecture) {
	o.Architecture = &v
}

// GetDns returns the Dns field value if set, zero value otherwise.
func (o *Environment) GetDns() Dns {
	if o == nil || o.Dns == nil {
		var ret Dns
		return ret
	}
	return *o.Dns
}

// GetDnsOk returns a tuple with the Dns field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Environment) GetDnsOk() (*Dns, bool) {
	if o == nil || o.Dns == nil {
		return nil, false
	}
	return o.Dns, true
}

// HasDns returns a boolean if a field has been set.
func (o *Environment) HasDns() bool {
	return o != nil && o.Dns != nil
}

// SetDns gets a reference to the given Dns and assigns it to the Dns field.
func (o *Environment) SetDns(v Dns) {
	o.Dns = &v
}

// GetSlaEnabled returns the SlaEnabled field value if set, zero value otherwise.
func (o *Environment) GetSlaEnabled() bool {
	if o == nil || o.SlaEnabled == nil {
		var ret bool
		return ret
	}
	return *o.SlaEnabled
}

// GetSlaEnabledOk returns a tuple with the SlaEnabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Environment) GetSlaEnabledOk() (*bool, bool) {
	if o == nil || o.SlaEnabled == nil {
		return nil, false
	}
	return o.SlaEnabled, true
}

// HasSlaEnabled returns a boolean if a field has been set.
func (o *Environment) HasSlaEnabled() bool {
	return o != nil && o.SlaEnabled != nil
}

// SetSlaEnabled gets a reference to the given bool and assigns it to the SlaEnabled field.
func (o *Environment) SetSlaEnabled(v bool) {
	o.SlaEnabled = &v
}

// GetKoordinatorEnabled returns the KoordinatorEnabled field value if set, zero value otherwise.
func (o *Environment) GetKoordinatorEnabled() bool {
	if o == nil || o.KoordinatorEnabled == nil {
		var ret bool
		return ret
	}
	return *o.KoordinatorEnabled
}

// GetKoordinatorEnabledOk returns a tuple with the KoordinatorEnabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Environment) GetKoordinatorEnabledOk() (*bool, bool) {
	if o == nil || o.KoordinatorEnabled == nil {
		return nil, false
	}
	return o.KoordinatorEnabled, true
}

// HasKoordinatorEnabled returns a boolean if a field has been set.
func (o *Environment) HasKoordinatorEnabled() bool {
	return o != nil && o.KoordinatorEnabled != nil
}

// SetKoordinatorEnabled gets a reference to the given bool and assigns it to the KoordinatorEnabled field.
func (o *Environment) SetKoordinatorEnabled(v bool) {
	o.KoordinatorEnabled = &v
}

// GetIpPoolProviders returns the IpPoolProviders field value.
func (o *Environment) GetIpPoolProviders() []IpPoolProvider {
	if o == nil {
		var ret []IpPoolProvider
		return ret
	}
	return o.IpPoolProviders
}

// GetIpPoolProvidersOk returns a tuple with the IpPoolProviders field value
// and a boolean to check if the value has been set.
func (o *Environment) GetIpPoolProvidersOk() (*[]IpPoolProvider, bool) {
	if o == nil {
		return nil, false
	}
	return &o.IpPoolProviders, true
}

// SetIpPoolProviders sets field value.
func (o *Environment) SetIpPoolProviders(v []IpPoolProvider) {
	o.IpPoolProviders = v
}

// MarshalJSON serializes the struct using spec logic.
func (o Environment) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.TaskId != nil {
		toSerialize["taskId"] = o.TaskId
	}
	if o.LogBackend != nil {
		toSerialize["logBackend"] = o.LogBackend
	}
	toSerialize["provider"] = o.Provider
	toSerialize["region"] = o.Region
	toSerialize["availabilityZones"] = o.AvailabilityZones
	if o.SchedulingConfig != nil {
		toSerialize["schedulingConfig"] = o.SchedulingConfig
	}
	if o.NetworkConfig != nil {
		toSerialize["networkConfig"] = o.NetworkConfig
	}
	if o.Description != nil {
		toSerialize["description"] = o.Description
	}
	toSerialize["displayName"] = o.DisplayName
	toSerialize["id"] = o.Id
	toSerialize["name"] = o.Name
	toSerialize["organizations"] = o.Organizations
	if o.MetricsMonitorEnabled != nil {
		toSerialize["metricsMonitorEnabled"] = o.MetricsMonitorEnabled
	}
	toSerialize["state"] = o.State
	if o.StateReasonCode != nil {
		toSerialize["stateReasonCode"] = o.StateReasonCode
	}
	if o.StateReason != nil {
		toSerialize["stateReason"] = o.StateReason
	}
	if o.StateReasonRecordedAt.IsSet() {
		toSerialize["stateReasonRecordedAt"] = o.StateReasonRecordedAt.Get()
	}
	toSerialize["type"] = o.Type
	toSerialize["provisionConfig"] = o.ProvisionConfig
	if o.AutohealingConfig != nil {
		toSerialize["autohealingConfig"] = o.AutohealingConfig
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
	if o.ExtraInfo != nil {
		toSerialize["extraInfo"] = o.ExtraInfo
	}
	if o.DeletePolicy != nil {
		toSerialize["deletePolicy"] = o.DeletePolicy
	}
	if o.ClusterValidationPolicy != nil {
		toSerialize["clusterValidationPolicy"] = o.ClusterValidationPolicy
	}
	if o.Architecture != nil {
		toSerialize["architecture"] = o.Architecture
	}
	if o.Dns != nil {
		toSerialize["dns"] = o.Dns
	}
	if o.SlaEnabled != nil {
		toSerialize["slaEnabled"] = o.SlaEnabled
	}
	if o.KoordinatorEnabled != nil {
		toSerialize["koordinatorEnabled"] = o.KoordinatorEnabled
	}
	toSerialize["ipPoolProviders"] = o.IpPoolProviders

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *Environment) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		TaskId                  *string                  `json:"taskId,omitempty"`
		LogBackend              *LogBackendType          `json:"logBackend,omitempty"`
		Provider                *string                  `json:"provider"`
		Region                  *string                  `json:"region"`
		AvailabilityZones       *[]string                `json:"availabilityZones"`
		SchedulingConfig        *SchedulingConfig        `json:"schedulingConfig,omitempty"`
		NetworkConfig           *NetworkConfig           `json:"networkConfig,omitempty"`
		Description             *string                  `json:"description,omitempty"`
		DisplayName             *string                  `json:"displayName"`
		Id                      *uuid.UUID               `json:"id"`
		Name                    *string                  `json:"name"`
		Organizations           *[]string                `json:"organizations"`
		MetricsMonitorEnabled   *bool                    `json:"metricsMonitorEnabled,omitempty"`
		State                   *EnvironmentState        `json:"state"`
		StateReasonCode         *string                  `json:"stateReasonCode,omitempty"`
		StateReason             *string                  `json:"stateReason,omitempty"`
		StateReasonRecordedAt   common.NullableTime      `json:"stateReasonRecordedAt,omitempty"`
		Type                    *EnvironmentType         `json:"type"`
		ProvisionConfig         *ProvisionConfig         `json:"provisionConfig"`
		AutohealingConfig       *AutohealingConfig       `json:"autohealingConfig,omitempty"`
		CreatedAt               *time.Time               `json:"createdAt"`
		UpdatedAt               *time.Time               `json:"updatedAt"`
		ExtraInfo               *string                  `json:"extraInfo,omitempty"`
		DeletePolicy            *EnvironmentDeletePolicy `json:"deletePolicy,omitempty"`
		ClusterValidationPolicy *ClusterValidationPolicy `json:"clusterValidationPolicy,omitempty"`
		Architecture            *EnvironmentArchitecture `json:"architecture,omitempty"`
		Dns                     *Dns                     `json:"dns,omitempty"`
		SlaEnabled              *bool                    `json:"slaEnabled,omitempty"`
		KoordinatorEnabled      *bool                    `json:"koordinatorEnabled,omitempty"`
		IpPoolProviders         *[]IpPoolProvider        `json:"ipPoolProviders"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.Provider == nil {
		return fmt.Errorf("required field provider missing")
	}
	if all.Region == nil {
		return fmt.Errorf("required field region missing")
	}
	if all.AvailabilityZones == nil {
		return fmt.Errorf("required field availabilityZones missing")
	}
	if all.DisplayName == nil {
		return fmt.Errorf("required field displayName missing")
	}
	if all.Id == nil {
		return fmt.Errorf("required field id missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.Organizations == nil {
		return fmt.Errorf("required field organizations missing")
	}
	if all.State == nil {
		return fmt.Errorf("required field state missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	if all.ProvisionConfig == nil {
		return fmt.Errorf("required field provisionConfig missing")
	}
	if all.CreatedAt == nil {
		return fmt.Errorf("required field createdAt missing")
	}
	if all.UpdatedAt == nil {
		return fmt.Errorf("required field updatedAt missing")
	}
	if all.IpPoolProviders == nil {
		return fmt.Errorf("required field ipPoolProviders missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"taskId", "logBackend", "provider", "region", "availabilityZones", "schedulingConfig", "networkConfig", "description", "displayName", "id", "name", "organizations", "metricsMonitorEnabled", "state", "stateReasonCode", "stateReason", "stateReasonRecordedAt", "type", "provisionConfig", "autohealingConfig", "createdAt", "updatedAt", "extraInfo", "deletePolicy", "clusterValidationPolicy", "architecture", "dns", "slaEnabled", "koordinatorEnabled", "ipPoolProviders"})
	} else {
		return err
	}

	hasInvalidField := false
	o.TaskId = all.TaskId
	if all.LogBackend != nil && !all.LogBackend.IsValid() {
		hasInvalidField = true
	} else {
		o.LogBackend = all.LogBackend
	}
	o.Provider = *all.Provider
	o.Region = *all.Region
	o.AvailabilityZones = *all.AvailabilityZones
	if all.SchedulingConfig != nil && all.SchedulingConfig.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.SchedulingConfig = all.SchedulingConfig
	if all.NetworkConfig != nil && all.NetworkConfig.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.NetworkConfig = all.NetworkConfig
	o.Description = all.Description
	o.DisplayName = *all.DisplayName
	o.Id = *all.Id
	o.Name = *all.Name
	o.Organizations = *all.Organizations
	o.MetricsMonitorEnabled = all.MetricsMonitorEnabled
	if !all.State.IsValid() {
		hasInvalidField = true
	} else {
		o.State = *all.State
	}
	o.StateReasonCode = all.StateReasonCode
	o.StateReason = all.StateReason
	o.StateReasonRecordedAt = all.StateReasonRecordedAt
	if !all.Type.IsValid() {
		hasInvalidField = true
	} else {
		o.Type = *all.Type
	}
	if all.ProvisionConfig.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.ProvisionConfig = *all.ProvisionConfig
	if all.AutohealingConfig != nil && all.AutohealingConfig.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.AutohealingConfig = all.AutohealingConfig
	o.CreatedAt = *all.CreatedAt
	o.UpdatedAt = *all.UpdatedAt
	o.ExtraInfo = all.ExtraInfo
	if all.DeletePolicy != nil && !all.DeletePolicy.IsValid() {
		hasInvalidField = true
	} else {
		o.DeletePolicy = all.DeletePolicy
	}
	if all.ClusterValidationPolicy != nil && !all.ClusterValidationPolicy.IsValid() {
		hasInvalidField = true
	} else {
		o.ClusterValidationPolicy = all.ClusterValidationPolicy
	}
	if all.Architecture != nil && !all.Architecture.IsValid() {
		hasInvalidField = true
	} else {
		o.Architecture = all.Architecture
	}
	if all.Dns != nil && all.Dns.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Dns = all.Dns
	o.SlaEnabled = all.SlaEnabled
	o.KoordinatorEnabled = all.KoordinatorEnabled
	o.IpPoolProviders = *all.IpPoolProviders

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
