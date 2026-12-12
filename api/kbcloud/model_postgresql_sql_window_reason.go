// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"fmt"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

type PostgresqlSQLWindowReason string

// List of PostgresqlSQLWindowReason.
const (
	PostgresqlSQLWindowReasonBaselineChanged           PostgresqlSQLWindowReason = "baseline_changed"
	PostgresqlSQLWindowReasonCollectionGap             PostgresqlSQLWindowReason = "collection_gap"
	PostgresqlSQLWindowReasonCollectorRestart          PostgresqlSQLWindowReason = "collector_restart"
	PostgresqlSQLWindowReasonEvictionDetected          PostgresqlSQLWindowReason = "eviction_detected"
	PostgresqlSQLWindowReasonFragmentedCoverage        PostgresqlSQLWindowReason = "fragmented_coverage"
	PostgresqlSQLWindowReasonIncompleteCollection      PostgresqlSQLWindowReason = "incomplete_collection"
	PostgresqlSQLWindowReasonIncompleteDelivery        PostgresqlSQLWindowReason = "incomplete_delivery"
	PostgresqlSQLWindowReasonIncompleteSnapshot        PostgresqlSQLWindowReason = "incomplete_snapshot"
	PostgresqlSQLWindowReasonInsufficientCoverage      PostgresqlSQLWindowReason = "insufficient_coverage"
	PostgresqlSQLWindowReasonInvalidAggregation        PostgresqlSQLWindowReason = "invalid_aggregation"
	PostgresqlSQLWindowReasonInvalidCoverage           PostgresqlSQLWindowReason = "invalid_coverage"
	PostgresqlSQLWindowReasonInvalidStatementCounters  PostgresqlSQLWindowReason = "invalid_statement_counters"
	PostgresqlSQLWindowReasonInvalidTime               PostgresqlSQLWindowReason = "invalid_time"
	PostgresqlSQLWindowReasonNoUsableCollections       PostgresqlSQLWindowReason = "no_usable_collections"
	PostgresqlSQLWindowReasonObservationChanged        PostgresqlSQLWindowReason = "observation_changed"
	PostgresqlSQLWindowReasonOrphanStatementCollection PostgresqlSQLWindowReason = "orphan_statement_collection"
	PostgresqlSQLWindowReasonOutOfRange                PostgresqlSQLWindowReason = "out_of_range"
	PostgresqlSQLWindowReasonOverLimit                 PostgresqlSQLWindowReason = "over_limit"
	PostgresqlSQLWindowReasonOverlappingCollections    PostgresqlSQLWindowReason = "overlapping_collections"
	PostgresqlSQLWindowReasonPartial                   PostgresqlSQLWindowReason = "partial"
	PostgresqlSQLWindowReasonPermissionDenied          PostgresqlSQLWindowReason = "permission_denied"
	PostgresqlSQLWindowReasonQueryError                PostgresqlSQLWindowReason = "query_error"
	PostgresqlSQLWindowReasonReadFailed                PostgresqlSQLWindowReason = "read_failed"
	PostgresqlSQLWindowReasonScopeUnavailable          PostgresqlSQLWindowReason = "scope_unavailable"
	PostgresqlSQLWindowReasonStorageQueryFailed        PostgresqlSQLWindowReason = "storage_query_failed"
	PostgresqlSQLWindowReasonStorageUnavailable        PostgresqlSQLWindowReason = "storage_unavailable"
	PostgresqlSQLWindowReasonTimeout                   PostgresqlSQLWindowReason = "timeout"
	PostgresqlSQLWindowReasonTooManyStatements         PostgresqlSQLWindowReason = "too_many_statements"
	PostgresqlSQLWindowReasonTrendIncomplete           PostgresqlSQLWindowReason = "trend_incomplete"
)

var allowedPostgresqlSQLWindowReasonEnumValues = []PostgresqlSQLWindowReason{
	PostgresqlSQLWindowReasonBaselineChanged,
	PostgresqlSQLWindowReasonCollectionGap,
	PostgresqlSQLWindowReasonCollectorRestart,
	PostgresqlSQLWindowReasonEvictionDetected,
	PostgresqlSQLWindowReasonFragmentedCoverage,
	PostgresqlSQLWindowReasonIncompleteCollection,
	PostgresqlSQLWindowReasonIncompleteDelivery,
	PostgresqlSQLWindowReasonIncompleteSnapshot,
	PostgresqlSQLWindowReasonInsufficientCoverage,
	PostgresqlSQLWindowReasonInvalidAggregation,
	PostgresqlSQLWindowReasonInvalidCoverage,
	PostgresqlSQLWindowReasonInvalidStatementCounters,
	PostgresqlSQLWindowReasonInvalidTime,
	PostgresqlSQLWindowReasonNoUsableCollections,
	PostgresqlSQLWindowReasonObservationChanged,
	PostgresqlSQLWindowReasonOrphanStatementCollection,
	PostgresqlSQLWindowReasonOutOfRange,
	PostgresqlSQLWindowReasonOverLimit,
	PostgresqlSQLWindowReasonOverlappingCollections,
	PostgresqlSQLWindowReasonPartial,
	PostgresqlSQLWindowReasonPermissionDenied,
	PostgresqlSQLWindowReasonQueryError,
	PostgresqlSQLWindowReasonReadFailed,
	PostgresqlSQLWindowReasonScopeUnavailable,
	PostgresqlSQLWindowReasonStorageQueryFailed,
	PostgresqlSQLWindowReasonStorageUnavailable,
	PostgresqlSQLWindowReasonTimeout,
	PostgresqlSQLWindowReasonTooManyStatements,
	PostgresqlSQLWindowReasonTrendIncomplete,
}

// GetAllowedValues returns the list of possible values.
func (v *PostgresqlSQLWindowReason) GetAllowedValues() []PostgresqlSQLWindowReason {
	return allowedPostgresqlSQLWindowReasonEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *PostgresqlSQLWindowReason) UnmarshalJSON(src []byte) error {
	var value string
	err := common.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = PostgresqlSQLWindowReason(value)
	return nil
}

// NewPostgresqlSQLWindowReasonFromValue returns a pointer to a valid PostgresqlSQLWindowReason
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewPostgresqlSQLWindowReasonFromValue(v string) (*PostgresqlSQLWindowReason, error) {
	ev := PostgresqlSQLWindowReason(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for PostgresqlSQLWindowReason: valid values are %v", v, allowedPostgresqlSQLWindowReasonEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v PostgresqlSQLWindowReason) IsValid() bool {
	for _, existing := range allowedPostgresqlSQLWindowReasonEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to PostgresqlSQLWindowReason value.
func (v PostgresqlSQLWindowReason) Ptr() *PostgresqlSQLWindowReason {
	return &v
}
