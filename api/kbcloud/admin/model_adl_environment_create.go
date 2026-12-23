// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package admin

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type AdlEnvironmentCreate struct {
	Name        string  `json:"name"`
	DisplayName string  `json:"displayName"`
	Description *string `json:"description,omitempty"`
	// Type of this environment
	Type          EnvironmentType `json:"type"`
	Organizations []string        `json:"organizations"`
	Provider      string          `json:"provider"`
	Region        string          `json:"region"`
	// Registration settings for an ADL environment.
	Adl AdlRegistration `json:"adl"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewAdlEnvironmentCreate instantiates a new AdlEnvironmentCreate object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAdlEnvironmentCreate(name string, displayName string, typeVar EnvironmentType, organizations []string, provider string, region string, adl AdlRegistration) *AdlEnvironmentCreate {
	this := AdlEnvironmentCreate{}
	this.Name = name
	this.DisplayName = displayName
	this.Type = typeVar
	this.Organizations = organizations
	this.Provider = provider
	this.Region = region
	this.Adl = adl
	return &this
}

// NewAdlEnvironmentCreateWithDefaults instantiates a new AdlEnvironmentCreate object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAdlEnvironmentCreateWithDefaults() *AdlEnvironmentCreate {
	this := AdlEnvironmentCreate{}
	var typeVar EnvironmentType = EnvironmentTypePublic
	this.Type = typeVar
	return &this
}

// GetName returns the Name field value.
func (o *AdlEnvironmentCreate) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *AdlEnvironmentCreate) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *AdlEnvironmentCreate) SetName(v string) {
	o.Name = v
}

// GetDisplayName returns the DisplayName field value.
func (o *AdlEnvironmentCreate) GetDisplayName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.DisplayName
}

// GetDisplayNameOk returns a tuple with the DisplayName field value
// and a boolean to check if the value has been set.
func (o *AdlEnvironmentCreate) GetDisplayNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DisplayName, true
}

// SetDisplayName sets field value.
func (o *AdlEnvironmentCreate) SetDisplayName(v string) {
	o.DisplayName = v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *AdlEnvironmentCreate) GetDescription() string {
	if o == nil || o.Description == nil {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AdlEnvironmentCreate) GetDescriptionOk() (*string, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *AdlEnvironmentCreate) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *AdlEnvironmentCreate) SetDescription(v string) {
	o.Description = &v
}

// GetType returns the Type field value.
func (o *AdlEnvironmentCreate) GetType() EnvironmentType {
	if o == nil {
		var ret EnvironmentType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *AdlEnvironmentCreate) GetTypeOk() (*EnvironmentType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *AdlEnvironmentCreate) SetType(v EnvironmentType) {
	o.Type = v
}

// GetOrganizations returns the Organizations field value.
func (o *AdlEnvironmentCreate) GetOrganizations() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.Organizations
}

// GetOrganizationsOk returns a tuple with the Organizations field value
// and a boolean to check if the value has been set.
func (o *AdlEnvironmentCreate) GetOrganizationsOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Organizations, true
}

// SetOrganizations sets field value.
func (o *AdlEnvironmentCreate) SetOrganizations(v []string) {
	o.Organizations = v
}

// GetProvider returns the Provider field value.
func (o *AdlEnvironmentCreate) GetProvider() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Provider
}

// GetProviderOk returns a tuple with the Provider field value
// and a boolean to check if the value has been set.
func (o *AdlEnvironmentCreate) GetProviderOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Provider, true
}

// SetProvider sets field value.
func (o *AdlEnvironmentCreate) SetProvider(v string) {
	o.Provider = v
}

// GetRegion returns the Region field value.
func (o *AdlEnvironmentCreate) GetRegion() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Region
}

// GetRegionOk returns a tuple with the Region field value
// and a boolean to check if the value has been set.
func (o *AdlEnvironmentCreate) GetRegionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Region, true
}

// SetRegion sets field value.
func (o *AdlEnvironmentCreate) SetRegion(v string) {
	o.Region = v
}

// GetAdl returns the Adl field value.
func (o *AdlEnvironmentCreate) GetAdl() AdlRegistration {
	if o == nil {
		var ret AdlRegistration
		return ret
	}
	return o.Adl
}

// GetAdlOk returns a tuple with the Adl field value
// and a boolean to check if the value has been set.
func (o *AdlEnvironmentCreate) GetAdlOk() (*AdlRegistration, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Adl, true
}

// SetAdl sets field value.
func (o *AdlEnvironmentCreate) SetAdl(v AdlRegistration) {
	o.Adl = v
}

// MarshalJSON serializes the struct using spec logic.
func (o AdlEnvironmentCreate) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["name"] = o.Name
	toSerialize["displayName"] = o.DisplayName
	if o.Description != nil {
		toSerialize["description"] = o.Description
	}
	toSerialize["type"] = o.Type
	toSerialize["organizations"] = o.Organizations
	toSerialize["provider"] = o.Provider
	toSerialize["region"] = o.Region
	toSerialize["adl"] = o.Adl
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AdlEnvironmentCreate) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Name          *string          `json:"name"`
		DisplayName   *string          `json:"displayName"`
		Description   *string          `json:"description,omitempty"`
		Type          *EnvironmentType `json:"type"`
		Organizations *[]string        `json:"organizations"`
		Provider      *string          `json:"provider"`
		Region        *string          `json:"region"`
		Adl           *AdlRegistration `json:"adl"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.DisplayName == nil {
		return fmt.Errorf("required field displayName missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	if all.Organizations == nil {
		return fmt.Errorf("required field organizations missing")
	}
	if all.Provider == nil {
		return fmt.Errorf("required field provider missing")
	}
	if all.Region == nil {
		return fmt.Errorf("required field region missing")
	}
	if all.Adl == nil {
		return fmt.Errorf("required field adl missing")
	}

	hasInvalidField := false
	o.Name = *all.Name
	o.DisplayName = *all.DisplayName
	o.Description = all.Description
	if !all.Type.IsValid() {
		hasInvalidField = true
	} else {
		o.Type = *all.Type
	}
	o.Organizations = *all.Organizations
	o.Provider = *all.Provider
	o.Region = *all.Region
	if all.Adl.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Adl = *all.Adl

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
