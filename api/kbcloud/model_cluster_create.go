// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// ClusterCreate KubeBlocks cluster information
type ClusterCreate struct {
	// Metrics retention class for KubeBlocks 1.x workloads. Use default to restore the default storage policy.
	MetricsRetentionClass *MetricsRetentionClass `json:"metricsRetentionClass,omitempty"`
	// When two clusters have a relationship, parentId records the parent cluster id.Can be empty when there is no relationship
	ParentId common.NullableString `json:"parentId,omitempty"`
	// Describes the type of cluster
	ClusterType NullableClusterType `json:"clusterType,omitempty"`
	// Org Name
	OrgName *string `json:"orgName,omitempty"`
	// Environment Name
	EnvironmentName string `json:"environmentName"`
	// Name of project, it is the alias of environment namespace
	Project *string `json:"project,omitempty"`
	// Name of cluster. Name must be unique within an Org
	Name string `json:"name"`
	// Cluster Application Engine
	Engine  string          `json:"engine"`
	License *ClusterLicense `json:"license,omitempty"`
	// Items is the list of parameter template in the list
	ParamTpls []ParamTplsItem `json:"paramTpls,omitempty"`
	// Cluster Application Version
	Version *string `json:"version,omitempty"`
	// The termination policy of cluster.
	TerminationPolicy *ClusterTerminationPolicy `json:"terminationPolicy,omitempty"`
	// Cluster topology mode
	Mode *string `json:"mode,omitempty"`
	// Components is the list of components
	Components []ComponentItemCreate `json:"components,omitempty"`
	// Extra configuration for cluster. This will be added to helm values to render the cluster chart.
	Extra map[string]interface{} `json:"extra,omitempty"`
	// InitOptions is the list of init option
	InitOptions []InitOptionItem `json:"initOptions,omitempty"`
	// Deprecated: use availabilityZones to specify the eligible availability zones. To select one zone, provide a single-element list.
	// Deprecated
	SingleZone *bool `json:"singleZone,omitempty"`
	// Eligible availability zones for cluster-level placement on KubeBlocks 1.x. Supply one zone for single-zone placement or multiple zones for preferred spread across those zones. An omitted or empty list uses the environment's availability zones.
	AvailabilityZones []string `json:"availabilityZones,omitempty"`
	// clusterBackup is the payload for cluster backup
	Backup *ClusterBackup `json:"backup,omitempty"`
	// Specify a NodeGroup for the cluster
	NodeGroup common.NullableString `json:"nodeGroup,omitempty"`
	// Display name of cluster.
	DisplayName *string `json:"displayName,omitempty"`
	// if cluster is static cluster
	Static      *bool        `json:"static,omitempty"`
	NetworkMode *NetworkMode `json:"networkMode,omitempty"`
	// Name of the VIP Pool (VIP Pool poolName) used as the MetalLB address pool for LoadBalancer services. Only effective when networkMode is LoadBalancer.
	VipPoolName *string      `json:"vipPoolName,omitempty"`
	ServiceRefs []ServiceRef `json:"serviceRefs,omitempty"`
	// Specify the object storage config for cluster like starrocks
	ObjectStorageConfig *ClusterObjectStorageConfig `json:"objectStorageConfig,omitempty"`
	// the maintenance window for a cluster
	MaintainceWindow *ClusterMaintainceWindow `json:"maintainceWindow,omitempty"`
	// * `HardAntiAffinity` - Strictly enforce pod anti-affinity across nodes. Pods will not be scheduled when the anti-affinity constraints cannot be satisfied.
	// * `SoftAntiAffinity` - Prefer to spread pods across nodes using anti-affinity, but allow scheduling on the same node when constraints cannot be fully satisfied.
	// * `Disabled` - Do not apply pod anti-affinity constraints on nodes.
	//
	SchedulingPolicy *SchedulingPolicyType `json:"schedulingPolicy,omitempty"`
	// Scheduler used by this cluster. If omitted, KBE uses the environment default. When koordinatorEnabled is true for the target environment, the environment default is the globally configured Koordinator scheduler.
	SchedulerName            common.NullableString                `json:"schedulerName,omitempty"`
	ReservationResourceClass *KoordinatorReservationResourceClass `json:"reservationResourceClass,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewClusterCreate instantiates a new ClusterCreate object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewClusterCreate(environmentName string, name string, engine string) *ClusterCreate {
	this := ClusterCreate{}
	var clusterType ClusterType = ClusterTypeNormal
	this.ClusterType = *NewNullableClusterType(&clusterType)
	this.EnvironmentName = environmentName
	var project string = "kubeblocks-cloud-ns"
	this.Project = &project
	this.Name = name
	this.Engine = engine
	var terminationPolicy ClusterTerminationPolicy = ClusterTerminationPolicyDelete
	this.TerminationPolicy = &terminationPolicy
	var singleZone bool = false
	this.SingleZone = &singleZone
	var schedulingPolicy SchedulingPolicyType = SchedulingPolicyTypeDisabled
	this.SchedulingPolicy = &schedulingPolicy
	return &this
}

// NewClusterCreateWithDefaults instantiates a new ClusterCreate object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewClusterCreateWithDefaults() *ClusterCreate {
	this := ClusterCreate{}
	var clusterType ClusterType = ClusterTypeNormal
	this.ClusterType = *NewNullableClusterType(&clusterType)
	var project string = "kubeblocks-cloud-ns"
	this.Project = &project
	var terminationPolicy ClusterTerminationPolicy = ClusterTerminationPolicyDelete
	this.TerminationPolicy = &terminationPolicy
	var singleZone bool = false
	this.SingleZone = &singleZone
	var schedulingPolicy SchedulingPolicyType = SchedulingPolicyTypeDisabled
	this.SchedulingPolicy = &schedulingPolicy
	return &this
}

// GetMetricsRetentionClass returns the MetricsRetentionClass field value if set, zero value otherwise.
func (o *ClusterCreate) GetMetricsRetentionClass() MetricsRetentionClass {
	if o == nil || o.MetricsRetentionClass == nil {
		var ret MetricsRetentionClass
		return ret
	}
	return *o.MetricsRetentionClass
}

// GetMetricsRetentionClassOk returns a tuple with the MetricsRetentionClass field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterCreate) GetMetricsRetentionClassOk() (*MetricsRetentionClass, bool) {
	if o == nil || o.MetricsRetentionClass == nil {
		return nil, false
	}
	return o.MetricsRetentionClass, true
}

// HasMetricsRetentionClass returns a boolean if a field has been set.
func (o *ClusterCreate) HasMetricsRetentionClass() bool {
	return o != nil && o.MetricsRetentionClass != nil
}

// SetMetricsRetentionClass gets a reference to the given MetricsRetentionClass and assigns it to the MetricsRetentionClass field.
func (o *ClusterCreate) SetMetricsRetentionClass(v MetricsRetentionClass) {
	o.MetricsRetentionClass = &v
}

// GetParentId returns the ParentId field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *ClusterCreate) GetParentId() string {
	if o == nil || o.ParentId.Get() == nil {
		var ret string
		return ret
	}
	return *o.ParentId.Get()
}

// GetParentIdOk returns a tuple with the ParentId field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *ClusterCreate) GetParentIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.ParentId.Get(), o.ParentId.IsSet()
}

// HasParentId returns a boolean if a field has been set.
func (o *ClusterCreate) HasParentId() bool {
	return o != nil && o.ParentId.IsSet()
}

// SetParentId gets a reference to the given common.NullableString and assigns it to the ParentId field.
func (o *ClusterCreate) SetParentId(v string) {
	o.ParentId.Set(&v)
}

// SetParentIdNil sets the value for ParentId to be an explicit nil.
func (o *ClusterCreate) SetParentIdNil() {
	o.ParentId.Set(nil)
}

// UnsetParentId ensures that no value is present for ParentId, not even an explicit nil.
func (o *ClusterCreate) UnsetParentId() {
	o.ParentId.Unset()
}

// GetClusterType returns the ClusterType field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *ClusterCreate) GetClusterType() ClusterType {
	if o == nil || o.ClusterType.Get() == nil {
		var ret ClusterType
		return ret
	}
	return *o.ClusterType.Get()
}

// GetClusterTypeOk returns a tuple with the ClusterType field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *ClusterCreate) GetClusterTypeOk() (*ClusterType, bool) {
	if o == nil {
		return nil, false
	}
	return o.ClusterType.Get(), o.ClusterType.IsSet()
}

// HasClusterType returns a boolean if a field has been set.
func (o *ClusterCreate) HasClusterType() bool {
	return o != nil && o.ClusterType.IsSet()
}

// SetClusterType gets a reference to the given NullableClusterType and assigns it to the ClusterType field.
func (o *ClusterCreate) SetClusterType(v ClusterType) {
	o.ClusterType.Set(&v)
}

// SetClusterTypeNil sets the value for ClusterType to be an explicit nil.
func (o *ClusterCreate) SetClusterTypeNil() {
	o.ClusterType.Set(nil)
}

// UnsetClusterType ensures that no value is present for ClusterType, not even an explicit nil.
func (o *ClusterCreate) UnsetClusterType() {
	o.ClusterType.Unset()
}

// GetOrgName returns the OrgName field value if set, zero value otherwise.
func (o *ClusterCreate) GetOrgName() string {
	if o == nil || o.OrgName == nil {
		var ret string
		return ret
	}
	return *o.OrgName
}

// GetOrgNameOk returns a tuple with the OrgName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterCreate) GetOrgNameOk() (*string, bool) {
	if o == nil || o.OrgName == nil {
		return nil, false
	}
	return o.OrgName, true
}

// HasOrgName returns a boolean if a field has been set.
func (o *ClusterCreate) HasOrgName() bool {
	return o != nil && o.OrgName != nil
}

// SetOrgName gets a reference to the given string and assigns it to the OrgName field.
func (o *ClusterCreate) SetOrgName(v string) {
	o.OrgName = &v
}

// GetEnvironmentName returns the EnvironmentName field value.
func (o *ClusterCreate) GetEnvironmentName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.EnvironmentName
}

// GetEnvironmentNameOk returns a tuple with the EnvironmentName field value
// and a boolean to check if the value has been set.
func (o *ClusterCreate) GetEnvironmentNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.EnvironmentName, true
}

// SetEnvironmentName sets field value.
func (o *ClusterCreate) SetEnvironmentName(v string) {
	o.EnvironmentName = v
}

// GetProject returns the Project field value if set, zero value otherwise.
func (o *ClusterCreate) GetProject() string {
	if o == nil || o.Project == nil {
		var ret string
		return ret
	}
	return *o.Project
}

// GetProjectOk returns a tuple with the Project field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterCreate) GetProjectOk() (*string, bool) {
	if o == nil || o.Project == nil {
		return nil, false
	}
	return o.Project, true
}

// HasProject returns a boolean if a field has been set.
func (o *ClusterCreate) HasProject() bool {
	return o != nil && o.Project != nil
}

// SetProject gets a reference to the given string and assigns it to the Project field.
func (o *ClusterCreate) SetProject(v string) {
	o.Project = &v
}

// GetName returns the Name field value.
func (o *ClusterCreate) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *ClusterCreate) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *ClusterCreate) SetName(v string) {
	o.Name = v
}

// GetEngine returns the Engine field value.
func (o *ClusterCreate) GetEngine() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Engine
}

// GetEngineOk returns a tuple with the Engine field value
// and a boolean to check if the value has been set.
func (o *ClusterCreate) GetEngineOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Engine, true
}

// SetEngine sets field value.
func (o *ClusterCreate) SetEngine(v string) {
	o.Engine = v
}

// GetLicense returns the License field value if set, zero value otherwise.
func (o *ClusterCreate) GetLicense() ClusterLicense {
	if o == nil || o.License == nil {
		var ret ClusterLicense
		return ret
	}
	return *o.License
}

// GetLicenseOk returns a tuple with the License field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterCreate) GetLicenseOk() (*ClusterLicense, bool) {
	if o == nil || o.License == nil {
		return nil, false
	}
	return o.License, true
}

// HasLicense returns a boolean if a field has been set.
func (o *ClusterCreate) HasLicense() bool {
	return o != nil && o.License != nil
}

// SetLicense gets a reference to the given ClusterLicense and assigns it to the License field.
func (o *ClusterCreate) SetLicense(v ClusterLicense) {
	o.License = &v
}

// GetParamTpls returns the ParamTpls field value if set, zero value otherwise.
func (o *ClusterCreate) GetParamTpls() []ParamTplsItem {
	if o == nil || o.ParamTpls == nil {
		var ret []ParamTplsItem
		return ret
	}
	return o.ParamTpls
}

// GetParamTplsOk returns a tuple with the ParamTpls field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterCreate) GetParamTplsOk() (*[]ParamTplsItem, bool) {
	if o == nil || o.ParamTpls == nil {
		return nil, false
	}
	return &o.ParamTpls, true
}

// HasParamTpls returns a boolean if a field has been set.
func (o *ClusterCreate) HasParamTpls() bool {
	return o != nil && o.ParamTpls != nil
}

// SetParamTpls gets a reference to the given []ParamTplsItem and assigns it to the ParamTpls field.
func (o *ClusterCreate) SetParamTpls(v []ParamTplsItem) {
	o.ParamTpls = v
}

// GetVersion returns the Version field value if set, zero value otherwise.
func (o *ClusterCreate) GetVersion() string {
	if o == nil || o.Version == nil {
		var ret string
		return ret
	}
	return *o.Version
}

// GetVersionOk returns a tuple with the Version field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterCreate) GetVersionOk() (*string, bool) {
	if o == nil || o.Version == nil {
		return nil, false
	}
	return o.Version, true
}

// HasVersion returns a boolean if a field has been set.
func (o *ClusterCreate) HasVersion() bool {
	return o != nil && o.Version != nil
}

// SetVersion gets a reference to the given string and assigns it to the Version field.
func (o *ClusterCreate) SetVersion(v string) {
	o.Version = &v
}

// GetTerminationPolicy returns the TerminationPolicy field value if set, zero value otherwise.
func (o *ClusterCreate) GetTerminationPolicy() ClusterTerminationPolicy {
	if o == nil || o.TerminationPolicy == nil {
		var ret ClusterTerminationPolicy
		return ret
	}
	return *o.TerminationPolicy
}

// GetTerminationPolicyOk returns a tuple with the TerminationPolicy field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterCreate) GetTerminationPolicyOk() (*ClusterTerminationPolicy, bool) {
	if o == nil || o.TerminationPolicy == nil {
		return nil, false
	}
	return o.TerminationPolicy, true
}

// HasTerminationPolicy returns a boolean if a field has been set.
func (o *ClusterCreate) HasTerminationPolicy() bool {
	return o != nil && o.TerminationPolicy != nil
}

// SetTerminationPolicy gets a reference to the given ClusterTerminationPolicy and assigns it to the TerminationPolicy field.
func (o *ClusterCreate) SetTerminationPolicy(v ClusterTerminationPolicy) {
	o.TerminationPolicy = &v
}

// GetMode returns the Mode field value if set, zero value otherwise.
func (o *ClusterCreate) GetMode() string {
	if o == nil || o.Mode == nil {
		var ret string
		return ret
	}
	return *o.Mode
}

// GetModeOk returns a tuple with the Mode field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterCreate) GetModeOk() (*string, bool) {
	if o == nil || o.Mode == nil {
		return nil, false
	}
	return o.Mode, true
}

// HasMode returns a boolean if a field has been set.
func (o *ClusterCreate) HasMode() bool {
	return o != nil && o.Mode != nil
}

// SetMode gets a reference to the given string and assigns it to the Mode field.
func (o *ClusterCreate) SetMode(v string) {
	o.Mode = &v
}

// GetComponents returns the Components field value if set, zero value otherwise.
func (o *ClusterCreate) GetComponents() []ComponentItemCreate {
	if o == nil || o.Components == nil {
		var ret []ComponentItemCreate
		return ret
	}
	return o.Components
}

// GetComponentsOk returns a tuple with the Components field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterCreate) GetComponentsOk() (*[]ComponentItemCreate, bool) {
	if o == nil || o.Components == nil {
		return nil, false
	}
	return &o.Components, true
}

// HasComponents returns a boolean if a field has been set.
func (o *ClusterCreate) HasComponents() bool {
	return o != nil && o.Components != nil
}

// SetComponents gets a reference to the given []ComponentItemCreate and assigns it to the Components field.
func (o *ClusterCreate) SetComponents(v []ComponentItemCreate) {
	o.Components = v
}

// GetExtra returns the Extra field value if set, zero value otherwise.
func (o *ClusterCreate) GetExtra() map[string]interface{} {
	if o == nil || o.Extra == nil {
		var ret map[string]interface{}
		return ret
	}
	return o.Extra
}

// GetExtraOk returns a tuple with the Extra field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterCreate) GetExtraOk() (*map[string]interface{}, bool) {
	if o == nil || o.Extra == nil {
		return nil, false
	}
	return &o.Extra, true
}

// HasExtra returns a boolean if a field has been set.
func (o *ClusterCreate) HasExtra() bool {
	return o != nil && o.Extra != nil
}

// SetExtra gets a reference to the given map[string]interface{} and assigns it to the Extra field.
func (o *ClusterCreate) SetExtra(v map[string]interface{}) {
	o.Extra = v
}

// GetInitOptions returns the InitOptions field value if set, zero value otherwise.
func (o *ClusterCreate) GetInitOptions() []InitOptionItem {
	if o == nil || o.InitOptions == nil {
		var ret []InitOptionItem
		return ret
	}
	return o.InitOptions
}

// GetInitOptionsOk returns a tuple with the InitOptions field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterCreate) GetInitOptionsOk() (*[]InitOptionItem, bool) {
	if o == nil || o.InitOptions == nil {
		return nil, false
	}
	return &o.InitOptions, true
}

// HasInitOptions returns a boolean if a field has been set.
func (o *ClusterCreate) HasInitOptions() bool {
	return o != nil && o.InitOptions != nil
}

// SetInitOptions gets a reference to the given []InitOptionItem and assigns it to the InitOptions field.
func (o *ClusterCreate) SetInitOptions(v []InitOptionItem) {
	o.InitOptions = v
}

// GetSingleZone returns the SingleZone field value if set, zero value otherwise.
// Deprecated
func (o *ClusterCreate) GetSingleZone() bool {
	if o == nil || o.SingleZone == nil {
		var ret bool
		return ret
	}
	return *o.SingleZone
}

// GetSingleZoneOk returns a tuple with the SingleZone field value if set, nil otherwise
// and a boolean to check if the value has been set.
// Deprecated
func (o *ClusterCreate) GetSingleZoneOk() (*bool, bool) {
	if o == nil || o.SingleZone == nil {
		return nil, false
	}
	return o.SingleZone, true
}

// HasSingleZone returns a boolean if a field has been set.
func (o *ClusterCreate) HasSingleZone() bool {
	return o != nil && o.SingleZone != nil
}

// SetSingleZone gets a reference to the given bool and assigns it to the SingleZone field.
// Deprecated
func (o *ClusterCreate) SetSingleZone(v bool) {
	o.SingleZone = &v
}

// GetAvailabilityZones returns the AvailabilityZones field value if set, zero value otherwise.
func (o *ClusterCreate) GetAvailabilityZones() []string {
	if o == nil || o.AvailabilityZones == nil {
		var ret []string
		return ret
	}
	return o.AvailabilityZones
}

// GetAvailabilityZonesOk returns a tuple with the AvailabilityZones field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterCreate) GetAvailabilityZonesOk() (*[]string, bool) {
	if o == nil || o.AvailabilityZones == nil {
		return nil, false
	}
	return &o.AvailabilityZones, true
}

// HasAvailabilityZones returns a boolean if a field has been set.
func (o *ClusterCreate) HasAvailabilityZones() bool {
	return o != nil && o.AvailabilityZones != nil
}

// SetAvailabilityZones gets a reference to the given []string and assigns it to the AvailabilityZones field.
func (o *ClusterCreate) SetAvailabilityZones(v []string) {
	o.AvailabilityZones = v
}

// GetBackup returns the Backup field value if set, zero value otherwise.
func (o *ClusterCreate) GetBackup() ClusterBackup {
	if o == nil || o.Backup == nil {
		var ret ClusterBackup
		return ret
	}
	return *o.Backup
}

// GetBackupOk returns a tuple with the Backup field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterCreate) GetBackupOk() (*ClusterBackup, bool) {
	if o == nil || o.Backup == nil {
		return nil, false
	}
	return o.Backup, true
}

// HasBackup returns a boolean if a field has been set.
func (o *ClusterCreate) HasBackup() bool {
	return o != nil && o.Backup != nil
}

// SetBackup gets a reference to the given ClusterBackup and assigns it to the Backup field.
func (o *ClusterCreate) SetBackup(v ClusterBackup) {
	o.Backup = &v
}

// GetNodeGroup returns the NodeGroup field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *ClusterCreate) GetNodeGroup() string {
	if o == nil || o.NodeGroup.Get() == nil {
		var ret string
		return ret
	}
	return *o.NodeGroup.Get()
}

// GetNodeGroupOk returns a tuple with the NodeGroup field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *ClusterCreate) GetNodeGroupOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.NodeGroup.Get(), o.NodeGroup.IsSet()
}

// HasNodeGroup returns a boolean if a field has been set.
func (o *ClusterCreate) HasNodeGroup() bool {
	return o != nil && o.NodeGroup.IsSet()
}

// SetNodeGroup gets a reference to the given common.NullableString and assigns it to the NodeGroup field.
func (o *ClusterCreate) SetNodeGroup(v string) {
	o.NodeGroup.Set(&v)
}

// SetNodeGroupNil sets the value for NodeGroup to be an explicit nil.
func (o *ClusterCreate) SetNodeGroupNil() {
	o.NodeGroup.Set(nil)
}

// UnsetNodeGroup ensures that no value is present for NodeGroup, not even an explicit nil.
func (o *ClusterCreate) UnsetNodeGroup() {
	o.NodeGroup.Unset()
}

// GetDisplayName returns the DisplayName field value if set, zero value otherwise.
func (o *ClusterCreate) GetDisplayName() string {
	if o == nil || o.DisplayName == nil {
		var ret string
		return ret
	}
	return *o.DisplayName
}

// GetDisplayNameOk returns a tuple with the DisplayName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterCreate) GetDisplayNameOk() (*string, bool) {
	if o == nil || o.DisplayName == nil {
		return nil, false
	}
	return o.DisplayName, true
}

// HasDisplayName returns a boolean if a field has been set.
func (o *ClusterCreate) HasDisplayName() bool {
	return o != nil && o.DisplayName != nil
}

// SetDisplayName gets a reference to the given string and assigns it to the DisplayName field.
func (o *ClusterCreate) SetDisplayName(v string) {
	o.DisplayName = &v
}

// GetStatic returns the Static field value if set, zero value otherwise.
func (o *ClusterCreate) GetStatic() bool {
	if o == nil || o.Static == nil {
		var ret bool
		return ret
	}
	return *o.Static
}

// GetStaticOk returns a tuple with the Static field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterCreate) GetStaticOk() (*bool, bool) {
	if o == nil || o.Static == nil {
		return nil, false
	}
	return o.Static, true
}

// HasStatic returns a boolean if a field has been set.
func (o *ClusterCreate) HasStatic() bool {
	return o != nil && o.Static != nil
}

// SetStatic gets a reference to the given bool and assigns it to the Static field.
func (o *ClusterCreate) SetStatic(v bool) {
	o.Static = &v
}

// GetNetworkMode returns the NetworkMode field value if set, zero value otherwise.
func (o *ClusterCreate) GetNetworkMode() NetworkMode {
	if o == nil || o.NetworkMode == nil {
		var ret NetworkMode
		return ret
	}
	return *o.NetworkMode
}

// GetNetworkModeOk returns a tuple with the NetworkMode field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterCreate) GetNetworkModeOk() (*NetworkMode, bool) {
	if o == nil || o.NetworkMode == nil {
		return nil, false
	}
	return o.NetworkMode, true
}

// HasNetworkMode returns a boolean if a field has been set.
func (o *ClusterCreate) HasNetworkMode() bool {
	return o != nil && o.NetworkMode != nil
}

// SetNetworkMode gets a reference to the given NetworkMode and assigns it to the NetworkMode field.
func (o *ClusterCreate) SetNetworkMode(v NetworkMode) {
	o.NetworkMode = &v
}

// GetVipPoolName returns the VipPoolName field value if set, zero value otherwise.
func (o *ClusterCreate) GetVipPoolName() string {
	if o == nil || o.VipPoolName == nil {
		var ret string
		return ret
	}
	return *o.VipPoolName
}

// GetVipPoolNameOk returns a tuple with the VipPoolName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterCreate) GetVipPoolNameOk() (*string, bool) {
	if o == nil || o.VipPoolName == nil {
		return nil, false
	}
	return o.VipPoolName, true
}

// HasVipPoolName returns a boolean if a field has been set.
func (o *ClusterCreate) HasVipPoolName() bool {
	return o != nil && o.VipPoolName != nil
}

// SetVipPoolName gets a reference to the given string and assigns it to the VipPoolName field.
func (o *ClusterCreate) SetVipPoolName(v string) {
	o.VipPoolName = &v
}

// GetServiceRefs returns the ServiceRefs field value if set, zero value otherwise.
func (o *ClusterCreate) GetServiceRefs() []ServiceRef {
	if o == nil || o.ServiceRefs == nil {
		var ret []ServiceRef
		return ret
	}
	return o.ServiceRefs
}

// GetServiceRefsOk returns a tuple with the ServiceRefs field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterCreate) GetServiceRefsOk() (*[]ServiceRef, bool) {
	if o == nil || o.ServiceRefs == nil {
		return nil, false
	}
	return &o.ServiceRefs, true
}

// HasServiceRefs returns a boolean if a field has been set.
func (o *ClusterCreate) HasServiceRefs() bool {
	return o != nil && o.ServiceRefs != nil
}

// SetServiceRefs gets a reference to the given []ServiceRef and assigns it to the ServiceRefs field.
func (o *ClusterCreate) SetServiceRefs(v []ServiceRef) {
	o.ServiceRefs = v
}

// GetObjectStorageConfig returns the ObjectStorageConfig field value if set, zero value otherwise.
func (o *ClusterCreate) GetObjectStorageConfig() ClusterObjectStorageConfig {
	if o == nil || o.ObjectStorageConfig == nil {
		var ret ClusterObjectStorageConfig
		return ret
	}
	return *o.ObjectStorageConfig
}

// GetObjectStorageConfigOk returns a tuple with the ObjectStorageConfig field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterCreate) GetObjectStorageConfigOk() (*ClusterObjectStorageConfig, bool) {
	if o == nil || o.ObjectStorageConfig == nil {
		return nil, false
	}
	return o.ObjectStorageConfig, true
}

// HasObjectStorageConfig returns a boolean if a field has been set.
func (o *ClusterCreate) HasObjectStorageConfig() bool {
	return o != nil && o.ObjectStorageConfig != nil
}

// SetObjectStorageConfig gets a reference to the given ClusterObjectStorageConfig and assigns it to the ObjectStorageConfig field.
func (o *ClusterCreate) SetObjectStorageConfig(v ClusterObjectStorageConfig) {
	o.ObjectStorageConfig = &v
}

// GetMaintainceWindow returns the MaintainceWindow field value if set, zero value otherwise.
func (o *ClusterCreate) GetMaintainceWindow() ClusterMaintainceWindow {
	if o == nil || o.MaintainceWindow == nil {
		var ret ClusterMaintainceWindow
		return ret
	}
	return *o.MaintainceWindow
}

// GetMaintainceWindowOk returns a tuple with the MaintainceWindow field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterCreate) GetMaintainceWindowOk() (*ClusterMaintainceWindow, bool) {
	if o == nil || o.MaintainceWindow == nil {
		return nil, false
	}
	return o.MaintainceWindow, true
}

// HasMaintainceWindow returns a boolean if a field has been set.
func (o *ClusterCreate) HasMaintainceWindow() bool {
	return o != nil && o.MaintainceWindow != nil
}

// SetMaintainceWindow gets a reference to the given ClusterMaintainceWindow and assigns it to the MaintainceWindow field.
func (o *ClusterCreate) SetMaintainceWindow(v ClusterMaintainceWindow) {
	o.MaintainceWindow = &v
}

// GetSchedulingPolicy returns the SchedulingPolicy field value if set, zero value otherwise.
func (o *ClusterCreate) GetSchedulingPolicy() SchedulingPolicyType {
	if o == nil || o.SchedulingPolicy == nil {
		var ret SchedulingPolicyType
		return ret
	}
	return *o.SchedulingPolicy
}

// GetSchedulingPolicyOk returns a tuple with the SchedulingPolicy field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterCreate) GetSchedulingPolicyOk() (*SchedulingPolicyType, bool) {
	if o == nil || o.SchedulingPolicy == nil {
		return nil, false
	}
	return o.SchedulingPolicy, true
}

// HasSchedulingPolicy returns a boolean if a field has been set.
func (o *ClusterCreate) HasSchedulingPolicy() bool {
	return o != nil && o.SchedulingPolicy != nil
}

// SetSchedulingPolicy gets a reference to the given SchedulingPolicyType and assigns it to the SchedulingPolicy field.
func (o *ClusterCreate) SetSchedulingPolicy(v SchedulingPolicyType) {
	o.SchedulingPolicy = &v
}

// GetSchedulerName returns the SchedulerName field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *ClusterCreate) GetSchedulerName() string {
	if o == nil || o.SchedulerName.Get() == nil {
		var ret string
		return ret
	}
	return *o.SchedulerName.Get()
}

// GetSchedulerNameOk returns a tuple with the SchedulerName field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *ClusterCreate) GetSchedulerNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.SchedulerName.Get(), o.SchedulerName.IsSet()
}

// HasSchedulerName returns a boolean if a field has been set.
func (o *ClusterCreate) HasSchedulerName() bool {
	return o != nil && o.SchedulerName.IsSet()
}

// SetSchedulerName gets a reference to the given common.NullableString and assigns it to the SchedulerName field.
func (o *ClusterCreate) SetSchedulerName(v string) {
	o.SchedulerName.Set(&v)
}

// SetSchedulerNameNil sets the value for SchedulerName to be an explicit nil.
func (o *ClusterCreate) SetSchedulerNameNil() {
	o.SchedulerName.Set(nil)
}

// UnsetSchedulerName ensures that no value is present for SchedulerName, not even an explicit nil.
func (o *ClusterCreate) UnsetSchedulerName() {
	o.SchedulerName.Unset()
}

// GetReservationResourceClass returns the ReservationResourceClass field value if set, zero value otherwise.
func (o *ClusterCreate) GetReservationResourceClass() KoordinatorReservationResourceClass {
	if o == nil || o.ReservationResourceClass == nil {
		var ret KoordinatorReservationResourceClass
		return ret
	}
	return *o.ReservationResourceClass
}

// GetReservationResourceClassOk returns a tuple with the ReservationResourceClass field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterCreate) GetReservationResourceClassOk() (*KoordinatorReservationResourceClass, bool) {
	if o == nil || o.ReservationResourceClass == nil {
		return nil, false
	}
	return o.ReservationResourceClass, true
}

// HasReservationResourceClass returns a boolean if a field has been set.
func (o *ClusterCreate) HasReservationResourceClass() bool {
	return o != nil && o.ReservationResourceClass != nil
}

// SetReservationResourceClass gets a reference to the given KoordinatorReservationResourceClass and assigns it to the ReservationResourceClass field.
func (o *ClusterCreate) SetReservationResourceClass(v KoordinatorReservationResourceClass) {
	o.ReservationResourceClass = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ClusterCreate) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.MetricsRetentionClass != nil {
		toSerialize["metricsRetentionClass"] = o.MetricsRetentionClass
	}
	if o.ParentId.IsSet() {
		toSerialize["parentId"] = o.ParentId.Get()
	}
	if o.ClusterType.IsSet() {
		toSerialize["clusterType"] = o.ClusterType.Get()
	}
	if o.OrgName != nil {
		toSerialize["orgName"] = o.OrgName
	}
	toSerialize["environmentName"] = o.EnvironmentName
	if o.Project != nil {
		toSerialize["project"] = o.Project
	}
	toSerialize["name"] = o.Name
	toSerialize["engine"] = o.Engine
	if o.License != nil {
		toSerialize["license"] = o.License
	}
	if o.ParamTpls != nil {
		toSerialize["paramTpls"] = o.ParamTpls
	}
	if o.Version != nil {
		toSerialize["version"] = o.Version
	}
	if o.TerminationPolicy != nil {
		toSerialize["terminationPolicy"] = o.TerminationPolicy
	}
	if o.Mode != nil {
		toSerialize["mode"] = o.Mode
	}
	if o.Components != nil {
		toSerialize["components"] = o.Components
	}
	if o.Extra != nil {
		toSerialize["extra"] = o.Extra
	}
	if o.InitOptions != nil {
		toSerialize["initOptions"] = o.InitOptions
	}
	if o.SingleZone != nil {
		toSerialize["singleZone"] = o.SingleZone
	}
	if o.AvailabilityZones != nil {
		toSerialize["availabilityZones"] = o.AvailabilityZones
	}
	if o.Backup != nil {
		toSerialize["backup"] = o.Backup
	}
	if o.NodeGroup.IsSet() {
		toSerialize["nodeGroup"] = o.NodeGroup.Get()
	}
	if o.DisplayName != nil {
		toSerialize["displayName"] = o.DisplayName
	}
	if o.Static != nil {
		toSerialize["static"] = o.Static
	}
	if o.NetworkMode != nil {
		toSerialize["networkMode"] = o.NetworkMode
	}
	if o.VipPoolName != nil {
		toSerialize["vipPoolName"] = o.VipPoolName
	}
	if o.ServiceRefs != nil {
		toSerialize["serviceRefs"] = o.ServiceRefs
	}
	if o.ObjectStorageConfig != nil {
		toSerialize["objectStorageConfig"] = o.ObjectStorageConfig
	}
	if o.MaintainceWindow != nil {
		toSerialize["maintainceWindow"] = o.MaintainceWindow
	}
	if o.SchedulingPolicy != nil {
		toSerialize["schedulingPolicy"] = o.SchedulingPolicy
	}
	if o.SchedulerName.IsSet() {
		toSerialize["schedulerName"] = o.SchedulerName.Get()
	}
	if o.ReservationResourceClass != nil {
		toSerialize["reservationResourceClass"] = o.ReservationResourceClass
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ClusterCreate) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		MetricsRetentionClass    *MetricsRetentionClass               `json:"metricsRetentionClass,omitempty"`
		ParentId                 common.NullableString                `json:"parentId,omitempty"`
		ClusterType              NullableClusterType                  `json:"clusterType,omitempty"`
		OrgName                  *string                              `json:"orgName,omitempty"`
		EnvironmentName          *string                              `json:"environmentName"`
		Project                  *string                              `json:"project,omitempty"`
		Name                     *string                              `json:"name"`
		Engine                   *string                              `json:"engine"`
		License                  *ClusterLicense                      `json:"license,omitempty"`
		ParamTpls                []ParamTplsItem                      `json:"paramTpls,omitempty"`
		Version                  *string                              `json:"version,omitempty"`
		TerminationPolicy        *ClusterTerminationPolicy            `json:"terminationPolicy,omitempty"`
		Mode                     *string                              `json:"mode,omitempty"`
		Components               []ComponentItemCreate                `json:"components,omitempty"`
		Extra                    map[string]interface{}               `json:"extra,omitempty"`
		InitOptions              []InitOptionItem                     `json:"initOptions,omitempty"`
		SingleZone               *bool                                `json:"singleZone,omitempty"`
		AvailabilityZones        []string                             `json:"availabilityZones,omitempty"`
		Backup                   *ClusterBackup                       `json:"backup,omitempty"`
		NodeGroup                common.NullableString                `json:"nodeGroup,omitempty"`
		DisplayName              *string                              `json:"displayName,omitempty"`
		Static                   *bool                                `json:"static,omitempty"`
		NetworkMode              *NetworkMode                         `json:"networkMode,omitempty"`
		VipPoolName              *string                              `json:"vipPoolName,omitempty"`
		ServiceRefs              []ServiceRef                         `json:"serviceRefs,omitempty"`
		ObjectStorageConfig      *ClusterObjectStorageConfig          `json:"objectStorageConfig,omitempty"`
		MaintainceWindow         *ClusterMaintainceWindow             `json:"maintainceWindow,omitempty"`
		SchedulingPolicy         *SchedulingPolicyType                `json:"schedulingPolicy,omitempty"`
		SchedulerName            common.NullableString                `json:"schedulerName,omitempty"`
		ReservationResourceClass *KoordinatorReservationResourceClass `json:"reservationResourceClass,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.EnvironmentName == nil {
		return fmt.Errorf("required field environmentName missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.Engine == nil {
		return fmt.Errorf("required field engine missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"metricsRetentionClass", "parentId", "clusterType", "orgName", "environmentName", "project", "name", "engine", "license", "paramTpls", "version", "terminationPolicy", "mode", "components", "extra", "initOptions", "singleZone", "availabilityZones", "backup", "nodeGroup", "displayName", "static", "networkMode", "vipPoolName", "serviceRefs", "objectStorageConfig", "maintainceWindow", "schedulingPolicy", "schedulerName", "reservationResourceClass"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.MetricsRetentionClass != nil && !all.MetricsRetentionClass.IsValid() {
		hasInvalidField = true
	} else {
		o.MetricsRetentionClass = all.MetricsRetentionClass
	}
	o.ParentId = all.ParentId
	if all.ClusterType.Get() != nil && !all.ClusterType.Get().IsValid() {
		hasInvalidField = true
	} else {
		o.ClusterType = all.ClusterType
	}
	o.OrgName = all.OrgName
	o.EnvironmentName = *all.EnvironmentName
	o.Project = all.Project
	o.Name = *all.Name
	o.Engine = *all.Engine
	if all.License != nil && all.License.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.License = all.License
	o.ParamTpls = all.ParamTpls
	o.Version = all.Version
	if all.TerminationPolicy != nil && !all.TerminationPolicy.IsValid() {
		hasInvalidField = true
	} else {
		o.TerminationPolicy = all.TerminationPolicy
	}
	o.Mode = all.Mode
	o.Components = all.Components
	o.Extra = all.Extra
	o.InitOptions = all.InitOptions
	o.SingleZone = all.SingleZone
	o.AvailabilityZones = all.AvailabilityZones
	if all.Backup != nil && all.Backup.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Backup = all.Backup
	o.NodeGroup = all.NodeGroup
	o.DisplayName = all.DisplayName
	o.Static = all.Static
	if all.NetworkMode != nil && !all.NetworkMode.IsValid() {
		hasInvalidField = true
	} else {
		o.NetworkMode = all.NetworkMode
	}
	o.VipPoolName = all.VipPoolName
	o.ServiceRefs = all.ServiceRefs
	if all.ObjectStorageConfig != nil && all.ObjectStorageConfig.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.ObjectStorageConfig = all.ObjectStorageConfig
	if all.MaintainceWindow != nil && all.MaintainceWindow.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.MaintainceWindow = all.MaintainceWindow
	if all.SchedulingPolicy != nil && !all.SchedulingPolicy.IsValid() {
		hasInvalidField = true
	} else {
		o.SchedulingPolicy = all.SchedulingPolicy
	}
	o.SchedulerName = all.SchedulerName
	if all.ReservationResourceClass != nil && !all.ReservationResourceClass.IsValid() {
		hasInvalidField = true
	} else {
		o.ReservationResourceClass = all.ReservationResourceClass
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
