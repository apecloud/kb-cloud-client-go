// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package admin

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type CredentialKeyCluster struct {
	Id              string `json:"id"`
	Name            string `json:"name"`
	OrgName         string `json:"orgName"`
	EnvironmentName string `json:"environmentName"`
	InRecycleBin    bool   `json:"inRecycleBin"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewCredentialKeyCluster instantiates a new CredentialKeyCluster object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewCredentialKeyCluster(id string, name string, orgName string, environmentName string, inRecycleBin bool) *CredentialKeyCluster {
	this := CredentialKeyCluster{}
	this.Id = id
	this.Name = name
	this.OrgName = orgName
	this.EnvironmentName = environmentName
	this.InRecycleBin = inRecycleBin
	return &this
}

// NewCredentialKeyClusterWithDefaults instantiates a new CredentialKeyCluster object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewCredentialKeyClusterWithDefaults() *CredentialKeyCluster {
	this := CredentialKeyCluster{}
	return &this
}

// GetId returns the Id field value.
func (o *CredentialKeyCluster) GetId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *CredentialKeyCluster) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *CredentialKeyCluster) SetId(v string) {
	o.Id = v
}

// GetName returns the Name field value.
func (o *CredentialKeyCluster) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *CredentialKeyCluster) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *CredentialKeyCluster) SetName(v string) {
	o.Name = v
}

// GetOrgName returns the OrgName field value.
func (o *CredentialKeyCluster) GetOrgName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.OrgName
}

// GetOrgNameOk returns a tuple with the OrgName field value
// and a boolean to check if the value has been set.
func (o *CredentialKeyCluster) GetOrgNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.OrgName, true
}

// SetOrgName sets field value.
func (o *CredentialKeyCluster) SetOrgName(v string) {
	o.OrgName = v
}

// GetEnvironmentName returns the EnvironmentName field value.
func (o *CredentialKeyCluster) GetEnvironmentName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.EnvironmentName
}

// GetEnvironmentNameOk returns a tuple with the EnvironmentName field value
// and a boolean to check if the value has been set.
func (o *CredentialKeyCluster) GetEnvironmentNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.EnvironmentName, true
}

// SetEnvironmentName sets field value.
func (o *CredentialKeyCluster) SetEnvironmentName(v string) {
	o.EnvironmentName = v
}

// GetInRecycleBin returns the InRecycleBin field value.
func (o *CredentialKeyCluster) GetInRecycleBin() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.InRecycleBin
}

// GetInRecycleBinOk returns a tuple with the InRecycleBin field value
// and a boolean to check if the value has been set.
func (o *CredentialKeyCluster) GetInRecycleBinOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.InRecycleBin, true
}

// SetInRecycleBin sets field value.
func (o *CredentialKeyCluster) SetInRecycleBin(v bool) {
	o.InRecycleBin = v
}

// MarshalJSON serializes the struct using spec logic.
func (o CredentialKeyCluster) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["id"] = o.Id
	toSerialize["name"] = o.Name
	toSerialize["orgName"] = o.OrgName
	toSerialize["environmentName"] = o.EnvironmentName
	toSerialize["inRecycleBin"] = o.InRecycleBin

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *CredentialKeyCluster) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Id              *string `json:"id"`
		Name            *string `json:"name"`
		OrgName         *string `json:"orgName"`
		EnvironmentName *string `json:"environmentName"`
		InRecycleBin    *bool   `json:"inRecycleBin"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.Id == nil {
		return fmt.Errorf("required field id missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.OrgName == nil {
		return fmt.Errorf("required field orgName missing")
	}
	if all.EnvironmentName == nil {
		return fmt.Errorf("required field environmentName missing")
	}
	if all.InRecycleBin == nil {
		return fmt.Errorf("required field inRecycleBin missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"id", "name", "orgName", "environmentName", "inRecycleBin"})
	} else {
		return err
	}
	o.Id = *all.Id
	o.Name = *all.Name
	o.OrgName = *all.OrgName
	o.EnvironmentName = *all.EnvironmentName
	o.InRecycleBin = *all.InRecycleBin

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
