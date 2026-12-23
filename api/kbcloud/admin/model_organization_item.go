// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package admin

import (
	"fmt"
	"time"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// OrganizationItem Organization items.
type OrganizationItem struct {
	Id     string    `json:"id"`
	Status OrgStatus `json:"status"`
	// Whether the organization is enabled for user access.
	Enabled        bool                `json:"enabled"`
	ExpiredAt      common.NullableTime `json:"expiredAt"`
	PurgeError     *string             `json:"purgeError,omitempty"`
	AllowedActions []string            `json:"allowedActions"`
	// The name of the organization.
	Name string `json:"name"`
	// The display name of the organization.
	DisplayName string `json:"displayName"`
	// The display name of the creator of the organization.
	Creator *string `json:"creator,omitempty"`
	// The ID of the creator of the organization
	CreatorId *string `json:"creatorID,omitempty"`
	// The total number of clusters in the organization.
	ClusterTotal int32 `json:"clusterTotal"`
	// The time the organization was created.
	CreatedAt time.Time `json:"createdAt"`
	// The description of the organization.
	Description *string `json:"description,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewOrganizationItem instantiates a new OrganizationItem object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewOrganizationItem(id string, status OrgStatus, enabled bool, expiredAt common.NullableTime, allowedActions []string, name string, displayName string, clusterTotal int32, createdAt time.Time) *OrganizationItem {
	this := OrganizationItem{}
	this.Id = id
	this.Status = status
	this.Enabled = enabled
	this.ExpiredAt = expiredAt
	this.AllowedActions = allowedActions
	this.Name = name
	this.DisplayName = displayName
	this.ClusterTotal = clusterTotal
	this.CreatedAt = createdAt
	return &this
}

// NewOrganizationItemWithDefaults instantiates a new OrganizationItem object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewOrganizationItemWithDefaults() *OrganizationItem {
	this := OrganizationItem{}
	return &this
}

// GetId returns the Id field value.
func (o *OrganizationItem) GetId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *OrganizationItem) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *OrganizationItem) SetId(v string) {
	o.Id = v
}

// GetStatus returns the Status field value.
func (o *OrganizationItem) GetStatus() OrgStatus {
	if o == nil {
		var ret OrgStatus
		return ret
	}
	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *OrganizationItem) GetStatusOk() (*OrgStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value.
func (o *OrganizationItem) SetStatus(v OrgStatus) {
	o.Status = v
}

// GetEnabled returns the Enabled field value.
func (o *OrganizationItem) GetEnabled() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.Enabled
}

// GetEnabledOk returns a tuple with the Enabled field value
// and a boolean to check if the value has been set.
func (o *OrganizationItem) GetEnabledOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Enabled, true
}

// SetEnabled sets field value.
func (o *OrganizationItem) SetEnabled(v bool) {
	o.Enabled = v
}

// GetExpiredAt returns the ExpiredAt field value.
// If the value is explicit nil, the zero value for time.Time will be returned.
func (o *OrganizationItem) GetExpiredAt() time.Time {
	if o == nil || o.ExpiredAt.Get() == nil {
		var ret time.Time
		return ret
	}
	return *o.ExpiredAt.Get()
}

// GetExpiredAtOk returns a tuple with the ExpiredAt field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *OrganizationItem) GetExpiredAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return o.ExpiredAt.Get(), o.ExpiredAt.IsSet()
}

// SetExpiredAt sets field value.
func (o *OrganizationItem) SetExpiredAt(v time.Time) {
	o.ExpiredAt.Set(&v)
}

// GetPurgeError returns the PurgeError field value if set, zero value otherwise.
func (o *OrganizationItem) GetPurgeError() string {
	if o == nil || o.PurgeError == nil {
		var ret string
		return ret
	}
	return *o.PurgeError
}

// GetPurgeErrorOk returns a tuple with the PurgeError field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OrganizationItem) GetPurgeErrorOk() (*string, bool) {
	if o == nil || o.PurgeError == nil {
		return nil, false
	}
	return o.PurgeError, true
}

// HasPurgeError returns a boolean if a field has been set.
func (o *OrganizationItem) HasPurgeError() bool {
	return o != nil && o.PurgeError != nil
}

// SetPurgeError gets a reference to the given string and assigns it to the PurgeError field.
func (o *OrganizationItem) SetPurgeError(v string) {
	o.PurgeError = &v
}

// GetAllowedActions returns the AllowedActions field value.
func (o *OrganizationItem) GetAllowedActions() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.AllowedActions
}

// GetAllowedActionsOk returns a tuple with the AllowedActions field value
// and a boolean to check if the value has been set.
func (o *OrganizationItem) GetAllowedActionsOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AllowedActions, true
}

// SetAllowedActions sets field value.
func (o *OrganizationItem) SetAllowedActions(v []string) {
	o.AllowedActions = v
}

// GetName returns the Name field value.
func (o *OrganizationItem) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *OrganizationItem) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *OrganizationItem) SetName(v string) {
	o.Name = v
}

// GetDisplayName returns the DisplayName field value.
func (o *OrganizationItem) GetDisplayName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.DisplayName
}

// GetDisplayNameOk returns a tuple with the DisplayName field value
// and a boolean to check if the value has been set.
func (o *OrganizationItem) GetDisplayNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DisplayName, true
}

// SetDisplayName sets field value.
func (o *OrganizationItem) SetDisplayName(v string) {
	o.DisplayName = v
}

// GetCreator returns the Creator field value if set, zero value otherwise.
func (o *OrganizationItem) GetCreator() string {
	if o == nil || o.Creator == nil {
		var ret string
		return ret
	}
	return *o.Creator
}

// GetCreatorOk returns a tuple with the Creator field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OrganizationItem) GetCreatorOk() (*string, bool) {
	if o == nil || o.Creator == nil {
		return nil, false
	}
	return o.Creator, true
}

// HasCreator returns a boolean if a field has been set.
func (o *OrganizationItem) HasCreator() bool {
	return o != nil && o.Creator != nil
}

// SetCreator gets a reference to the given string and assigns it to the Creator field.
func (o *OrganizationItem) SetCreator(v string) {
	o.Creator = &v
}

// GetCreatorId returns the CreatorId field value if set, zero value otherwise.
func (o *OrganizationItem) GetCreatorId() string {
	if o == nil || o.CreatorId == nil {
		var ret string
		return ret
	}
	return *o.CreatorId
}

// GetCreatorIdOk returns a tuple with the CreatorId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OrganizationItem) GetCreatorIdOk() (*string, bool) {
	if o == nil || o.CreatorId == nil {
		return nil, false
	}
	return o.CreatorId, true
}

// HasCreatorId returns a boolean if a field has been set.
func (o *OrganizationItem) HasCreatorId() bool {
	return o != nil && o.CreatorId != nil
}

// SetCreatorId gets a reference to the given string and assigns it to the CreatorId field.
func (o *OrganizationItem) SetCreatorId(v string) {
	o.CreatorId = &v
}

// GetClusterTotal returns the ClusterTotal field value.
func (o *OrganizationItem) GetClusterTotal() int32 {
	if o == nil {
		var ret int32
		return ret
	}
	return o.ClusterTotal
}

// GetClusterTotalOk returns a tuple with the ClusterTotal field value
// and a boolean to check if the value has been set.
func (o *OrganizationItem) GetClusterTotalOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ClusterTotal, true
}

// SetClusterTotal sets field value.
func (o *OrganizationItem) SetClusterTotal(v int32) {
	o.ClusterTotal = v
}

// GetCreatedAt returns the CreatedAt field value.
func (o *OrganizationItem) GetCreatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *OrganizationItem) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value.
func (o *OrganizationItem) SetCreatedAt(v time.Time) {
	o.CreatedAt = v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *OrganizationItem) GetDescription() string {
	if o == nil || o.Description == nil {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OrganizationItem) GetDescriptionOk() (*string, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *OrganizationItem) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *OrganizationItem) SetDescription(v string) {
	o.Description = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o OrganizationItem) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["id"] = o.Id
	toSerialize["status"] = o.Status
	toSerialize["enabled"] = o.Enabled
	toSerialize["expiredAt"] = o.ExpiredAt.Get()
	if o.PurgeError != nil {
		toSerialize["purgeError"] = o.PurgeError
	}
	toSerialize["allowedActions"] = o.AllowedActions
	toSerialize["name"] = o.Name
	toSerialize["displayName"] = o.DisplayName
	if o.Creator != nil {
		toSerialize["creator"] = o.Creator
	}
	if o.CreatorId != nil {
		toSerialize["creatorID"] = o.CreatorId
	}
	toSerialize["clusterTotal"] = o.ClusterTotal
	if o.CreatedAt.Nanosecond() == 0 {
		toSerialize["createdAt"] = o.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["createdAt"] = o.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	if o.Description != nil {
		toSerialize["description"] = o.Description
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *OrganizationItem) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Id             *string             `json:"id"`
		Status         *OrgStatus          `json:"status"`
		Enabled        *bool               `json:"enabled"`
		ExpiredAt      common.NullableTime `json:"expiredAt"`
		PurgeError     *string             `json:"purgeError,omitempty"`
		AllowedActions *[]string           `json:"allowedActions"`
		Name           *string             `json:"name"`
		DisplayName    *string             `json:"displayName"`
		Creator        *string             `json:"creator,omitempty"`
		CreatorId      *string             `json:"creatorID,omitempty"`
		ClusterTotal   *int32              `json:"clusterTotal"`
		CreatedAt      *time.Time          `json:"createdAt"`
		Description    *string             `json:"description,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.Id == nil {
		return fmt.Errorf("required field id missing")
	}
	if all.Status == nil {
		return fmt.Errorf("required field status missing")
	}
	if all.Enabled == nil {
		return fmt.Errorf("required field enabled missing")
	}
	if !all.ExpiredAt.IsSet() {
		return fmt.Errorf("required field expiredAt missing")
	}
	if all.AllowedActions == nil {
		return fmt.Errorf("required field allowedActions missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.DisplayName == nil {
		return fmt.Errorf("required field displayName missing")
	}
	if all.ClusterTotal == nil {
		return fmt.Errorf("required field clusterTotal missing")
	}
	if all.CreatedAt == nil {
		return fmt.Errorf("required field createdAt missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"id", "status", "enabled", "expiredAt", "purgeError", "allowedActions", "name", "displayName", "creator", "creatorID", "clusterTotal", "createdAt", "description"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Id = *all.Id
	if !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = *all.Status
	}
	o.Enabled = *all.Enabled
	o.ExpiredAt = all.ExpiredAt
	o.PurgeError = all.PurgeError
	o.AllowedActions = *all.AllowedActions
	o.Name = *all.Name
	o.DisplayName = *all.DisplayName
	o.Creator = all.Creator
	o.CreatorId = all.CreatorId
	o.ClusterTotal = *all.ClusterTotal
	o.CreatedAt = *all.CreatedAt
	o.Description = all.Description

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
