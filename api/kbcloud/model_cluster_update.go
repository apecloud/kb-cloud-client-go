// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// ClusterUpdate ClusterUpdate is the payload to update a KubeBlocks cluster
type ClusterUpdate struct {
	// Enable SQL history collection for this PostgreSQL cluster.
	SqlHistoryEnabled common.NullableBool `json:"sqlHistoryEnabled,omitempty"`
	// The termination policy of cluster.
	TerminationPolicy *ClusterTerminationPolicy `json:"terminationPolicy,omitempty"`
	// Display name of cluster.
	DisplayName common.NullableString `json:"displayName,omitempty"`
	// the maintenance window for a cluster
	MaintainceWindow *ClusterMaintainceWindow `json:"maintainceWindow,omitempty"`
	// ServiceRefs to add to the cluster. Each serviceRef must be supported
	// by the current engine mode and must not duplicate the existing
	// serviceRefs of the cluster.
	//
	NewServiceRefs []ServiceRef `json:"newServiceRefs,omitempty"`
	// ServiceRefs to update. Each serviceRef name must match an existing
	// serviceRef of the cluster, and the corresponding engine option
	// modeServiceRef.update.enable must be true. ServiceRefs that auto
	// create their ServiceDescriptor and Secret get their corresponding
	// K8s objects updated; serviceRefs with manual input must be handled
	// by each engine individually and are rejected.
	//
	ServiceRefsUpdate []ServiceRef `json:"serviceRefsUpdate,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewClusterUpdate instantiates a new ClusterUpdate object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewClusterUpdate() *ClusterUpdate {
	this := ClusterUpdate{}
	var terminationPolicy ClusterTerminationPolicy = ClusterTerminationPolicyDelete
	this.TerminationPolicy = &terminationPolicy
	return &this
}

// NewClusterUpdateWithDefaults instantiates a new ClusterUpdate object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewClusterUpdateWithDefaults() *ClusterUpdate {
	this := ClusterUpdate{}
	var terminationPolicy ClusterTerminationPolicy = ClusterTerminationPolicyDelete
	this.TerminationPolicy = &terminationPolicy
	return &this
}

// GetSqlHistoryEnabled returns the SqlHistoryEnabled field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *ClusterUpdate) GetSqlHistoryEnabled() bool {
	if o == nil || o.SqlHistoryEnabled.Get() == nil {
		var ret bool
		return ret
	}
	return *o.SqlHistoryEnabled.Get()
}

// GetSqlHistoryEnabledOk returns a tuple with the SqlHistoryEnabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *ClusterUpdate) GetSqlHistoryEnabledOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return o.SqlHistoryEnabled.Get(), o.SqlHistoryEnabled.IsSet()
}

// HasSqlHistoryEnabled returns a boolean if a field has been set.
func (o *ClusterUpdate) HasSqlHistoryEnabled() bool {
	return o != nil && o.SqlHistoryEnabled.IsSet()
}

// SetSqlHistoryEnabled gets a reference to the given common.NullableBool and assigns it to the SqlHistoryEnabled field.
func (o *ClusterUpdate) SetSqlHistoryEnabled(v bool) {
	o.SqlHistoryEnabled.Set(&v)
}

// SetSqlHistoryEnabledNil sets the value for SqlHistoryEnabled to be an explicit nil.
func (o *ClusterUpdate) SetSqlHistoryEnabledNil() {
	o.SqlHistoryEnabled.Set(nil)
}

// UnsetSqlHistoryEnabled ensures that no value is present for SqlHistoryEnabled, not even an explicit nil.
func (o *ClusterUpdate) UnsetSqlHistoryEnabled() {
	o.SqlHistoryEnabled.Unset()
}

// GetTerminationPolicy returns the TerminationPolicy field value if set, zero value otherwise.
func (o *ClusterUpdate) GetTerminationPolicy() ClusterTerminationPolicy {
	if o == nil || o.TerminationPolicy == nil {
		var ret ClusterTerminationPolicy
		return ret
	}
	return *o.TerminationPolicy
}

// GetTerminationPolicyOk returns a tuple with the TerminationPolicy field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterUpdate) GetTerminationPolicyOk() (*ClusterTerminationPolicy, bool) {
	if o == nil || o.TerminationPolicy == nil {
		return nil, false
	}
	return o.TerminationPolicy, true
}

// HasTerminationPolicy returns a boolean if a field has been set.
func (o *ClusterUpdate) HasTerminationPolicy() bool {
	return o != nil && o.TerminationPolicy != nil
}

// SetTerminationPolicy gets a reference to the given ClusterTerminationPolicy and assigns it to the TerminationPolicy field.
func (o *ClusterUpdate) SetTerminationPolicy(v ClusterTerminationPolicy) {
	o.TerminationPolicy = &v
}

// GetDisplayName returns the DisplayName field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *ClusterUpdate) GetDisplayName() string {
	if o == nil || o.DisplayName.Get() == nil {
		var ret string
		return ret
	}
	return *o.DisplayName.Get()
}

// GetDisplayNameOk returns a tuple with the DisplayName field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *ClusterUpdate) GetDisplayNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.DisplayName.Get(), o.DisplayName.IsSet()
}

// HasDisplayName returns a boolean if a field has been set.
func (o *ClusterUpdate) HasDisplayName() bool {
	return o != nil && o.DisplayName.IsSet()
}

// SetDisplayName gets a reference to the given common.NullableString and assigns it to the DisplayName field.
func (o *ClusterUpdate) SetDisplayName(v string) {
	o.DisplayName.Set(&v)
}

// SetDisplayNameNil sets the value for DisplayName to be an explicit nil.
func (o *ClusterUpdate) SetDisplayNameNil() {
	o.DisplayName.Set(nil)
}

// UnsetDisplayName ensures that no value is present for DisplayName, not even an explicit nil.
func (o *ClusterUpdate) UnsetDisplayName() {
	o.DisplayName.Unset()
}

// GetMaintainceWindow returns the MaintainceWindow field value if set, zero value otherwise.
func (o *ClusterUpdate) GetMaintainceWindow() ClusterMaintainceWindow {
	if o == nil || o.MaintainceWindow == nil {
		var ret ClusterMaintainceWindow
		return ret
	}
	return *o.MaintainceWindow
}

// GetMaintainceWindowOk returns a tuple with the MaintainceWindow field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterUpdate) GetMaintainceWindowOk() (*ClusterMaintainceWindow, bool) {
	if o == nil || o.MaintainceWindow == nil {
		return nil, false
	}
	return o.MaintainceWindow, true
}

// HasMaintainceWindow returns a boolean if a field has been set.
func (o *ClusterUpdate) HasMaintainceWindow() bool {
	return o != nil && o.MaintainceWindow != nil
}

// SetMaintainceWindow gets a reference to the given ClusterMaintainceWindow and assigns it to the MaintainceWindow field.
func (o *ClusterUpdate) SetMaintainceWindow(v ClusterMaintainceWindow) {
	o.MaintainceWindow = &v
}

// GetNewServiceRefs returns the NewServiceRefs field value if set, zero value otherwise.
func (o *ClusterUpdate) GetNewServiceRefs() []ServiceRef {
	if o == nil || o.NewServiceRefs == nil {
		var ret []ServiceRef
		return ret
	}
	return o.NewServiceRefs
}

// GetNewServiceRefsOk returns a tuple with the NewServiceRefs field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterUpdate) GetNewServiceRefsOk() (*[]ServiceRef, bool) {
	if o == nil || o.NewServiceRefs == nil {
		return nil, false
	}
	return &o.NewServiceRefs, true
}

// HasNewServiceRefs returns a boolean if a field has been set.
func (o *ClusterUpdate) HasNewServiceRefs() bool {
	return o != nil && o.NewServiceRefs != nil
}

// SetNewServiceRefs gets a reference to the given []ServiceRef and assigns it to the NewServiceRefs field.
func (o *ClusterUpdate) SetNewServiceRefs(v []ServiceRef) {
	o.NewServiceRefs = v
}

// GetServiceRefsUpdate returns the ServiceRefsUpdate field value if set, zero value otherwise.
func (o *ClusterUpdate) GetServiceRefsUpdate() []ServiceRef {
	if o == nil || o.ServiceRefsUpdate == nil {
		var ret []ServiceRef
		return ret
	}
	return o.ServiceRefsUpdate
}

// GetServiceRefsUpdateOk returns a tuple with the ServiceRefsUpdate field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterUpdate) GetServiceRefsUpdateOk() (*[]ServiceRef, bool) {
	if o == nil || o.ServiceRefsUpdate == nil {
		return nil, false
	}
	return &o.ServiceRefsUpdate, true
}

// HasServiceRefsUpdate returns a boolean if a field has been set.
func (o *ClusterUpdate) HasServiceRefsUpdate() bool {
	return o != nil && o.ServiceRefsUpdate != nil
}

// SetServiceRefsUpdate gets a reference to the given []ServiceRef and assigns it to the ServiceRefsUpdate field.
func (o *ClusterUpdate) SetServiceRefsUpdate(v []ServiceRef) {
	o.ServiceRefsUpdate = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ClusterUpdate) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.SqlHistoryEnabled.IsSet() {
		toSerialize["sqlHistoryEnabled"] = o.SqlHistoryEnabled.Get()
	}
	if o.TerminationPolicy != nil {
		toSerialize["terminationPolicy"] = o.TerminationPolicy
	}
	if o.DisplayName.IsSet() {
		toSerialize["displayName"] = o.DisplayName.Get()
	}
	if o.MaintainceWindow != nil {
		toSerialize["maintainceWindow"] = o.MaintainceWindow
	}
	if o.NewServiceRefs != nil {
		toSerialize["newServiceRefs"] = o.NewServiceRefs
	}
	if o.ServiceRefsUpdate != nil {
		toSerialize["serviceRefsUpdate"] = o.ServiceRefsUpdate
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ClusterUpdate) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		SqlHistoryEnabled common.NullableBool       `json:"sqlHistoryEnabled,omitempty"`
		TerminationPolicy *ClusterTerminationPolicy `json:"terminationPolicy,omitempty"`
		DisplayName       common.NullableString     `json:"displayName,omitempty"`
		MaintainceWindow  *ClusterMaintainceWindow  `json:"maintainceWindow,omitempty"`
		NewServiceRefs    []ServiceRef              `json:"newServiceRefs,omitempty"`
		ServiceRefsUpdate []ServiceRef              `json:"serviceRefsUpdate,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"sqlHistoryEnabled", "terminationPolicy", "displayName", "maintainceWindow", "newServiceRefs", "serviceRefsUpdate"})
	} else {
		return err
	}

	hasInvalidField := false
	o.SqlHistoryEnabled = all.SqlHistoryEnabled
	if all.TerminationPolicy != nil && !all.TerminationPolicy.IsValid() {
		hasInvalidField = true
	} else {
		o.TerminationPolicy = all.TerminationPolicy
	}
	o.DisplayName = all.DisplayName
	if all.MaintainceWindow != nil && all.MaintainceWindow.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.MaintainceWindow = all.MaintainceWindow
	o.NewServiceRefs = all.NewServiceRefs
	o.ServiceRefsUpdate = all.ServiceRefsUpdate

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
