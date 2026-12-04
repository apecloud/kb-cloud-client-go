// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import "github.com/apecloud/kb-cloud-client-go/api/common"

// ParamTplUpdate paramTplUpdate is the payload to update a parameter template
type ParamTplUpdate struct {
	// The configuration spec that contains the file to update.
	SpecName *string `json:"specName,omitempty"`
	// The configuration file to update. Required when modifying the content of a spec that contains multiple files.
	FileName *string `json:"fileName,omitempty"`
	// Parameter edits by name. Use native arrays for list parameters. The parameter catalog defines the element type and allowed values.
	Parameters map[string]ParameterEditValue `json:"parameters,omitempty"`
	// Specify parameters list to be removed from the template
	ParametersToRemove []string `json:"parametersToRemove,omitempty"`
	// Specify the new name of the parameter template
	NewParamTplName *string `json:"newParamTplName,omitempty"`
	// The description of the parameter template
	Description *string `json:"description,omitempty"`
	// The raw content of the configuration file
	RawContent *string `json:"rawContent,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewParamTplUpdate instantiates a new ParamTplUpdate object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewParamTplUpdate() *ParamTplUpdate {
	this := ParamTplUpdate{}
	return &this
}

// NewParamTplUpdateWithDefaults instantiates a new ParamTplUpdate object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewParamTplUpdateWithDefaults() *ParamTplUpdate {
	this := ParamTplUpdate{}
	return &this
}

// GetSpecName returns the SpecName field value if set, zero value otherwise.
func (o *ParamTplUpdate) GetSpecName() string {
	if o == nil || o.SpecName == nil {
		var ret string
		return ret
	}
	return *o.SpecName
}

// GetSpecNameOk returns a tuple with the SpecName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ParamTplUpdate) GetSpecNameOk() (*string, bool) {
	if o == nil || o.SpecName == nil {
		return nil, false
	}
	return o.SpecName, true
}

// HasSpecName returns a boolean if a field has been set.
func (o *ParamTplUpdate) HasSpecName() bool {
	return o != nil && o.SpecName != nil
}

// SetSpecName gets a reference to the given string and assigns it to the SpecName field.
func (o *ParamTplUpdate) SetSpecName(v string) {
	o.SpecName = &v
}

// GetFileName returns the FileName field value if set, zero value otherwise.
func (o *ParamTplUpdate) GetFileName() string {
	if o == nil || o.FileName == nil {
		var ret string
		return ret
	}
	return *o.FileName
}

// GetFileNameOk returns a tuple with the FileName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ParamTplUpdate) GetFileNameOk() (*string, bool) {
	if o == nil || o.FileName == nil {
		return nil, false
	}
	return o.FileName, true
}

// HasFileName returns a boolean if a field has been set.
func (o *ParamTplUpdate) HasFileName() bool {
	return o != nil && o.FileName != nil
}

// SetFileName gets a reference to the given string and assigns it to the FileName field.
func (o *ParamTplUpdate) SetFileName(v string) {
	o.FileName = &v
}

// GetParameters returns the Parameters field value if set, zero value otherwise.
func (o *ParamTplUpdate) GetParameters() map[string]ParameterEditValue {
	if o == nil || o.Parameters == nil {
		var ret map[string]ParameterEditValue
		return ret
	}
	return o.Parameters
}

// GetParametersOk returns a tuple with the Parameters field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ParamTplUpdate) GetParametersOk() (*map[string]ParameterEditValue, bool) {
	if o == nil || o.Parameters == nil {
		return nil, false
	}
	return &o.Parameters, true
}

// HasParameters returns a boolean if a field has been set.
func (o *ParamTplUpdate) HasParameters() bool {
	return o != nil && o.Parameters != nil
}

// SetParameters gets a reference to the given map[string]ParameterEditValue and assigns it to the Parameters field.
func (o *ParamTplUpdate) SetParameters(v map[string]ParameterEditValue) {
	o.Parameters = v
}

// GetParametersToRemove returns the ParametersToRemove field value if set, zero value otherwise.
func (o *ParamTplUpdate) GetParametersToRemove() []string {
	if o == nil || o.ParametersToRemove == nil {
		var ret []string
		return ret
	}
	return o.ParametersToRemove
}

// GetParametersToRemoveOk returns a tuple with the ParametersToRemove field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ParamTplUpdate) GetParametersToRemoveOk() (*[]string, bool) {
	if o == nil || o.ParametersToRemove == nil {
		return nil, false
	}
	return &o.ParametersToRemove, true
}

// HasParametersToRemove returns a boolean if a field has been set.
func (o *ParamTplUpdate) HasParametersToRemove() bool {
	return o != nil && o.ParametersToRemove != nil
}

// SetParametersToRemove gets a reference to the given []string and assigns it to the ParametersToRemove field.
func (o *ParamTplUpdate) SetParametersToRemove(v []string) {
	o.ParametersToRemove = v
}

// GetNewParamTplName returns the NewParamTplName field value if set, zero value otherwise.
func (o *ParamTplUpdate) GetNewParamTplName() string {
	if o == nil || o.NewParamTplName == nil {
		var ret string
		return ret
	}
	return *o.NewParamTplName
}

// GetNewParamTplNameOk returns a tuple with the NewParamTplName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ParamTplUpdate) GetNewParamTplNameOk() (*string, bool) {
	if o == nil || o.NewParamTplName == nil {
		return nil, false
	}
	return o.NewParamTplName, true
}

// HasNewParamTplName returns a boolean if a field has been set.
func (o *ParamTplUpdate) HasNewParamTplName() bool {
	return o != nil && o.NewParamTplName != nil
}

// SetNewParamTplName gets a reference to the given string and assigns it to the NewParamTplName field.
func (o *ParamTplUpdate) SetNewParamTplName(v string) {
	o.NewParamTplName = &v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *ParamTplUpdate) GetDescription() string {
	if o == nil || o.Description == nil {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ParamTplUpdate) GetDescriptionOk() (*string, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *ParamTplUpdate) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *ParamTplUpdate) SetDescription(v string) {
	o.Description = &v
}

// GetRawContent returns the RawContent field value if set, zero value otherwise.
func (o *ParamTplUpdate) GetRawContent() string {
	if o == nil || o.RawContent == nil {
		var ret string
		return ret
	}
	return *o.RawContent
}

// GetRawContentOk returns a tuple with the RawContent field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ParamTplUpdate) GetRawContentOk() (*string, bool) {
	if o == nil || o.RawContent == nil {
		return nil, false
	}
	return o.RawContent, true
}

// HasRawContent returns a boolean if a field has been set.
func (o *ParamTplUpdate) HasRawContent() bool {
	return o != nil && o.RawContent != nil
}

// SetRawContent gets a reference to the given string and assigns it to the RawContent field.
func (o *ParamTplUpdate) SetRawContent(v string) {
	o.RawContent = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ParamTplUpdate) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.SpecName != nil {
		toSerialize["specName"] = o.SpecName
	}
	if o.FileName != nil {
		toSerialize["fileName"] = o.FileName
	}
	if o.Parameters != nil {
		toSerialize["parameters"] = o.Parameters
	}
	if o.ParametersToRemove != nil {
		toSerialize["parametersToRemove"] = o.ParametersToRemove
	}
	if o.NewParamTplName != nil {
		toSerialize["newParamTplName"] = o.NewParamTplName
	}
	if o.Description != nil {
		toSerialize["description"] = o.Description
	}
	if o.RawContent != nil {
		toSerialize["rawContent"] = o.RawContent
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ParamTplUpdate) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		SpecName           *string                       `json:"specName,omitempty"`
		FileName           *string                       `json:"fileName,omitempty"`
		Parameters         map[string]ParameterEditValue `json:"parameters,omitempty"`
		ParametersToRemove []string                      `json:"parametersToRemove,omitempty"`
		NewParamTplName    *string                       `json:"newParamTplName,omitempty"`
		Description        *string                       `json:"description,omitempty"`
		RawContent         *string                       `json:"rawContent,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"specName", "fileName", "parameters", "parametersToRemove", "newParamTplName", "description", "rawContent"})
	} else {
		return err
	}
	o.SpecName = all.SpecName
	o.FileName = all.FileName
	o.Parameters = all.Parameters
	o.ParametersToRemove = all.ParametersToRemove
	o.NewParamTplName = all.NewParamTplName
	o.Description = all.Description
	o.RawContent = all.RawContent

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
