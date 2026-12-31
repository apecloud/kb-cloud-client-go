// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type EngineOption struct {
	EngineName string `json:"engineName"`
	// engine maturity level
	MaturityLevel *string              `json:"maturityLevel,omitempty"`
	Title         string               `json:"title"`
	Status        *EngineOptionStatus  `json:"status,omitempty"`
	Description   LocalizedDescription `json:"description"`
	Versions      []string             `json:"versions,omitempty"`
	Components    []ComponentOption    `json:"components"`
	Scripts       *EngineScriptOptions `json:"scripts,omitempty"`
	Modes         []ModeOption         `json:"modes"`
	// The default mode name to be selected when creating a cluster.
	// This field is used by the frontend only.
	// The value should match one of the mode names defined in the modes array.
	//
	DefaultMode common.NullableString `json:"defaultMode,omitempty"`
	Account     *AccountOption        `json:"account,omitempty"`
	Database    *DatabaseOption       `json:"database,omitempty"`
	Dms         DmsOption             `json:"dms"`
	// If present, it must be set defaultMethod and fullMethod
	Backup       *BackupOption           `json:"backup,omitempty"`
	Bench        *BenchOption            `json:"bench,omitempty"`
	Endpoints    []EndpointOption        `json:"endpoints"`
	NetworkModes []NetworkModeOptionItem `json:"networkModes,omitempty"`
	Promote      []ComponentOpsOption    `json:"promote"`
	Stop         []ComponentOpsOption    `json:"stop"`
	Start        []ComponentOpsOption    `json:"start"`
	Restart      []ComponentOpsOption    `json:"restart"`
	Hscale       []ComponentOpsOption    `json:"hscale"`
	Vscale       []ComponentOpsOption    `json:"vscale"`
	// Whether to show credential key management in the engine settings menu.
	SupportsCredentialKeys *bool `json:"supportsCredentialKeys,omitempty"`
	// Whether the cluster chart consumes the platform license through the standard addon-license.existingSecret name/key values.
	NeedAddonlicense *bool                   `json:"needAddonlicense,omitempty"`
	License          *EngineOptionLicense    `json:"license,omitempty"`
	StorageExpansion []ComponentOpsOption    `json:"storageExpansion,omitempty"`
	RebuildInstance  []ComponentOpsOption    `json:"rebuildInstance,omitempty"`
	Upgrade          []ComponentOpsOption    `json:"upgrade,omitempty"`
	Metrics          *MetricsOption          `json:"metrics,omitempty"`
	Dashboards       []DashboardOption       `json:"dashboards"`
	Logs             []LogOption             `json:"logs"`
	Parameters       []ParameterOption       `json:"parameters"`
	DisasterRecovery *DisasterRecoveryOption `json:"disasterRecovery,omitempty"`
	Cdc              []CdcOption             `json:"cdc,omitempty"`
	DataReplication  *DataReplicationOption  `json:"dataReplication,omitempty"`
	Import           *ImportOption           `json:"import,omitempty"`
	// List of CPU architectures supported by this engine. If not set, all architectures are supported.
	//
	Architectures common.NullableList[string] `json:"architectures,omitempty"`
	// blueGreenDeploymentEngine is the engine of a blue-green deployment.
	BlueGreenDeployment *BlueGreenDeploymentEngineOption `json:"blueGreenDeployment,omitempty"`
	Tls                 *EngineTlsOption                 `json:"tls,omitempty"`
	// Transparent data encryption configuration.
	Tde []TdeOption `json:"tde,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewEngineOption instantiates a new EngineOption object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewEngineOption(engineName string, title string, description LocalizedDescription, components []ComponentOption, modes []ModeOption, dms DmsOption, endpoints []EndpointOption, promote []ComponentOpsOption, stop []ComponentOpsOption, start []ComponentOpsOption, restart []ComponentOpsOption, hscale []ComponentOpsOption, vscale []ComponentOpsOption, dashboards []DashboardOption, logs []LogOption, parameters []ParameterOption) *EngineOption {
	this := EngineOption{}
	this.EngineName = engineName
	this.Title = title
	var status EngineOptionStatus = EngineOptionStatusRelease
	this.Status = &status
	this.Description = description
	this.Components = components
	this.Modes = modes
	this.Dms = dms
	this.Endpoints = endpoints
	this.Promote = promote
	this.Stop = stop
	this.Start = start
	this.Restart = restart
	this.Hscale = hscale
	this.Vscale = vscale
	this.Dashboards = dashboards
	this.Logs = logs
	this.Parameters = parameters
	return &this
}

// NewEngineOptionWithDefaults instantiates a new EngineOption object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewEngineOptionWithDefaults() *EngineOption {
	this := EngineOption{}
	var status EngineOptionStatus = EngineOptionStatusRelease
	this.Status = &status
	return &this
}

// GetEngineName returns the EngineName field value.
func (o *EngineOption) GetEngineName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.EngineName
}

// GetEngineNameOk returns a tuple with the EngineName field value
// and a boolean to check if the value has been set.
func (o *EngineOption) GetEngineNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.EngineName, true
}

// SetEngineName sets field value.
func (o *EngineOption) SetEngineName(v string) {
	o.EngineName = v
}

// GetMaturityLevel returns the MaturityLevel field value if set, zero value otherwise.
func (o *EngineOption) GetMaturityLevel() string {
	if o == nil || o.MaturityLevel == nil {
		var ret string
		return ret
	}
	return *o.MaturityLevel
}

// GetMaturityLevelOk returns a tuple with the MaturityLevel field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EngineOption) GetMaturityLevelOk() (*string, bool) {
	if o == nil || o.MaturityLevel == nil {
		return nil, false
	}
	return o.MaturityLevel, true
}

// HasMaturityLevel returns a boolean if a field has been set.
func (o *EngineOption) HasMaturityLevel() bool {
	return o != nil && o.MaturityLevel != nil
}

// SetMaturityLevel gets a reference to the given string and assigns it to the MaturityLevel field.
func (o *EngineOption) SetMaturityLevel(v string) {
	o.MaturityLevel = &v
}

// GetTitle returns the Title field value.
func (o *EngineOption) GetTitle() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Title
}

// GetTitleOk returns a tuple with the Title field value
// and a boolean to check if the value has been set.
func (o *EngineOption) GetTitleOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Title, true
}

// SetTitle sets field value.
func (o *EngineOption) SetTitle(v string) {
	o.Title = v
}

// GetStatus returns the Status field value if set, zero value otherwise.
func (o *EngineOption) GetStatus() EngineOptionStatus {
	if o == nil || o.Status == nil {
		var ret EngineOptionStatus
		return ret
	}
	return *o.Status
}

// GetStatusOk returns a tuple with the Status field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EngineOption) GetStatusOk() (*EngineOptionStatus, bool) {
	if o == nil || o.Status == nil {
		return nil, false
	}
	return o.Status, true
}

// HasStatus returns a boolean if a field has been set.
func (o *EngineOption) HasStatus() bool {
	return o != nil && o.Status != nil
}

// SetStatus gets a reference to the given EngineOptionStatus and assigns it to the Status field.
func (o *EngineOption) SetStatus(v EngineOptionStatus) {
	o.Status = &v
}

// GetDescription returns the Description field value.
func (o *EngineOption) GetDescription() LocalizedDescription {
	if o == nil {
		var ret LocalizedDescription
		return ret
	}
	return o.Description
}

// GetDescriptionOk returns a tuple with the Description field value
// and a boolean to check if the value has been set.
func (o *EngineOption) GetDescriptionOk() (*LocalizedDescription, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Description, true
}

// SetDescription sets field value.
func (o *EngineOption) SetDescription(v LocalizedDescription) {
	o.Description = v
}

// GetVersions returns the Versions field value if set, zero value otherwise.
func (o *EngineOption) GetVersions() []string {
	if o == nil || o.Versions == nil {
		var ret []string
		return ret
	}
	return o.Versions
}

// GetVersionsOk returns a tuple with the Versions field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EngineOption) GetVersionsOk() (*[]string, bool) {
	if o == nil || o.Versions == nil {
		return nil, false
	}
	return &o.Versions, true
}

// HasVersions returns a boolean if a field has been set.
func (o *EngineOption) HasVersions() bool {
	return o != nil && o.Versions != nil
}

// SetVersions gets a reference to the given []string and assigns it to the Versions field.
func (o *EngineOption) SetVersions(v []string) {
	o.Versions = v
}

// GetComponents returns the Components field value.
func (o *EngineOption) GetComponents() []ComponentOption {
	if o == nil {
		var ret []ComponentOption
		return ret
	}
	return o.Components
}

// GetComponentsOk returns a tuple with the Components field value
// and a boolean to check if the value has been set.
func (o *EngineOption) GetComponentsOk() (*[]ComponentOption, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Components, true
}

// SetComponents sets field value.
func (o *EngineOption) SetComponents(v []ComponentOption) {
	o.Components = v
}

// GetScripts returns the Scripts field value if set, zero value otherwise.
func (o *EngineOption) GetScripts() EngineScriptOptions {
	if o == nil || o.Scripts == nil {
		var ret EngineScriptOptions
		return ret
	}
	return *o.Scripts
}

// GetScriptsOk returns a tuple with the Scripts field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EngineOption) GetScriptsOk() (*EngineScriptOptions, bool) {
	if o == nil || o.Scripts == nil {
		return nil, false
	}
	return o.Scripts, true
}

// HasScripts returns a boolean if a field has been set.
func (o *EngineOption) HasScripts() bool {
	return o != nil && o.Scripts != nil
}

// SetScripts gets a reference to the given EngineScriptOptions and assigns it to the Scripts field.
func (o *EngineOption) SetScripts(v EngineScriptOptions) {
	o.Scripts = &v
}

// GetModes returns the Modes field value.
func (o *EngineOption) GetModes() []ModeOption {
	if o == nil {
		var ret []ModeOption
		return ret
	}
	return o.Modes
}

// GetModesOk returns a tuple with the Modes field value
// and a boolean to check if the value has been set.
func (o *EngineOption) GetModesOk() (*[]ModeOption, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Modes, true
}

// SetModes sets field value.
func (o *EngineOption) SetModes(v []ModeOption) {
	o.Modes = v
}

// GetDefaultMode returns the DefaultMode field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *EngineOption) GetDefaultMode() string {
	if o == nil || o.DefaultMode.Get() == nil {
		var ret string
		return ret
	}
	return *o.DefaultMode.Get()
}

// GetDefaultModeOk returns a tuple with the DefaultMode field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *EngineOption) GetDefaultModeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.DefaultMode.Get(), o.DefaultMode.IsSet()
}

// HasDefaultMode returns a boolean if a field has been set.
func (o *EngineOption) HasDefaultMode() bool {
	return o != nil && o.DefaultMode.IsSet()
}

// SetDefaultMode gets a reference to the given common.NullableString and assigns it to the DefaultMode field.
func (o *EngineOption) SetDefaultMode(v string) {
	o.DefaultMode.Set(&v)
}

// SetDefaultModeNil sets the value for DefaultMode to be an explicit nil.
func (o *EngineOption) SetDefaultModeNil() {
	o.DefaultMode.Set(nil)
}

// UnsetDefaultMode ensures that no value is present for DefaultMode, not even an explicit nil.
func (o *EngineOption) UnsetDefaultMode() {
	o.DefaultMode.Unset()
}

// GetAccount returns the Account field value if set, zero value otherwise.
func (o *EngineOption) GetAccount() AccountOption {
	if o == nil || o.Account == nil {
		var ret AccountOption
		return ret
	}
	return *o.Account
}

// GetAccountOk returns a tuple with the Account field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EngineOption) GetAccountOk() (*AccountOption, bool) {
	if o == nil || o.Account == nil {
		return nil, false
	}
	return o.Account, true
}

// HasAccount returns a boolean if a field has been set.
func (o *EngineOption) HasAccount() bool {
	return o != nil && o.Account != nil
}

// SetAccount gets a reference to the given AccountOption and assigns it to the Account field.
func (o *EngineOption) SetAccount(v AccountOption) {
	o.Account = &v
}

// GetDatabase returns the Database field value if set, zero value otherwise.
func (o *EngineOption) GetDatabase() DatabaseOption {
	if o == nil || o.Database == nil {
		var ret DatabaseOption
		return ret
	}
	return *o.Database
}

// GetDatabaseOk returns a tuple with the Database field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EngineOption) GetDatabaseOk() (*DatabaseOption, bool) {
	if o == nil || o.Database == nil {
		return nil, false
	}
	return o.Database, true
}

// HasDatabase returns a boolean if a field has been set.
func (o *EngineOption) HasDatabase() bool {
	return o != nil && o.Database != nil
}

// SetDatabase gets a reference to the given DatabaseOption and assigns it to the Database field.
func (o *EngineOption) SetDatabase(v DatabaseOption) {
	o.Database = &v
}

// GetDms returns the Dms field value.
func (o *EngineOption) GetDms() DmsOption {
	if o == nil {
		var ret DmsOption
		return ret
	}
	return o.Dms
}

// GetDmsOk returns a tuple with the Dms field value
// and a boolean to check if the value has been set.
func (o *EngineOption) GetDmsOk() (*DmsOption, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Dms, true
}

// SetDms sets field value.
func (o *EngineOption) SetDms(v DmsOption) {
	o.Dms = v
}

// GetBackup returns the Backup field value if set, zero value otherwise.
func (o *EngineOption) GetBackup() BackupOption {
	if o == nil || o.Backup == nil {
		var ret BackupOption
		return ret
	}
	return *o.Backup
}

// GetBackupOk returns a tuple with the Backup field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EngineOption) GetBackupOk() (*BackupOption, bool) {
	if o == nil || o.Backup == nil {
		return nil, false
	}
	return o.Backup, true
}

// HasBackup returns a boolean if a field has been set.
func (o *EngineOption) HasBackup() bool {
	return o != nil && o.Backup != nil
}

// SetBackup gets a reference to the given BackupOption and assigns it to the Backup field.
func (o *EngineOption) SetBackup(v BackupOption) {
	o.Backup = &v
}

// GetBench returns the Bench field value if set, zero value otherwise.
func (o *EngineOption) GetBench() BenchOption {
	if o == nil || o.Bench == nil {
		var ret BenchOption
		return ret
	}
	return *o.Bench
}

// GetBenchOk returns a tuple with the Bench field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EngineOption) GetBenchOk() (*BenchOption, bool) {
	if o == nil || o.Bench == nil {
		return nil, false
	}
	return o.Bench, true
}

// HasBench returns a boolean if a field has been set.
func (o *EngineOption) HasBench() bool {
	return o != nil && o.Bench != nil
}

// SetBench gets a reference to the given BenchOption and assigns it to the Bench field.
func (o *EngineOption) SetBench(v BenchOption) {
	o.Bench = &v
}

// GetEndpoints returns the Endpoints field value.
func (o *EngineOption) GetEndpoints() []EndpointOption {
	if o == nil {
		var ret []EndpointOption
		return ret
	}
	return o.Endpoints
}

// GetEndpointsOk returns a tuple with the Endpoints field value
// and a boolean to check if the value has been set.
func (o *EngineOption) GetEndpointsOk() (*[]EndpointOption, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Endpoints, true
}

// SetEndpoints sets field value.
func (o *EngineOption) SetEndpoints(v []EndpointOption) {
	o.Endpoints = v
}

// GetNetworkModes returns the NetworkModes field value if set, zero value otherwise.
func (o *EngineOption) GetNetworkModes() []NetworkModeOptionItem {
	if o == nil || o.NetworkModes == nil {
		var ret []NetworkModeOptionItem
		return ret
	}
	return o.NetworkModes
}

// GetNetworkModesOk returns a tuple with the NetworkModes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EngineOption) GetNetworkModesOk() (*[]NetworkModeOptionItem, bool) {
	if o == nil || o.NetworkModes == nil {
		return nil, false
	}
	return &o.NetworkModes, true
}

// HasNetworkModes returns a boolean if a field has been set.
func (o *EngineOption) HasNetworkModes() bool {
	return o != nil && o.NetworkModes != nil
}

// SetNetworkModes gets a reference to the given []NetworkModeOptionItem and assigns it to the NetworkModes field.
func (o *EngineOption) SetNetworkModes(v []NetworkModeOptionItem) {
	o.NetworkModes = v
}

// GetPromote returns the Promote field value.
func (o *EngineOption) GetPromote() []ComponentOpsOption {
	if o == nil {
		var ret []ComponentOpsOption
		return ret
	}
	return o.Promote
}

// GetPromoteOk returns a tuple with the Promote field value
// and a boolean to check if the value has been set.
func (o *EngineOption) GetPromoteOk() (*[]ComponentOpsOption, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Promote, true
}

// SetPromote sets field value.
func (o *EngineOption) SetPromote(v []ComponentOpsOption) {
	o.Promote = v
}

// GetStop returns the Stop field value.
func (o *EngineOption) GetStop() []ComponentOpsOption {
	if o == nil {
		var ret []ComponentOpsOption
		return ret
	}
	return o.Stop
}

// GetStopOk returns a tuple with the Stop field value
// and a boolean to check if the value has been set.
func (o *EngineOption) GetStopOk() (*[]ComponentOpsOption, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Stop, true
}

// SetStop sets field value.
func (o *EngineOption) SetStop(v []ComponentOpsOption) {
	o.Stop = v
}

// GetStart returns the Start field value.
func (o *EngineOption) GetStart() []ComponentOpsOption {
	if o == nil {
		var ret []ComponentOpsOption
		return ret
	}
	return o.Start
}

// GetStartOk returns a tuple with the Start field value
// and a boolean to check if the value has been set.
func (o *EngineOption) GetStartOk() (*[]ComponentOpsOption, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Start, true
}

// SetStart sets field value.
func (o *EngineOption) SetStart(v []ComponentOpsOption) {
	o.Start = v
}

// GetRestart returns the Restart field value.
func (o *EngineOption) GetRestart() []ComponentOpsOption {
	if o == nil {
		var ret []ComponentOpsOption
		return ret
	}
	return o.Restart
}

// GetRestartOk returns a tuple with the Restart field value
// and a boolean to check if the value has been set.
func (o *EngineOption) GetRestartOk() (*[]ComponentOpsOption, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Restart, true
}

// SetRestart sets field value.
func (o *EngineOption) SetRestart(v []ComponentOpsOption) {
	o.Restart = v
}

// GetHscale returns the Hscale field value.
func (o *EngineOption) GetHscale() []ComponentOpsOption {
	if o == nil {
		var ret []ComponentOpsOption
		return ret
	}
	return o.Hscale
}

// GetHscaleOk returns a tuple with the Hscale field value
// and a boolean to check if the value has been set.
func (o *EngineOption) GetHscaleOk() (*[]ComponentOpsOption, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Hscale, true
}

// SetHscale sets field value.
func (o *EngineOption) SetHscale(v []ComponentOpsOption) {
	o.Hscale = v
}

// GetVscale returns the Vscale field value.
func (o *EngineOption) GetVscale() []ComponentOpsOption {
	if o == nil {
		var ret []ComponentOpsOption
		return ret
	}
	return o.Vscale
}

// GetVscaleOk returns a tuple with the Vscale field value
// and a boolean to check if the value has been set.
func (o *EngineOption) GetVscaleOk() (*[]ComponentOpsOption, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Vscale, true
}

// SetVscale sets field value.
func (o *EngineOption) SetVscale(v []ComponentOpsOption) {
	o.Vscale = v
}

// GetSupportsCredentialKeys returns the SupportsCredentialKeys field value if set, zero value otherwise.
func (o *EngineOption) GetSupportsCredentialKeys() bool {
	if o == nil || o.SupportsCredentialKeys == nil {
		var ret bool
		return ret
	}
	return *o.SupportsCredentialKeys
}

// GetSupportsCredentialKeysOk returns a tuple with the SupportsCredentialKeys field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EngineOption) GetSupportsCredentialKeysOk() (*bool, bool) {
	if o == nil || o.SupportsCredentialKeys == nil {
		return nil, false
	}
	return o.SupportsCredentialKeys, true
}

// HasSupportsCredentialKeys returns a boolean if a field has been set.
func (o *EngineOption) HasSupportsCredentialKeys() bool {
	return o != nil && o.SupportsCredentialKeys != nil
}

// SetSupportsCredentialKeys gets a reference to the given bool and assigns it to the SupportsCredentialKeys field.
func (o *EngineOption) SetSupportsCredentialKeys(v bool) {
	o.SupportsCredentialKeys = &v
}

// GetNeedAddonlicense returns the NeedAddonlicense field value if set, zero value otherwise.
func (o *EngineOption) GetNeedAddonlicense() bool {
	if o == nil || o.NeedAddonlicense == nil {
		var ret bool
		return ret
	}
	return *o.NeedAddonlicense
}

// GetNeedAddonlicenseOk returns a tuple with the NeedAddonlicense field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EngineOption) GetNeedAddonlicenseOk() (*bool, bool) {
	if o == nil || o.NeedAddonlicense == nil {
		return nil, false
	}
	return o.NeedAddonlicense, true
}

// HasNeedAddonlicense returns a boolean if a field has been set.
func (o *EngineOption) HasNeedAddonlicense() bool {
	return o != nil && o.NeedAddonlicense != nil
}

// SetNeedAddonlicense gets a reference to the given bool and assigns it to the NeedAddonlicense field.
func (o *EngineOption) SetNeedAddonlicense(v bool) {
	o.NeedAddonlicense = &v
}

// GetLicense returns the License field value if set, zero value otherwise.
func (o *EngineOption) GetLicense() EngineOptionLicense {
	if o == nil || o.License == nil {
		var ret EngineOptionLicense
		return ret
	}
	return *o.License
}

// GetLicenseOk returns a tuple with the License field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EngineOption) GetLicenseOk() (*EngineOptionLicense, bool) {
	if o == nil || o.License == nil {
		return nil, false
	}
	return o.License, true
}

// HasLicense returns a boolean if a field has been set.
func (o *EngineOption) HasLicense() bool {
	return o != nil && o.License != nil
}

// SetLicense gets a reference to the given EngineOptionLicense and assigns it to the License field.
func (o *EngineOption) SetLicense(v EngineOptionLicense) {
	o.License = &v
}

// GetStorageExpansion returns the StorageExpansion field value if set, zero value otherwise.
func (o *EngineOption) GetStorageExpansion() []ComponentOpsOption {
	if o == nil || o.StorageExpansion == nil {
		var ret []ComponentOpsOption
		return ret
	}
	return o.StorageExpansion
}

// GetStorageExpansionOk returns a tuple with the StorageExpansion field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EngineOption) GetStorageExpansionOk() (*[]ComponentOpsOption, bool) {
	if o == nil || o.StorageExpansion == nil {
		return nil, false
	}
	return &o.StorageExpansion, true
}

// HasStorageExpansion returns a boolean if a field has been set.
func (o *EngineOption) HasStorageExpansion() bool {
	return o != nil && o.StorageExpansion != nil
}

// SetStorageExpansion gets a reference to the given []ComponentOpsOption and assigns it to the StorageExpansion field.
func (o *EngineOption) SetStorageExpansion(v []ComponentOpsOption) {
	o.StorageExpansion = v
}

// GetRebuildInstance returns the RebuildInstance field value if set, zero value otherwise.
func (o *EngineOption) GetRebuildInstance() []ComponentOpsOption {
	if o == nil || o.RebuildInstance == nil {
		var ret []ComponentOpsOption
		return ret
	}
	return o.RebuildInstance
}

// GetRebuildInstanceOk returns a tuple with the RebuildInstance field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EngineOption) GetRebuildInstanceOk() (*[]ComponentOpsOption, bool) {
	if o == nil || o.RebuildInstance == nil {
		return nil, false
	}
	return &o.RebuildInstance, true
}

// HasRebuildInstance returns a boolean if a field has been set.
func (o *EngineOption) HasRebuildInstance() bool {
	return o != nil && o.RebuildInstance != nil
}

// SetRebuildInstance gets a reference to the given []ComponentOpsOption and assigns it to the RebuildInstance field.
func (o *EngineOption) SetRebuildInstance(v []ComponentOpsOption) {
	o.RebuildInstance = v
}

// GetUpgrade returns the Upgrade field value if set, zero value otherwise.
func (o *EngineOption) GetUpgrade() []ComponentOpsOption {
	if o == nil || o.Upgrade == nil {
		var ret []ComponentOpsOption
		return ret
	}
	return o.Upgrade
}

// GetUpgradeOk returns a tuple with the Upgrade field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EngineOption) GetUpgradeOk() (*[]ComponentOpsOption, bool) {
	if o == nil || o.Upgrade == nil {
		return nil, false
	}
	return &o.Upgrade, true
}

// HasUpgrade returns a boolean if a field has been set.
func (o *EngineOption) HasUpgrade() bool {
	return o != nil && o.Upgrade != nil
}

// SetUpgrade gets a reference to the given []ComponentOpsOption and assigns it to the Upgrade field.
func (o *EngineOption) SetUpgrade(v []ComponentOpsOption) {
	o.Upgrade = v
}

// GetMetrics returns the Metrics field value if set, zero value otherwise.
func (o *EngineOption) GetMetrics() MetricsOption {
	if o == nil || o.Metrics == nil {
		var ret MetricsOption
		return ret
	}
	return *o.Metrics
}

// GetMetricsOk returns a tuple with the Metrics field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EngineOption) GetMetricsOk() (*MetricsOption, bool) {
	if o == nil || o.Metrics == nil {
		return nil, false
	}
	return o.Metrics, true
}

// HasMetrics returns a boolean if a field has been set.
func (o *EngineOption) HasMetrics() bool {
	return o != nil && o.Metrics != nil
}

// SetMetrics gets a reference to the given MetricsOption and assigns it to the Metrics field.
func (o *EngineOption) SetMetrics(v MetricsOption) {
	o.Metrics = &v
}

// GetDashboards returns the Dashboards field value.
func (o *EngineOption) GetDashboards() []DashboardOption {
	if o == nil {
		var ret []DashboardOption
		return ret
	}
	return o.Dashboards
}

// GetDashboardsOk returns a tuple with the Dashboards field value
// and a boolean to check if the value has been set.
func (o *EngineOption) GetDashboardsOk() (*[]DashboardOption, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Dashboards, true
}

// SetDashboards sets field value.
func (o *EngineOption) SetDashboards(v []DashboardOption) {
	o.Dashboards = v
}

// GetLogs returns the Logs field value.
func (o *EngineOption) GetLogs() []LogOption {
	if o == nil {
		var ret []LogOption
		return ret
	}
	return o.Logs
}

// GetLogsOk returns a tuple with the Logs field value
// and a boolean to check if the value has been set.
func (o *EngineOption) GetLogsOk() (*[]LogOption, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Logs, true
}

// SetLogs sets field value.
func (o *EngineOption) SetLogs(v []LogOption) {
	o.Logs = v
}

// GetParameters returns the Parameters field value.
func (o *EngineOption) GetParameters() []ParameterOption {
	if o == nil {
		var ret []ParameterOption
		return ret
	}
	return o.Parameters
}

// GetParametersOk returns a tuple with the Parameters field value
// and a boolean to check if the value has been set.
func (o *EngineOption) GetParametersOk() (*[]ParameterOption, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Parameters, true
}

// SetParameters sets field value.
func (o *EngineOption) SetParameters(v []ParameterOption) {
	o.Parameters = v
}

// GetDisasterRecovery returns the DisasterRecovery field value if set, zero value otherwise.
func (o *EngineOption) GetDisasterRecovery() DisasterRecoveryOption {
	if o == nil || o.DisasterRecovery == nil {
		var ret DisasterRecoveryOption
		return ret
	}
	return *o.DisasterRecovery
}

// GetDisasterRecoveryOk returns a tuple with the DisasterRecovery field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EngineOption) GetDisasterRecoveryOk() (*DisasterRecoveryOption, bool) {
	if o == nil || o.DisasterRecovery == nil {
		return nil, false
	}
	return o.DisasterRecovery, true
}

// HasDisasterRecovery returns a boolean if a field has been set.
func (o *EngineOption) HasDisasterRecovery() bool {
	return o != nil && o.DisasterRecovery != nil
}

// SetDisasterRecovery gets a reference to the given DisasterRecoveryOption and assigns it to the DisasterRecovery field.
func (o *EngineOption) SetDisasterRecovery(v DisasterRecoveryOption) {
	o.DisasterRecovery = &v
}

// GetCdc returns the Cdc field value if set, zero value otherwise.
func (o *EngineOption) GetCdc() []CdcOption {
	if o == nil || o.Cdc == nil {
		var ret []CdcOption
		return ret
	}
	return o.Cdc
}

// GetCdcOk returns a tuple with the Cdc field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EngineOption) GetCdcOk() (*[]CdcOption, bool) {
	if o == nil || o.Cdc == nil {
		return nil, false
	}
	return &o.Cdc, true
}

// HasCdc returns a boolean if a field has been set.
func (o *EngineOption) HasCdc() bool {
	return o != nil && o.Cdc != nil
}

// SetCdc gets a reference to the given []CdcOption and assigns it to the Cdc field.
func (o *EngineOption) SetCdc(v []CdcOption) {
	o.Cdc = v
}

// GetDataReplication returns the DataReplication field value if set, zero value otherwise.
func (o *EngineOption) GetDataReplication() DataReplicationOption {
	if o == nil || o.DataReplication == nil {
		var ret DataReplicationOption
		return ret
	}
	return *o.DataReplication
}

// GetDataReplicationOk returns a tuple with the DataReplication field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EngineOption) GetDataReplicationOk() (*DataReplicationOption, bool) {
	if o == nil || o.DataReplication == nil {
		return nil, false
	}
	return o.DataReplication, true
}

// HasDataReplication returns a boolean if a field has been set.
func (o *EngineOption) HasDataReplication() bool {
	return o != nil && o.DataReplication != nil
}

// SetDataReplication gets a reference to the given DataReplicationOption and assigns it to the DataReplication field.
func (o *EngineOption) SetDataReplication(v DataReplicationOption) {
	o.DataReplication = &v
}

// GetImport returns the Import field value if set, zero value otherwise.
func (o *EngineOption) GetImport() ImportOption {
	if o == nil || o.Import == nil {
		var ret ImportOption
		return ret
	}
	return *o.Import
}

// GetImportOk returns a tuple with the Import field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EngineOption) GetImportOk() (*ImportOption, bool) {
	if o == nil || o.Import == nil {
		return nil, false
	}
	return o.Import, true
}

// HasImport returns a boolean if a field has been set.
func (o *EngineOption) HasImport() bool {
	return o != nil && o.Import != nil
}

// SetImport gets a reference to the given ImportOption and assigns it to the Import field.
func (o *EngineOption) SetImport(v ImportOption) {
	o.Import = &v
}

// GetArchitectures returns the Architectures field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *EngineOption) GetArchitectures() []string {
	if o == nil || o.Architectures.Get() == nil {
		var ret []string
		return ret
	}
	return *o.Architectures.Get()
}

// GetArchitecturesOk returns a tuple with the Architectures field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *EngineOption) GetArchitecturesOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Architectures.Get(), o.Architectures.IsSet()
}

// HasArchitectures returns a boolean if a field has been set.
func (o *EngineOption) HasArchitectures() bool {
	return o != nil && o.Architectures.IsSet()
}

// SetArchitectures gets a reference to the given common.NullableList[string] and assigns it to the Architectures field.
func (o *EngineOption) SetArchitectures(v []string) {
	o.Architectures.Set(&v)
}

// SetArchitecturesNil sets the value for Architectures to be an explicit nil.
func (o *EngineOption) SetArchitecturesNil() {
	o.Architectures.Set(nil)
}

// UnsetArchitectures ensures that no value is present for Architectures, not even an explicit nil.
func (o *EngineOption) UnsetArchitectures() {
	o.Architectures.Unset()
}

// GetBlueGreenDeployment returns the BlueGreenDeployment field value if set, zero value otherwise.
func (o *EngineOption) GetBlueGreenDeployment() BlueGreenDeploymentEngineOption {
	if o == nil || o.BlueGreenDeployment == nil {
		var ret BlueGreenDeploymentEngineOption
		return ret
	}
	return *o.BlueGreenDeployment
}

// GetBlueGreenDeploymentOk returns a tuple with the BlueGreenDeployment field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EngineOption) GetBlueGreenDeploymentOk() (*BlueGreenDeploymentEngineOption, bool) {
	if o == nil || o.BlueGreenDeployment == nil {
		return nil, false
	}
	return o.BlueGreenDeployment, true
}

// HasBlueGreenDeployment returns a boolean if a field has been set.
func (o *EngineOption) HasBlueGreenDeployment() bool {
	return o != nil && o.BlueGreenDeployment != nil
}

// SetBlueGreenDeployment gets a reference to the given BlueGreenDeploymentEngineOption and assigns it to the BlueGreenDeployment field.
func (o *EngineOption) SetBlueGreenDeployment(v BlueGreenDeploymentEngineOption) {
	o.BlueGreenDeployment = &v
}

// GetTls returns the Tls field value if set, zero value otherwise.
func (o *EngineOption) GetTls() EngineTlsOption {
	if o == nil || o.Tls == nil {
		var ret EngineTlsOption
		return ret
	}
	return *o.Tls
}

// GetTlsOk returns a tuple with the Tls field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EngineOption) GetTlsOk() (*EngineTlsOption, bool) {
	if o == nil || o.Tls == nil {
		return nil, false
	}
	return o.Tls, true
}

// HasTls returns a boolean if a field has been set.
func (o *EngineOption) HasTls() bool {
	return o != nil && o.Tls != nil
}

// SetTls gets a reference to the given EngineTlsOption and assigns it to the Tls field.
func (o *EngineOption) SetTls(v EngineTlsOption) {
	o.Tls = &v
}

// GetTde returns the Tde field value if set, zero value otherwise.
func (o *EngineOption) GetTde() []TdeOption {
	if o == nil || o.Tde == nil {
		var ret []TdeOption
		return ret
	}
	return o.Tde
}

// GetTdeOk returns a tuple with the Tde field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EngineOption) GetTdeOk() (*[]TdeOption, bool) {
	if o == nil || o.Tde == nil {
		return nil, false
	}
	return &o.Tde, true
}

// HasTde returns a boolean if a field has been set.
func (o *EngineOption) HasTde() bool {
	return o != nil && o.Tde != nil
}

// SetTde gets a reference to the given []TdeOption and assigns it to the Tde field.
func (o *EngineOption) SetTde(v []TdeOption) {
	o.Tde = v
}

// MarshalJSON serializes the struct using spec logic.
func (o EngineOption) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["engineName"] = o.EngineName
	if o.MaturityLevel != nil {
		toSerialize["maturityLevel"] = o.MaturityLevel
	}
	toSerialize["title"] = o.Title
	if o.Status != nil {
		toSerialize["status"] = o.Status
	}
	toSerialize["description"] = o.Description
	if o.Versions != nil {
		toSerialize["versions"] = o.Versions
	}
	toSerialize["components"] = o.Components
	if o.Scripts != nil {
		toSerialize["scripts"] = o.Scripts
	}
	toSerialize["modes"] = o.Modes
	if o.DefaultMode.IsSet() {
		toSerialize["defaultMode"] = o.DefaultMode.Get()
	}
	if o.Account != nil {
		toSerialize["account"] = o.Account
	}
	if o.Database != nil {
		toSerialize["database"] = o.Database
	}
	toSerialize["dms"] = o.Dms
	if o.Backup != nil {
		toSerialize["backup"] = o.Backup
	}
	if o.Bench != nil {
		toSerialize["bench"] = o.Bench
	}
	toSerialize["endpoints"] = o.Endpoints
	if o.NetworkModes != nil {
		toSerialize["networkModes"] = o.NetworkModes
	}
	toSerialize["promote"] = o.Promote
	toSerialize["stop"] = o.Stop
	toSerialize["start"] = o.Start
	toSerialize["restart"] = o.Restart
	toSerialize["hscale"] = o.Hscale
	toSerialize["vscale"] = o.Vscale
	if o.SupportsCredentialKeys != nil {
		toSerialize["supportsCredentialKeys"] = o.SupportsCredentialKeys
	}
	if o.NeedAddonlicense != nil {
		toSerialize["needAddonlicense"] = o.NeedAddonlicense
	}
	if o.License != nil {
		toSerialize["license"] = o.License
	}
	if o.StorageExpansion != nil {
		toSerialize["storageExpansion"] = o.StorageExpansion
	}
	if o.RebuildInstance != nil {
		toSerialize["rebuildInstance"] = o.RebuildInstance
	}
	if o.Upgrade != nil {
		toSerialize["upgrade"] = o.Upgrade
	}
	if o.Metrics != nil {
		toSerialize["metrics"] = o.Metrics
	}
	toSerialize["dashboards"] = o.Dashboards
	toSerialize["logs"] = o.Logs
	toSerialize["parameters"] = o.Parameters
	if o.DisasterRecovery != nil {
		toSerialize["disasterRecovery"] = o.DisasterRecovery
	}
	if o.Cdc != nil {
		toSerialize["cdc"] = o.Cdc
	}
	if o.DataReplication != nil {
		toSerialize["dataReplication"] = o.DataReplication
	}
	if o.Import != nil {
		toSerialize["import"] = o.Import
	}
	if o.Architectures.IsSet() {
		toSerialize["architectures"] = o.Architectures.Get()
	}
	if o.BlueGreenDeployment != nil {
		toSerialize["blueGreenDeployment"] = o.BlueGreenDeployment
	}
	if o.Tls != nil {
		toSerialize["tls"] = o.Tls
	}
	if o.Tde != nil {
		toSerialize["tde"] = o.Tde
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *EngineOption) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		EngineName             *string                          `json:"engineName"`
		MaturityLevel          *string                          `json:"maturityLevel,omitempty"`
		Title                  *string                          `json:"title"`
		Status                 *EngineOptionStatus              `json:"status,omitempty"`
		Description            *LocalizedDescription            `json:"description"`
		Versions               []string                         `json:"versions,omitempty"`
		Components             *[]ComponentOption               `json:"components"`
		Scripts                *EngineScriptOptions             `json:"scripts,omitempty"`
		Modes                  *[]ModeOption                    `json:"modes"`
		DefaultMode            common.NullableString            `json:"defaultMode,omitempty"`
		Account                *AccountOption                   `json:"account,omitempty"`
		Database               *DatabaseOption                  `json:"database,omitempty"`
		Dms                    *DmsOption                       `json:"dms"`
		Backup                 *BackupOption                    `json:"backup,omitempty"`
		Bench                  *BenchOption                     `json:"bench,omitempty"`
		Endpoints              *[]EndpointOption                `json:"endpoints"`
		NetworkModes           []NetworkModeOptionItem          `json:"networkModes,omitempty"`
		Promote                *[]ComponentOpsOption            `json:"promote"`
		Stop                   *[]ComponentOpsOption            `json:"stop"`
		Start                  *[]ComponentOpsOption            `json:"start"`
		Restart                *[]ComponentOpsOption            `json:"restart"`
		Hscale                 *[]ComponentOpsOption            `json:"hscale"`
		Vscale                 *[]ComponentOpsOption            `json:"vscale"`
		SupportsCredentialKeys *bool                            `json:"supportsCredentialKeys,omitempty"`
		NeedAddonlicense       *bool                            `json:"needAddonlicense,omitempty"`
		License                *EngineOptionLicense             `json:"license,omitempty"`
		StorageExpansion       []ComponentOpsOption             `json:"storageExpansion,omitempty"`
		RebuildInstance        []ComponentOpsOption             `json:"rebuildInstance,omitempty"`
		Upgrade                []ComponentOpsOption             `json:"upgrade,omitempty"`
		Metrics                *MetricsOption                   `json:"metrics,omitempty"`
		Dashboards             *[]DashboardOption               `json:"dashboards"`
		Logs                   *[]LogOption                     `json:"logs"`
		Parameters             *[]ParameterOption               `json:"parameters"`
		DisasterRecovery       *DisasterRecoveryOption          `json:"disasterRecovery,omitempty"`
		Cdc                    []CdcOption                      `json:"cdc,omitempty"`
		DataReplication        *DataReplicationOption           `json:"dataReplication,omitempty"`
		Import                 *ImportOption                    `json:"import,omitempty"`
		Architectures          common.NullableList[string]      `json:"architectures,omitempty"`
		BlueGreenDeployment    *BlueGreenDeploymentEngineOption `json:"blueGreenDeployment,omitempty"`
		Tls                    *EngineTlsOption                 `json:"tls,omitempty"`
		Tde                    []TdeOption                      `json:"tde,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.EngineName == nil {
		return fmt.Errorf("required field engineName missing")
	}
	if all.Title == nil {
		return fmt.Errorf("required field title missing")
	}
	if all.Description == nil {
		return fmt.Errorf("required field description missing")
	}
	if all.Components == nil {
		return fmt.Errorf("required field components missing")
	}
	if all.Modes == nil {
		return fmt.Errorf("required field modes missing")
	}
	if all.Dms == nil {
		return fmt.Errorf("required field dms missing")
	}
	if all.Endpoints == nil {
		return fmt.Errorf("required field endpoints missing")
	}
	if all.Promote == nil {
		return fmt.Errorf("required field promote missing")
	}
	if all.Stop == nil {
		return fmt.Errorf("required field stop missing")
	}
	if all.Start == nil {
		return fmt.Errorf("required field start missing")
	}
	if all.Restart == nil {
		return fmt.Errorf("required field restart missing")
	}
	if all.Hscale == nil {
		return fmt.Errorf("required field hscale missing")
	}
	if all.Vscale == nil {
		return fmt.Errorf("required field vscale missing")
	}
	if all.Dashboards == nil {
		return fmt.Errorf("required field dashboards missing")
	}
	if all.Logs == nil {
		return fmt.Errorf("required field logs missing")
	}
	if all.Parameters == nil {
		return fmt.Errorf("required field parameters missing")
	}

	hasInvalidField := false
	o.EngineName = *all.EngineName
	o.MaturityLevel = all.MaturityLevel
	o.Title = *all.Title
	if all.Status != nil && !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = all.Status
	}
	if all.Description.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Description = *all.Description
	o.Versions = all.Versions
	o.Components = *all.Components
	if all.Scripts != nil && all.Scripts.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Scripts = all.Scripts
	o.Modes = *all.Modes
	o.DefaultMode = all.DefaultMode
	if all.Account != nil && all.Account.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Account = all.Account
	if all.Database != nil && all.Database.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Database = all.Database
	if all.Dms.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Dms = *all.Dms
	if all.Backup != nil && all.Backup.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Backup = all.Backup
	if all.Bench != nil && all.Bench.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Bench = all.Bench
	o.Endpoints = *all.Endpoints
	o.NetworkModes = all.NetworkModes
	o.Promote = *all.Promote
	o.Stop = *all.Stop
	o.Start = *all.Start
	o.Restart = *all.Restart
	o.Hscale = *all.Hscale
	o.Vscale = *all.Vscale
	o.SupportsCredentialKeys = all.SupportsCredentialKeys
	o.NeedAddonlicense = all.NeedAddonlicense
	if all.License != nil && all.License.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.License = all.License
	o.StorageExpansion = all.StorageExpansion
	o.RebuildInstance = all.RebuildInstance
	o.Upgrade = all.Upgrade
	if all.Metrics != nil && all.Metrics.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Metrics = all.Metrics
	o.Dashboards = *all.Dashboards
	o.Logs = *all.Logs
	o.Parameters = *all.Parameters
	if all.DisasterRecovery != nil && all.DisasterRecovery.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.DisasterRecovery = all.DisasterRecovery
	o.Cdc = all.Cdc
	if all.DataReplication != nil && all.DataReplication.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.DataReplication = all.DataReplication
	if all.Import != nil && all.Import.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Import = all.Import
	o.Architectures = all.Architectures
	if all.BlueGreenDeployment != nil && all.BlueGreenDeployment.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.BlueGreenDeployment = all.BlueGreenDeployment
	if all.Tls != nil && all.Tls.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Tls = all.Tls
	o.Tde = all.Tde

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
