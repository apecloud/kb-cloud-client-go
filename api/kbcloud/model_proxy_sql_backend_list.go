// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type ProxySQLBackendList struct {
	ProxyReachable bool              `json:"proxyReachable"`
	ProxyWarning   *string           `json:"proxyWarning,omitempty"`
	Items          []ProxySQLBackend `json:"items"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewProxySQLBackendList instantiates a new ProxySQLBackendList object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewProxySQLBackendList(proxyReachable bool, items []ProxySQLBackend) *ProxySQLBackendList {
	this := ProxySQLBackendList{}
	this.ProxyReachable = proxyReachable
	this.Items = items
	return &this
}

// NewProxySQLBackendListWithDefaults instantiates a new ProxySQLBackendList object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewProxySQLBackendListWithDefaults() *ProxySQLBackendList {
	this := ProxySQLBackendList{}
	return &this
}

// GetProxyReachable returns the ProxyReachable field value.
func (o *ProxySQLBackendList) GetProxyReachable() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.ProxyReachable
}

// GetProxyReachableOk returns a tuple with the ProxyReachable field value
// and a boolean to check if the value has been set.
func (o *ProxySQLBackendList) GetProxyReachableOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ProxyReachable, true
}

// SetProxyReachable sets field value.
func (o *ProxySQLBackendList) SetProxyReachable(v bool) {
	o.ProxyReachable = v
}

// GetProxyWarning returns the ProxyWarning field value if set, zero value otherwise.
func (o *ProxySQLBackendList) GetProxyWarning() string {
	if o == nil || o.ProxyWarning == nil {
		var ret string
		return ret
	}
	return *o.ProxyWarning
}

// GetProxyWarningOk returns a tuple with the ProxyWarning field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ProxySQLBackendList) GetProxyWarningOk() (*string, bool) {
	if o == nil || o.ProxyWarning == nil {
		return nil, false
	}
	return o.ProxyWarning, true
}

// HasProxyWarning returns a boolean if a field has been set.
func (o *ProxySQLBackendList) HasProxyWarning() bool {
	return o != nil && o.ProxyWarning != nil
}

// SetProxyWarning gets a reference to the given string and assigns it to the ProxyWarning field.
func (o *ProxySQLBackendList) SetProxyWarning(v string) {
	o.ProxyWarning = &v
}

// GetItems returns the Items field value.
func (o *ProxySQLBackendList) GetItems() []ProxySQLBackend {
	if o == nil {
		var ret []ProxySQLBackend
		return ret
	}
	return o.Items
}

// GetItemsOk returns a tuple with the Items field value
// and a boolean to check if the value has been set.
func (o *ProxySQLBackendList) GetItemsOk() (*[]ProxySQLBackend, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Items, true
}

// SetItems sets field value.
func (o *ProxySQLBackendList) SetItems(v []ProxySQLBackend) {
	o.Items = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ProxySQLBackendList) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["proxyReachable"] = o.ProxyReachable
	if o.ProxyWarning != nil {
		toSerialize["proxyWarning"] = o.ProxyWarning
	}
	toSerialize["items"] = o.Items

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ProxySQLBackendList) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ProxyReachable *bool              `json:"proxyReachable"`
		ProxyWarning   *string            `json:"proxyWarning,omitempty"`
		Items          *[]ProxySQLBackend `json:"items"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.ProxyReachable == nil {
		return fmt.Errorf("required field proxyReachable missing")
	}
	if all.Items == nil {
		return fmt.Errorf("required field items missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"proxyReachable", "proxyWarning", "items"})
	} else {
		return err
	}
	o.ProxyReachable = *all.ProxyReachable
	o.ProxyWarning = all.ProxyWarning
	o.Items = *all.Items

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
