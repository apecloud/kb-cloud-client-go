// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type ProxySQLBackendCreate struct {
	TargetClusterName  string `json:"targetClusterName"`
	SyncDefaultAccount *bool  `json:"syncDefaultAccount,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewProxySQLBackendCreate instantiates a new ProxySQLBackendCreate object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewProxySQLBackendCreate(targetClusterName string) *ProxySQLBackendCreate {
	this := ProxySQLBackendCreate{}
	this.TargetClusterName = targetClusterName
	return &this
}

// NewProxySQLBackendCreateWithDefaults instantiates a new ProxySQLBackendCreate object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewProxySQLBackendCreateWithDefaults() *ProxySQLBackendCreate {
	this := ProxySQLBackendCreate{}
	return &this
}

// GetTargetClusterName returns the TargetClusterName field value.
func (o *ProxySQLBackendCreate) GetTargetClusterName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.TargetClusterName
}

// GetTargetClusterNameOk returns a tuple with the TargetClusterName field value
// and a boolean to check if the value has been set.
func (o *ProxySQLBackendCreate) GetTargetClusterNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.TargetClusterName, true
}

// SetTargetClusterName sets field value.
func (o *ProxySQLBackendCreate) SetTargetClusterName(v string) {
	o.TargetClusterName = v
}

// GetSyncDefaultAccount returns the SyncDefaultAccount field value if set, zero value otherwise.
func (o *ProxySQLBackendCreate) GetSyncDefaultAccount() bool {
	if o == nil || o.SyncDefaultAccount == nil {
		var ret bool
		return ret
	}
	return *o.SyncDefaultAccount
}

// GetSyncDefaultAccountOk returns a tuple with the SyncDefaultAccount field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ProxySQLBackendCreate) GetSyncDefaultAccountOk() (*bool, bool) {
	if o == nil || o.SyncDefaultAccount == nil {
		return nil, false
	}
	return o.SyncDefaultAccount, true
}

// HasSyncDefaultAccount returns a boolean if a field has been set.
func (o *ProxySQLBackendCreate) HasSyncDefaultAccount() bool {
	return o != nil && o.SyncDefaultAccount != nil
}

// SetSyncDefaultAccount gets a reference to the given bool and assigns it to the SyncDefaultAccount field.
func (o *ProxySQLBackendCreate) SetSyncDefaultAccount(v bool) {
	o.SyncDefaultAccount = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ProxySQLBackendCreate) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["targetClusterName"] = o.TargetClusterName
	if o.SyncDefaultAccount != nil {
		toSerialize["syncDefaultAccount"] = o.SyncDefaultAccount
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ProxySQLBackendCreate) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		TargetClusterName  *string `json:"targetClusterName"`
		SyncDefaultAccount *bool   `json:"syncDefaultAccount,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.TargetClusterName == nil {
		return fmt.Errorf("required field targetClusterName missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"targetClusterName", "syncDefaultAccount"})
	} else {
		return err
	}
	o.TargetClusterName = *all.TargetClusterName
	o.SyncDefaultAccount = all.SyncDefaultAccount

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
