// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type ProxySQLAdminSQLRequest struct {
	Sql string `json:"sql"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewProxySQLAdminSQLRequest instantiates a new ProxySQLAdminSQLRequest object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewProxySQLAdminSQLRequest(sql string) *ProxySQLAdminSQLRequest {
	this := ProxySQLAdminSQLRequest{}
	this.Sql = sql
	return &this
}

// NewProxySQLAdminSQLRequestWithDefaults instantiates a new ProxySQLAdminSQLRequest object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewProxySQLAdminSQLRequestWithDefaults() *ProxySQLAdminSQLRequest {
	this := ProxySQLAdminSQLRequest{}
	return &this
}

// GetSql returns the Sql field value.
func (o *ProxySQLAdminSQLRequest) GetSql() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Sql
}

// GetSqlOk returns a tuple with the Sql field value
// and a boolean to check if the value has been set.
func (o *ProxySQLAdminSQLRequest) GetSqlOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Sql, true
}

// SetSql sets field value.
func (o *ProxySQLAdminSQLRequest) SetSql(v string) {
	o.Sql = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ProxySQLAdminSQLRequest) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["sql"] = o.Sql

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ProxySQLAdminSQLRequest) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Sql *string `json:"sql"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.Sql == nil {
		return fmt.Errorf("required field sql missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"sql"})
	} else {
		return err
	}
	o.Sql = *all.Sql

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
