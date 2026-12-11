// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type ProxySQLAdminSQLResponse struct {
	Columns    []string   `json:"columns"`
	Rows       [][]string `json:"rows"`
	DurationMs int64      `json:"durationMs"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewProxySQLAdminSQLResponse instantiates a new ProxySQLAdminSQLResponse object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewProxySQLAdminSQLResponse(columns []string, rows [][]string, durationMs int64) *ProxySQLAdminSQLResponse {
	this := ProxySQLAdminSQLResponse{}
	this.Columns = columns
	this.Rows = rows
	this.DurationMs = durationMs
	return &this
}

// NewProxySQLAdminSQLResponseWithDefaults instantiates a new ProxySQLAdminSQLResponse object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewProxySQLAdminSQLResponseWithDefaults() *ProxySQLAdminSQLResponse {
	this := ProxySQLAdminSQLResponse{}
	return &this
}

// GetColumns returns the Columns field value.
func (o *ProxySQLAdminSQLResponse) GetColumns() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.Columns
}

// GetColumnsOk returns a tuple with the Columns field value
// and a boolean to check if the value has been set.
func (o *ProxySQLAdminSQLResponse) GetColumnsOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Columns, true
}

// SetColumns sets field value.
func (o *ProxySQLAdminSQLResponse) SetColumns(v []string) {
	o.Columns = v
}

// GetRows returns the Rows field value.
func (o *ProxySQLAdminSQLResponse) GetRows() [][]string {
	if o == nil {
		var ret [][]string
		return ret
	}
	return o.Rows
}

// GetRowsOk returns a tuple with the Rows field value
// and a boolean to check if the value has been set.
func (o *ProxySQLAdminSQLResponse) GetRowsOk() (*[][]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Rows, true
}

// SetRows sets field value.
func (o *ProxySQLAdminSQLResponse) SetRows(v [][]string) {
	o.Rows = v
}

// GetDurationMs returns the DurationMs field value.
func (o *ProxySQLAdminSQLResponse) GetDurationMs() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.DurationMs
}

// GetDurationMsOk returns a tuple with the DurationMs field value
// and a boolean to check if the value has been set.
func (o *ProxySQLAdminSQLResponse) GetDurationMsOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DurationMs, true
}

// SetDurationMs sets field value.
func (o *ProxySQLAdminSQLResponse) SetDurationMs(v int64) {
	o.DurationMs = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ProxySQLAdminSQLResponse) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["columns"] = o.Columns
	toSerialize["rows"] = o.Rows
	toSerialize["durationMs"] = o.DurationMs

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ProxySQLAdminSQLResponse) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Columns    *[]string   `json:"columns"`
		Rows       *[][]string `json:"rows"`
		DurationMs *int64      `json:"durationMs"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.Columns == nil {
		return fmt.Errorf("required field columns missing")
	}
	if all.Rows == nil {
		return fmt.Errorf("required field rows missing")
	}
	if all.DurationMs == nil {
		return fmt.Errorf("required field durationMs missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"columns", "rows", "durationMs"})
	} else {
		return err
	}
	o.Columns = *all.Columns
	o.Rows = *all.Rows
	o.DurationMs = *all.DurationMs

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
