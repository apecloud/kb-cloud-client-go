// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import "github.com/apecloud/kb-cloud-client-go/api/common"

// AutoInspectionPatch Partial update of an inspection plan. Every field is optional; omitted fields keep their stored values and explicit zero values are applied. An explicit schedule resets its components. A request containing both a schedule and components is accepted only if all submitted schedule fields match the stored plan. resourceType, resourceID, resourceName, orgName and creator are immutable: submitting values different from the stored plan returns 400. To move a plan to another target, delete it and create a new one.
type AutoInspectionPatch struct {
	ResourceType *AutoInspectionPatchResourceType `json:"resourceType,omitempty"`
	ResourceId   *string                          `json:"resourceID,omitempty"`
	ResourceName *string                          `json:"resourceName,omitempty"`
	OrgName      *string                          `json:"orgName,omitempty"`
	Creator      *string                          `json:"creator,omitempty"`
	Schedule     *string                          `json:"schedule,omitempty"`
	RunEvery     *AutoInspectionPatchRunEvery     `json:"runEvery,omitempty"`
	DaysOfWeek   []int32                          `json:"daysOfWeek,omitempty"`
	DaysOfMonth  []int32                          `json:"daysOfMonth,omitempty"`
	Hour         *int32                           `json:"hour,omitempty"`
	Minute       *int32                           `json:"minute,omitempty"`
	SavedDays    *int32                           `json:"savedDays,omitempty"`
	Enabled      *bool                            `json:"enabled,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAutoInspectionPatch instantiates a new AutoInspectionPatch object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAutoInspectionPatch() *AutoInspectionPatch {
	this := AutoInspectionPatch{}
	return &this
}

// NewAutoInspectionPatchWithDefaults instantiates a new AutoInspectionPatch object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAutoInspectionPatchWithDefaults() *AutoInspectionPatch {
	this := AutoInspectionPatch{}
	return &this
}

// GetResourceType returns the ResourceType field value if set, zero value otherwise.
func (o *AutoInspectionPatch) GetResourceType() AutoInspectionPatchResourceType {
	if o == nil || o.ResourceType == nil {
		var ret AutoInspectionPatchResourceType
		return ret
	}
	return *o.ResourceType
}

// GetResourceTypeOk returns a tuple with the ResourceType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AutoInspectionPatch) GetResourceTypeOk() (*AutoInspectionPatchResourceType, bool) {
	if o == nil || o.ResourceType == nil {
		return nil, false
	}
	return o.ResourceType, true
}

// HasResourceType returns a boolean if a field has been set.
func (o *AutoInspectionPatch) HasResourceType() bool {
	return o != nil && o.ResourceType != nil
}

// SetResourceType gets a reference to the given AutoInspectionPatchResourceType and assigns it to the ResourceType field.
func (o *AutoInspectionPatch) SetResourceType(v AutoInspectionPatchResourceType) {
	o.ResourceType = &v
}

// GetResourceId returns the ResourceId field value if set, zero value otherwise.
func (o *AutoInspectionPatch) GetResourceId() string {
	if o == nil || o.ResourceId == nil {
		var ret string
		return ret
	}
	return *o.ResourceId
}

// GetResourceIdOk returns a tuple with the ResourceId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AutoInspectionPatch) GetResourceIdOk() (*string, bool) {
	if o == nil || o.ResourceId == nil {
		return nil, false
	}
	return o.ResourceId, true
}

// HasResourceId returns a boolean if a field has been set.
func (o *AutoInspectionPatch) HasResourceId() bool {
	return o != nil && o.ResourceId != nil
}

// SetResourceId gets a reference to the given string and assigns it to the ResourceId field.
func (o *AutoInspectionPatch) SetResourceId(v string) {
	o.ResourceId = &v
}

// GetResourceName returns the ResourceName field value if set, zero value otherwise.
func (o *AutoInspectionPatch) GetResourceName() string {
	if o == nil || o.ResourceName == nil {
		var ret string
		return ret
	}
	return *o.ResourceName
}

// GetResourceNameOk returns a tuple with the ResourceName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AutoInspectionPatch) GetResourceNameOk() (*string, bool) {
	if o == nil || o.ResourceName == nil {
		return nil, false
	}
	return o.ResourceName, true
}

// HasResourceName returns a boolean if a field has been set.
func (o *AutoInspectionPatch) HasResourceName() bool {
	return o != nil && o.ResourceName != nil
}

// SetResourceName gets a reference to the given string and assigns it to the ResourceName field.
func (o *AutoInspectionPatch) SetResourceName(v string) {
	o.ResourceName = &v
}

// GetOrgName returns the OrgName field value if set, zero value otherwise.
func (o *AutoInspectionPatch) GetOrgName() string {
	if o == nil || o.OrgName == nil {
		var ret string
		return ret
	}
	return *o.OrgName
}

// GetOrgNameOk returns a tuple with the OrgName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AutoInspectionPatch) GetOrgNameOk() (*string, bool) {
	if o == nil || o.OrgName == nil {
		return nil, false
	}
	return o.OrgName, true
}

// HasOrgName returns a boolean if a field has been set.
func (o *AutoInspectionPatch) HasOrgName() bool {
	return o != nil && o.OrgName != nil
}

// SetOrgName gets a reference to the given string and assigns it to the OrgName field.
func (o *AutoInspectionPatch) SetOrgName(v string) {
	o.OrgName = &v
}

// GetCreator returns the Creator field value if set, zero value otherwise.
func (o *AutoInspectionPatch) GetCreator() string {
	if o == nil || o.Creator == nil {
		var ret string
		return ret
	}
	return *o.Creator
}

// GetCreatorOk returns a tuple with the Creator field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AutoInspectionPatch) GetCreatorOk() (*string, bool) {
	if o == nil || o.Creator == nil {
		return nil, false
	}
	return o.Creator, true
}

// HasCreator returns a boolean if a field has been set.
func (o *AutoInspectionPatch) HasCreator() bool {
	return o != nil && o.Creator != nil
}

// SetCreator gets a reference to the given string and assigns it to the Creator field.
func (o *AutoInspectionPatch) SetCreator(v string) {
	o.Creator = &v
}

// GetSchedule returns the Schedule field value if set, zero value otherwise.
func (o *AutoInspectionPatch) GetSchedule() string {
	if o == nil || o.Schedule == nil {
		var ret string
		return ret
	}
	return *o.Schedule
}

// GetScheduleOk returns a tuple with the Schedule field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AutoInspectionPatch) GetScheduleOk() (*string, bool) {
	if o == nil || o.Schedule == nil {
		return nil, false
	}
	return o.Schedule, true
}

// HasSchedule returns a boolean if a field has been set.
func (o *AutoInspectionPatch) HasSchedule() bool {
	return o != nil && o.Schedule != nil
}

// SetSchedule gets a reference to the given string and assigns it to the Schedule field.
func (o *AutoInspectionPatch) SetSchedule(v string) {
	o.Schedule = &v
}

// GetRunEvery returns the RunEvery field value if set, zero value otherwise.
func (o *AutoInspectionPatch) GetRunEvery() AutoInspectionPatchRunEvery {
	if o == nil || o.RunEvery == nil {
		var ret AutoInspectionPatchRunEvery
		return ret
	}
	return *o.RunEvery
}

// GetRunEveryOk returns a tuple with the RunEvery field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AutoInspectionPatch) GetRunEveryOk() (*AutoInspectionPatchRunEvery, bool) {
	if o == nil || o.RunEvery == nil {
		return nil, false
	}
	return o.RunEvery, true
}

// HasRunEvery returns a boolean if a field has been set.
func (o *AutoInspectionPatch) HasRunEvery() bool {
	return o != nil && o.RunEvery != nil
}

// SetRunEvery gets a reference to the given AutoInspectionPatchRunEvery and assigns it to the RunEvery field.
func (o *AutoInspectionPatch) SetRunEvery(v AutoInspectionPatchRunEvery) {
	o.RunEvery = &v
}

// GetDaysOfWeek returns the DaysOfWeek field value if set, zero value otherwise.
func (o *AutoInspectionPatch) GetDaysOfWeek() []int32 {
	if o == nil || o.DaysOfWeek == nil {
		var ret []int32
		return ret
	}
	return o.DaysOfWeek
}

// GetDaysOfWeekOk returns a tuple with the DaysOfWeek field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AutoInspectionPatch) GetDaysOfWeekOk() (*[]int32, bool) {
	if o == nil || o.DaysOfWeek == nil {
		return nil, false
	}
	return &o.DaysOfWeek, true
}

// HasDaysOfWeek returns a boolean if a field has been set.
func (o *AutoInspectionPatch) HasDaysOfWeek() bool {
	return o != nil && o.DaysOfWeek != nil
}

// SetDaysOfWeek gets a reference to the given []int32 and assigns it to the DaysOfWeek field.
func (o *AutoInspectionPatch) SetDaysOfWeek(v []int32) {
	o.DaysOfWeek = v
}

// GetDaysOfMonth returns the DaysOfMonth field value if set, zero value otherwise.
func (o *AutoInspectionPatch) GetDaysOfMonth() []int32 {
	if o == nil || o.DaysOfMonth == nil {
		var ret []int32
		return ret
	}
	return o.DaysOfMonth
}

// GetDaysOfMonthOk returns a tuple with the DaysOfMonth field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AutoInspectionPatch) GetDaysOfMonthOk() (*[]int32, bool) {
	if o == nil || o.DaysOfMonth == nil {
		return nil, false
	}
	return &o.DaysOfMonth, true
}

// HasDaysOfMonth returns a boolean if a field has been set.
func (o *AutoInspectionPatch) HasDaysOfMonth() bool {
	return o != nil && o.DaysOfMonth != nil
}

// SetDaysOfMonth gets a reference to the given []int32 and assigns it to the DaysOfMonth field.
func (o *AutoInspectionPatch) SetDaysOfMonth(v []int32) {
	o.DaysOfMonth = v
}

// GetHour returns the Hour field value if set, zero value otherwise.
func (o *AutoInspectionPatch) GetHour() int32 {
	if o == nil || o.Hour == nil {
		var ret int32
		return ret
	}
	return *o.Hour
}

// GetHourOk returns a tuple with the Hour field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AutoInspectionPatch) GetHourOk() (*int32, bool) {
	if o == nil || o.Hour == nil {
		return nil, false
	}
	return o.Hour, true
}

// HasHour returns a boolean if a field has been set.
func (o *AutoInspectionPatch) HasHour() bool {
	return o != nil && o.Hour != nil
}

// SetHour gets a reference to the given int32 and assigns it to the Hour field.
func (o *AutoInspectionPatch) SetHour(v int32) {
	o.Hour = &v
}

// GetMinute returns the Minute field value if set, zero value otherwise.
func (o *AutoInspectionPatch) GetMinute() int32 {
	if o == nil || o.Minute == nil {
		var ret int32
		return ret
	}
	return *o.Minute
}

// GetMinuteOk returns a tuple with the Minute field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AutoInspectionPatch) GetMinuteOk() (*int32, bool) {
	if o == nil || o.Minute == nil {
		return nil, false
	}
	return o.Minute, true
}

// HasMinute returns a boolean if a field has been set.
func (o *AutoInspectionPatch) HasMinute() bool {
	return o != nil && o.Minute != nil
}

// SetMinute gets a reference to the given int32 and assigns it to the Minute field.
func (o *AutoInspectionPatch) SetMinute(v int32) {
	o.Minute = &v
}

// GetSavedDays returns the SavedDays field value if set, zero value otherwise.
func (o *AutoInspectionPatch) GetSavedDays() int32 {
	if o == nil || o.SavedDays == nil {
		var ret int32
		return ret
	}
	return *o.SavedDays
}

// GetSavedDaysOk returns a tuple with the SavedDays field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AutoInspectionPatch) GetSavedDaysOk() (*int32, bool) {
	if o == nil || o.SavedDays == nil {
		return nil, false
	}
	return o.SavedDays, true
}

// HasSavedDays returns a boolean if a field has been set.
func (o *AutoInspectionPatch) HasSavedDays() bool {
	return o != nil && o.SavedDays != nil
}

// SetSavedDays gets a reference to the given int32 and assigns it to the SavedDays field.
func (o *AutoInspectionPatch) SetSavedDays(v int32) {
	o.SavedDays = &v
}

// GetEnabled returns the Enabled field value if set, zero value otherwise.
func (o *AutoInspectionPatch) GetEnabled() bool {
	if o == nil || o.Enabled == nil {
		var ret bool
		return ret
	}
	return *o.Enabled
}

// GetEnabledOk returns a tuple with the Enabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AutoInspectionPatch) GetEnabledOk() (*bool, bool) {
	if o == nil || o.Enabled == nil {
		return nil, false
	}
	return o.Enabled, true
}

// HasEnabled returns a boolean if a field has been set.
func (o *AutoInspectionPatch) HasEnabled() bool {
	return o != nil && o.Enabled != nil
}

// SetEnabled gets a reference to the given bool and assigns it to the Enabled field.
func (o *AutoInspectionPatch) SetEnabled(v bool) {
	o.Enabled = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o AutoInspectionPatch) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	if o.ResourceType != nil {
		toSerialize["resourceType"] = o.ResourceType
	}
	if o.ResourceId != nil {
		toSerialize["resourceID"] = o.ResourceId
	}
	if o.ResourceName != nil {
		toSerialize["resourceName"] = o.ResourceName
	}
	if o.OrgName != nil {
		toSerialize["orgName"] = o.OrgName
	}
	if o.Creator != nil {
		toSerialize["creator"] = o.Creator
	}
	if o.Schedule != nil {
		toSerialize["schedule"] = o.Schedule
	}
	if o.RunEvery != nil {
		toSerialize["runEvery"] = o.RunEvery
	}
	if o.DaysOfWeek != nil {
		toSerialize["daysOfWeek"] = o.DaysOfWeek
	}
	if o.DaysOfMonth != nil {
		toSerialize["daysOfMonth"] = o.DaysOfMonth
	}
	if o.Hour != nil {
		toSerialize["hour"] = o.Hour
	}
	if o.Minute != nil {
		toSerialize["minute"] = o.Minute
	}
	if o.SavedDays != nil {
		toSerialize["savedDays"] = o.SavedDays
	}
	if o.Enabled != nil {
		toSerialize["enabled"] = o.Enabled
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AutoInspectionPatch) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ResourceType *AutoInspectionPatchResourceType `json:"resourceType,omitempty"`
		ResourceId   *string                          `json:"resourceID,omitempty"`
		ResourceName *string                          `json:"resourceName,omitempty"`
		OrgName      *string                          `json:"orgName,omitempty"`
		Creator      *string                          `json:"creator,omitempty"`
		Schedule     *string                          `json:"schedule,omitempty"`
		RunEvery     *AutoInspectionPatchRunEvery     `json:"runEvery,omitempty"`
		DaysOfWeek   []int32                          `json:"daysOfWeek,omitempty"`
		DaysOfMonth  []int32                          `json:"daysOfMonth,omitempty"`
		Hour         *int32                           `json:"hour,omitempty"`
		Minute       *int32                           `json:"minute,omitempty"`
		SavedDays    *int32                           `json:"savedDays,omitempty"`
		Enabled      *bool                            `json:"enabled,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"resourceType", "resourceID", "resourceName", "orgName", "creator", "schedule", "runEvery", "daysOfWeek", "daysOfMonth", "hour", "minute", "savedDays", "enabled"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.ResourceType != nil && all.ResourceType.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.ResourceType = all.ResourceType
	o.ResourceId = all.ResourceId
	o.ResourceName = all.ResourceName
	o.OrgName = all.OrgName
	o.Creator = all.Creator
	o.Schedule = all.Schedule
	if all.RunEvery != nil && all.RunEvery.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.RunEvery = all.RunEvery
	o.DaysOfWeek = all.DaysOfWeek
	o.DaysOfMonth = all.DaysOfMonth
	o.Hour = all.Hour
	o.Minute = all.Minute
	o.SavedDays = all.SavedDays
	o.Enabled = all.Enabled

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
