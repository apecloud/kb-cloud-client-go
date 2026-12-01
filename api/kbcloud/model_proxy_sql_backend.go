// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"
	"time"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type ProxySQLBackend struct {
	ClusterId              string                    `json:"clusterId"`
	ClusterName            string                    `json:"clusterName"`
	Engine                 string                    `json:"engine"`
	Protocol               ProxySQLProtocol          `json:"protocol"`
	Mode                   *string                   `json:"mode,omitempty"`
	Version                *string                   `json:"version,omitempty"`
	ClusterStatus          *string                   `json:"clusterStatus,omitempty"`
	WriterHostgroup        int32                     `json:"writerHostgroup"`
	ReaderHostgroup        int32                     `json:"readerHostgroup"`
	SyncDefaultAccount     bool                      `json:"syncDefaultAccount"`
	DefaultAccountUsername *string                   `json:"defaultAccountUsername,omitempty"`
	SyncedAt               *time.Time                `json:"syncedAt,omitempty"`
	ReadWriteEndpoint      *ProxySQLEndpointSummary  `json:"readWriteEndpoint,omitempty"`
	ReadOnlyEndpoint       *ProxySQLEndpointSummary  `json:"readOnlyEndpoint,omitempty"`
	SyncStatus             ProxySQLBackendSyncStatus `json:"syncStatus"`
	SyncMessage            *string                   `json:"syncMessage,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewProxySQLBackend instantiates a new ProxySQLBackend object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewProxySQLBackend(clusterId string, clusterName string, engine string, protocol ProxySQLProtocol, writerHostgroup int32, readerHostgroup int32, syncDefaultAccount bool, syncStatus ProxySQLBackendSyncStatus) *ProxySQLBackend {
	this := ProxySQLBackend{}
	this.ClusterId = clusterId
	this.ClusterName = clusterName
	this.Engine = engine
	this.Protocol = protocol
	this.WriterHostgroup = writerHostgroup
	this.ReaderHostgroup = readerHostgroup
	this.SyncDefaultAccount = syncDefaultAccount
	this.SyncStatus = syncStatus
	return &this
}

// NewProxySQLBackendWithDefaults instantiates a new ProxySQLBackend object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewProxySQLBackendWithDefaults() *ProxySQLBackend {
	this := ProxySQLBackend{}
	return &this
}

// GetClusterId returns the ClusterId field value.
func (o *ProxySQLBackend) GetClusterId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.ClusterId
}

// GetClusterIdOk returns a tuple with the ClusterId field value
// and a boolean to check if the value has been set.
func (o *ProxySQLBackend) GetClusterIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ClusterId, true
}

// SetClusterId sets field value.
func (o *ProxySQLBackend) SetClusterId(v string) {
	o.ClusterId = v
}

// GetClusterName returns the ClusterName field value.
func (o *ProxySQLBackend) GetClusterName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.ClusterName
}

// GetClusterNameOk returns a tuple with the ClusterName field value
// and a boolean to check if the value has been set.
func (o *ProxySQLBackend) GetClusterNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ClusterName, true
}

// SetClusterName sets field value.
func (o *ProxySQLBackend) SetClusterName(v string) {
	o.ClusterName = v
}

// GetEngine returns the Engine field value.
func (o *ProxySQLBackend) GetEngine() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Engine
}

// GetEngineOk returns a tuple with the Engine field value
// and a boolean to check if the value has been set.
func (o *ProxySQLBackend) GetEngineOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Engine, true
}

// SetEngine sets field value.
func (o *ProxySQLBackend) SetEngine(v string) {
	o.Engine = v
}

// GetProtocol returns the Protocol field value.
func (o *ProxySQLBackend) GetProtocol() ProxySQLProtocol {
	if o == nil {
		var ret ProxySQLProtocol
		return ret
	}
	return o.Protocol
}

// GetProtocolOk returns a tuple with the Protocol field value
// and a boolean to check if the value has been set.
func (o *ProxySQLBackend) GetProtocolOk() (*ProxySQLProtocol, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Protocol, true
}

// SetProtocol sets field value.
func (o *ProxySQLBackend) SetProtocol(v ProxySQLProtocol) {
	o.Protocol = v
}

// GetMode returns the Mode field value if set, zero value otherwise.
func (o *ProxySQLBackend) GetMode() string {
	if o == nil || o.Mode == nil {
		var ret string
		return ret
	}
	return *o.Mode
}

// GetModeOk returns a tuple with the Mode field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ProxySQLBackend) GetModeOk() (*string, bool) {
	if o == nil || o.Mode == nil {
		return nil, false
	}
	return o.Mode, true
}

// HasMode returns a boolean if a field has been set.
func (o *ProxySQLBackend) HasMode() bool {
	return o != nil && o.Mode != nil
}

// SetMode gets a reference to the given string and assigns it to the Mode field.
func (o *ProxySQLBackend) SetMode(v string) {
	o.Mode = &v
}

// GetVersion returns the Version field value if set, zero value otherwise.
func (o *ProxySQLBackend) GetVersion() string {
	if o == nil || o.Version == nil {
		var ret string
		return ret
	}
	return *o.Version
}

// GetVersionOk returns a tuple with the Version field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ProxySQLBackend) GetVersionOk() (*string, bool) {
	if o == nil || o.Version == nil {
		return nil, false
	}
	return o.Version, true
}

// HasVersion returns a boolean if a field has been set.
func (o *ProxySQLBackend) HasVersion() bool {
	return o != nil && o.Version != nil
}

// SetVersion gets a reference to the given string and assigns it to the Version field.
func (o *ProxySQLBackend) SetVersion(v string) {
	o.Version = &v
}

// GetClusterStatus returns the ClusterStatus field value if set, zero value otherwise.
func (o *ProxySQLBackend) GetClusterStatus() string {
	if o == nil || o.ClusterStatus == nil {
		var ret string
		return ret
	}
	return *o.ClusterStatus
}

// GetClusterStatusOk returns a tuple with the ClusterStatus field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ProxySQLBackend) GetClusterStatusOk() (*string, bool) {
	if o == nil || o.ClusterStatus == nil {
		return nil, false
	}
	return o.ClusterStatus, true
}

// HasClusterStatus returns a boolean if a field has been set.
func (o *ProxySQLBackend) HasClusterStatus() bool {
	return o != nil && o.ClusterStatus != nil
}

// SetClusterStatus gets a reference to the given string and assigns it to the ClusterStatus field.
func (o *ProxySQLBackend) SetClusterStatus(v string) {
	o.ClusterStatus = &v
}

// GetWriterHostgroup returns the WriterHostgroup field value.
func (o *ProxySQLBackend) GetWriterHostgroup() int32 {
	if o == nil {
		var ret int32
		return ret
	}
	return o.WriterHostgroup
}

// GetWriterHostgroupOk returns a tuple with the WriterHostgroup field value
// and a boolean to check if the value has been set.
func (o *ProxySQLBackend) GetWriterHostgroupOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return &o.WriterHostgroup, true
}

// SetWriterHostgroup sets field value.
func (o *ProxySQLBackend) SetWriterHostgroup(v int32) {
	o.WriterHostgroup = v
}

// GetReaderHostgroup returns the ReaderHostgroup field value.
func (o *ProxySQLBackend) GetReaderHostgroup() int32 {
	if o == nil {
		var ret int32
		return ret
	}
	return o.ReaderHostgroup
}

// GetReaderHostgroupOk returns a tuple with the ReaderHostgroup field value
// and a boolean to check if the value has been set.
func (o *ProxySQLBackend) GetReaderHostgroupOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ReaderHostgroup, true
}

// SetReaderHostgroup sets field value.
func (o *ProxySQLBackend) SetReaderHostgroup(v int32) {
	o.ReaderHostgroup = v
}

// GetSyncDefaultAccount returns the SyncDefaultAccount field value.
func (o *ProxySQLBackend) GetSyncDefaultAccount() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.SyncDefaultAccount
}

// GetSyncDefaultAccountOk returns a tuple with the SyncDefaultAccount field value
// and a boolean to check if the value has been set.
func (o *ProxySQLBackend) GetSyncDefaultAccountOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SyncDefaultAccount, true
}

// SetSyncDefaultAccount sets field value.
func (o *ProxySQLBackend) SetSyncDefaultAccount(v bool) {
	o.SyncDefaultAccount = v
}

// GetDefaultAccountUsername returns the DefaultAccountUsername field value if set, zero value otherwise.
func (o *ProxySQLBackend) GetDefaultAccountUsername() string {
	if o == nil || o.DefaultAccountUsername == nil {
		var ret string
		return ret
	}
	return *o.DefaultAccountUsername
}

// GetDefaultAccountUsernameOk returns a tuple with the DefaultAccountUsername field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ProxySQLBackend) GetDefaultAccountUsernameOk() (*string, bool) {
	if o == nil || o.DefaultAccountUsername == nil {
		return nil, false
	}
	return o.DefaultAccountUsername, true
}

// HasDefaultAccountUsername returns a boolean if a field has been set.
func (o *ProxySQLBackend) HasDefaultAccountUsername() bool {
	return o != nil && o.DefaultAccountUsername != nil
}

// SetDefaultAccountUsername gets a reference to the given string and assigns it to the DefaultAccountUsername field.
func (o *ProxySQLBackend) SetDefaultAccountUsername(v string) {
	o.DefaultAccountUsername = &v
}

// GetSyncedAt returns the SyncedAt field value if set, zero value otherwise.
func (o *ProxySQLBackend) GetSyncedAt() time.Time {
	if o == nil || o.SyncedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.SyncedAt
}

// GetSyncedAtOk returns a tuple with the SyncedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ProxySQLBackend) GetSyncedAtOk() (*time.Time, bool) {
	if o == nil || o.SyncedAt == nil {
		return nil, false
	}
	return o.SyncedAt, true
}

// HasSyncedAt returns a boolean if a field has been set.
func (o *ProxySQLBackend) HasSyncedAt() bool {
	return o != nil && o.SyncedAt != nil
}

// SetSyncedAt gets a reference to the given time.Time and assigns it to the SyncedAt field.
func (o *ProxySQLBackend) SetSyncedAt(v time.Time) {
	o.SyncedAt = &v
}

// GetReadWriteEndpoint returns the ReadWriteEndpoint field value if set, zero value otherwise.
func (o *ProxySQLBackend) GetReadWriteEndpoint() ProxySQLEndpointSummary {
	if o == nil || o.ReadWriteEndpoint == nil {
		var ret ProxySQLEndpointSummary
		return ret
	}
	return *o.ReadWriteEndpoint
}

// GetReadWriteEndpointOk returns a tuple with the ReadWriteEndpoint field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ProxySQLBackend) GetReadWriteEndpointOk() (*ProxySQLEndpointSummary, bool) {
	if o == nil || o.ReadWriteEndpoint == nil {
		return nil, false
	}
	return o.ReadWriteEndpoint, true
}

// HasReadWriteEndpoint returns a boolean if a field has been set.
func (o *ProxySQLBackend) HasReadWriteEndpoint() bool {
	return o != nil && o.ReadWriteEndpoint != nil
}

// SetReadWriteEndpoint gets a reference to the given ProxySQLEndpointSummary and assigns it to the ReadWriteEndpoint field.
func (o *ProxySQLBackend) SetReadWriteEndpoint(v ProxySQLEndpointSummary) {
	o.ReadWriteEndpoint = &v
}

// GetReadOnlyEndpoint returns the ReadOnlyEndpoint field value if set, zero value otherwise.
func (o *ProxySQLBackend) GetReadOnlyEndpoint() ProxySQLEndpointSummary {
	if o == nil || o.ReadOnlyEndpoint == nil {
		var ret ProxySQLEndpointSummary
		return ret
	}
	return *o.ReadOnlyEndpoint
}

// GetReadOnlyEndpointOk returns a tuple with the ReadOnlyEndpoint field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ProxySQLBackend) GetReadOnlyEndpointOk() (*ProxySQLEndpointSummary, bool) {
	if o == nil || o.ReadOnlyEndpoint == nil {
		return nil, false
	}
	return o.ReadOnlyEndpoint, true
}

// HasReadOnlyEndpoint returns a boolean if a field has been set.
func (o *ProxySQLBackend) HasReadOnlyEndpoint() bool {
	return o != nil && o.ReadOnlyEndpoint != nil
}

// SetReadOnlyEndpoint gets a reference to the given ProxySQLEndpointSummary and assigns it to the ReadOnlyEndpoint field.
func (o *ProxySQLBackend) SetReadOnlyEndpoint(v ProxySQLEndpointSummary) {
	o.ReadOnlyEndpoint = &v
}

// GetSyncStatus returns the SyncStatus field value.
func (o *ProxySQLBackend) GetSyncStatus() ProxySQLBackendSyncStatus {
	if o == nil {
		var ret ProxySQLBackendSyncStatus
		return ret
	}
	return o.SyncStatus
}

// GetSyncStatusOk returns a tuple with the SyncStatus field value
// and a boolean to check if the value has been set.
func (o *ProxySQLBackend) GetSyncStatusOk() (*ProxySQLBackendSyncStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SyncStatus, true
}

// SetSyncStatus sets field value.
func (o *ProxySQLBackend) SetSyncStatus(v ProxySQLBackendSyncStatus) {
	o.SyncStatus = v
}

// GetSyncMessage returns the SyncMessage field value if set, zero value otherwise.
func (o *ProxySQLBackend) GetSyncMessage() string {
	if o == nil || o.SyncMessage == nil {
		var ret string
		return ret
	}
	return *o.SyncMessage
}

// GetSyncMessageOk returns a tuple with the SyncMessage field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ProxySQLBackend) GetSyncMessageOk() (*string, bool) {
	if o == nil || o.SyncMessage == nil {
		return nil, false
	}
	return o.SyncMessage, true
}

// HasSyncMessage returns a boolean if a field has been set.
func (o *ProxySQLBackend) HasSyncMessage() bool {
	return o != nil && o.SyncMessage != nil
}

// SetSyncMessage gets a reference to the given string and assigns it to the SyncMessage field.
func (o *ProxySQLBackend) SetSyncMessage(v string) {
	o.SyncMessage = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ProxySQLBackend) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return common.Marshal(o.UnparsedObject)
	}
	toSerialize["clusterId"] = o.ClusterId
	toSerialize["clusterName"] = o.ClusterName
	toSerialize["engine"] = o.Engine
	toSerialize["protocol"] = o.Protocol
	if o.Mode != nil {
		toSerialize["mode"] = o.Mode
	}
	if o.Version != nil {
		toSerialize["version"] = o.Version
	}
	if o.ClusterStatus != nil {
		toSerialize["clusterStatus"] = o.ClusterStatus
	}
	toSerialize["writerHostgroup"] = o.WriterHostgroup
	toSerialize["readerHostgroup"] = o.ReaderHostgroup
	toSerialize["syncDefaultAccount"] = o.SyncDefaultAccount
	if o.DefaultAccountUsername != nil {
		toSerialize["defaultAccountUsername"] = o.DefaultAccountUsername
	}
	if o.SyncedAt != nil {
		if o.SyncedAt.Nanosecond() == 0 {
			toSerialize["syncedAt"] = o.SyncedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["syncedAt"] = o.SyncedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.ReadWriteEndpoint != nil {
		toSerialize["readWriteEndpoint"] = o.ReadWriteEndpoint
	}
	if o.ReadOnlyEndpoint != nil {
		toSerialize["readOnlyEndpoint"] = o.ReadOnlyEndpoint
	}
	toSerialize["syncStatus"] = o.SyncStatus
	if o.SyncMessage != nil {
		toSerialize["syncMessage"] = o.SyncMessage
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return common.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ProxySQLBackend) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ClusterId              *string                    `json:"clusterId"`
		ClusterName            *string                    `json:"clusterName"`
		Engine                 *string                    `json:"engine"`
		Protocol               *ProxySQLProtocol          `json:"protocol"`
		Mode                   *string                    `json:"mode,omitempty"`
		Version                *string                    `json:"version,omitempty"`
		ClusterStatus          *string                    `json:"clusterStatus,omitempty"`
		WriterHostgroup        *int32                     `json:"writerHostgroup"`
		ReaderHostgroup        *int32                     `json:"readerHostgroup"`
		SyncDefaultAccount     *bool                      `json:"syncDefaultAccount"`
		DefaultAccountUsername *string                    `json:"defaultAccountUsername,omitempty"`
		SyncedAt               *time.Time                 `json:"syncedAt,omitempty"`
		ReadWriteEndpoint      *ProxySQLEndpointSummary   `json:"readWriteEndpoint,omitempty"`
		ReadOnlyEndpoint       *ProxySQLEndpointSummary   `json:"readOnlyEndpoint,omitempty"`
		SyncStatus             *ProxySQLBackendSyncStatus `json:"syncStatus"`
		SyncMessage            *string                    `json:"syncMessage,omitempty"`
	}{}
	if err = common.Unmarshal(bytes, &all); err != nil {
		return err
	}
	if all.ClusterId == nil {
		return fmt.Errorf("required field clusterId missing")
	}
	if all.ClusterName == nil {
		return fmt.Errorf("required field clusterName missing")
	}
	if all.Engine == nil {
		return fmt.Errorf("required field engine missing")
	}
	if all.Protocol == nil {
		return fmt.Errorf("required field protocol missing")
	}
	if all.WriterHostgroup == nil {
		return fmt.Errorf("required field writerHostgroup missing")
	}
	if all.ReaderHostgroup == nil {
		return fmt.Errorf("required field readerHostgroup missing")
	}
	if all.SyncDefaultAccount == nil {
		return fmt.Errorf("required field syncDefaultAccount missing")
	}
	if all.SyncStatus == nil {
		return fmt.Errorf("required field syncStatus missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = common.Unmarshal(bytes, &additionalProperties); err == nil {
		common.DeleteKeys(additionalProperties, &[]string{"clusterId", "clusterName", "engine", "protocol", "mode", "version", "clusterStatus", "writerHostgroup", "readerHostgroup", "syncDefaultAccount", "defaultAccountUsername", "syncedAt", "readWriteEndpoint", "readOnlyEndpoint", "syncStatus", "syncMessage"})
	} else {
		return err
	}

	hasInvalidField := false
	o.ClusterId = *all.ClusterId
	o.ClusterName = *all.ClusterName
	o.Engine = *all.Engine
	if !all.Protocol.IsValid() {
		hasInvalidField = true
	} else {
		o.Protocol = *all.Protocol
	}
	o.Mode = all.Mode
	o.Version = all.Version
	o.ClusterStatus = all.ClusterStatus
	o.WriterHostgroup = *all.WriterHostgroup
	o.ReaderHostgroup = *all.ReaderHostgroup
	o.SyncDefaultAccount = *all.SyncDefaultAccount
	o.DefaultAccountUsername = all.DefaultAccountUsername
	o.SyncedAt = all.SyncedAt
	if all.ReadWriteEndpoint != nil && all.ReadWriteEndpoint.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.ReadWriteEndpoint = all.ReadWriteEndpoint
	if all.ReadOnlyEndpoint != nil && all.ReadOnlyEndpoint.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.ReadOnlyEndpoint = all.ReadOnlyEndpoint
	if !all.SyncStatus.IsValid() {
		hasInvalidField = true
	} else {
		o.SyncStatus = *all.SyncStatus
	}
	o.SyncMessage = all.SyncMessage

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return common.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
