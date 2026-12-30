// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// ComponentItemCreate ComponentItem is the information of a component
type ComponentItemCreate struct {
	// One script per component slot, keyed by the slot key in EngineOption.
	Scripts map[string]ComponentScript `json:"scripts,omitempty"`
	// User-provided component annotations, merged over chart defaults. Platform-managed keys cannot be overridden. Omitted or empty preserves defaults; empty string values are literal values, not deletions.
	Annotations map[string]string `json:"annotations,omitempty"`
	// User-provided component labels, merged over chart defaults. Key prefixes before / matching kubeblocks.io, kubernetes.io, k8s.io or any of their subdomains are reserved. Keys and values must satisfy Kubernetes label syntax. Omitted or empty preserves defaults; empty string values are literal values, not deletions.
	Labels map[string]string `json:"labels,omitempty"`
	// Optional host group in this environment and the explicitly selected availabilityZone. Requires availabilityZone; no upper-level host group is inherited.
	NodeGroup *string `json:"nodeGroup,omitempty"`
	// Component AZ, enabled in the environment. Required when placementScope is component and this component has no templates; otherwise forbidden. An omitted nodeGroup does not inherit the cluster host group.
	AvailabilityZone *string `json:"availabilityZone,omitempty"`
	// component type, refer to componentDef and support NamePrefix
	Component string `json:"component"`
	// The number of components, if often used as shards number
	CompNum *int32 `json:"compNum,omitempty"`
	// The number of replicas, for standalone mode, the replicas is 1, for raftGroup mode, the default replicas is 3. When instanceTemplates is provided, this must equal the sum of all template replica counts.
	Replicas *int32 `json:"replicas,omitempty"`
	// Per-template replicas and optional overlays (env, availability zone, storage class). Required when the current mode component declares instanceTemplate in engine_options; otherwise omit. Names must exactly match all chart-rendered instances, without missing, extra, or duplicate names; order does not matter. Component replicas must equal the sum of all requested instance template replica counts.
	InstanceTemplates []InstanceTemplateCreate `json:"instanceTemplates,omitempty"`
	// Whether to skip resource constraint validation when creating cluster
	SkipResourceConstraints *bool   `json:"skipResourceConstraints,omitempty"`
	ClassCode               *string `json:"classCode,omitempty"`
	// CPU cores.
	Cpu *float64 `json:"cpu,omitempty"`
	// Memory, the unit is Gi.
	Memory *float64 `json:"memory,omitempty"`
	// StorageClass name
	StorageClass *string               `json:"storageClass,omitempty"`
	Volumes      []ComponentVolumeItem `json:"volumes,omitempty"`
	// The name of the secret that contains the system account credentials
	SystemAccountSecretName *string `json:"systemAccountSecretName,omitempty"`
	// Per-component network configuration.
	Network *ComponentNetwork `json:"network,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewComponentItemCreate instantiates a new ComponentItemCreate object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewComponentItemCreate(component string) *ComponentItemCreate {
	this := ComponentItemCreate{}
	this.Component = component
	var skipResourceConstraints bool = false
	this.SkipResourceConstraints = &skipResourceConstraints
	return &this
}

// NewComponentItemCreateWithDefaults instantiates a new ComponentItemCreate object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewComponentItemCreateWithDefaults() *ComponentItemCreate {
	this := ComponentItemCreate{}
	var skipResourceConstraints bool = false
	this.SkipResourceConstraints = &skipResourceConstraints
	return &this
}

// GetScripts returns the Scripts field value if set, zero value otherwise.
func (o *ComponentItemCreate) GetScripts() map[string]ComponentScript {
	if o == nil || o.Scripts == nil {
		var ret map[string]ComponentScript
		return ret
	}
	return o.Scripts
}

// GetScriptsOk returns a tuple with the Scripts field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ComponentItemCreate) GetScriptsOk() (*map[string]ComponentScript, bool) {
	if o == nil || o.Scripts == nil {
		return nil, false
	}
	return &o.Scripts, true
}

// HasScripts returns a boolean if a field has been set.
func (o *ComponentItemCreate) HasScripts() bool {
	return o != nil && o.Scripts != nil
}

// SetScripts gets a reference to the given map[string]ComponentScript and assigns it to the Scripts field.
func (o *ComponentItemCreate) SetScripts(v map[string]ComponentScript) {
	o.Scripts = v
}

// GetAnnotations returns the Annotations field value if set, zero value otherwise.
func (o *ComponentItemCreate) GetAnnotations() map[string]string {
	if o == nil || o.Annotations == nil {
		var ret map[string]string
		return ret
	}
	return o.Annotations
}

// GetAnnotationsOk returns a tuple with the Annotations field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ComponentItemCreate) GetAnnotationsOk() (*map[string]string, bool) {
	if o == nil || o.Annotations == nil {
		return nil, false
	}
	return &o.Annotations, true
}

// HasAnnotations returns a boolean if a field has been set.
func (o *ComponentItemCreate) HasAnnotations() bool {
	return o != nil && o.Annotations != nil
}

// SetAnnotations gets a reference to the given map[string]string and assigns it to the Annotations field.
func (o *ComponentItemCreate) SetAnnotations(v map[string]string) {
	o.Annotations = v
}

// GetLabels returns the Labels field value if set, zero value otherwise.
func (o *ComponentItemCreate) GetLabels() map[string]string {
	if o == nil || o.Labels == nil {
		var ret map[string]string
		return ret
	}
	return o.Labels
}

// GetLabelsOk returns a tuple with the Labels field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ComponentItemCreate) GetLabelsOk() (*map[string]string, bool) {
	if o == nil || o.Labels == nil {
		return nil, false
	}
	return &o.Labels, true
}

// HasLabels returns a boolean if a field has been set.
func (o *ComponentItemCreate) HasLabels() bool {
	return o != nil && o.Labels != nil
}

// SetLabels gets a reference to the given map[string]string and assigns it to the Labels field.
func (o *ComponentItemCreate) SetLabels(v map[string]string) {
	o.Labels = v
}

// GetNodeGroup returns the NodeGroup field value if set, zero value otherwise.
func (o *ComponentItemCreate) GetNodeGroup() string {
	if o == nil || o.NodeGroup == nil {
		var ret string
		return ret
	}
	return *o.NodeGroup
}

// GetNodeGroupOk returns a tuple with the NodeGroup field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ComponentItemCreate) GetNodeGroupOk() (*string, bool) {
	if o == nil || o.NodeGroup == nil {
		return nil, false
	}
	return o.NodeGroup, true
}

// HasNodeGroup returns a boolean if a field has been set.
func (o *ComponentItemCreate) HasNodeGroup() bool {
	return o != nil && o.NodeGroup != nil
}

// SetNodeGroup gets a reference to the given string and assigns it to the NodeGroup field.
func (o *ComponentItemCreate) SetNodeGroup(v string) {
	o.NodeGroup = &v
}

// GetAvailabilityZone returns the AvailabilityZone field value if set, zero value otherwise.
func (o *ComponentItemCreate) GetAvailabilityZone() string {
	if o == nil || o.AvailabilityZone == nil {
		var ret string
		return ret
	}
	return *o.AvailabilityZone
}

// GetAvailabilityZoneOk returns a tuple with the AvailabilityZone field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ComponentItemCreate) GetAvailabilityZoneOk() (*string, bool) {
	if o == nil || o.AvailabilityZone == nil {
		return nil, false
	}
	return o.AvailabilityZone, true
}

// HasAvailabilityZone returns a boolean if a field has been set.
func (o *ComponentItemCreate) HasAvailabilityZone() bool {
	return o != nil && o.AvailabilityZone != nil
}

// SetAvailabilityZone gets a reference to the given string and assigns it to the AvailabilityZone field.
func (o *ComponentItemCreate) SetAvailabilityZone(v string) {
	o.AvailabilityZone = &v
}

// GetComponent returns the Component field value.
func (o *ComponentItemCreate) GetComponent() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Component
}

// GetComponentOk returns a tuple with the Component field value
// and a boolean to check if the value has been set.
func (o *ComponentItemCreate) GetComponentOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Component, true
}

// SetComponent sets field value.
func (o *ComponentItemCreate) SetComponent(v string) {
	o.Component = v
}

// GetCompNum returns the CompNum field value if set, zero value otherwise.
func (o *ComponentItemCreate) GetCompNum() int32 {
	if o == nil || o.CompNum == nil {
		var ret int32
		return ret
	}
	return *o.CompNum
}

// GetCompNumOk returns a tuple with the CompNum field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ComponentItemCreate) GetCompNumOk() (*int32, bool) {
	if o == nil || o.CompNum == nil {
		return nil, false
	}
	return o.CompNum, true
}

// HasCompNum returns a boolean if a field has been set.
func (o *ComponentItemCreate) HasCompNum() bool {
	return o != nil && o.CompNum != nil
}

// SetCompNum gets a reference to the given int32 and assigns it to the CompNum field.
func (o *ComponentItemCreate) SetCompNum(v int32) {
	o.CompNum = &v
}

// GetReplicas returns the Replicas field value if set, zero value otherwise.
func (o *ComponentItemCreate) GetReplicas() int32 {
	if o == nil || o.Replicas == nil {
		var ret int32
		return ret
	}
	return *o.Replicas
}

// GetReplicasOk returns a tuple with the Replicas field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ComponentItemCreate) GetReplicasOk() (*int32, bool) {
	if o == nil || o.Replicas == nil {
		return nil, false
	}
	return o.Replicas, true
}

// HasReplicas returns a boolean if a field has been set.
func (o *ComponentItemCreate) HasReplicas() bool {
	return o != nil && o.Replicas != nil
}

// SetReplicas gets a reference to the given int32 and assigns it to the Replicas field.
func (o *ComponentItemCreate) SetReplicas(v int32) {
	o.Replicas = &v
}

// GetInstanceTemplates returns the InstanceTemplates field value if set, zero value otherwise.
func (o *ComponentItemCreate) GetInstanceTemplates() []InstanceTemplateCreate {
	if o == nil || o.InstanceTemplates == nil {
		var ret []InstanceTemplateCreate
		return ret
	}
	return o.InstanceTemplates
}

// GetInstanceTemplatesOk returns a tuple with the InstanceTemplates field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ComponentItemCreate) GetInstanceTemplatesOk() (*[]InstanceTemplateCreate, bool) {
	if o == nil || o.InstanceTemplates == nil {
		return nil, false
	}
	return &o.InstanceTemplates, true
}

// HasInstanceTemplates returns a boolean if a field has been set.
func (o *ComponentItemCreate) HasInstanceTemplates() bool {
	return o != nil && o.InstanceTemplates != nil
}

// SetInstanceTemplates gets a reference to the given []InstanceTemplateCreate and assigns it to the InstanceTemplates field.
func (o *ComponentItemCreate) SetInstanceTemplates(v []InstanceTemplateCreate) {
	o.InstanceTemplates = v
}

// GetSkipResourceConstraints returns the SkipResourceConstraints field value if set, zero value otherwise.
func (o *ComponentItemCreate) GetSkipResourceConstraints() bool {
	if o == nil || o.SkipResourceConstraints == nil {
		var ret bool
		return ret
	}
	return *o.SkipResourceConstraints
}

// GetSkipResourceConstraintsOk returns a tuple with the SkipResourceConstraints field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ComponentItemCreate) GetSkipResourceConstraintsOk() (*bool, bool) {
	if o == nil || o.SkipResourceConstraints == nil {
		return nil, false
	}
	return o.SkipResourceConstraints, true
}

// HasSkipResourceConstraints returns a boolean if a field has been set.
func (o *ComponentItemCreate) HasSkipResourceConstraints() bool {
	return o != nil && o.SkipResourceConstraints != nil
}

// SetSkipResourceConstraints gets a reference to the given bool and assigns it to the SkipResourceConstraints field.
func (o *ComponentItemCreate) SetSkipResourceConstraints(v bool) {
	o.SkipResourceConstraints = &v
}

// GetClassCode returns the ClassCode field value if set, zero value otherwise.
func (o *ComponentItemCreate) GetClassCode() string {
	if o == nil || o.ClassCode == nil {
		var ret string
		return ret
	}
	return *o.ClassCode
}

// GetClassCodeOk returns a tuple with the ClassCode field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ComponentItemCreate) GetClassCodeOk() (*string, bool) {
	if o == nil || o.ClassCode == nil {
		return nil, false
	}
	return o.ClassCode, true
}

// HasClassCode returns a boolean if a field has been set.
func (o *ComponentItemCreate) HasClassCode() bool {
	return o != nil && o.ClassCode != nil
}

// SetClassCode gets a reference to the given string and assigns it to the ClassCode field.
func (o *ComponentItemCreate) SetClassCode(v string) {
	o.ClassCode = &v
}

// GetCpu returns the Cpu field value if set, zero value otherwise.
func (o *ComponentItemCreate) GetCpu() float64 {
	if o == nil || o.Cpu == nil {
		var ret float64
		return ret
	}
	return *o.Cpu
}

// GetCpuOk returns a tuple with the Cpu field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ComponentItemCreate) GetCpuOk() (*float64, bool) {
	if o == nil || o.Cpu == nil {
		return nil, false
	}
	return o.Cpu, true
}

// HasCpu returns a boolean if a field has been set.
func (o *ComponentItemCreate) HasCpu() bool {
	return o != nil && o.Cpu != nil
}

// SetCpu gets a reference to the given float64 and assigns it to the Cpu field.
func (o *ComponentItemCreate) SetCpu(v float64) {
	o.Cpu = &v
}

// GetMemory returns the Memory field value if set, zero value otherwise.
func (o *ComponentItemCreate) GetMemory() float64 {
	if o == nil || o.Memory == nil {
		var ret float64
		return ret
	}
	return *o.Memory
}

// GetMemoryOk returns a tuple with the Memory field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ComponentItemCreate) GetMemoryOk() (*float64, bool) {
	if o == nil || o.Memory == nil {
		return nil, false
	}
	return o.Memory, true
}

// HasMemory returns a boolean if a field has been set.
func (o *ComponentItemCreate) HasMemory() bool {
	return o != nil && o.Memory != nil
}

// SetMemory gets a reference to the given float64 and assigns it to the Memory field.
func (o *ComponentItemCreate) SetMemory(v float64) {
	o.Memory = &v
}

// GetStorageClass returns the StorageClass field value if set, zero value otherwise.
func (o *ComponentItemCreate) GetStorageClass() string {
	if o == nil || o.StorageClass == nil {
		var ret string
		return ret
	}
	return *o.StorageClass
}

// GetStorageClassOk returns a tuple with the StorageClass field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ComponentItemCreate) GetStorageClassOk() (*string, bool) {
	if o == nil || o.StorageClass == nil {
		return nil, false
	}
	return o.StorageClass, true
}

// HasStorageClass returns a boolean if a field has been set.
func (o *ComponentItemCreate) HasStorageClass() bool {
	return o != nil && o.StorageClass != nil
}

// SetStorageClass gets a reference to the given string and assigns it to the StorageClass field.
func (o *ComponentItemCreate) SetStorageClass(v string) {
	o.StorageClass = &v
}

// GetVolumes returns the Volumes field value if set, zero value otherwise.
func (o *ComponentItemCreate) GetVolumes() []ComponentVolumeItem {
	if o == nil || o.Volumes == nil {
		var ret []ComponentVolumeItem
		return ret
	}
	return o.Volumes
}

// GetVolumesOk returns a tuple with the Volumes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ComponentItemCreate) GetVolumesOk() (*[]ComponentVolumeItem, bool) {
	if o == nil || o.Volumes == nil {
		return nil, false
	}
	return &o.Volumes, true
}

// HasVolumes returns a boolean if a field has been set.
func (o *ComponentItemCreate) HasVolumes() bool {
	return o != nil && o.Volumes != nil
}

// SetVolumes gets a reference to the given []ComponentVolumeItem and assigns it to the Volumes field.
func (o *ComponentItemCreate) SetVolumes(v []ComponentVolumeItem) {
	o.Volumes = v
}

// GetSystemAccountSecretName returns the SystemAccountSecretName field value if set, zero value otherwise.
func (o *ComponentItemCreate) GetSystemAccountSecretName() string {
	if o == nil || o.SystemAccountSecretName == nil {
		var ret string
		return ret
	}
	return *o.SystemAccountSecretName
}

// GetSystemAccountSecretNameOk returns a tuple with the SystemAccountSecretName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ComponentItemCreate) GetSystemAccountSecretNameOk() (*string, bool) {
	if o == nil || o.SystemAccountSecretName == nil {
		return nil, false
	}
	return o.SystemAccountSecretName, true
}

// HasSystemAccountSecretName returns a boolean if a field has been set.
func (o *ComponentItemCreate) HasSystemAccountSecretName() bool {
	return o != nil && o.SystemAccountSecretName != nil
}

// SetSystemAccountSecretName gets a reference to the given string and assigns it to the SystemAccountSecretName field.
func (o *ComponentItemCreate) SetSystemAccountSecretName(v string) {
	o.SystemAccountSecretName = &v
}

// GetNetwork returns the Network field value if set, zero value otherwise.
func (o *ComponentItemCreate) GetNetwork() ComponentNetwork {
	if o == nil || o.Network == nil {
		var ret ComponentNetwork
		return ret
	}
	return *o.Network
}

// GetNetworkOk returns a tuple with the Network field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ComponentItemCreate) GetNetworkOk() (*ComponentNetwork, bool) {
	if o == nil || o.Network == nil {
		return nil, false
	}
	return o.Network, true
}

// HasNetwork returns a boolean if a field has been set.
func (o *ComponentItemCreate) HasNetwork() bool {
	return o != nil && o.Network != nil
}

// SetNetwork gets a reference to the given ComponentNetwork and assigns it to the Network field.
func (o *ComponentItemCreate) SetNetwork(v ComponentNetwork) {
	o.Network = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ComponentItemCreate) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.Scripts != nil {
		toSerialize["scripts"] = o.Scripts
	}
	if o.Annotations != nil {
		toSerialize["annotations"] = o.Annotations
	}
	if o.Labels != nil {
		toSerialize["labels"] = o.Labels
	}
	if o.NodeGroup != nil {
		toSerialize["nodeGroup"] = o.NodeGroup
	}
	if o.AvailabilityZone != nil {
		toSerialize["availabilityZone"] = o.AvailabilityZone
	}
	toSerialize["component"] = o.Component
	if o.CompNum != nil {
		toSerialize["compNum"] = o.CompNum
	}
	if o.Replicas != nil {
		toSerialize["replicas"] = o.Replicas
	}
	if o.InstanceTemplates != nil {
		toSerialize["instanceTemplates"] = o.InstanceTemplates
	}
	if o.SkipResourceConstraints != nil {
		toSerialize["skipResourceConstraints"] = o.SkipResourceConstraints
	}
	if o.ClassCode != nil {
		toSerialize["classCode"] = o.ClassCode
	}
	if o.Cpu != nil {
		toSerialize["cpu"] = o.Cpu
	}
	if o.Memory != nil {
		toSerialize["memory"] = o.Memory
	}
	if o.StorageClass != nil {
		toSerialize["storageClass"] = o.StorageClass
	}
	if o.Volumes != nil {
		toSerialize["volumes"] = o.Volumes
	}
	if o.SystemAccountSecretName != nil {
		toSerialize["systemAccountSecretName"] = o.SystemAccountSecretName
	}
	if o.Network != nil {
		toSerialize["network"] = o.Network
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ComponentItemCreate) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Scripts                 map[string]ComponentScript `json:"scripts,omitempty"`
		Annotations             map[string]string          `json:"annotations,omitempty"`
		Labels                  map[string]string          `json:"labels,omitempty"`
		NodeGroup               *string                    `json:"nodeGroup,omitempty"`
		AvailabilityZone        *string                    `json:"availabilityZone,omitempty"`
		Component               *string                    `json:"component"`
		CompNum                 *int32                     `json:"compNum,omitempty"`
		Replicas                *int32                     `json:"replicas,omitempty"`
		InstanceTemplates       []InstanceTemplateCreate   `json:"instanceTemplates,omitempty"`
		SkipResourceConstraints *bool                      `json:"skipResourceConstraints,omitempty"`
		ClassCode               *string                    `json:"classCode,omitempty"`
		Cpu                     *float64                   `json:"cpu,omitempty"`
		Memory                  *float64                   `json:"memory,omitempty"`
		StorageClass            *string                    `json:"storageClass,omitempty"`
		Volumes                 []ComponentVolumeItem      `json:"volumes,omitempty"`
		SystemAccountSecretName *string                    `json:"systemAccountSecretName,omitempty"`
		Network                 *ComponentNetwork          `json:"network,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.Component == nil {
		return fmt.Errorf("required field component missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"scripts", "annotations", "labels", "nodeGroup", "availabilityZone", "component", "compNum", "replicas", "instanceTemplates", "skipResourceConstraints", "classCode", "cpu", "memory", "storageClass", "volumes", "systemAccountSecretName", "network"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Scripts = all.Scripts
	o.Annotations = all.Annotations
	o.Labels = all.Labels
	o.NodeGroup = all.NodeGroup
	o.AvailabilityZone = all.AvailabilityZone
	o.Component = *all.Component
	o.CompNum = all.CompNum
	o.Replicas = all.Replicas
	o.InstanceTemplates = all.InstanceTemplates
	o.SkipResourceConstraints = all.SkipResourceConstraints
	o.ClassCode = all.ClassCode
	o.Cpu = all.Cpu
	o.Memory = all.Memory
	o.StorageClass = all.StorageClass
	o.Volumes = all.Volumes
	o.SystemAccountSecretName = all.SystemAccountSecretName
	if all.Network != nil && all.Network.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Network = all.Network

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
