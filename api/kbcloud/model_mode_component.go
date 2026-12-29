// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type ModeComponent struct {
	// Optional ordered script slots for this component on KubeBlocks 1.0.
	Scripts           []ScriptSlot          `json:"scripts,omitempty"`
	ScriptDescription *LocalizedDescription `json:"scriptDescription,omitempty"`
	Component         string                `json:"component"`
	HideEnpoints      bool                  `json:"hideEnpoints"`
	HideOnCreate      bool                  `json:"hideOnCreate"`
	// Template fields and operations shared by the frontend and backend.
	// Requested components require creation template targets when instanceTemplate is declared.
	// Declaring hscale or storageExpansion in ops requires explicit targets
	// for every name. The hscale requirement applies to replica scaling only.
	//
	InstanceTemplate *ModeComponentInstanceTemplate `json:"instanceTemplate,omitempty"`
	// the name of the serviceRef defined in mode's serviceRefs.
	// If set, it means a serviceRef can be used to replace this component.
	//
	ServiceRef       *string               `json:"serviceRef,omitempty"`
	ReadonlyEndpoint *ModeReadonlyEndpoint `json:"readonlyEndpoint,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewModeComponent instantiates a new ModeComponent object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewModeComponent(component string, hideEnpoints bool, hideOnCreate bool) *ModeComponent {
	this := ModeComponent{}
	this.Component = component
	this.HideEnpoints = hideEnpoints
	this.HideOnCreate = hideOnCreate
	return &this
}

// NewModeComponentWithDefaults instantiates a new ModeComponent object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewModeComponentWithDefaults() *ModeComponent {
	this := ModeComponent{}
	return &this
}

// GetScripts returns the Scripts field value if set, zero value otherwise.
func (o *ModeComponent) GetScripts() []ScriptSlot {
	if o == nil || o.Scripts == nil {
		var ret []ScriptSlot
		return ret
	}
	return o.Scripts
}

// GetScriptsOk returns a tuple with the Scripts field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ModeComponent) GetScriptsOk() (*[]ScriptSlot, bool) {
	if o == nil || o.Scripts == nil {
		return nil, false
	}
	return &o.Scripts, true
}

// HasScripts returns a boolean if a field has been set.
func (o *ModeComponent) HasScripts() bool {
	return o != nil && o.Scripts != nil
}

// SetScripts gets a reference to the given []ScriptSlot and assigns it to the Scripts field.
func (o *ModeComponent) SetScripts(v []ScriptSlot) {
	o.Scripts = v
}

// GetScriptDescription returns the ScriptDescription field value if set, zero value otherwise.
func (o *ModeComponent) GetScriptDescription() LocalizedDescription {
	if o == nil || o.ScriptDescription == nil {
		var ret LocalizedDescription
		return ret
	}
	return *o.ScriptDescription
}

// GetScriptDescriptionOk returns a tuple with the ScriptDescription field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ModeComponent) GetScriptDescriptionOk() (*LocalizedDescription, bool) {
	if o == nil || o.ScriptDescription == nil {
		return nil, false
	}
	return o.ScriptDescription, true
}

// HasScriptDescription returns a boolean if a field has been set.
func (o *ModeComponent) HasScriptDescription() bool {
	return o != nil && o.ScriptDescription != nil
}

// SetScriptDescription gets a reference to the given LocalizedDescription and assigns it to the ScriptDescription field.
func (o *ModeComponent) SetScriptDescription(v LocalizedDescription) {
	o.ScriptDescription = &v
}

// GetComponent returns the Component field value.
func (o *ModeComponent) GetComponent() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Component
}

// GetComponentOk returns a tuple with the Component field value
// and a boolean to check if the value has been set.
func (o *ModeComponent) GetComponentOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Component, true
}

// SetComponent sets field value.
func (o *ModeComponent) SetComponent(v string) {
	o.Component = v
}

// GetHideEnpoints returns the HideEnpoints field value.
func (o *ModeComponent) GetHideEnpoints() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.HideEnpoints
}

// GetHideEnpointsOk returns a tuple with the HideEnpoints field value
// and a boolean to check if the value has been set.
func (o *ModeComponent) GetHideEnpointsOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.HideEnpoints, true
}

// SetHideEnpoints sets field value.
func (o *ModeComponent) SetHideEnpoints(v bool) {
	o.HideEnpoints = v
}

// GetHideOnCreate returns the HideOnCreate field value.
func (o *ModeComponent) GetHideOnCreate() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.HideOnCreate
}

// GetHideOnCreateOk returns a tuple with the HideOnCreate field value
// and a boolean to check if the value has been set.
func (o *ModeComponent) GetHideOnCreateOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.HideOnCreate, true
}

// SetHideOnCreate sets field value.
func (o *ModeComponent) SetHideOnCreate(v bool) {
	o.HideOnCreate = v
}

// GetInstanceTemplate returns the InstanceTemplate field value if set, zero value otherwise.
func (o *ModeComponent) GetInstanceTemplate() ModeComponentInstanceTemplate {
	if o == nil || o.InstanceTemplate == nil {
		var ret ModeComponentInstanceTemplate
		return ret
	}
	return *o.InstanceTemplate
}

// GetInstanceTemplateOk returns a tuple with the InstanceTemplate field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ModeComponent) GetInstanceTemplateOk() (*ModeComponentInstanceTemplate, bool) {
	if o == nil || o.InstanceTemplate == nil {
		return nil, false
	}
	return o.InstanceTemplate, true
}

// HasInstanceTemplate returns a boolean if a field has been set.
func (o *ModeComponent) HasInstanceTemplate() bool {
	return o != nil && o.InstanceTemplate != nil
}

// SetInstanceTemplate gets a reference to the given ModeComponentInstanceTemplate and assigns it to the InstanceTemplate field.
func (o *ModeComponent) SetInstanceTemplate(v ModeComponentInstanceTemplate) {
	o.InstanceTemplate = &v
}

// GetServiceRef returns the ServiceRef field value if set, zero value otherwise.
func (o *ModeComponent) GetServiceRef() string {
	if o == nil || o.ServiceRef == nil {
		var ret string
		return ret
	}
	return *o.ServiceRef
}

// GetServiceRefOk returns a tuple with the ServiceRef field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ModeComponent) GetServiceRefOk() (*string, bool) {
	if o == nil || o.ServiceRef == nil {
		return nil, false
	}
	return o.ServiceRef, true
}

// HasServiceRef returns a boolean if a field has been set.
func (o *ModeComponent) HasServiceRef() bool {
	return o != nil && o.ServiceRef != nil
}

// SetServiceRef gets a reference to the given string and assigns it to the ServiceRef field.
func (o *ModeComponent) SetServiceRef(v string) {
	o.ServiceRef = &v
}

// GetReadonlyEndpoint returns the ReadonlyEndpoint field value if set, zero value otherwise.
func (o *ModeComponent) GetReadonlyEndpoint() ModeReadonlyEndpoint {
	if o == nil || o.ReadonlyEndpoint == nil {
		var ret ModeReadonlyEndpoint
		return ret
	}
	return *o.ReadonlyEndpoint
}

// GetReadonlyEndpointOk returns a tuple with the ReadonlyEndpoint field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ModeComponent) GetReadonlyEndpointOk() (*ModeReadonlyEndpoint, bool) {
	if o == nil || o.ReadonlyEndpoint == nil {
		return nil, false
	}
	return o.ReadonlyEndpoint, true
}

// HasReadonlyEndpoint returns a boolean if a field has been set.
func (o *ModeComponent) HasReadonlyEndpoint() bool {
	return o != nil && o.ReadonlyEndpoint != nil
}

// SetReadonlyEndpoint gets a reference to the given ModeReadonlyEndpoint and assigns it to the ReadonlyEndpoint field.
func (o *ModeComponent) SetReadonlyEndpoint(v ModeReadonlyEndpoint) {
	o.ReadonlyEndpoint = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ModeComponent) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.Scripts != nil {
		toSerialize["scripts"] = o.Scripts
	}
	if o.ScriptDescription != nil {
		toSerialize["scriptDescription"] = o.ScriptDescription
	}
	toSerialize["component"] = o.Component
	toSerialize["hideEnpoints"] = o.HideEnpoints
	toSerialize["hideOnCreate"] = o.HideOnCreate
	if o.InstanceTemplate != nil {
		toSerialize["instanceTemplate"] = o.InstanceTemplate
	}
	if o.ServiceRef != nil {
		toSerialize["serviceRef"] = o.ServiceRef
	}
	if o.ReadonlyEndpoint != nil {
		toSerialize["readonlyEndpoint"] = o.ReadonlyEndpoint
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ModeComponent) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Scripts           []ScriptSlot                   `json:"scripts,omitempty"`
		ScriptDescription *LocalizedDescription          `json:"scriptDescription,omitempty"`
		Component         *string                        `json:"component"`
		HideEnpoints      *bool                          `json:"hideEnpoints"`
		HideOnCreate      *bool                          `json:"hideOnCreate"`
		InstanceTemplate  *ModeComponentInstanceTemplate `json:"instanceTemplate,omitempty"`
		ServiceRef        *string                        `json:"serviceRef,omitempty"`
		ReadonlyEndpoint  *ModeReadonlyEndpoint          `json:"readonlyEndpoint,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.Component == nil {
		return fmt.Errorf("required field component missing")
	}
	if all.HideEnpoints == nil {
		return fmt.Errorf("required field hideEnpoints missing")
	}
	if all.HideOnCreate == nil {
		return fmt.Errorf("required field hideOnCreate missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"scripts", "scriptDescription", "component", "hideEnpoints", "hideOnCreate", "instanceTemplate", "serviceRef", "readonlyEndpoint"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Scripts = all.Scripts
	if all.ScriptDescription != nil && all.ScriptDescription.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.ScriptDescription = all.ScriptDescription
	o.Component = *all.Component
	o.HideEnpoints = *all.HideEnpoints
	o.HideOnCreate = *all.HideOnCreate
	if all.InstanceTemplate != nil && all.InstanceTemplate.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.InstanceTemplate = all.InstanceTemplate
	o.ServiceRef = all.ServiceRef
	if all.ReadonlyEndpoint != nil && all.ReadonlyEndpoint.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.ReadonlyEndpoint = all.ReadonlyEndpoint

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
