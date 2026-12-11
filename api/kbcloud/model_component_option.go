// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type ComponentOption struct {
	// cloud shell type
	CloudShellType *string `json:"cloudShellType,omitempty"`
	// component type
	Name string `json:"name"`
	// Determine whether the componentDef of kb-cluster belongs to this component type through this matching regularization.
	// if not set, componentDef must be equal to component type.
	//
	MatchRegex                *string              `json:"matchRegex,omitempty"`
	Title                     LocalizedDescription `json:"title"`
	Order                     int32                `json:"order"`
	RoleOrder                 []string             `json:"roleOrder,omitempty"`
	DisasterRecoveryRoleOrder []string             `json:"disasterRecoveryRoleOrder,omitempty"`
	// Expose every instance of the component on the primary endpoint instead of
	// selecting `roleOrder[0]`. Use it for engines whose clients can connect to
	// any instance. KubeBlocks requires a roleSelector or podSelector for a
	// component that defines roles; when this is true the expose operation uses
	// a component-level podSelector.
	// The read-only endpoint still selects its configured role.
	//
	ExposeAllInstances *bool                  `json:"exposeAllInstances,omitempty"`
	Version            ComponentOptionVersion `json:"version"`
	// Main component flag
	Main *bool `json:"main,omitempty"`
	// Whether to show the component annotations editor during cluster creation. Omitted or false hides the editor. This is a UI visibility hint and does not restrict the cluster creation API. Applies to this component in every engine mode, including sharding templates, on KubeBlocks 0.9 and 1.0.
	CustomAnnotations *bool `json:"customAnnotations,omitempty"`
	// Whether to show the component labels editor during cluster creation. Omitted or false hides the editor. This is a UI visibility hint and does not restrict the cluster creation API. Applies to this component in every engine mode, including sharding templates, on KubeBlocks 0.9 and 1.0.
	CustomLabels *bool `json:"customLabels,omitempty"`
	// whether the component supports custom secret
	CustomSecret *bool `json:"customSecret,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewComponentOption instantiates a new ComponentOption object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewComponentOption(name string, title LocalizedDescription, order int32, version ComponentOptionVersion) *ComponentOption {
	this := ComponentOption{}
	this.Name = name
	this.Title = title
	this.Order = order
	this.Version = version
	return &this
}

// NewComponentOptionWithDefaults instantiates a new ComponentOption object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewComponentOptionWithDefaults() *ComponentOption {
	this := ComponentOption{}
	return &this
}

// GetCloudShellType returns the CloudShellType field value if set, zero value otherwise.
func (o *ComponentOption) GetCloudShellType() string {
	if o == nil || o.CloudShellType == nil {
		var ret string
		return ret
	}
	return *o.CloudShellType
}

// GetCloudShellTypeOk returns a tuple with the CloudShellType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ComponentOption) GetCloudShellTypeOk() (*string, bool) {
	if o == nil || o.CloudShellType == nil {
		return nil, false
	}
	return o.CloudShellType, true
}

// HasCloudShellType returns a boolean if a field has been set.
func (o *ComponentOption) HasCloudShellType() bool {
	return o != nil && o.CloudShellType != nil
}

// SetCloudShellType gets a reference to the given string and assigns it to the CloudShellType field.
func (o *ComponentOption) SetCloudShellType(v string) {
	o.CloudShellType = &v
}

// GetName returns the Name field value.
func (o *ComponentOption) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *ComponentOption) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *ComponentOption) SetName(v string) {
	o.Name = v
}

// GetMatchRegex returns the MatchRegex field value if set, zero value otherwise.
func (o *ComponentOption) GetMatchRegex() string {
	if o == nil || o.MatchRegex == nil {
		var ret string
		return ret
	}
	return *o.MatchRegex
}

// GetMatchRegexOk returns a tuple with the MatchRegex field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ComponentOption) GetMatchRegexOk() (*string, bool) {
	if o == nil || o.MatchRegex == nil {
		return nil, false
	}
	return o.MatchRegex, true
}

// HasMatchRegex returns a boolean if a field has been set.
func (o *ComponentOption) HasMatchRegex() bool {
	return o != nil && o.MatchRegex != nil
}

// SetMatchRegex gets a reference to the given string and assigns it to the MatchRegex field.
func (o *ComponentOption) SetMatchRegex(v string) {
	o.MatchRegex = &v
}

// GetTitle returns the Title field value.
func (o *ComponentOption) GetTitle() LocalizedDescription {
	if o == nil {
		var ret LocalizedDescription
		return ret
	}
	return o.Title
}

// GetTitleOk returns a tuple with the Title field value
// and a boolean to check if the value has been set.
func (o *ComponentOption) GetTitleOk() (*LocalizedDescription, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Title, true
}

// SetTitle sets field value.
func (o *ComponentOption) SetTitle(v LocalizedDescription) {
	o.Title = v
}

// GetOrder returns the Order field value.
func (o *ComponentOption) GetOrder() int32 {
	if o == nil {
		var ret int32
		return ret
	}
	return o.Order
}

// GetOrderOk returns a tuple with the Order field value
// and a boolean to check if the value has been set.
func (o *ComponentOption) GetOrderOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Order, true
}

// SetOrder sets field value.
func (o *ComponentOption) SetOrder(v int32) {
	o.Order = v
}

// GetRoleOrder returns the RoleOrder field value if set, zero value otherwise.
func (o *ComponentOption) GetRoleOrder() []string {
	if o == nil || o.RoleOrder == nil {
		var ret []string
		return ret
	}
	return o.RoleOrder
}

// GetRoleOrderOk returns a tuple with the RoleOrder field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ComponentOption) GetRoleOrderOk() (*[]string, bool) {
	if o == nil || o.RoleOrder == nil {
		return nil, false
	}
	return &o.RoleOrder, true
}

// HasRoleOrder returns a boolean if a field has been set.
func (o *ComponentOption) HasRoleOrder() bool {
	return o != nil && o.RoleOrder != nil
}

// SetRoleOrder gets a reference to the given []string and assigns it to the RoleOrder field.
func (o *ComponentOption) SetRoleOrder(v []string) {
	o.RoleOrder = v
}

// GetDisasterRecoveryRoleOrder returns the DisasterRecoveryRoleOrder field value if set, zero value otherwise.
func (o *ComponentOption) GetDisasterRecoveryRoleOrder() []string {
	if o == nil || o.DisasterRecoveryRoleOrder == nil {
		var ret []string
		return ret
	}
	return o.DisasterRecoveryRoleOrder
}

// GetDisasterRecoveryRoleOrderOk returns a tuple with the DisasterRecoveryRoleOrder field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ComponentOption) GetDisasterRecoveryRoleOrderOk() (*[]string, bool) {
	if o == nil || o.DisasterRecoveryRoleOrder == nil {
		return nil, false
	}
	return &o.DisasterRecoveryRoleOrder, true
}

// HasDisasterRecoveryRoleOrder returns a boolean if a field has been set.
func (o *ComponentOption) HasDisasterRecoveryRoleOrder() bool {
	return o != nil && o.DisasterRecoveryRoleOrder != nil
}

// SetDisasterRecoveryRoleOrder gets a reference to the given []string and assigns it to the DisasterRecoveryRoleOrder field.
func (o *ComponentOption) SetDisasterRecoveryRoleOrder(v []string) {
	o.DisasterRecoveryRoleOrder = v
}

// GetExposeAllInstances returns the ExposeAllInstances field value if set, zero value otherwise.
func (o *ComponentOption) GetExposeAllInstances() bool {
	if o == nil || o.ExposeAllInstances == nil {
		var ret bool
		return ret
	}
	return *o.ExposeAllInstances
}

// GetExposeAllInstancesOk returns a tuple with the ExposeAllInstances field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ComponentOption) GetExposeAllInstancesOk() (*bool, bool) {
	if o == nil || o.ExposeAllInstances == nil {
		return nil, false
	}
	return o.ExposeAllInstances, true
}

// HasExposeAllInstances returns a boolean if a field has been set.
func (o *ComponentOption) HasExposeAllInstances() bool {
	return o != nil && o.ExposeAllInstances != nil
}

// SetExposeAllInstances gets a reference to the given bool and assigns it to the ExposeAllInstances field.
func (o *ComponentOption) SetExposeAllInstances(v bool) {
	o.ExposeAllInstances = &v
}

// GetVersion returns the Version field value.
func (o *ComponentOption) GetVersion() ComponentOptionVersion {
	if o == nil {
		var ret ComponentOptionVersion
		return ret
	}
	return o.Version
}

// GetVersionOk returns a tuple with the Version field value
// and a boolean to check if the value has been set.
func (o *ComponentOption) GetVersionOk() (*ComponentOptionVersion, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Version, true
}

// SetVersion sets field value.
func (o *ComponentOption) SetVersion(v ComponentOptionVersion) {
	o.Version = v
}

// GetMain returns the Main field value if set, zero value otherwise.
func (o *ComponentOption) GetMain() bool {
	if o == nil || o.Main == nil {
		var ret bool
		return ret
	}
	return *o.Main
}

// GetMainOk returns a tuple with the Main field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ComponentOption) GetMainOk() (*bool, bool) {
	if o == nil || o.Main == nil {
		return nil, false
	}
	return o.Main, true
}

// HasMain returns a boolean if a field has been set.
func (o *ComponentOption) HasMain() bool {
	return o != nil && o.Main != nil
}

// SetMain gets a reference to the given bool and assigns it to the Main field.
func (o *ComponentOption) SetMain(v bool) {
	o.Main = &v
}

// GetCustomAnnotations returns the CustomAnnotations field value if set, zero value otherwise.
func (o *ComponentOption) GetCustomAnnotations() bool {
	if o == nil || o.CustomAnnotations == nil {
		var ret bool
		return ret
	}
	return *o.CustomAnnotations
}

// GetCustomAnnotationsOk returns a tuple with the CustomAnnotations field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ComponentOption) GetCustomAnnotationsOk() (*bool, bool) {
	if o == nil || o.CustomAnnotations == nil {
		return nil, false
	}
	return o.CustomAnnotations, true
}

// HasCustomAnnotations returns a boolean if a field has been set.
func (o *ComponentOption) HasCustomAnnotations() bool {
	return o != nil && o.CustomAnnotations != nil
}

// SetCustomAnnotations gets a reference to the given bool and assigns it to the CustomAnnotations field.
func (o *ComponentOption) SetCustomAnnotations(v bool) {
	o.CustomAnnotations = &v
}

// GetCustomLabels returns the CustomLabels field value if set, zero value otherwise.
func (o *ComponentOption) GetCustomLabels() bool {
	if o == nil || o.CustomLabels == nil {
		var ret bool
		return ret
	}
	return *o.CustomLabels
}

// GetCustomLabelsOk returns a tuple with the CustomLabels field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ComponentOption) GetCustomLabelsOk() (*bool, bool) {
	if o == nil || o.CustomLabels == nil {
		return nil, false
	}
	return o.CustomLabels, true
}

// HasCustomLabels returns a boolean if a field has been set.
func (o *ComponentOption) HasCustomLabels() bool {
	return o != nil && o.CustomLabels != nil
}

// SetCustomLabels gets a reference to the given bool and assigns it to the CustomLabels field.
func (o *ComponentOption) SetCustomLabels(v bool) {
	o.CustomLabels = &v
}

// GetCustomSecret returns the CustomSecret field value if set, zero value otherwise.
func (o *ComponentOption) GetCustomSecret() bool {
	if o == nil || o.CustomSecret == nil {
		var ret bool
		return ret
	}
	return *o.CustomSecret
}

// GetCustomSecretOk returns a tuple with the CustomSecret field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ComponentOption) GetCustomSecretOk() (*bool, bool) {
	if o == nil || o.CustomSecret == nil {
		return nil, false
	}
	return o.CustomSecret, true
}

// HasCustomSecret returns a boolean if a field has been set.
func (o *ComponentOption) HasCustomSecret() bool {
	return o != nil && o.CustomSecret != nil
}

// SetCustomSecret gets a reference to the given bool and assigns it to the CustomSecret field.
func (o *ComponentOption) SetCustomSecret(v bool) {
	o.CustomSecret = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ComponentOption) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.CloudShellType != nil {
		toSerialize["cloudShellType"] = o.CloudShellType
	}
	toSerialize["name"] = o.Name
	if o.MatchRegex != nil {
		toSerialize["matchRegex"] = o.MatchRegex
	}
	toSerialize["title"] = o.Title
	toSerialize["order"] = o.Order
	if o.RoleOrder != nil {
		toSerialize["roleOrder"] = o.RoleOrder
	}
	if o.DisasterRecoveryRoleOrder != nil {
		toSerialize["disasterRecoveryRoleOrder"] = o.DisasterRecoveryRoleOrder
	}
	if o.ExposeAllInstances != nil {
		toSerialize["exposeAllInstances"] = o.ExposeAllInstances
	}
	toSerialize["version"] = o.Version
	if o.Main != nil {
		toSerialize["main"] = o.Main
	}
	if o.CustomAnnotations != nil {
		toSerialize["customAnnotations"] = o.CustomAnnotations
	}
	if o.CustomLabels != nil {
		toSerialize["customLabels"] = o.CustomLabels
	}
	if o.CustomSecret != nil {
		toSerialize["customSecret"] = o.CustomSecret
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ComponentOption) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CloudShellType            *string                 `json:"cloudShellType,omitempty"`
		Name                      *string                 `json:"name"`
		MatchRegex                *string                 `json:"matchRegex,omitempty"`
		Title                     *LocalizedDescription   `json:"title"`
		Order                     *int32                  `json:"order"`
		RoleOrder                 []string                `json:"roleOrder,omitempty"`
		DisasterRecoveryRoleOrder []string                `json:"disasterRecoveryRoleOrder,omitempty"`
		ExposeAllInstances        *bool                   `json:"exposeAllInstances,omitempty"`
		Version                   *ComponentOptionVersion `json:"version"`
		Main                      *bool                   `json:"main,omitempty"`
		CustomAnnotations         *bool                   `json:"customAnnotations,omitempty"`
		CustomLabels              *bool                   `json:"customLabels,omitempty"`
		CustomSecret              *bool                   `json:"customSecret,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.Title == nil {
		return fmt.Errorf("required field title missing")
	}
	if all.Order == nil {
		return fmt.Errorf("required field order missing")
	}
	if all.Version == nil {
		return fmt.Errorf("required field version missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"cloudShellType", "name", "matchRegex", "title", "order", "roleOrder", "disasterRecoveryRoleOrder", "exposeAllInstances", "version", "main", "customAnnotations", "customLabels", "customSecret"})
	} else {
		return err
	}

	hasInvalidField := false
	o.CloudShellType = all.CloudShellType
	o.Name = *all.Name
	o.MatchRegex = all.MatchRegex
	if all.Title.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Title = *all.Title
	o.Order = *all.Order
	o.RoleOrder = all.RoleOrder
	o.DisasterRecoveryRoleOrder = all.DisasterRecoveryRoleOrder
	o.ExposeAllInstances = all.ExposeAllInstances
	if all.Version.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Version = *all.Version
	o.Main = all.Main
	o.CustomAnnotations = all.CustomAnnotations
	o.CustomLabels = all.CustomLabels
	o.CustomSecret = all.CustomSecret

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
