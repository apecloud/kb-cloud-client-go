// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package kbcloud

import (
	"context"
	_context "context"
	_io "io"
	_nethttp "net/http"
	_neturl "net/url"
	"reflect"
	"strings"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// ClusterLogApi service type
type ClusterLogApi common.Service

// AggregateAuditLogsOptionalParameters holds optional parameters for AggregateAuditLogs.
type AggregateAuditLogsOptionalParameters struct {
	ComponentName *string
	InstanceName  *string
	Query         *string
	Limit         *string
	SortType      *SortType
	GroupBy       *string
	TopN          *int32
}

// NewAggregateAuditLogsOptionalParameters creates an empty struct for parameters.
func NewAggregateAuditLogsOptionalParameters() *AggregateAuditLogsOptionalParameters {
	this := AggregateAuditLogsOptionalParameters{}
	return &this
}

// WithComponentName sets the corresponding parameter name and returns the struct.
func (r *AggregateAuditLogsOptionalParameters) WithComponentName(componentName string) *AggregateAuditLogsOptionalParameters {
	r.ComponentName = &componentName
	return r
}

// WithInstanceName sets the corresponding parameter name and returns the struct.
func (r *AggregateAuditLogsOptionalParameters) WithInstanceName(instanceName string) *AggregateAuditLogsOptionalParameters {
	r.InstanceName = &instanceName
	return r
}

// WithQuery sets the corresponding parameter name and returns the struct.
func (r *AggregateAuditLogsOptionalParameters) WithQuery(query string) *AggregateAuditLogsOptionalParameters {
	r.Query = &query
	return r
}

// WithLimit sets the corresponding parameter name and returns the struct.
func (r *AggregateAuditLogsOptionalParameters) WithLimit(limit string) *AggregateAuditLogsOptionalParameters {
	r.Limit = &limit
	return r
}

// WithSortType sets the corresponding parameter name and returns the struct.
func (r *AggregateAuditLogsOptionalParameters) WithSortType(sortType SortType) *AggregateAuditLogsOptionalParameters {
	r.SortType = &sortType
	return r
}

// WithGroupBy sets the corresponding parameter name and returns the struct.
func (r *AggregateAuditLogsOptionalParameters) WithGroupBy(groupBy string) *AggregateAuditLogsOptionalParameters {
	r.GroupBy = &groupBy
	return r
}

// WithTopN sets the corresponding parameter name and returns the struct.
func (r *AggregateAuditLogsOptionalParameters) WithTopN(topN int32) *AggregateAuditLogsOptionalParameters {
	r.TopN = &topN
	return r
}

// AggregateAuditLogs Aggregate cluster audit logs.
// Aggregate audit logs of a cluster (Victoria Logs backend only)
func (a *ClusterLogApi) AggregateAuditLogs(ctx _context.Context, orgName string, clusterName string, startTime string, endTime string, o ...AggregateAuditLogsOptionalParameters) (ClusterExecutionLogAggregateResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue ClusterExecutionLogAggregateResponse
		optionalParams      AggregateAuditLogsOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, common.ReportError("only one argument of type AggregateAuditLogsOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	// Add api info to context
	apiInfo := common.APIInfo{
		Tag:         "clusterLog",
		OperationID: "aggregateAuditLogs",
		Path:        "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/audit/aggregate",
		Version:     "",
	}
	ctx = context.WithValue(ctx, common.APIInfoCtxKey, apiInfo)

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, ".ClusterLogApi.AggregateAuditLogs")
	if err != nil {
		return localVarReturnValue, nil, common.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/audit/aggregate"
	localVarPath = strings.Replace(localVarPath, "{"+"orgName"+"}", _neturl.PathEscape(common.ParameterToString(orgName, "")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"clusterName"+"}", _neturl.PathEscape(common.ParameterToString(clusterName, "")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarQueryParams.Add("startTime", common.ParameterToString(startTime, ""))
	localVarQueryParams.Add("endTime", common.ParameterToString(endTime, ""))
	if optionalParams.ComponentName != nil {
		localVarQueryParams.Add("componentName", common.ParameterToString(*optionalParams.ComponentName, ""))
	}
	if optionalParams.InstanceName != nil {
		localVarQueryParams.Add("instanceName", common.ParameterToString(*optionalParams.InstanceName, ""))
	}
	if optionalParams.Query != nil {
		localVarQueryParams.Add("query", common.ParameterToString(*optionalParams.Query, ""))
	}
	if optionalParams.Limit != nil {
		localVarQueryParams.Add("limit", common.ParameterToString(*optionalParams.Limit, ""))
	}
	if optionalParams.SortType != nil {
		localVarQueryParams.Add("sortType", common.ParameterToString(*optionalParams.SortType, ""))
	}
	if optionalParams.GroupBy != nil {
		localVarQueryParams.Add("groupBy", common.ParameterToString(*optionalParams.GroupBy, ""))
	}
	if optionalParams.TopN != nil {
		localVarQueryParams.Add("topN", common.ParameterToString(*optionalParams.TopN, ""))
	}
	localVarHeaderParams["Accept"] = "application/json"

	common.SetAuthKeys(
		ctx,
		&localVarHeaderParams,
		[2]string{"DigestAuth", "Authorization"},
	)
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := common.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 401 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 {
			var v APIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// AggregateSlowLogsOptionalParameters holds optional parameters for AggregateSlowLogs.
type AggregateSlowLogsOptionalParameters struct {
	ComponentName    *string
	InstanceName     *string
	Query            *string
	Limit            *string
	SortType         *SortType
	GroupBy          *string
	TopN             *int32
	MinExecutionTime *float64
	MaxExecutionTime *float64
	MinLockTime      *float64
	MaxLockTime      *float64
	MinRowsExamined  *int64
	MaxRowsExamined  *int64
	MinRowsSent      *int64
	MaxRowsSent      *int64
	DbName           *string
	UserName         *string
	ClientIp         *string
	AppName          *string
	TemplateId       *string
	UnclassifiedOnly *bool
}

// NewAggregateSlowLogsOptionalParameters creates an empty struct for parameters.
func NewAggregateSlowLogsOptionalParameters() *AggregateSlowLogsOptionalParameters {
	this := AggregateSlowLogsOptionalParameters{}
	return &this
}

// WithComponentName sets the corresponding parameter name and returns the struct.
func (r *AggregateSlowLogsOptionalParameters) WithComponentName(componentName string) *AggregateSlowLogsOptionalParameters {
	r.ComponentName = &componentName
	return r
}

// WithInstanceName sets the corresponding parameter name and returns the struct.
func (r *AggregateSlowLogsOptionalParameters) WithInstanceName(instanceName string) *AggregateSlowLogsOptionalParameters {
	r.InstanceName = &instanceName
	return r
}

// WithQuery sets the corresponding parameter name and returns the struct.
func (r *AggregateSlowLogsOptionalParameters) WithQuery(query string) *AggregateSlowLogsOptionalParameters {
	r.Query = &query
	return r
}

// WithLimit sets the corresponding parameter name and returns the struct.
func (r *AggregateSlowLogsOptionalParameters) WithLimit(limit string) *AggregateSlowLogsOptionalParameters {
	r.Limit = &limit
	return r
}

// WithSortType sets the corresponding parameter name and returns the struct.
func (r *AggregateSlowLogsOptionalParameters) WithSortType(sortType SortType) *AggregateSlowLogsOptionalParameters {
	r.SortType = &sortType
	return r
}

// WithGroupBy sets the corresponding parameter name and returns the struct.
func (r *AggregateSlowLogsOptionalParameters) WithGroupBy(groupBy string) *AggregateSlowLogsOptionalParameters {
	r.GroupBy = &groupBy
	return r
}

// WithTopN sets the corresponding parameter name and returns the struct.
func (r *AggregateSlowLogsOptionalParameters) WithTopN(topN int32) *AggregateSlowLogsOptionalParameters {
	r.TopN = &topN
	return r
}

// WithMinExecutionTime sets the corresponding parameter name and returns the struct.
func (r *AggregateSlowLogsOptionalParameters) WithMinExecutionTime(minExecutionTime float64) *AggregateSlowLogsOptionalParameters {
	r.MinExecutionTime = &minExecutionTime
	return r
}

// WithMaxExecutionTime sets the corresponding parameter name and returns the struct.
func (r *AggregateSlowLogsOptionalParameters) WithMaxExecutionTime(maxExecutionTime float64) *AggregateSlowLogsOptionalParameters {
	r.MaxExecutionTime = &maxExecutionTime
	return r
}

// WithMinLockTime sets the corresponding parameter name and returns the struct.
func (r *AggregateSlowLogsOptionalParameters) WithMinLockTime(minLockTime float64) *AggregateSlowLogsOptionalParameters {
	r.MinLockTime = &minLockTime
	return r
}

// WithMaxLockTime sets the corresponding parameter name and returns the struct.
func (r *AggregateSlowLogsOptionalParameters) WithMaxLockTime(maxLockTime float64) *AggregateSlowLogsOptionalParameters {
	r.MaxLockTime = &maxLockTime
	return r
}

// WithMinRowsExamined sets the corresponding parameter name and returns the struct.
func (r *AggregateSlowLogsOptionalParameters) WithMinRowsExamined(minRowsExamined int64) *AggregateSlowLogsOptionalParameters {
	r.MinRowsExamined = &minRowsExamined
	return r
}

// WithMaxRowsExamined sets the corresponding parameter name and returns the struct.
func (r *AggregateSlowLogsOptionalParameters) WithMaxRowsExamined(maxRowsExamined int64) *AggregateSlowLogsOptionalParameters {
	r.MaxRowsExamined = &maxRowsExamined
	return r
}

// WithMinRowsSent sets the corresponding parameter name and returns the struct.
func (r *AggregateSlowLogsOptionalParameters) WithMinRowsSent(minRowsSent int64) *AggregateSlowLogsOptionalParameters {
	r.MinRowsSent = &minRowsSent
	return r
}

// WithMaxRowsSent sets the corresponding parameter name and returns the struct.
func (r *AggregateSlowLogsOptionalParameters) WithMaxRowsSent(maxRowsSent int64) *AggregateSlowLogsOptionalParameters {
	r.MaxRowsSent = &maxRowsSent
	return r
}

// WithDbName sets the corresponding parameter name and returns the struct.
func (r *AggregateSlowLogsOptionalParameters) WithDbName(dbName string) *AggregateSlowLogsOptionalParameters {
	r.DbName = &dbName
	return r
}

// WithUserName sets the corresponding parameter name and returns the struct.
func (r *AggregateSlowLogsOptionalParameters) WithUserName(userName string) *AggregateSlowLogsOptionalParameters {
	r.UserName = &userName
	return r
}

// WithClientIp sets the corresponding parameter name and returns the struct.
func (r *AggregateSlowLogsOptionalParameters) WithClientIp(clientIp string) *AggregateSlowLogsOptionalParameters {
	r.ClientIp = &clientIp
	return r
}

// WithAppName sets the corresponding parameter name and returns the struct.
func (r *AggregateSlowLogsOptionalParameters) WithAppName(appName string) *AggregateSlowLogsOptionalParameters {
	r.AppName = &appName
	return r
}

// WithTemplateId sets the corresponding parameter name and returns the struct.
func (r *AggregateSlowLogsOptionalParameters) WithTemplateId(templateId string) *AggregateSlowLogsOptionalParameters {
	r.TemplateId = &templateId
	return r
}

// WithUnclassifiedOnly sets the corresponding parameter name and returns the struct.
func (r *AggregateSlowLogsOptionalParameters) WithUnclassifiedOnly(unclassifiedOnly bool) *AggregateSlowLogsOptionalParameters {
	r.UnclassifiedOnly = &unclassifiedOnly
	return r
}

// AggregateSlowLogs Aggregate cluster slow logs.
// Aggregate slow logs of a cluster over the full requested time range (Victoria Logs backend only). The result is not limited by the slow log list page size.
func (a *ClusterLogApi) AggregateSlowLogs(ctx _context.Context, orgName string, clusterName string, startTime string, endTime string, o ...AggregateSlowLogsOptionalParameters) (ClusterExecutionLogAggregateResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue ClusterExecutionLogAggregateResponse
		optionalParams      AggregateSlowLogsOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, common.ReportError("only one argument of type AggregateSlowLogsOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	// Add api info to context
	apiInfo := common.APIInfo{
		Tag:         "clusterLog",
		OperationID: "aggregateSlowLogs",
		Path:        "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/slow/aggregate",
		Version:     "",
	}
	ctx = context.WithValue(ctx, common.APIInfoCtxKey, apiInfo)

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, ".ClusterLogApi.AggregateSlowLogs")
	if err != nil {
		return localVarReturnValue, nil, common.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/slow/aggregate"
	localVarPath = strings.Replace(localVarPath, "{"+"orgName"+"}", _neturl.PathEscape(common.ParameterToString(orgName, "")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"clusterName"+"}", _neturl.PathEscape(common.ParameterToString(clusterName, "")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarQueryParams.Add("startTime", common.ParameterToString(startTime, ""))
	localVarQueryParams.Add("endTime", common.ParameterToString(endTime, ""))
	if optionalParams.ComponentName != nil {
		localVarQueryParams.Add("componentName", common.ParameterToString(*optionalParams.ComponentName, ""))
	}
	if optionalParams.InstanceName != nil {
		localVarQueryParams.Add("instanceName", common.ParameterToString(*optionalParams.InstanceName, ""))
	}
	if optionalParams.Query != nil {
		localVarQueryParams.Add("query", common.ParameterToString(*optionalParams.Query, ""))
	}
	if optionalParams.Limit != nil {
		localVarQueryParams.Add("limit", common.ParameterToString(*optionalParams.Limit, ""))
	}
	if optionalParams.SortType != nil {
		localVarQueryParams.Add("sortType", common.ParameterToString(*optionalParams.SortType, ""))
	}
	if optionalParams.GroupBy != nil {
		localVarQueryParams.Add("groupBy", common.ParameterToString(*optionalParams.GroupBy, ""))
	}
	if optionalParams.TopN != nil {
		localVarQueryParams.Add("topN", common.ParameterToString(*optionalParams.TopN, ""))
	}
	if optionalParams.MinExecutionTime != nil {
		localVarQueryParams.Add("minExecutionTime", common.ParameterToString(*optionalParams.MinExecutionTime, ""))
	}
	if optionalParams.MaxExecutionTime != nil {
		localVarQueryParams.Add("maxExecutionTime", common.ParameterToString(*optionalParams.MaxExecutionTime, ""))
	}
	if optionalParams.MinLockTime != nil {
		localVarQueryParams.Add("minLockTime", common.ParameterToString(*optionalParams.MinLockTime, ""))
	}
	if optionalParams.MaxLockTime != nil {
		localVarQueryParams.Add("maxLockTime", common.ParameterToString(*optionalParams.MaxLockTime, ""))
	}
	if optionalParams.MinRowsExamined != nil {
		localVarQueryParams.Add("minRowsExamined", common.ParameterToString(*optionalParams.MinRowsExamined, ""))
	}
	if optionalParams.MaxRowsExamined != nil {
		localVarQueryParams.Add("maxRowsExamined", common.ParameterToString(*optionalParams.MaxRowsExamined, ""))
	}
	if optionalParams.MinRowsSent != nil {
		localVarQueryParams.Add("minRowsSent", common.ParameterToString(*optionalParams.MinRowsSent, ""))
	}
	if optionalParams.MaxRowsSent != nil {
		localVarQueryParams.Add("maxRowsSent", common.ParameterToString(*optionalParams.MaxRowsSent, ""))
	}
	if optionalParams.DbName != nil {
		localVarQueryParams.Add("dbName", common.ParameterToString(*optionalParams.DbName, ""))
	}
	if optionalParams.UserName != nil {
		localVarQueryParams.Add("userName", common.ParameterToString(*optionalParams.UserName, ""))
	}
	if optionalParams.ClientIp != nil {
		localVarQueryParams.Add("clientIp", common.ParameterToString(*optionalParams.ClientIp, ""))
	}
	if optionalParams.AppName != nil {
		localVarQueryParams.Add("appName", common.ParameterToString(*optionalParams.AppName, ""))
	}
	if optionalParams.TemplateId != nil {
		localVarQueryParams.Add("templateId", common.ParameterToString(*optionalParams.TemplateId, ""))
	}
	if optionalParams.UnclassifiedOnly != nil {
		localVarQueryParams.Add("unclassifiedOnly", common.ParameterToString(*optionalParams.UnclassifiedOnly, ""))
	}
	localVarHeaderParams["Accept"] = "application/json"

	common.SetAuthKeys(
		ctx,
		&localVarHeaderParams,
		[2]string{"DigestAuth", "Authorization"},
	)
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := common.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 401 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 {
			var v APIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// CreateLogSavedQuery Create saved log query.
// Save a named expression shared across the organization. Only the search expression is saved. Separate filters and the time range are not included. Requires cluster write permission.
func (a *ClusterLogApi) CreateLogSavedQuery(ctx _context.Context, orgName string, body LogSavedQueryCreate) (LogSavedQuery, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPost
		localVarPostBody    interface{}
		localVarReturnValue LogSavedQuery
	)

	// Add api info to context
	apiInfo := common.APIInfo{
		Tag:         "clusterLog",
		OperationID: "createLogSavedQuery",
		Path:        "/api/v1/organizations/{orgName}/logs/savedQueries",
		Version:     "",
	}
	ctx = context.WithValue(ctx, common.APIInfoCtxKey, apiInfo)

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, ".ClusterLogApi.CreateLogSavedQuery")
	if err != nil {
		return localVarReturnValue, nil, common.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v1/organizations/{orgName}/logs/savedQueries"
	localVarPath = strings.Replace(localVarPath, "{"+"orgName"+"}", _neturl.PathEscape(common.ParameterToString(orgName, "")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarHeaderParams["Content-Type"] = "application/json"
	localVarHeaderParams["Accept"] = "application/json"

	// body params
	localVarPostBody = &body
	common.SetAuthKeys(
		ctx,
		&localVarHeaderParams,
		[2]string{"DigestAuth", "Authorization"},
	)
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := common.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 401 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 409 || localVarHTTPResponse.StatusCode == 500 {
			var v APIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// DeleteClusterLogRetention Reset cluster log retention.
// Removes cluster overrides and returns the retention inherited from the environment.
func (a *ClusterLogApi) DeleteClusterLogRetention(ctx _context.Context, orgName string, clusterName string) (LogRetention, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodDelete
		localVarPostBody    interface{}
		localVarReturnValue LogRetention
	)

	// Add api info to context
	apiInfo := common.APIInfo{
		Tag:         "clusterLog",
		OperationID: "deleteClusterLogRetention",
		Path:        "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/retention",
		Version:     "",
	}
	ctx = context.WithValue(ctx, common.APIInfoCtxKey, apiInfo)

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, ".ClusterLogApi.DeleteClusterLogRetention")
	if err != nil {
		return localVarReturnValue, nil, common.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/retention"
	localVarPath = strings.Replace(localVarPath, "{"+"orgName"+"}", _neturl.PathEscape(common.ParameterToString(orgName, "")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"clusterName"+"}", _neturl.PathEscape(common.ParameterToString(clusterName, "")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarHeaderParams["Accept"] = "application/json"

	common.SetAuthKeys(
		ctx,
		&localVarHeaderParams,
		[2]string{"DigestAuth", "Authorization"},
	)
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := common.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 401 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 500 {
			var v APIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// DeleteLogSavedQuery Delete saved log query.
// Users with cluster write permission can delete any saved log query in the organization.
func (a *ClusterLogApi) DeleteLogSavedQuery(ctx _context.Context, orgName string, queryId string) (*_nethttp.Response, error) {
	var (
		localVarHTTPMethod = _nethttp.MethodDelete
		localVarPostBody   interface{}
	)

	// Add api info to context
	apiInfo := common.APIInfo{
		Tag:         "clusterLog",
		OperationID: "deleteLogSavedQuery",
		Path:        "/api/v1/organizations/{orgName}/logs/savedQueries/{queryId}",
		Version:     "",
	}
	ctx = context.WithValue(ctx, common.APIInfoCtxKey, apiInfo)

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, ".ClusterLogApi.DeleteLogSavedQuery")
	if err != nil {
		return nil, common.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v1/organizations/{orgName}/logs/savedQueries/{queryId}"
	localVarPath = strings.Replace(localVarPath, "{"+"orgName"+"}", _neturl.PathEscape(common.ParameterToString(orgName, "")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"queryId"+"}", _neturl.PathEscape(common.ParameterToString(queryId, "")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarHeaderParams["Accept"] = "application/json"

	common.SetAuthKeys(
		ctx,
		&localVarHeaderParams,
		[2]string{"DigestAuth", "Authorization"},
	)
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarHTTPResponse, err
	}

	localVarBody, err := common.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 401 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 500 {
			var v APIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarHTTPResponse, newErr
	}

	return localVarHTTPResponse, nil
}

// ExplainSlowLog Explain cluster slow log SQL.
// Explain a concrete SQL from a slow log using the cluster default datasource.
func (a *ClusterLogApi) ExplainSlowLog(ctx _context.Context, orgName string, clusterName string, body DmsExplainRequest) (ClusterSlowLogExplainResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPost
		localVarPostBody    interface{}
		localVarReturnValue ClusterSlowLogExplainResponse
	)

	// Add api info to context
	apiInfo := common.APIInfo{
		Tag:         "clusterLog",
		OperationID: "explainSlowLog",
		Path:        "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/slow/explain",
		Version:     "",
	}
	ctx = context.WithValue(ctx, common.APIInfoCtxKey, apiInfo)

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, ".ClusterLogApi.ExplainSlowLog")
	if err != nil {
		return localVarReturnValue, nil, common.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/slow/explain"
	localVarPath = strings.Replace(localVarPath, "{"+"orgName"+"}", _neturl.PathEscape(common.ParameterToString(orgName, "")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"clusterName"+"}", _neturl.PathEscape(common.ParameterToString(clusterName, "")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarHeaderParams["Content-Type"] = "application/json"
	localVarHeaderParams["Accept"] = "application/json"

	// body params
	localVarPostBody = &body
	common.SetAuthKeys(
		ctx,
		&localVarHeaderParams,
		[2]string{"DigestAuth", "Authorization"},
	)
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := common.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 401 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 {
			var v APIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// ExplainSlowLogTemplateOptionalParameters holds optional parameters for ExplainSlowLogTemplate.
type ExplainSlowLogTemplateOptionalParameters struct {
	ComponentName    *string
	InstanceName     *string
	Query            *string
	MinExecutionTime *float64
	MaxExecutionTime *float64
	MinLockTime      *float64
	MaxLockTime      *float64
	MinRowsExamined  *int64
	MaxRowsExamined  *int64
	MinRowsSent      *int64
	MaxRowsSent      *int64
	DbName           *string
	UserName         *string
	ClientIp         *string
	AppName          *string
}

// NewExplainSlowLogTemplateOptionalParameters creates an empty struct for parameters.
func NewExplainSlowLogTemplateOptionalParameters() *ExplainSlowLogTemplateOptionalParameters {
	this := ExplainSlowLogTemplateOptionalParameters{}
	return &this
}

// WithComponentName sets the corresponding parameter name and returns the struct.
func (r *ExplainSlowLogTemplateOptionalParameters) WithComponentName(componentName string) *ExplainSlowLogTemplateOptionalParameters {
	r.ComponentName = &componentName
	return r
}

// WithInstanceName sets the corresponding parameter name and returns the struct.
func (r *ExplainSlowLogTemplateOptionalParameters) WithInstanceName(instanceName string) *ExplainSlowLogTemplateOptionalParameters {
	r.InstanceName = &instanceName
	return r
}

// WithQuery sets the corresponding parameter name and returns the struct.
func (r *ExplainSlowLogTemplateOptionalParameters) WithQuery(query string) *ExplainSlowLogTemplateOptionalParameters {
	r.Query = &query
	return r
}

// WithMinExecutionTime sets the corresponding parameter name and returns the struct.
func (r *ExplainSlowLogTemplateOptionalParameters) WithMinExecutionTime(minExecutionTime float64) *ExplainSlowLogTemplateOptionalParameters {
	r.MinExecutionTime = &minExecutionTime
	return r
}

// WithMaxExecutionTime sets the corresponding parameter name and returns the struct.
func (r *ExplainSlowLogTemplateOptionalParameters) WithMaxExecutionTime(maxExecutionTime float64) *ExplainSlowLogTemplateOptionalParameters {
	r.MaxExecutionTime = &maxExecutionTime
	return r
}

// WithMinLockTime sets the corresponding parameter name and returns the struct.
func (r *ExplainSlowLogTemplateOptionalParameters) WithMinLockTime(minLockTime float64) *ExplainSlowLogTemplateOptionalParameters {
	r.MinLockTime = &minLockTime
	return r
}

// WithMaxLockTime sets the corresponding parameter name and returns the struct.
func (r *ExplainSlowLogTemplateOptionalParameters) WithMaxLockTime(maxLockTime float64) *ExplainSlowLogTemplateOptionalParameters {
	r.MaxLockTime = &maxLockTime
	return r
}

// WithMinRowsExamined sets the corresponding parameter name and returns the struct.
func (r *ExplainSlowLogTemplateOptionalParameters) WithMinRowsExamined(minRowsExamined int64) *ExplainSlowLogTemplateOptionalParameters {
	r.MinRowsExamined = &minRowsExamined
	return r
}

// WithMaxRowsExamined sets the corresponding parameter name and returns the struct.
func (r *ExplainSlowLogTemplateOptionalParameters) WithMaxRowsExamined(maxRowsExamined int64) *ExplainSlowLogTemplateOptionalParameters {
	r.MaxRowsExamined = &maxRowsExamined
	return r
}

// WithMinRowsSent sets the corresponding parameter name and returns the struct.
func (r *ExplainSlowLogTemplateOptionalParameters) WithMinRowsSent(minRowsSent int64) *ExplainSlowLogTemplateOptionalParameters {
	r.MinRowsSent = &minRowsSent
	return r
}

// WithMaxRowsSent sets the corresponding parameter name and returns the struct.
func (r *ExplainSlowLogTemplateOptionalParameters) WithMaxRowsSent(maxRowsSent int64) *ExplainSlowLogTemplateOptionalParameters {
	r.MaxRowsSent = &maxRowsSent
	return r
}

// WithDbName sets the corresponding parameter name and returns the struct.
func (r *ExplainSlowLogTemplateOptionalParameters) WithDbName(dbName string) *ExplainSlowLogTemplateOptionalParameters {
	r.DbName = &dbName
	return r
}

// WithUserName sets the corresponding parameter name and returns the struct.
func (r *ExplainSlowLogTemplateOptionalParameters) WithUserName(userName string) *ExplainSlowLogTemplateOptionalParameters {
	r.UserName = &userName
	return r
}

// WithClientIp sets the corresponding parameter name and returns the struct.
func (r *ExplainSlowLogTemplateOptionalParameters) WithClientIp(clientIp string) *ExplainSlowLogTemplateOptionalParameters {
	r.ClientIp = &clientIp
	return r
}

// WithAppName sets the corresponding parameter name and returns the struct.
func (r *ExplainSlowLogTemplateOptionalParameters) WithAppName(appName string) *ExplainSlowLogTemplateOptionalParameters {
	r.AppName = &appName
	return r
}

// ExplainSlowLogTemplate Explain cluster slow log template.
// Explain a slow log template sample using DMS. The SQL is selected by templateId and time range; request body does not accept raw SQL. Only MySQL-compatible, PostgreSQL, and SQL Server SELECT samples are supported.
func (a *ClusterLogApi) ExplainSlowLogTemplate(ctx _context.Context, orgName string, clusterName string, templateId string, startTime string, endTime string, o ...ExplainSlowLogTemplateOptionalParameters) (ClusterSlowLogExplainResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPost
		localVarPostBody    interface{}
		localVarReturnValue ClusterSlowLogExplainResponse
		optionalParams      ExplainSlowLogTemplateOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, common.ReportError("only one argument of type ExplainSlowLogTemplateOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	// Add api info to context
	apiInfo := common.APIInfo{
		Tag:         "clusterLog",
		OperationID: "explainSlowLogTemplate",
		Path:        "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/slow/templates/{templateId}/explain",
		Version:     "",
	}
	ctx = context.WithValue(ctx, common.APIInfoCtxKey, apiInfo)

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, ".ClusterLogApi.ExplainSlowLogTemplate")
	if err != nil {
		return localVarReturnValue, nil, common.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/slow/templates/{templateId}/explain"
	localVarPath = strings.Replace(localVarPath, "{"+"orgName"+"}", _neturl.PathEscape(common.ParameterToString(orgName, "")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"clusterName"+"}", _neturl.PathEscape(common.ParameterToString(clusterName, "")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"templateId"+"}", _neturl.PathEscape(common.ParameterToString(templateId, "")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarQueryParams.Add("startTime", common.ParameterToString(startTime, ""))
	localVarQueryParams.Add("endTime", common.ParameterToString(endTime, ""))
	if optionalParams.ComponentName != nil {
		localVarQueryParams.Add("componentName", common.ParameterToString(*optionalParams.ComponentName, ""))
	}
	if optionalParams.InstanceName != nil {
		localVarQueryParams.Add("instanceName", common.ParameterToString(*optionalParams.InstanceName, ""))
	}
	if optionalParams.Query != nil {
		localVarQueryParams.Add("query", common.ParameterToString(*optionalParams.Query, ""))
	}
	if optionalParams.MinExecutionTime != nil {
		localVarQueryParams.Add("minExecutionTime", common.ParameterToString(*optionalParams.MinExecutionTime, ""))
	}
	if optionalParams.MaxExecutionTime != nil {
		localVarQueryParams.Add("maxExecutionTime", common.ParameterToString(*optionalParams.MaxExecutionTime, ""))
	}
	if optionalParams.MinLockTime != nil {
		localVarQueryParams.Add("minLockTime", common.ParameterToString(*optionalParams.MinLockTime, ""))
	}
	if optionalParams.MaxLockTime != nil {
		localVarQueryParams.Add("maxLockTime", common.ParameterToString(*optionalParams.MaxLockTime, ""))
	}
	if optionalParams.MinRowsExamined != nil {
		localVarQueryParams.Add("minRowsExamined", common.ParameterToString(*optionalParams.MinRowsExamined, ""))
	}
	if optionalParams.MaxRowsExamined != nil {
		localVarQueryParams.Add("maxRowsExamined", common.ParameterToString(*optionalParams.MaxRowsExamined, ""))
	}
	if optionalParams.MinRowsSent != nil {
		localVarQueryParams.Add("minRowsSent", common.ParameterToString(*optionalParams.MinRowsSent, ""))
	}
	if optionalParams.MaxRowsSent != nil {
		localVarQueryParams.Add("maxRowsSent", common.ParameterToString(*optionalParams.MaxRowsSent, ""))
	}
	if optionalParams.DbName != nil {
		localVarQueryParams.Add("dbName", common.ParameterToString(*optionalParams.DbName, ""))
	}
	if optionalParams.UserName != nil {
		localVarQueryParams.Add("userName", common.ParameterToString(*optionalParams.UserName, ""))
	}
	if optionalParams.ClientIp != nil {
		localVarQueryParams.Add("clientIp", common.ParameterToString(*optionalParams.ClientIp, ""))
	}
	if optionalParams.AppName != nil {
		localVarQueryParams.Add("appName", common.ParameterToString(*optionalParams.AppName, ""))
	}
	localVarHeaderParams["Accept"] = "application/json"

	common.SetAuthKeys(
		ctx,
		&localVarHeaderParams,
		[2]string{"DigestAuth", "Authorization"},
	)
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := common.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 401 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 {
			var v APIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// ExportClusterLogsOptionalParameters holds optional parameters for ExportClusterLogs.
type ExportClusterLogsOptionalParameters struct {
	StartTime        *int64
	EndTime          *int64
	Format           *string
	Query            *string
	QueryMode        *string
	Filename         *string
	ComponentName    *string
	InstanceName     *string
	InstanceNames    *[]string
	Levels           *[]string
	MinExecutionTime *float64
	MaxExecutionTime *float64
	MinLockTime      *float64
	MaxLockTime      *float64
	MinRowsExamined  *int64
	MaxRowsExamined  *int64
	MinRowsSent      *int64
	MaxRowsSent      *int64
	DbName           *string
	UserName         *string
	ClientIp         *string
	AppName          *string
	TemplateId       *string
	UnclassifiedOnly *bool
	MaxLines         *int64
}

// NewExportClusterLogsOptionalParameters creates an empty struct for parameters.
func NewExportClusterLogsOptionalParameters() *ExportClusterLogsOptionalParameters {
	this := ExportClusterLogsOptionalParameters{}
	return &this
}

// WithStartTime sets the corresponding parameter name and returns the struct.
func (r *ExportClusterLogsOptionalParameters) WithStartTime(startTime int64) *ExportClusterLogsOptionalParameters {
	r.StartTime = &startTime
	return r
}

// WithEndTime sets the corresponding parameter name and returns the struct.
func (r *ExportClusterLogsOptionalParameters) WithEndTime(endTime int64) *ExportClusterLogsOptionalParameters {
	r.EndTime = &endTime
	return r
}

// WithFormat sets the corresponding parameter name and returns the struct.
func (r *ExportClusterLogsOptionalParameters) WithFormat(format string) *ExportClusterLogsOptionalParameters {
	r.Format = &format
	return r
}

// WithQuery sets the corresponding parameter name and returns the struct.
func (r *ExportClusterLogsOptionalParameters) WithQuery(query string) *ExportClusterLogsOptionalParameters {
	r.Query = &query
	return r
}

// WithQueryMode sets the corresponding parameter name and returns the struct.
func (r *ExportClusterLogsOptionalParameters) WithQueryMode(queryMode string) *ExportClusterLogsOptionalParameters {
	r.QueryMode = &queryMode
	return r
}

// WithFilename sets the corresponding parameter name and returns the struct.
func (r *ExportClusterLogsOptionalParameters) WithFilename(filename string) *ExportClusterLogsOptionalParameters {
	r.Filename = &filename
	return r
}

// WithComponentName sets the corresponding parameter name and returns the struct.
func (r *ExportClusterLogsOptionalParameters) WithComponentName(componentName string) *ExportClusterLogsOptionalParameters {
	r.ComponentName = &componentName
	return r
}

// WithInstanceName sets the corresponding parameter name and returns the struct.
func (r *ExportClusterLogsOptionalParameters) WithInstanceName(instanceName string) *ExportClusterLogsOptionalParameters {
	r.InstanceName = &instanceName
	return r
}

// WithInstanceNames sets the corresponding parameter name and returns the struct.
func (r *ExportClusterLogsOptionalParameters) WithInstanceNames(instanceNames []string) *ExportClusterLogsOptionalParameters {
	r.InstanceNames = &instanceNames
	return r
}

// WithLevels sets the corresponding parameter name and returns the struct.
func (r *ExportClusterLogsOptionalParameters) WithLevels(levels []string) *ExportClusterLogsOptionalParameters {
	r.Levels = &levels
	return r
}

// WithMinExecutionTime sets the corresponding parameter name and returns the struct.
func (r *ExportClusterLogsOptionalParameters) WithMinExecutionTime(minExecutionTime float64) *ExportClusterLogsOptionalParameters {
	r.MinExecutionTime = &minExecutionTime
	return r
}

// WithMaxExecutionTime sets the corresponding parameter name and returns the struct.
func (r *ExportClusterLogsOptionalParameters) WithMaxExecutionTime(maxExecutionTime float64) *ExportClusterLogsOptionalParameters {
	r.MaxExecutionTime = &maxExecutionTime
	return r
}

// WithMinLockTime sets the corresponding parameter name and returns the struct.
func (r *ExportClusterLogsOptionalParameters) WithMinLockTime(minLockTime float64) *ExportClusterLogsOptionalParameters {
	r.MinLockTime = &minLockTime
	return r
}

// WithMaxLockTime sets the corresponding parameter name and returns the struct.
func (r *ExportClusterLogsOptionalParameters) WithMaxLockTime(maxLockTime float64) *ExportClusterLogsOptionalParameters {
	r.MaxLockTime = &maxLockTime
	return r
}

// WithMinRowsExamined sets the corresponding parameter name and returns the struct.
func (r *ExportClusterLogsOptionalParameters) WithMinRowsExamined(minRowsExamined int64) *ExportClusterLogsOptionalParameters {
	r.MinRowsExamined = &minRowsExamined
	return r
}

// WithMaxRowsExamined sets the corresponding parameter name and returns the struct.
func (r *ExportClusterLogsOptionalParameters) WithMaxRowsExamined(maxRowsExamined int64) *ExportClusterLogsOptionalParameters {
	r.MaxRowsExamined = &maxRowsExamined
	return r
}

// WithMinRowsSent sets the corresponding parameter name and returns the struct.
func (r *ExportClusterLogsOptionalParameters) WithMinRowsSent(minRowsSent int64) *ExportClusterLogsOptionalParameters {
	r.MinRowsSent = &minRowsSent
	return r
}

// WithMaxRowsSent sets the corresponding parameter name and returns the struct.
func (r *ExportClusterLogsOptionalParameters) WithMaxRowsSent(maxRowsSent int64) *ExportClusterLogsOptionalParameters {
	r.MaxRowsSent = &maxRowsSent
	return r
}

// WithDbName sets the corresponding parameter name and returns the struct.
func (r *ExportClusterLogsOptionalParameters) WithDbName(dbName string) *ExportClusterLogsOptionalParameters {
	r.DbName = &dbName
	return r
}

// WithUserName sets the corresponding parameter name and returns the struct.
func (r *ExportClusterLogsOptionalParameters) WithUserName(userName string) *ExportClusterLogsOptionalParameters {
	r.UserName = &userName
	return r
}

// WithClientIp sets the corresponding parameter name and returns the struct.
func (r *ExportClusterLogsOptionalParameters) WithClientIp(clientIp string) *ExportClusterLogsOptionalParameters {
	r.ClientIp = &clientIp
	return r
}

// WithAppName sets the corresponding parameter name and returns the struct.
func (r *ExportClusterLogsOptionalParameters) WithAppName(appName string) *ExportClusterLogsOptionalParameters {
	r.AppName = &appName
	return r
}

// WithTemplateId sets the corresponding parameter name and returns the struct.
func (r *ExportClusterLogsOptionalParameters) WithTemplateId(templateId string) *ExportClusterLogsOptionalParameters {
	r.TemplateId = &templateId
	return r
}

// WithUnclassifiedOnly sets the corresponding parameter name and returns the struct.
func (r *ExportClusterLogsOptionalParameters) WithUnclassifiedOnly(unclassifiedOnly bool) *ExportClusterLogsOptionalParameters {
	r.UnclassifiedOnly = &unclassifiedOnly
	return r
}

// WithMaxLines sets the corresponding parameter name and returns the struct.
func (r *ExportClusterLogsOptionalParameters) WithMaxLines(maxLines int64) *ExportClusterLogsOptionalParameters {
	r.MaxLines = &maxLines
	return r
}

// ExportClusterLogs Export cluster logs.
// Export cluster logs and return as a file download
func (a *ClusterLogApi) ExportClusterLogs(ctx _context.Context, orgName string, clusterName string, logType string, o ...ExportClusterLogsOptionalParameters) (_io.Reader, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue _io.Reader
		optionalParams      ExportClusterLogsOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, common.ReportError("only one argument of type ExportClusterLogsOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	// Add api info to context
	apiInfo := common.APIInfo{
		Tag:         "clusterLog",
		OperationID: "exportClusterLogs",
		Path:        "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/export",
		Version:     "",
	}
	ctx = context.WithValue(ctx, common.APIInfoCtxKey, apiInfo)

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, ".ClusterLogApi.ExportClusterLogs")
	if err != nil {
		return localVarReturnValue, nil, common.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/export"
	localVarPath = strings.Replace(localVarPath, "{"+"orgName"+"}", _neturl.PathEscape(common.ParameterToString(orgName, "")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"clusterName"+"}", _neturl.PathEscape(common.ParameterToString(clusterName, "")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarQueryParams.Add("logType", common.ParameterToString(logType, ""))
	if optionalParams.StartTime != nil {
		localVarQueryParams.Add("startTime", common.ParameterToString(*optionalParams.StartTime, ""))
	}
	if optionalParams.EndTime != nil {
		localVarQueryParams.Add("endTime", common.ParameterToString(*optionalParams.EndTime, ""))
	}
	if optionalParams.Format != nil {
		localVarQueryParams.Add("format", common.ParameterToString(*optionalParams.Format, ""))
	}
	if optionalParams.Query != nil {
		localVarQueryParams.Add("query", common.ParameterToString(*optionalParams.Query, ""))
	}
	if optionalParams.QueryMode != nil {
		localVarQueryParams.Add("queryMode", common.ParameterToString(*optionalParams.QueryMode, ""))
	}
	if optionalParams.Filename != nil {
		localVarQueryParams.Add("filename", common.ParameterToString(*optionalParams.Filename, ""))
	}
	if optionalParams.ComponentName != nil {
		localVarQueryParams.Add("componentName", common.ParameterToString(*optionalParams.ComponentName, ""))
	}
	if optionalParams.InstanceName != nil {
		localVarQueryParams.Add("instanceName", common.ParameterToString(*optionalParams.InstanceName, ""))
	}
	if optionalParams.InstanceNames != nil {
		t := *optionalParams.InstanceNames
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("instanceNames", common.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("instanceNames", common.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.Levels != nil {
		t := *optionalParams.Levels
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("levels", common.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("levels", common.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.MinExecutionTime != nil {
		localVarQueryParams.Add("minExecutionTime", common.ParameterToString(*optionalParams.MinExecutionTime, ""))
	}
	if optionalParams.MaxExecutionTime != nil {
		localVarQueryParams.Add("maxExecutionTime", common.ParameterToString(*optionalParams.MaxExecutionTime, ""))
	}
	if optionalParams.MinLockTime != nil {
		localVarQueryParams.Add("minLockTime", common.ParameterToString(*optionalParams.MinLockTime, ""))
	}
	if optionalParams.MaxLockTime != nil {
		localVarQueryParams.Add("maxLockTime", common.ParameterToString(*optionalParams.MaxLockTime, ""))
	}
	if optionalParams.MinRowsExamined != nil {
		localVarQueryParams.Add("minRowsExamined", common.ParameterToString(*optionalParams.MinRowsExamined, ""))
	}
	if optionalParams.MaxRowsExamined != nil {
		localVarQueryParams.Add("maxRowsExamined", common.ParameterToString(*optionalParams.MaxRowsExamined, ""))
	}
	if optionalParams.MinRowsSent != nil {
		localVarQueryParams.Add("minRowsSent", common.ParameterToString(*optionalParams.MinRowsSent, ""))
	}
	if optionalParams.MaxRowsSent != nil {
		localVarQueryParams.Add("maxRowsSent", common.ParameterToString(*optionalParams.MaxRowsSent, ""))
	}
	if optionalParams.DbName != nil {
		localVarQueryParams.Add("dbName", common.ParameterToString(*optionalParams.DbName, ""))
	}
	if optionalParams.UserName != nil {
		localVarQueryParams.Add("userName", common.ParameterToString(*optionalParams.UserName, ""))
	}
	if optionalParams.ClientIp != nil {
		localVarQueryParams.Add("clientIp", common.ParameterToString(*optionalParams.ClientIp, ""))
	}
	if optionalParams.AppName != nil {
		localVarQueryParams.Add("appName", common.ParameterToString(*optionalParams.AppName, ""))
	}
	if optionalParams.TemplateId != nil {
		localVarQueryParams.Add("templateId", common.ParameterToString(*optionalParams.TemplateId, ""))
	}
	if optionalParams.UnclassifiedOnly != nil {
		localVarQueryParams.Add("unclassifiedOnly", common.ParameterToString(*optionalParams.UnclassifiedOnly, ""))
	}
	if optionalParams.MaxLines != nil {
		localVarQueryParams.Add("maxLines", common.ParameterToString(*optionalParams.MaxLines, ""))
	}
	localVarHeaderParams["Accept"] = "application/json"

	common.SetAuthKeys(
		ctx,
		&localVarHeaderParams,
		[2]string{"DigestAuth", "Authorization"},
	)
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {

		localVarBody, err := common.ReadBody(localVarHTTPResponse)
		if err != nil {
			return localVarReturnValue, localVarHTTPResponse, err
		}
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 401 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 503 || localVarHTTPResponse.StatusCode == 504 {
			var v APIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}
	localVarReturnValue = localVarHTTPResponse.Body

	return localVarReturnValue, localVarHTTPResponse, nil
}

// GetClusterLogRetention Get cluster log retention.
func (a *ClusterLogApi) GetClusterLogRetention(ctx _context.Context, orgName string, clusterName string) (LogRetention, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue LogRetention
	)

	// Add api info to context
	apiInfo := common.APIInfo{
		Tag:         "clusterLog",
		OperationID: "getClusterLogRetention",
		Path:        "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/retention",
		Version:     "",
	}
	ctx = context.WithValue(ctx, common.APIInfoCtxKey, apiInfo)

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, ".ClusterLogApi.GetClusterLogRetention")
	if err != nil {
		return localVarReturnValue, nil, common.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/retention"
	localVarPath = strings.Replace(localVarPath, "{"+"orgName"+"}", _neturl.PathEscape(common.ParameterToString(orgName, "")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"clusterName"+"}", _neturl.PathEscape(common.ParameterToString(clusterName, "")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarHeaderParams["Accept"] = "application/json"

	common.SetAuthKeys(
		ctx,
		&localVarHeaderParams,
		[2]string{"DigestAuth", "Authorization"},
	)
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := common.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 401 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 500 {
			var v APIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// GetSlowLogStatsOptionalParameters holds optional parameters for GetSlowLogStats.
type GetSlowLogStatsOptionalParameters struct {
	ComponentName    *string
	InstanceName     *string
	Query            *string
	MinExecutionTime *float64
	MaxExecutionTime *float64
	MinLockTime      *float64
	MaxLockTime      *float64
	MinRowsExamined  *int64
	MaxRowsExamined  *int64
	MinRowsSent      *int64
	MaxRowsSent      *int64
	DbName           *string
	UserName         *string
	ClientIp         *string
	AppName          *string
	TemplateId       *string
	UnclassifiedOnly *bool
}

// NewGetSlowLogStatsOptionalParameters creates an empty struct for parameters.
func NewGetSlowLogStatsOptionalParameters() *GetSlowLogStatsOptionalParameters {
	this := GetSlowLogStatsOptionalParameters{}
	return &this
}

// WithComponentName sets the corresponding parameter name and returns the struct.
func (r *GetSlowLogStatsOptionalParameters) WithComponentName(componentName string) *GetSlowLogStatsOptionalParameters {
	r.ComponentName = &componentName
	return r
}

// WithInstanceName sets the corresponding parameter name and returns the struct.
func (r *GetSlowLogStatsOptionalParameters) WithInstanceName(instanceName string) *GetSlowLogStatsOptionalParameters {
	r.InstanceName = &instanceName
	return r
}

// WithQuery sets the corresponding parameter name and returns the struct.
func (r *GetSlowLogStatsOptionalParameters) WithQuery(query string) *GetSlowLogStatsOptionalParameters {
	r.Query = &query
	return r
}

// WithMinExecutionTime sets the corresponding parameter name and returns the struct.
func (r *GetSlowLogStatsOptionalParameters) WithMinExecutionTime(minExecutionTime float64) *GetSlowLogStatsOptionalParameters {
	r.MinExecutionTime = &minExecutionTime
	return r
}

// WithMaxExecutionTime sets the corresponding parameter name and returns the struct.
func (r *GetSlowLogStatsOptionalParameters) WithMaxExecutionTime(maxExecutionTime float64) *GetSlowLogStatsOptionalParameters {
	r.MaxExecutionTime = &maxExecutionTime
	return r
}

// WithMinLockTime sets the corresponding parameter name and returns the struct.
func (r *GetSlowLogStatsOptionalParameters) WithMinLockTime(minLockTime float64) *GetSlowLogStatsOptionalParameters {
	r.MinLockTime = &minLockTime
	return r
}

// WithMaxLockTime sets the corresponding parameter name and returns the struct.
func (r *GetSlowLogStatsOptionalParameters) WithMaxLockTime(maxLockTime float64) *GetSlowLogStatsOptionalParameters {
	r.MaxLockTime = &maxLockTime
	return r
}

// WithMinRowsExamined sets the corresponding parameter name and returns the struct.
func (r *GetSlowLogStatsOptionalParameters) WithMinRowsExamined(minRowsExamined int64) *GetSlowLogStatsOptionalParameters {
	r.MinRowsExamined = &minRowsExamined
	return r
}

// WithMaxRowsExamined sets the corresponding parameter name and returns the struct.
func (r *GetSlowLogStatsOptionalParameters) WithMaxRowsExamined(maxRowsExamined int64) *GetSlowLogStatsOptionalParameters {
	r.MaxRowsExamined = &maxRowsExamined
	return r
}

// WithMinRowsSent sets the corresponding parameter name and returns the struct.
func (r *GetSlowLogStatsOptionalParameters) WithMinRowsSent(minRowsSent int64) *GetSlowLogStatsOptionalParameters {
	r.MinRowsSent = &minRowsSent
	return r
}

// WithMaxRowsSent sets the corresponding parameter name and returns the struct.
func (r *GetSlowLogStatsOptionalParameters) WithMaxRowsSent(maxRowsSent int64) *GetSlowLogStatsOptionalParameters {
	r.MaxRowsSent = &maxRowsSent
	return r
}

// WithDbName sets the corresponding parameter name and returns the struct.
func (r *GetSlowLogStatsOptionalParameters) WithDbName(dbName string) *GetSlowLogStatsOptionalParameters {
	r.DbName = &dbName
	return r
}

// WithUserName sets the corresponding parameter name and returns the struct.
func (r *GetSlowLogStatsOptionalParameters) WithUserName(userName string) *GetSlowLogStatsOptionalParameters {
	r.UserName = &userName
	return r
}

// WithClientIp sets the corresponding parameter name and returns the struct.
func (r *GetSlowLogStatsOptionalParameters) WithClientIp(clientIp string) *GetSlowLogStatsOptionalParameters {
	r.ClientIp = &clientIp
	return r
}

// WithAppName sets the corresponding parameter name and returns the struct.
func (r *GetSlowLogStatsOptionalParameters) WithAppName(appName string) *GetSlowLogStatsOptionalParameters {
	r.AppName = &appName
	return r
}

// WithTemplateId sets the corresponding parameter name and returns the struct.
func (r *GetSlowLogStatsOptionalParameters) WithTemplateId(templateId string) *GetSlowLogStatsOptionalParameters {
	r.TemplateId = &templateId
	return r
}

// WithUnclassifiedOnly sets the corresponding parameter name and returns the struct.
func (r *GetSlowLogStatsOptionalParameters) WithUnclassifiedOnly(unclassifiedOnly bool) *GetSlowLogStatsOptionalParameters {
	r.UnclassifiedOnly = &unclassifiedOnly
	return r
}

// GetSlowLogStats Get cluster slow log statistics.
// Get statistics summary for slow logs of a cluster. When the same slow log filters are supplied, totalSlowLogs can be used as the filtered list preview count.
func (a *ClusterLogApi) GetSlowLogStats(ctx _context.Context, orgName string, clusterName string, startTime string, endTime string, o ...GetSlowLogStatsOptionalParameters) (ClusterSlowLogStats, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue ClusterSlowLogStats
		optionalParams      GetSlowLogStatsOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, common.ReportError("only one argument of type GetSlowLogStatsOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	// Add api info to context
	apiInfo := common.APIInfo{
		Tag:         "clusterLog",
		OperationID: "getSlowLogStats",
		Path:        "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/slow/stats",
		Version:     "",
	}
	ctx = context.WithValue(ctx, common.APIInfoCtxKey, apiInfo)

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, ".ClusterLogApi.GetSlowLogStats")
	if err != nil {
		return localVarReturnValue, nil, common.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/slow/stats"
	localVarPath = strings.Replace(localVarPath, "{"+"orgName"+"}", _neturl.PathEscape(common.ParameterToString(orgName, "")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"clusterName"+"}", _neturl.PathEscape(common.ParameterToString(clusterName, "")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarQueryParams.Add("startTime", common.ParameterToString(startTime, ""))
	localVarQueryParams.Add("endTime", common.ParameterToString(endTime, ""))
	if optionalParams.ComponentName != nil {
		localVarQueryParams.Add("componentName", common.ParameterToString(*optionalParams.ComponentName, ""))
	}
	if optionalParams.InstanceName != nil {
		localVarQueryParams.Add("instanceName", common.ParameterToString(*optionalParams.InstanceName, ""))
	}
	if optionalParams.Query != nil {
		localVarQueryParams.Add("query", common.ParameterToString(*optionalParams.Query, ""))
	}
	if optionalParams.MinExecutionTime != nil {
		localVarQueryParams.Add("minExecutionTime", common.ParameterToString(*optionalParams.MinExecutionTime, ""))
	}
	if optionalParams.MaxExecutionTime != nil {
		localVarQueryParams.Add("maxExecutionTime", common.ParameterToString(*optionalParams.MaxExecutionTime, ""))
	}
	if optionalParams.MinLockTime != nil {
		localVarQueryParams.Add("minLockTime", common.ParameterToString(*optionalParams.MinLockTime, ""))
	}
	if optionalParams.MaxLockTime != nil {
		localVarQueryParams.Add("maxLockTime", common.ParameterToString(*optionalParams.MaxLockTime, ""))
	}
	if optionalParams.MinRowsExamined != nil {
		localVarQueryParams.Add("minRowsExamined", common.ParameterToString(*optionalParams.MinRowsExamined, ""))
	}
	if optionalParams.MaxRowsExamined != nil {
		localVarQueryParams.Add("maxRowsExamined", common.ParameterToString(*optionalParams.MaxRowsExamined, ""))
	}
	if optionalParams.MinRowsSent != nil {
		localVarQueryParams.Add("minRowsSent", common.ParameterToString(*optionalParams.MinRowsSent, ""))
	}
	if optionalParams.MaxRowsSent != nil {
		localVarQueryParams.Add("maxRowsSent", common.ParameterToString(*optionalParams.MaxRowsSent, ""))
	}
	if optionalParams.DbName != nil {
		localVarQueryParams.Add("dbName", common.ParameterToString(*optionalParams.DbName, ""))
	}
	if optionalParams.UserName != nil {
		localVarQueryParams.Add("userName", common.ParameterToString(*optionalParams.UserName, ""))
	}
	if optionalParams.ClientIp != nil {
		localVarQueryParams.Add("clientIp", common.ParameterToString(*optionalParams.ClientIp, ""))
	}
	if optionalParams.AppName != nil {
		localVarQueryParams.Add("appName", common.ParameterToString(*optionalParams.AppName, ""))
	}
	if optionalParams.TemplateId != nil {
		localVarQueryParams.Add("templateId", common.ParameterToString(*optionalParams.TemplateId, ""))
	}
	if optionalParams.UnclassifiedOnly != nil {
		localVarQueryParams.Add("unclassifiedOnly", common.ParameterToString(*optionalParams.UnclassifiedOnly, ""))
	}
	localVarHeaderParams["Accept"] = "application/json"

	common.SetAuthKeys(
		ctx,
		&localVarHeaderParams,
		[2]string{"DigestAuth", "Authorization"},
	)
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := common.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 401 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 {
			var v APIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// GetSlowLogTemplateOptionalParameters holds optional parameters for GetSlowLogTemplate.
type GetSlowLogTemplateOptionalParameters struct {
	ComponentName    *string
	InstanceName     *string
	Query            *string
	MinExecutionTime *float64
	MaxExecutionTime *float64
	MinLockTime      *float64
	MaxLockTime      *float64
	MinRowsExamined  *int64
	MaxRowsExamined  *int64
	MinRowsSent      *int64
	MaxRowsSent      *int64
	DbName           *string
	UserName         *string
	ClientIp         *string
	AppName          *string
}

// NewGetSlowLogTemplateOptionalParameters creates an empty struct for parameters.
func NewGetSlowLogTemplateOptionalParameters() *GetSlowLogTemplateOptionalParameters {
	this := GetSlowLogTemplateOptionalParameters{}
	return &this
}

// WithComponentName sets the corresponding parameter name and returns the struct.
func (r *GetSlowLogTemplateOptionalParameters) WithComponentName(componentName string) *GetSlowLogTemplateOptionalParameters {
	r.ComponentName = &componentName
	return r
}

// WithInstanceName sets the corresponding parameter name and returns the struct.
func (r *GetSlowLogTemplateOptionalParameters) WithInstanceName(instanceName string) *GetSlowLogTemplateOptionalParameters {
	r.InstanceName = &instanceName
	return r
}

// WithQuery sets the corresponding parameter name and returns the struct.
func (r *GetSlowLogTemplateOptionalParameters) WithQuery(query string) *GetSlowLogTemplateOptionalParameters {
	r.Query = &query
	return r
}

// WithMinExecutionTime sets the corresponding parameter name and returns the struct.
func (r *GetSlowLogTemplateOptionalParameters) WithMinExecutionTime(minExecutionTime float64) *GetSlowLogTemplateOptionalParameters {
	r.MinExecutionTime = &minExecutionTime
	return r
}

// WithMaxExecutionTime sets the corresponding parameter name and returns the struct.
func (r *GetSlowLogTemplateOptionalParameters) WithMaxExecutionTime(maxExecutionTime float64) *GetSlowLogTemplateOptionalParameters {
	r.MaxExecutionTime = &maxExecutionTime
	return r
}

// WithMinLockTime sets the corresponding parameter name and returns the struct.
func (r *GetSlowLogTemplateOptionalParameters) WithMinLockTime(minLockTime float64) *GetSlowLogTemplateOptionalParameters {
	r.MinLockTime = &minLockTime
	return r
}

// WithMaxLockTime sets the corresponding parameter name and returns the struct.
func (r *GetSlowLogTemplateOptionalParameters) WithMaxLockTime(maxLockTime float64) *GetSlowLogTemplateOptionalParameters {
	r.MaxLockTime = &maxLockTime
	return r
}

// WithMinRowsExamined sets the corresponding parameter name and returns the struct.
func (r *GetSlowLogTemplateOptionalParameters) WithMinRowsExamined(minRowsExamined int64) *GetSlowLogTemplateOptionalParameters {
	r.MinRowsExamined = &minRowsExamined
	return r
}

// WithMaxRowsExamined sets the corresponding parameter name and returns the struct.
func (r *GetSlowLogTemplateOptionalParameters) WithMaxRowsExamined(maxRowsExamined int64) *GetSlowLogTemplateOptionalParameters {
	r.MaxRowsExamined = &maxRowsExamined
	return r
}

// WithMinRowsSent sets the corresponding parameter name and returns the struct.
func (r *GetSlowLogTemplateOptionalParameters) WithMinRowsSent(minRowsSent int64) *GetSlowLogTemplateOptionalParameters {
	r.MinRowsSent = &minRowsSent
	return r
}

// WithMaxRowsSent sets the corresponding parameter name and returns the struct.
func (r *GetSlowLogTemplateOptionalParameters) WithMaxRowsSent(maxRowsSent int64) *GetSlowLogTemplateOptionalParameters {
	r.MaxRowsSent = &maxRowsSent
	return r
}

// WithDbName sets the corresponding parameter name and returns the struct.
func (r *GetSlowLogTemplateOptionalParameters) WithDbName(dbName string) *GetSlowLogTemplateOptionalParameters {
	r.DbName = &dbName
	return r
}

// WithUserName sets the corresponding parameter name and returns the struct.
func (r *GetSlowLogTemplateOptionalParameters) WithUserName(userName string) *GetSlowLogTemplateOptionalParameters {
	r.UserName = &userName
	return r
}

// WithClientIp sets the corresponding parameter name and returns the struct.
func (r *GetSlowLogTemplateOptionalParameters) WithClientIp(clientIp string) *GetSlowLogTemplateOptionalParameters {
	r.ClientIp = &clientIp
	return r
}

// WithAppName sets the corresponding parameter name and returns the struct.
func (r *GetSlowLogTemplateOptionalParameters) WithAppName(appName string) *GetSlowLogTemplateOptionalParameters {
	r.AppName = &appName
	return r
}

// GetSlowLogTemplate Get cluster slow log template.
// Get a slow log template of a cluster (VictoriaLogs backend only)
func (a *ClusterLogApi) GetSlowLogTemplate(ctx _context.Context, orgName string, clusterName string, templateId string, startTime string, endTime string, o ...GetSlowLogTemplateOptionalParameters) (ClusterSlowLogTemplate, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue ClusterSlowLogTemplate
		optionalParams      GetSlowLogTemplateOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, common.ReportError("only one argument of type GetSlowLogTemplateOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	// Add api info to context
	apiInfo := common.APIInfo{
		Tag:         "clusterLog",
		OperationID: "getSlowLogTemplate",
		Path:        "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/slow/templates/{templateId}",
		Version:     "",
	}
	ctx = context.WithValue(ctx, common.APIInfoCtxKey, apiInfo)

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, ".ClusterLogApi.GetSlowLogTemplate")
	if err != nil {
		return localVarReturnValue, nil, common.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/slow/templates/{templateId}"
	localVarPath = strings.Replace(localVarPath, "{"+"orgName"+"}", _neturl.PathEscape(common.ParameterToString(orgName, "")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"clusterName"+"}", _neturl.PathEscape(common.ParameterToString(clusterName, "")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"templateId"+"}", _neturl.PathEscape(common.ParameterToString(templateId, "")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarQueryParams.Add("startTime", common.ParameterToString(startTime, ""))
	localVarQueryParams.Add("endTime", common.ParameterToString(endTime, ""))
	if optionalParams.ComponentName != nil {
		localVarQueryParams.Add("componentName", common.ParameterToString(*optionalParams.ComponentName, ""))
	}
	if optionalParams.InstanceName != nil {
		localVarQueryParams.Add("instanceName", common.ParameterToString(*optionalParams.InstanceName, ""))
	}
	if optionalParams.Query != nil {
		localVarQueryParams.Add("query", common.ParameterToString(*optionalParams.Query, ""))
	}
	if optionalParams.MinExecutionTime != nil {
		localVarQueryParams.Add("minExecutionTime", common.ParameterToString(*optionalParams.MinExecutionTime, ""))
	}
	if optionalParams.MaxExecutionTime != nil {
		localVarQueryParams.Add("maxExecutionTime", common.ParameterToString(*optionalParams.MaxExecutionTime, ""))
	}
	if optionalParams.MinLockTime != nil {
		localVarQueryParams.Add("minLockTime", common.ParameterToString(*optionalParams.MinLockTime, ""))
	}
	if optionalParams.MaxLockTime != nil {
		localVarQueryParams.Add("maxLockTime", common.ParameterToString(*optionalParams.MaxLockTime, ""))
	}
	if optionalParams.MinRowsExamined != nil {
		localVarQueryParams.Add("minRowsExamined", common.ParameterToString(*optionalParams.MinRowsExamined, ""))
	}
	if optionalParams.MaxRowsExamined != nil {
		localVarQueryParams.Add("maxRowsExamined", common.ParameterToString(*optionalParams.MaxRowsExamined, ""))
	}
	if optionalParams.MinRowsSent != nil {
		localVarQueryParams.Add("minRowsSent", common.ParameterToString(*optionalParams.MinRowsSent, ""))
	}
	if optionalParams.MaxRowsSent != nil {
		localVarQueryParams.Add("maxRowsSent", common.ParameterToString(*optionalParams.MaxRowsSent, ""))
	}
	if optionalParams.DbName != nil {
		localVarQueryParams.Add("dbName", common.ParameterToString(*optionalParams.DbName, ""))
	}
	if optionalParams.UserName != nil {
		localVarQueryParams.Add("userName", common.ParameterToString(*optionalParams.UserName, ""))
	}
	if optionalParams.ClientIp != nil {
		localVarQueryParams.Add("clientIp", common.ParameterToString(*optionalParams.ClientIp, ""))
	}
	if optionalParams.AppName != nil {
		localVarQueryParams.Add("appName", common.ParameterToString(*optionalParams.AppName, ""))
	}
	localVarHeaderParams["Accept"] = "application/json"

	common.SetAuthKeys(
		ctx,
		&localVarHeaderParams,
		[2]string{"DigestAuth", "Authorization"},
	)
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := common.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 401 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 {
			var v APIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// ListLogSavedQueries List saved log queries.
// List the organization's shared log queries, newest first.
func (a *ClusterLogApi) ListLogSavedQueries(ctx _context.Context, orgName string) (LogSavedQueryList, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue LogSavedQueryList
	)

	// Add api info to context
	apiInfo := common.APIInfo{
		Tag:         "clusterLog",
		OperationID: "listLogSavedQueries",
		Path:        "/api/v1/organizations/{orgName}/logs/savedQueries",
		Version:     "",
	}
	ctx = context.WithValue(ctx, common.APIInfoCtxKey, apiInfo)

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, ".ClusterLogApi.ListLogSavedQueries")
	if err != nil {
		return localVarReturnValue, nil, common.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v1/organizations/{orgName}/logs/savedQueries"
	localVarPath = strings.Replace(localVarPath, "{"+"orgName"+"}", _neturl.PathEscape(common.ParameterToString(orgName, "")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarHeaderParams["Accept"] = "application/json"

	common.SetAuthKeys(
		ctx,
		&localVarHeaderParams,
		[2]string{"DigestAuth", "Authorization"},
	)
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := common.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 401 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 500 {
			var v APIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// PutClusterLogRetention Set cluster log retention.
// Replaces the current settings. Applies to the next cleanup.
func (a *ClusterLogApi) PutClusterLogRetention(ctx _context.Context, orgName string, clusterName string, body LogRetention) (LogRetention, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPut
		localVarPostBody    interface{}
		localVarReturnValue LogRetention
	)

	// Add api info to context
	apiInfo := common.APIInfo{
		Tag:         "clusterLog",
		OperationID: "putClusterLogRetention",
		Path:        "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/retention",
		Version:     "",
	}
	ctx = context.WithValue(ctx, common.APIInfoCtxKey, apiInfo)

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, ".ClusterLogApi.PutClusterLogRetention")
	if err != nil {
		return localVarReturnValue, nil, common.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/retention"
	localVarPath = strings.Replace(localVarPath, "{"+"orgName"+"}", _neturl.PathEscape(common.ParameterToString(orgName, "")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"clusterName"+"}", _neturl.PathEscape(common.ParameterToString(clusterName, "")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarHeaderParams["Content-Type"] = "application/json"
	localVarHeaderParams["Accept"] = "application/json"

	// body params
	localVarPostBody = &body
	common.SetAuthKeys(
		ctx,
		&localVarHeaderParams,
		[2]string{"DigestAuth", "Authorization"},
	)
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := common.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 401 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 500 {
			var v APIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// QueryAuditLogsOptionalParameters holds optional parameters for QueryAuditLogs.
type QueryAuditLogsOptionalParameters struct {
	Limit         *string
	ComponentName *string
	InstanceName  *string
	Query         *string
	Filename      *string
	SortType      *SortType
}

// NewQueryAuditLogsOptionalParameters creates an empty struct for parameters.
func NewQueryAuditLogsOptionalParameters() *QueryAuditLogsOptionalParameters {
	this := QueryAuditLogsOptionalParameters{}
	return &this
}

// WithLimit sets the corresponding parameter name and returns the struct.
func (r *QueryAuditLogsOptionalParameters) WithLimit(limit string) *QueryAuditLogsOptionalParameters {
	r.Limit = &limit
	return r
}

// WithComponentName sets the corresponding parameter name and returns the struct.
func (r *QueryAuditLogsOptionalParameters) WithComponentName(componentName string) *QueryAuditLogsOptionalParameters {
	r.ComponentName = &componentName
	return r
}

// WithInstanceName sets the corresponding parameter name and returns the struct.
func (r *QueryAuditLogsOptionalParameters) WithInstanceName(instanceName string) *QueryAuditLogsOptionalParameters {
	r.InstanceName = &instanceName
	return r
}

// WithQuery sets the corresponding parameter name and returns the struct.
func (r *QueryAuditLogsOptionalParameters) WithQuery(query string) *QueryAuditLogsOptionalParameters {
	r.Query = &query
	return r
}

// WithFilename sets the corresponding parameter name and returns the struct.
func (r *QueryAuditLogsOptionalParameters) WithFilename(filename string) *QueryAuditLogsOptionalParameters {
	r.Filename = &filename
	return r
}

// WithSortType sets the corresponding parameter name and returns the struct.
func (r *QueryAuditLogsOptionalParameters) WithSortType(sortType SortType) *QueryAuditLogsOptionalParameters {
	r.SortType = &sortType
	return r
}

// QueryAuditLogs Query cluster audit logs.
// Query audit logs of a cluster
func (a *ClusterLogApi) QueryAuditLogs(ctx _context.Context, orgName string, clusterName string, startTime string, endTime string, o ...QueryAuditLogsOptionalParameters) (ClusterExecutionLog, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue ClusterExecutionLog
		optionalParams      QueryAuditLogsOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, common.ReportError("only one argument of type QueryAuditLogsOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	// Add api info to context
	apiInfo := common.APIInfo{
		Tag:         "clusterLog",
		OperationID: "queryAuditLogs",
		Path:        "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/audit",
		Version:     "",
	}
	ctx = context.WithValue(ctx, common.APIInfoCtxKey, apiInfo)

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, ".ClusterLogApi.QueryAuditLogs")
	if err != nil {
		return localVarReturnValue, nil, common.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/audit"
	localVarPath = strings.Replace(localVarPath, "{"+"orgName"+"}", _neturl.PathEscape(common.ParameterToString(orgName, "")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"clusterName"+"}", _neturl.PathEscape(common.ParameterToString(clusterName, "")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarQueryParams.Add("startTime", common.ParameterToString(startTime, ""))
	localVarQueryParams.Add("endTime", common.ParameterToString(endTime, ""))
	if optionalParams.Limit != nil {
		localVarQueryParams.Add("limit", common.ParameterToString(*optionalParams.Limit, ""))
	}
	if optionalParams.ComponentName != nil {
		localVarQueryParams.Add("componentName", common.ParameterToString(*optionalParams.ComponentName, ""))
	}
	if optionalParams.InstanceName != nil {
		localVarQueryParams.Add("instanceName", common.ParameterToString(*optionalParams.InstanceName, ""))
	}
	if optionalParams.Query != nil {
		localVarQueryParams.Add("query", common.ParameterToString(*optionalParams.Query, ""))
	}
	if optionalParams.Filename != nil {
		localVarQueryParams.Add("filename", common.ParameterToString(*optionalParams.Filename, ""))
	}
	if optionalParams.SortType != nil {
		localVarQueryParams.Add("sortType", common.ParameterToString(*optionalParams.SortType, ""))
	}
	localVarHeaderParams["Accept"] = "application/json"

	common.SetAuthKeys(
		ctx,
		&localVarHeaderParams,
		[2]string{"DigestAuth", "Authorization"},
	)
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := common.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 401 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 {
			var v APIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// QueryErrorLogsOptionalParameters holds optional parameters for QueryErrorLogs.
type QueryErrorLogsOptionalParameters struct {
	ComponentName *string
	InstanceName  *string
	InstanceNames *[]string
	Filename      *string
	Levels        *[]string
	TemplateId    *string
	Query         *string
	QueryMode     *string
	Limit         *string
	SortType      *SortType
}

// NewQueryErrorLogsOptionalParameters creates an empty struct for parameters.
func NewQueryErrorLogsOptionalParameters() *QueryErrorLogsOptionalParameters {
	this := QueryErrorLogsOptionalParameters{}
	return &this
}

// WithComponentName sets the corresponding parameter name and returns the struct.
func (r *QueryErrorLogsOptionalParameters) WithComponentName(componentName string) *QueryErrorLogsOptionalParameters {
	r.ComponentName = &componentName
	return r
}

// WithInstanceName sets the corresponding parameter name and returns the struct.
func (r *QueryErrorLogsOptionalParameters) WithInstanceName(instanceName string) *QueryErrorLogsOptionalParameters {
	r.InstanceName = &instanceName
	return r
}

// WithInstanceNames sets the corresponding parameter name and returns the struct.
func (r *QueryErrorLogsOptionalParameters) WithInstanceNames(instanceNames []string) *QueryErrorLogsOptionalParameters {
	r.InstanceNames = &instanceNames
	return r
}

// WithFilename sets the corresponding parameter name and returns the struct.
func (r *QueryErrorLogsOptionalParameters) WithFilename(filename string) *QueryErrorLogsOptionalParameters {
	r.Filename = &filename
	return r
}

// WithLevels sets the corresponding parameter name and returns the struct.
func (r *QueryErrorLogsOptionalParameters) WithLevels(levels []string) *QueryErrorLogsOptionalParameters {
	r.Levels = &levels
	return r
}

// WithTemplateId sets the corresponding parameter name and returns the struct.
func (r *QueryErrorLogsOptionalParameters) WithTemplateId(templateId string) *QueryErrorLogsOptionalParameters {
	r.TemplateId = &templateId
	return r
}

// WithQuery sets the corresponding parameter name and returns the struct.
func (r *QueryErrorLogsOptionalParameters) WithQuery(query string) *QueryErrorLogsOptionalParameters {
	r.Query = &query
	return r
}

// WithQueryMode sets the corresponding parameter name and returns the struct.
func (r *QueryErrorLogsOptionalParameters) WithQueryMode(queryMode string) *QueryErrorLogsOptionalParameters {
	r.QueryMode = &queryMode
	return r
}

// WithLimit sets the corresponding parameter name and returns the struct.
func (r *QueryErrorLogsOptionalParameters) WithLimit(limit string) *QueryErrorLogsOptionalParameters {
	r.Limit = &limit
	return r
}

// WithSortType sets the corresponding parameter name and returns the struct.
func (r *QueryErrorLogsOptionalParameters) WithSortType(sortType SortType) *QueryErrorLogsOptionalParameters {
	r.SortType = &sortType
	return r
}

// QueryErrorLogs Query cluster error logs.
// Query error logs of a cluster
func (a *ClusterLogApi) QueryErrorLogs(ctx _context.Context, orgName string, clusterName string, startTime string, endTime string, o ...QueryErrorLogsOptionalParameters) (ClusterRawLogResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue ClusterRawLogResponse
		optionalParams      QueryErrorLogsOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, common.ReportError("only one argument of type QueryErrorLogsOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	// Add api info to context
	apiInfo := common.APIInfo{
		Tag:         "clusterLog",
		OperationID: "queryErrorLogs",
		Path:        "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/error",
		Version:     "",
	}
	ctx = context.WithValue(ctx, common.APIInfoCtxKey, apiInfo)

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, ".ClusterLogApi.QueryErrorLogs")
	if err != nil {
		return localVarReturnValue, nil, common.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/error"
	localVarPath = strings.Replace(localVarPath, "{"+"orgName"+"}", _neturl.PathEscape(common.ParameterToString(orgName, "")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"clusterName"+"}", _neturl.PathEscape(common.ParameterToString(clusterName, "")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarQueryParams.Add("startTime", common.ParameterToString(startTime, ""))
	localVarQueryParams.Add("endTime", common.ParameterToString(endTime, ""))
	if optionalParams.ComponentName != nil {
		localVarQueryParams.Add("componentName", common.ParameterToString(*optionalParams.ComponentName, ""))
	}
	if optionalParams.InstanceName != nil {
		localVarQueryParams.Add("instanceName", common.ParameterToString(*optionalParams.InstanceName, ""))
	}
	if optionalParams.InstanceNames != nil {
		t := *optionalParams.InstanceNames
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("instanceNames", common.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("instanceNames", common.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.Filename != nil {
		localVarQueryParams.Add("filename", common.ParameterToString(*optionalParams.Filename, ""))
	}
	if optionalParams.Levels != nil {
		t := *optionalParams.Levels
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("levels", common.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("levels", common.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.TemplateId != nil {
		localVarQueryParams.Add("templateId", common.ParameterToString(*optionalParams.TemplateId, ""))
	}
	if optionalParams.Query != nil {
		localVarQueryParams.Add("query", common.ParameterToString(*optionalParams.Query, ""))
	}
	if optionalParams.QueryMode != nil {
		localVarQueryParams.Add("queryMode", common.ParameterToString(*optionalParams.QueryMode, ""))
	}
	if optionalParams.Limit != nil {
		localVarQueryParams.Add("limit", common.ParameterToString(*optionalParams.Limit, ""))
	}
	if optionalParams.SortType != nil {
		localVarQueryParams.Add("sortType", common.ParameterToString(*optionalParams.SortType, ""))
	}
	localVarHeaderParams["Accept"] = "application/json"

	common.SetAuthKeys(
		ctx,
		&localVarHeaderParams,
		[2]string{"DigestAuth", "Authorization"},
	)
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := common.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 401 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 503 || localVarHTTPResponse.StatusCode == 504 {
			var v APIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// QueryLogContextOptionalParameters holds optional parameters for QueryLogContext.
type QueryLogContextOptionalParameters struct {
	ComponentName *string
	Filename      *string
	AnchorMessage *string
	Before        *int32
	After         *int32
}

// NewQueryLogContextOptionalParameters creates an empty struct for parameters.
func NewQueryLogContextOptionalParameters() *QueryLogContextOptionalParameters {
	this := QueryLogContextOptionalParameters{}
	return &this
}

// WithComponentName sets the corresponding parameter name and returns the struct.
func (r *QueryLogContextOptionalParameters) WithComponentName(componentName string) *QueryLogContextOptionalParameters {
	r.ComponentName = &componentName
	return r
}

// WithFilename sets the corresponding parameter name and returns the struct.
func (r *QueryLogContextOptionalParameters) WithFilename(filename string) *QueryLogContextOptionalParameters {
	r.Filename = &filename
	return r
}

// WithAnchorMessage sets the corresponding parameter name and returns the struct.
func (r *QueryLogContextOptionalParameters) WithAnchorMessage(anchorMessage string) *QueryLogContextOptionalParameters {
	r.AnchorMessage = &anchorMessage
	return r
}

// WithBefore sets the corresponding parameter name and returns the struct.
func (r *QueryLogContextOptionalParameters) WithBefore(before int32) *QueryLogContextOptionalParameters {
	r.Before = &before
	return r
}

// WithAfter sets the corresponding parameter name and returns the struct.
func (r *QueryLogContextOptionalParameters) WithAfter(after int32) *QueryLogContextOptionalParameters {
	r.After = &after
	return r
}

// QueryLogContext Query cluster log context.
// Query log entries surrounding an anchor entry on an instance
func (a *ClusterLogApi) QueryLogContext(ctx _context.Context, orgName string, clusterName string, logType string, instanceName string, anchorTime string, o ...QueryLogContextOptionalParameters) (ClusterLogContextResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue ClusterLogContextResponse
		optionalParams      QueryLogContextOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, common.ReportError("only one argument of type QueryLogContextOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	// Add api info to context
	apiInfo := common.APIInfo{
		Tag:         "clusterLog",
		OperationID: "queryLogContext",
		Path:        "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/context",
		Version:     "",
	}
	ctx = context.WithValue(ctx, common.APIInfoCtxKey, apiInfo)

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, ".ClusterLogApi.QueryLogContext")
	if err != nil {
		return localVarReturnValue, nil, common.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/context"
	localVarPath = strings.Replace(localVarPath, "{"+"orgName"+"}", _neturl.PathEscape(common.ParameterToString(orgName, "")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"clusterName"+"}", _neturl.PathEscape(common.ParameterToString(clusterName, "")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarQueryParams.Add("logType", common.ParameterToString(logType, ""))
	localVarQueryParams.Add("instanceName", common.ParameterToString(instanceName, ""))
	localVarQueryParams.Add("anchorTime", common.ParameterToString(anchorTime, ""))
	if optionalParams.ComponentName != nil {
		localVarQueryParams.Add("componentName", common.ParameterToString(*optionalParams.ComponentName, ""))
	}
	if optionalParams.Filename != nil {
		localVarQueryParams.Add("filename", common.ParameterToString(*optionalParams.Filename, ""))
	}
	if optionalParams.AnchorMessage != nil {
		localVarQueryParams.Add("anchorMessage", common.ParameterToString(*optionalParams.AnchorMessage, ""))
	}
	if optionalParams.Before != nil {
		localVarQueryParams.Add("before", common.ParameterToString(*optionalParams.Before, ""))
	}
	if optionalParams.After != nil {
		localVarQueryParams.Add("after", common.ParameterToString(*optionalParams.After, ""))
	}
	localVarHeaderParams["Accept"] = "application/json"

	common.SetAuthKeys(
		ctx,
		&localVarHeaderParams,
		[2]string{"DigestAuth", "Authorization"},
	)
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := common.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 401 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 503 || localVarHTTPResponse.StatusCode == 504 {
			var v APIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// QueryLogFacetsOptionalParameters holds optional parameters for QueryLogFacets.
type QueryLogFacetsOptionalParameters struct {
	ComponentName *string
	InstanceName  *string
	InstanceNames *[]string
	Filename      *string
	Levels        *[]string
	TemplateId    *string
	Query         *string
	QueryMode     *string
}

// NewQueryLogFacetsOptionalParameters creates an empty struct for parameters.
func NewQueryLogFacetsOptionalParameters() *QueryLogFacetsOptionalParameters {
	this := QueryLogFacetsOptionalParameters{}
	return &this
}

// WithComponentName sets the corresponding parameter name and returns the struct.
func (r *QueryLogFacetsOptionalParameters) WithComponentName(componentName string) *QueryLogFacetsOptionalParameters {
	r.ComponentName = &componentName
	return r
}

// WithInstanceName sets the corresponding parameter name and returns the struct.
func (r *QueryLogFacetsOptionalParameters) WithInstanceName(instanceName string) *QueryLogFacetsOptionalParameters {
	r.InstanceName = &instanceName
	return r
}

// WithInstanceNames sets the corresponding parameter name and returns the struct.
func (r *QueryLogFacetsOptionalParameters) WithInstanceNames(instanceNames []string) *QueryLogFacetsOptionalParameters {
	r.InstanceNames = &instanceNames
	return r
}

// WithFilename sets the corresponding parameter name and returns the struct.
func (r *QueryLogFacetsOptionalParameters) WithFilename(filename string) *QueryLogFacetsOptionalParameters {
	r.Filename = &filename
	return r
}

// WithLevels sets the corresponding parameter name and returns the struct.
func (r *QueryLogFacetsOptionalParameters) WithLevels(levels []string) *QueryLogFacetsOptionalParameters {
	r.Levels = &levels
	return r
}

// WithTemplateId sets the corresponding parameter name and returns the struct.
func (r *QueryLogFacetsOptionalParameters) WithTemplateId(templateId string) *QueryLogFacetsOptionalParameters {
	r.TemplateId = &templateId
	return r
}

// WithQuery sets the corresponding parameter name and returns the struct.
func (r *QueryLogFacetsOptionalParameters) WithQuery(query string) *QueryLogFacetsOptionalParameters {
	r.Query = &query
	return r
}

// WithQueryMode sets the corresponding parameter name and returns the struct.
func (r *QueryLogFacetsOptionalParameters) WithQueryMode(queryMode string) *QueryLogFacetsOptionalParameters {
	r.QueryMode = &queryMode
	return r
}

// QueryLogFacets Query cluster log facets.
// Query instance log count distribution for matching running or error logs
func (a *ClusterLogApi) QueryLogFacets(ctx _context.Context, orgName string, clusterName string, logType string, startTime string, endTime string, o ...QueryLogFacetsOptionalParameters) (ClusterLogFacetsResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue ClusterLogFacetsResponse
		optionalParams      QueryLogFacetsOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, common.ReportError("only one argument of type QueryLogFacetsOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	// Add api info to context
	apiInfo := common.APIInfo{
		Tag:         "clusterLog",
		OperationID: "queryLogFacets",
		Path:        "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/facets",
		Version:     "",
	}
	ctx = context.WithValue(ctx, common.APIInfoCtxKey, apiInfo)

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, ".ClusterLogApi.QueryLogFacets")
	if err != nil {
		return localVarReturnValue, nil, common.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/facets"
	localVarPath = strings.Replace(localVarPath, "{"+"orgName"+"}", _neturl.PathEscape(common.ParameterToString(orgName, "")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"clusterName"+"}", _neturl.PathEscape(common.ParameterToString(clusterName, "")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarQueryParams.Add("logType", common.ParameterToString(logType, ""))
	localVarQueryParams.Add("startTime", common.ParameterToString(startTime, ""))
	localVarQueryParams.Add("endTime", common.ParameterToString(endTime, ""))
	if optionalParams.ComponentName != nil {
		localVarQueryParams.Add("componentName", common.ParameterToString(*optionalParams.ComponentName, ""))
	}
	if optionalParams.InstanceName != nil {
		localVarQueryParams.Add("instanceName", common.ParameterToString(*optionalParams.InstanceName, ""))
	}
	if optionalParams.InstanceNames != nil {
		t := *optionalParams.InstanceNames
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("instanceNames", common.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("instanceNames", common.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.Filename != nil {
		localVarQueryParams.Add("filename", common.ParameterToString(*optionalParams.Filename, ""))
	}
	if optionalParams.Levels != nil {
		t := *optionalParams.Levels
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("levels", common.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("levels", common.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.TemplateId != nil {
		localVarQueryParams.Add("templateId", common.ParameterToString(*optionalParams.TemplateId, ""))
	}
	if optionalParams.Query != nil {
		localVarQueryParams.Add("query", common.ParameterToString(*optionalParams.Query, ""))
	}
	if optionalParams.QueryMode != nil {
		localVarQueryParams.Add("queryMode", common.ParameterToString(*optionalParams.QueryMode, ""))
	}
	localVarHeaderParams["Accept"] = "application/json"

	common.SetAuthKeys(
		ctx,
		&localVarHeaderParams,
		[2]string{"DigestAuth", "Authorization"},
	)
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := common.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 401 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 503 || localVarHTTPResponse.StatusCode == 504 {
			var v APIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// QueryLogHitsOptionalParameters holds optional parameters for QueryLogHits.
type QueryLogHitsOptionalParameters struct {
	ComponentName    *string
	InstanceName     *string
	InstanceNames    *[]string
	Filename         *string
	Levels           *[]string
	GroupBy          *string
	Query            *string
	QueryMode        *string
	MinExecutionTime *float64
	MaxExecutionTime *float64
	MinLockTime      *float64
	MaxLockTime      *float64
	MinRowsExamined  *int64
	MaxRowsExamined  *int64
	MinRowsSent      *int64
	MaxRowsSent      *int64
	DbName           *string
	UserName         *string
	ClientIp         *string
	AppName          *string
	TemplateId       *string
	UnclassifiedOnly *bool
}

// NewQueryLogHitsOptionalParameters creates an empty struct for parameters.
func NewQueryLogHitsOptionalParameters() *QueryLogHitsOptionalParameters {
	this := QueryLogHitsOptionalParameters{}
	return &this
}

// WithComponentName sets the corresponding parameter name and returns the struct.
func (r *QueryLogHitsOptionalParameters) WithComponentName(componentName string) *QueryLogHitsOptionalParameters {
	r.ComponentName = &componentName
	return r
}

// WithInstanceName sets the corresponding parameter name and returns the struct.
func (r *QueryLogHitsOptionalParameters) WithInstanceName(instanceName string) *QueryLogHitsOptionalParameters {
	r.InstanceName = &instanceName
	return r
}

// WithInstanceNames sets the corresponding parameter name and returns the struct.
func (r *QueryLogHitsOptionalParameters) WithInstanceNames(instanceNames []string) *QueryLogHitsOptionalParameters {
	r.InstanceNames = &instanceNames
	return r
}

// WithFilename sets the corresponding parameter name and returns the struct.
func (r *QueryLogHitsOptionalParameters) WithFilename(filename string) *QueryLogHitsOptionalParameters {
	r.Filename = &filename
	return r
}

// WithLevels sets the corresponding parameter name and returns the struct.
func (r *QueryLogHitsOptionalParameters) WithLevels(levels []string) *QueryLogHitsOptionalParameters {
	r.Levels = &levels
	return r
}

// WithGroupBy sets the corresponding parameter name and returns the struct.
func (r *QueryLogHitsOptionalParameters) WithGroupBy(groupBy string) *QueryLogHitsOptionalParameters {
	r.GroupBy = &groupBy
	return r
}

// WithQuery sets the corresponding parameter name and returns the struct.
func (r *QueryLogHitsOptionalParameters) WithQuery(query string) *QueryLogHitsOptionalParameters {
	r.Query = &query
	return r
}

// WithQueryMode sets the corresponding parameter name and returns the struct.
func (r *QueryLogHitsOptionalParameters) WithQueryMode(queryMode string) *QueryLogHitsOptionalParameters {
	r.QueryMode = &queryMode
	return r
}

// WithMinExecutionTime sets the corresponding parameter name and returns the struct.
func (r *QueryLogHitsOptionalParameters) WithMinExecutionTime(minExecutionTime float64) *QueryLogHitsOptionalParameters {
	r.MinExecutionTime = &minExecutionTime
	return r
}

// WithMaxExecutionTime sets the corresponding parameter name and returns the struct.
func (r *QueryLogHitsOptionalParameters) WithMaxExecutionTime(maxExecutionTime float64) *QueryLogHitsOptionalParameters {
	r.MaxExecutionTime = &maxExecutionTime
	return r
}

// WithMinLockTime sets the corresponding parameter name and returns the struct.
func (r *QueryLogHitsOptionalParameters) WithMinLockTime(minLockTime float64) *QueryLogHitsOptionalParameters {
	r.MinLockTime = &minLockTime
	return r
}

// WithMaxLockTime sets the corresponding parameter name and returns the struct.
func (r *QueryLogHitsOptionalParameters) WithMaxLockTime(maxLockTime float64) *QueryLogHitsOptionalParameters {
	r.MaxLockTime = &maxLockTime
	return r
}

// WithMinRowsExamined sets the corresponding parameter name and returns the struct.
func (r *QueryLogHitsOptionalParameters) WithMinRowsExamined(minRowsExamined int64) *QueryLogHitsOptionalParameters {
	r.MinRowsExamined = &minRowsExamined
	return r
}

// WithMaxRowsExamined sets the corresponding parameter name and returns the struct.
func (r *QueryLogHitsOptionalParameters) WithMaxRowsExamined(maxRowsExamined int64) *QueryLogHitsOptionalParameters {
	r.MaxRowsExamined = &maxRowsExamined
	return r
}

// WithMinRowsSent sets the corresponding parameter name and returns the struct.
func (r *QueryLogHitsOptionalParameters) WithMinRowsSent(minRowsSent int64) *QueryLogHitsOptionalParameters {
	r.MinRowsSent = &minRowsSent
	return r
}

// WithMaxRowsSent sets the corresponding parameter name and returns the struct.
func (r *QueryLogHitsOptionalParameters) WithMaxRowsSent(maxRowsSent int64) *QueryLogHitsOptionalParameters {
	r.MaxRowsSent = &maxRowsSent
	return r
}

// WithDbName sets the corresponding parameter name and returns the struct.
func (r *QueryLogHitsOptionalParameters) WithDbName(dbName string) *QueryLogHitsOptionalParameters {
	r.DbName = &dbName
	return r
}

// WithUserName sets the corresponding parameter name and returns the struct.
func (r *QueryLogHitsOptionalParameters) WithUserName(userName string) *QueryLogHitsOptionalParameters {
	r.UserName = &userName
	return r
}

// WithClientIp sets the corresponding parameter name and returns the struct.
func (r *QueryLogHitsOptionalParameters) WithClientIp(clientIp string) *QueryLogHitsOptionalParameters {
	r.ClientIp = &clientIp
	return r
}

// WithAppName sets the corresponding parameter name and returns the struct.
func (r *QueryLogHitsOptionalParameters) WithAppName(appName string) *QueryLogHitsOptionalParameters {
	r.AppName = &appName
	return r
}

// WithTemplateId sets the corresponding parameter name and returns the struct.
func (r *QueryLogHitsOptionalParameters) WithTemplateId(templateId string) *QueryLogHitsOptionalParameters {
	r.TemplateId = &templateId
	return r
}

// WithUnclassifiedOnly sets the corresponding parameter name and returns the struct.
func (r *QueryLogHitsOptionalParameters) WithUnclassifiedOnly(unclassifiedOnly bool) *QueryLogHitsOptionalParameters {
	r.UnclassifiedOnly = &unclassifiedOnly
	return r
}

// QueryLogHits Query log hits histogram.
// Query log hits histogram for time-bucketed log counts (VictoriaLogs only). When logType=slow, buckets also include avgExecutionTime in seconds; templateId can be supplied for slow template trends.
func (a *ClusterLogApi) QueryLogHits(ctx _context.Context, orgName string, clusterName string, startTime string, endTime string, step string, logType string, o ...QueryLogHitsOptionalParameters) (ClusterLogHitsResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue ClusterLogHitsResponse
		optionalParams      QueryLogHitsOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, common.ReportError("only one argument of type QueryLogHitsOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	// Add api info to context
	apiInfo := common.APIInfo{
		Tag:         "clusterLog",
		OperationID: "queryLogHits",
		Path:        "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/hits",
		Version:     "",
	}
	ctx = context.WithValue(ctx, common.APIInfoCtxKey, apiInfo)

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, ".ClusterLogApi.QueryLogHits")
	if err != nil {
		return localVarReturnValue, nil, common.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/hits"
	localVarPath = strings.Replace(localVarPath, "{"+"orgName"+"}", _neturl.PathEscape(common.ParameterToString(orgName, "")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"clusterName"+"}", _neturl.PathEscape(common.ParameterToString(clusterName, "")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarQueryParams.Add("startTime", common.ParameterToString(startTime, ""))
	localVarQueryParams.Add("endTime", common.ParameterToString(endTime, ""))
	localVarQueryParams.Add("step", common.ParameterToString(step, ""))
	localVarQueryParams.Add("logType", common.ParameterToString(logType, ""))
	if optionalParams.ComponentName != nil {
		localVarQueryParams.Add("componentName", common.ParameterToString(*optionalParams.ComponentName, ""))
	}
	if optionalParams.InstanceName != nil {
		localVarQueryParams.Add("instanceName", common.ParameterToString(*optionalParams.InstanceName, ""))
	}
	if optionalParams.InstanceNames != nil {
		t := *optionalParams.InstanceNames
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("instanceNames", common.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("instanceNames", common.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.Filename != nil {
		localVarQueryParams.Add("filename", common.ParameterToString(*optionalParams.Filename, ""))
	}
	if optionalParams.Levels != nil {
		t := *optionalParams.Levels
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("levels", common.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("levels", common.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.GroupBy != nil {
		localVarQueryParams.Add("groupBy", common.ParameterToString(*optionalParams.GroupBy, ""))
	}
	if optionalParams.Query != nil {
		localVarQueryParams.Add("query", common.ParameterToString(*optionalParams.Query, ""))
	}
	if optionalParams.QueryMode != nil {
		localVarQueryParams.Add("queryMode", common.ParameterToString(*optionalParams.QueryMode, ""))
	}
	if optionalParams.MinExecutionTime != nil {
		localVarQueryParams.Add("minExecutionTime", common.ParameterToString(*optionalParams.MinExecutionTime, ""))
	}
	if optionalParams.MaxExecutionTime != nil {
		localVarQueryParams.Add("maxExecutionTime", common.ParameterToString(*optionalParams.MaxExecutionTime, ""))
	}
	if optionalParams.MinLockTime != nil {
		localVarQueryParams.Add("minLockTime", common.ParameterToString(*optionalParams.MinLockTime, ""))
	}
	if optionalParams.MaxLockTime != nil {
		localVarQueryParams.Add("maxLockTime", common.ParameterToString(*optionalParams.MaxLockTime, ""))
	}
	if optionalParams.MinRowsExamined != nil {
		localVarQueryParams.Add("minRowsExamined", common.ParameterToString(*optionalParams.MinRowsExamined, ""))
	}
	if optionalParams.MaxRowsExamined != nil {
		localVarQueryParams.Add("maxRowsExamined", common.ParameterToString(*optionalParams.MaxRowsExamined, ""))
	}
	if optionalParams.MinRowsSent != nil {
		localVarQueryParams.Add("minRowsSent", common.ParameterToString(*optionalParams.MinRowsSent, ""))
	}
	if optionalParams.MaxRowsSent != nil {
		localVarQueryParams.Add("maxRowsSent", common.ParameterToString(*optionalParams.MaxRowsSent, ""))
	}
	if optionalParams.DbName != nil {
		localVarQueryParams.Add("dbName", common.ParameterToString(*optionalParams.DbName, ""))
	}
	if optionalParams.UserName != nil {
		localVarQueryParams.Add("userName", common.ParameterToString(*optionalParams.UserName, ""))
	}
	if optionalParams.ClientIp != nil {
		localVarQueryParams.Add("clientIp", common.ParameterToString(*optionalParams.ClientIp, ""))
	}
	if optionalParams.AppName != nil {
		localVarQueryParams.Add("appName", common.ParameterToString(*optionalParams.AppName, ""))
	}
	if optionalParams.TemplateId != nil {
		localVarQueryParams.Add("templateId", common.ParameterToString(*optionalParams.TemplateId, ""))
	}
	if optionalParams.UnclassifiedOnly != nil {
		localVarQueryParams.Add("unclassifiedOnly", common.ParameterToString(*optionalParams.UnclassifiedOnly, ""))
	}
	localVarHeaderParams["Accept"] = "application/json"

	common.SetAuthKeys(
		ctx,
		&localVarHeaderParams,
		[2]string{"DigestAuth", "Authorization"},
	)
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := common.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 401 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 503 || localVarHTTPResponse.StatusCode == 504 {
			var v APIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// QueryLogPatternsOptionalParameters holds optional parameters for QueryLogPatterns.
type QueryLogPatternsOptionalParameters struct {
	ComponentName *string
	InstanceName  *string
	InstanceNames *[]string
	Filename      *string
	Levels        *[]string
	TemplateId    *string
	Query         *string
	QueryMode     *string
	TopN          *int32
}

// NewQueryLogPatternsOptionalParameters creates an empty struct for parameters.
func NewQueryLogPatternsOptionalParameters() *QueryLogPatternsOptionalParameters {
	this := QueryLogPatternsOptionalParameters{}
	return &this
}

// WithComponentName sets the corresponding parameter name and returns the struct.
func (r *QueryLogPatternsOptionalParameters) WithComponentName(componentName string) *QueryLogPatternsOptionalParameters {
	r.ComponentName = &componentName
	return r
}

// WithInstanceName sets the corresponding parameter name and returns the struct.
func (r *QueryLogPatternsOptionalParameters) WithInstanceName(instanceName string) *QueryLogPatternsOptionalParameters {
	r.InstanceName = &instanceName
	return r
}

// WithInstanceNames sets the corresponding parameter name and returns the struct.
func (r *QueryLogPatternsOptionalParameters) WithInstanceNames(instanceNames []string) *QueryLogPatternsOptionalParameters {
	r.InstanceNames = &instanceNames
	return r
}

// WithFilename sets the corresponding parameter name and returns the struct.
func (r *QueryLogPatternsOptionalParameters) WithFilename(filename string) *QueryLogPatternsOptionalParameters {
	r.Filename = &filename
	return r
}

// WithLevels sets the corresponding parameter name and returns the struct.
func (r *QueryLogPatternsOptionalParameters) WithLevels(levels []string) *QueryLogPatternsOptionalParameters {
	r.Levels = &levels
	return r
}

// WithTemplateId sets the corresponding parameter name and returns the struct.
func (r *QueryLogPatternsOptionalParameters) WithTemplateId(templateId string) *QueryLogPatternsOptionalParameters {
	r.TemplateId = &templateId
	return r
}

// WithQuery sets the corresponding parameter name and returns the struct.
func (r *QueryLogPatternsOptionalParameters) WithQuery(query string) *QueryLogPatternsOptionalParameters {
	r.Query = &query
	return r
}

// WithQueryMode sets the corresponding parameter name and returns the struct.
func (r *QueryLogPatternsOptionalParameters) WithQueryMode(queryMode string) *QueryLogPatternsOptionalParameters {
	r.QueryMode = &queryMode
	return r
}

// WithTopN sets the corresponding parameter name and returns the struct.
func (r *QueryLogPatternsOptionalParameters) WithTopN(topN int32) *QueryLogPatternsOptionalParameters {
	r.TopN = &topN
	return r
}

// QueryLogPatterns Query cluster error log patterns.
// Query top recurring error log patterns
func (a *ClusterLogApi) QueryLogPatterns(ctx _context.Context, orgName string, clusterName string, logType string, startTime string, endTime string, o ...QueryLogPatternsOptionalParameters) (ClusterLogPatternList, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue ClusterLogPatternList
		optionalParams      QueryLogPatternsOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, common.ReportError("only one argument of type QueryLogPatternsOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	// Add api info to context
	apiInfo := common.APIInfo{
		Tag:         "clusterLog",
		OperationID: "queryLogPatterns",
		Path:        "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/patterns",
		Version:     "",
	}
	ctx = context.WithValue(ctx, common.APIInfoCtxKey, apiInfo)

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, ".ClusterLogApi.QueryLogPatterns")
	if err != nil {
		return localVarReturnValue, nil, common.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/patterns"
	localVarPath = strings.Replace(localVarPath, "{"+"orgName"+"}", _neturl.PathEscape(common.ParameterToString(orgName, "")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"clusterName"+"}", _neturl.PathEscape(common.ParameterToString(clusterName, "")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarQueryParams.Add("logType", common.ParameterToString(logType, ""))
	localVarQueryParams.Add("startTime", common.ParameterToString(startTime, ""))
	localVarQueryParams.Add("endTime", common.ParameterToString(endTime, ""))
	if optionalParams.ComponentName != nil {
		localVarQueryParams.Add("componentName", common.ParameterToString(*optionalParams.ComponentName, ""))
	}
	if optionalParams.InstanceName != nil {
		localVarQueryParams.Add("instanceName", common.ParameterToString(*optionalParams.InstanceName, ""))
	}
	if optionalParams.InstanceNames != nil {
		t := *optionalParams.InstanceNames
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("instanceNames", common.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("instanceNames", common.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.Filename != nil {
		localVarQueryParams.Add("filename", common.ParameterToString(*optionalParams.Filename, ""))
	}
	if optionalParams.Levels != nil {
		t := *optionalParams.Levels
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("levels", common.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("levels", common.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.TemplateId != nil {
		localVarQueryParams.Add("templateId", common.ParameterToString(*optionalParams.TemplateId, ""))
	}
	if optionalParams.Query != nil {
		localVarQueryParams.Add("query", common.ParameterToString(*optionalParams.Query, ""))
	}
	if optionalParams.QueryMode != nil {
		localVarQueryParams.Add("queryMode", common.ParameterToString(*optionalParams.QueryMode, ""))
	}
	if optionalParams.TopN != nil {
		localVarQueryParams.Add("topN", common.ParameterToString(*optionalParams.TopN, ""))
	}
	localVarHeaderParams["Accept"] = "application/json"

	common.SetAuthKeys(
		ctx,
		&localVarHeaderParams,
		[2]string{"DigestAuth", "Authorization"},
	)
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := common.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 401 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 503 || localVarHTTPResponse.StatusCode == 504 {
			var v APIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// QueryPodLogsOptionalParameters holds optional parameters for QueryPodLogs.
type QueryPodLogsOptionalParameters struct {
	ComponentName *string
	InstanceName  *string
	Filename      *string
	Limit         *string
	SortType      *SortType
}

// NewQueryPodLogsOptionalParameters creates an empty struct for parameters.
func NewQueryPodLogsOptionalParameters() *QueryPodLogsOptionalParameters {
	this := QueryPodLogsOptionalParameters{}
	return &this
}

// WithComponentName sets the corresponding parameter name and returns the struct.
func (r *QueryPodLogsOptionalParameters) WithComponentName(componentName string) *QueryPodLogsOptionalParameters {
	r.ComponentName = &componentName
	return r
}

// WithInstanceName sets the corresponding parameter name and returns the struct.
func (r *QueryPodLogsOptionalParameters) WithInstanceName(instanceName string) *QueryPodLogsOptionalParameters {
	r.InstanceName = &instanceName
	return r
}

// WithFilename sets the corresponding parameter name and returns the struct.
func (r *QueryPodLogsOptionalParameters) WithFilename(filename string) *QueryPodLogsOptionalParameters {
	r.Filename = &filename
	return r
}

// WithLimit sets the corresponding parameter name and returns the struct.
func (r *QueryPodLogsOptionalParameters) WithLimit(limit string) *QueryPodLogsOptionalParameters {
	r.Limit = &limit
	return r
}

// WithSortType sets the corresponding parameter name and returns the struct.
func (r *QueryPodLogsOptionalParameters) WithSortType(sortType SortType) *QueryPodLogsOptionalParameters {
	r.SortType = &sortType
	return r
}

// QueryPodLogs Query cluster pod logs.
// Query pod logs of a cluster
func (a *ClusterLogApi) QueryPodLogs(ctx _context.Context, orgName string, clusterName string, startTime string, endTime string, o ...QueryPodLogsOptionalParameters) (ClusterRawLogResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue ClusterRawLogResponse
		optionalParams      QueryPodLogsOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, common.ReportError("only one argument of type QueryPodLogsOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	// Add api info to context
	apiInfo := common.APIInfo{
		Tag:         "clusterLog",
		OperationID: "queryPodLogs",
		Path:        "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/pod",
		Version:     "",
	}
	ctx = context.WithValue(ctx, common.APIInfoCtxKey, apiInfo)

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, ".ClusterLogApi.QueryPodLogs")
	if err != nil {
		return localVarReturnValue, nil, common.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/pod"
	localVarPath = strings.Replace(localVarPath, "{"+"orgName"+"}", _neturl.PathEscape(common.ParameterToString(orgName, "")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"clusterName"+"}", _neturl.PathEscape(common.ParameterToString(clusterName, "")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarQueryParams.Add("startTime", common.ParameterToString(startTime, ""))
	localVarQueryParams.Add("endTime", common.ParameterToString(endTime, ""))
	if optionalParams.ComponentName != nil {
		localVarQueryParams.Add("componentName", common.ParameterToString(*optionalParams.ComponentName, ""))
	}
	if optionalParams.InstanceName != nil {
		localVarQueryParams.Add("instanceName", common.ParameterToString(*optionalParams.InstanceName, ""))
	}
	if optionalParams.Filename != nil {
		localVarQueryParams.Add("filename", common.ParameterToString(*optionalParams.Filename, ""))
	}
	if optionalParams.Limit != nil {
		localVarQueryParams.Add("limit", common.ParameterToString(*optionalParams.Limit, ""))
	}
	if optionalParams.SortType != nil {
		localVarQueryParams.Add("sortType", common.ParameterToString(*optionalParams.SortType, ""))
	}
	localVarHeaderParams["Accept"] = "application/json"

	common.SetAuthKeys(
		ctx,
		&localVarHeaderParams,
		[2]string{"DigestAuth", "Authorization"},
	)
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := common.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 401 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 {
			var v APIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// QueryRunningLogsOptionalParameters holds optional parameters for QueryRunningLogs.
type QueryRunningLogsOptionalParameters struct {
	ComponentName *string
	InstanceName  *string
	InstanceNames *[]string
	Filename      *string
	Levels        *[]string
	TemplateId    *string
	Limit         *string
	Query         *string
	QueryMode     *string
	SortType      *SortType
}

// NewQueryRunningLogsOptionalParameters creates an empty struct for parameters.
func NewQueryRunningLogsOptionalParameters() *QueryRunningLogsOptionalParameters {
	this := QueryRunningLogsOptionalParameters{}
	return &this
}

// WithComponentName sets the corresponding parameter name and returns the struct.
func (r *QueryRunningLogsOptionalParameters) WithComponentName(componentName string) *QueryRunningLogsOptionalParameters {
	r.ComponentName = &componentName
	return r
}

// WithInstanceName sets the corresponding parameter name and returns the struct.
func (r *QueryRunningLogsOptionalParameters) WithInstanceName(instanceName string) *QueryRunningLogsOptionalParameters {
	r.InstanceName = &instanceName
	return r
}

// WithInstanceNames sets the corresponding parameter name and returns the struct.
func (r *QueryRunningLogsOptionalParameters) WithInstanceNames(instanceNames []string) *QueryRunningLogsOptionalParameters {
	r.InstanceNames = &instanceNames
	return r
}

// WithFilename sets the corresponding parameter name and returns the struct.
func (r *QueryRunningLogsOptionalParameters) WithFilename(filename string) *QueryRunningLogsOptionalParameters {
	r.Filename = &filename
	return r
}

// WithLevels sets the corresponding parameter name and returns the struct.
func (r *QueryRunningLogsOptionalParameters) WithLevels(levels []string) *QueryRunningLogsOptionalParameters {
	r.Levels = &levels
	return r
}

// WithTemplateId sets the corresponding parameter name and returns the struct.
func (r *QueryRunningLogsOptionalParameters) WithTemplateId(templateId string) *QueryRunningLogsOptionalParameters {
	r.TemplateId = &templateId
	return r
}

// WithLimit sets the corresponding parameter name and returns the struct.
func (r *QueryRunningLogsOptionalParameters) WithLimit(limit string) *QueryRunningLogsOptionalParameters {
	r.Limit = &limit
	return r
}

// WithQuery sets the corresponding parameter name and returns the struct.
func (r *QueryRunningLogsOptionalParameters) WithQuery(query string) *QueryRunningLogsOptionalParameters {
	r.Query = &query
	return r
}

// WithQueryMode sets the corresponding parameter name and returns the struct.
func (r *QueryRunningLogsOptionalParameters) WithQueryMode(queryMode string) *QueryRunningLogsOptionalParameters {
	r.QueryMode = &queryMode
	return r
}

// WithSortType sets the corresponding parameter name and returns the struct.
func (r *QueryRunningLogsOptionalParameters) WithSortType(sortType SortType) *QueryRunningLogsOptionalParameters {
	r.SortType = &sortType
	return r
}

// QueryRunningLogs Query cluster running logs.
// Query running logs of a cluster
func (a *ClusterLogApi) QueryRunningLogs(ctx _context.Context, orgName string, clusterName string, startTime string, endTime string, o ...QueryRunningLogsOptionalParameters) (ClusterRawLogResponse, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue ClusterRawLogResponse
		optionalParams      QueryRunningLogsOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, common.ReportError("only one argument of type QueryRunningLogsOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	// Add api info to context
	apiInfo := common.APIInfo{
		Tag:         "clusterLog",
		OperationID: "queryRunningLogs",
		Path:        "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/running",
		Version:     "",
	}
	ctx = context.WithValue(ctx, common.APIInfoCtxKey, apiInfo)

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, ".ClusterLogApi.QueryRunningLogs")
	if err != nil {
		return localVarReturnValue, nil, common.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/running"
	localVarPath = strings.Replace(localVarPath, "{"+"orgName"+"}", _neturl.PathEscape(common.ParameterToString(orgName, "")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"clusterName"+"}", _neturl.PathEscape(common.ParameterToString(clusterName, "")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarQueryParams.Add("startTime", common.ParameterToString(startTime, ""))
	localVarQueryParams.Add("endTime", common.ParameterToString(endTime, ""))
	if optionalParams.ComponentName != nil {
		localVarQueryParams.Add("componentName", common.ParameterToString(*optionalParams.ComponentName, ""))
	}
	if optionalParams.InstanceName != nil {
		localVarQueryParams.Add("instanceName", common.ParameterToString(*optionalParams.InstanceName, ""))
	}
	if optionalParams.InstanceNames != nil {
		t := *optionalParams.InstanceNames
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("instanceNames", common.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("instanceNames", common.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.Filename != nil {
		localVarQueryParams.Add("filename", common.ParameterToString(*optionalParams.Filename, ""))
	}
	if optionalParams.Levels != nil {
		t := *optionalParams.Levels
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("levels", common.ParameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("levels", common.ParameterToString(t, "multi"))
		}
	}
	if optionalParams.TemplateId != nil {
		localVarQueryParams.Add("templateId", common.ParameterToString(*optionalParams.TemplateId, ""))
	}
	if optionalParams.Limit != nil {
		localVarQueryParams.Add("limit", common.ParameterToString(*optionalParams.Limit, ""))
	}
	if optionalParams.Query != nil {
		localVarQueryParams.Add("query", common.ParameterToString(*optionalParams.Query, ""))
	}
	if optionalParams.QueryMode != nil {
		localVarQueryParams.Add("queryMode", common.ParameterToString(*optionalParams.QueryMode, ""))
	}
	if optionalParams.SortType != nil {
		localVarQueryParams.Add("sortType", common.ParameterToString(*optionalParams.SortType, ""))
	}
	localVarHeaderParams["Accept"] = "application/json"

	common.SetAuthKeys(
		ctx,
		&localVarHeaderParams,
		[2]string{"DigestAuth", "Authorization"},
	)
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := common.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 401 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 503 || localVarHTTPResponse.StatusCode == 504 {
			var v APIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// QuerySlowLogTemplateSamplesOptionalParameters holds optional parameters for QuerySlowLogTemplateSamples.
type QuerySlowLogTemplateSamplesOptionalParameters struct {
	ComponentName    *string
	InstanceName     *string
	Query            *string
	Limit            *string
	SortType         *SortType
	MinExecutionTime *float64
	MaxExecutionTime *float64
	MinLockTime      *float64
	MaxLockTime      *float64
	MinRowsExamined  *int64
	MaxRowsExamined  *int64
	MinRowsSent      *int64
	MaxRowsSent      *int64
	DbName           *string
	UserName         *string
	ClientIp         *string
	AppName          *string
	UnclassifiedOnly *bool
}

// NewQuerySlowLogTemplateSamplesOptionalParameters creates an empty struct for parameters.
func NewQuerySlowLogTemplateSamplesOptionalParameters() *QuerySlowLogTemplateSamplesOptionalParameters {
	this := QuerySlowLogTemplateSamplesOptionalParameters{}
	return &this
}

// WithComponentName sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogTemplateSamplesOptionalParameters) WithComponentName(componentName string) *QuerySlowLogTemplateSamplesOptionalParameters {
	r.ComponentName = &componentName
	return r
}

// WithInstanceName sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogTemplateSamplesOptionalParameters) WithInstanceName(instanceName string) *QuerySlowLogTemplateSamplesOptionalParameters {
	r.InstanceName = &instanceName
	return r
}

// WithQuery sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogTemplateSamplesOptionalParameters) WithQuery(query string) *QuerySlowLogTemplateSamplesOptionalParameters {
	r.Query = &query
	return r
}

// WithLimit sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogTemplateSamplesOptionalParameters) WithLimit(limit string) *QuerySlowLogTemplateSamplesOptionalParameters {
	r.Limit = &limit
	return r
}

// WithSortType sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogTemplateSamplesOptionalParameters) WithSortType(sortType SortType) *QuerySlowLogTemplateSamplesOptionalParameters {
	r.SortType = &sortType
	return r
}

// WithMinExecutionTime sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogTemplateSamplesOptionalParameters) WithMinExecutionTime(minExecutionTime float64) *QuerySlowLogTemplateSamplesOptionalParameters {
	r.MinExecutionTime = &minExecutionTime
	return r
}

// WithMaxExecutionTime sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogTemplateSamplesOptionalParameters) WithMaxExecutionTime(maxExecutionTime float64) *QuerySlowLogTemplateSamplesOptionalParameters {
	r.MaxExecutionTime = &maxExecutionTime
	return r
}

// WithMinLockTime sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogTemplateSamplesOptionalParameters) WithMinLockTime(minLockTime float64) *QuerySlowLogTemplateSamplesOptionalParameters {
	r.MinLockTime = &minLockTime
	return r
}

// WithMaxLockTime sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogTemplateSamplesOptionalParameters) WithMaxLockTime(maxLockTime float64) *QuerySlowLogTemplateSamplesOptionalParameters {
	r.MaxLockTime = &maxLockTime
	return r
}

// WithMinRowsExamined sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogTemplateSamplesOptionalParameters) WithMinRowsExamined(minRowsExamined int64) *QuerySlowLogTemplateSamplesOptionalParameters {
	r.MinRowsExamined = &minRowsExamined
	return r
}

// WithMaxRowsExamined sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogTemplateSamplesOptionalParameters) WithMaxRowsExamined(maxRowsExamined int64) *QuerySlowLogTemplateSamplesOptionalParameters {
	r.MaxRowsExamined = &maxRowsExamined
	return r
}

// WithMinRowsSent sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogTemplateSamplesOptionalParameters) WithMinRowsSent(minRowsSent int64) *QuerySlowLogTemplateSamplesOptionalParameters {
	r.MinRowsSent = &minRowsSent
	return r
}

// WithMaxRowsSent sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogTemplateSamplesOptionalParameters) WithMaxRowsSent(maxRowsSent int64) *QuerySlowLogTemplateSamplesOptionalParameters {
	r.MaxRowsSent = &maxRowsSent
	return r
}

// WithDbName sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogTemplateSamplesOptionalParameters) WithDbName(dbName string) *QuerySlowLogTemplateSamplesOptionalParameters {
	r.DbName = &dbName
	return r
}

// WithUserName sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogTemplateSamplesOptionalParameters) WithUserName(userName string) *QuerySlowLogTemplateSamplesOptionalParameters {
	r.UserName = &userName
	return r
}

// WithClientIp sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogTemplateSamplesOptionalParameters) WithClientIp(clientIp string) *QuerySlowLogTemplateSamplesOptionalParameters {
	r.ClientIp = &clientIp
	return r
}

// WithAppName sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogTemplateSamplesOptionalParameters) WithAppName(appName string) *QuerySlowLogTemplateSamplesOptionalParameters {
	r.AppName = &appName
	return r
}

// WithUnclassifiedOnly sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogTemplateSamplesOptionalParameters) WithUnclassifiedOnly(unclassifiedOnly bool) *QuerySlowLogTemplateSamplesOptionalParameters {
	r.UnclassifiedOnly = &unclassifiedOnly
	return r
}

// QuerySlowLogTemplateSamples Query cluster slow log template samples.
// Query slow log samples for a template
func (a *ClusterLogApi) QuerySlowLogTemplateSamples(ctx _context.Context, orgName string, clusterName string, templateId string, startTime string, endTime string, o ...QuerySlowLogTemplateSamplesOptionalParameters) (ClusterExecutionLog, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue ClusterExecutionLog
		optionalParams      QuerySlowLogTemplateSamplesOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, common.ReportError("only one argument of type QuerySlowLogTemplateSamplesOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	// Add api info to context
	apiInfo := common.APIInfo{
		Tag:         "clusterLog",
		OperationID: "querySlowLogTemplateSamples",
		Path:        "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/slow/templates/{templateId}/samples",
		Version:     "",
	}
	ctx = context.WithValue(ctx, common.APIInfoCtxKey, apiInfo)

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, ".ClusterLogApi.QuerySlowLogTemplateSamples")
	if err != nil {
		return localVarReturnValue, nil, common.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/slow/templates/{templateId}/samples"
	localVarPath = strings.Replace(localVarPath, "{"+"orgName"+"}", _neturl.PathEscape(common.ParameterToString(orgName, "")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"clusterName"+"}", _neturl.PathEscape(common.ParameterToString(clusterName, "")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"templateId"+"}", _neturl.PathEscape(common.ParameterToString(templateId, "")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarQueryParams.Add("startTime", common.ParameterToString(startTime, ""))
	localVarQueryParams.Add("endTime", common.ParameterToString(endTime, ""))
	if optionalParams.ComponentName != nil {
		localVarQueryParams.Add("componentName", common.ParameterToString(*optionalParams.ComponentName, ""))
	}
	if optionalParams.InstanceName != nil {
		localVarQueryParams.Add("instanceName", common.ParameterToString(*optionalParams.InstanceName, ""))
	}
	if optionalParams.Query != nil {
		localVarQueryParams.Add("query", common.ParameterToString(*optionalParams.Query, ""))
	}
	if optionalParams.Limit != nil {
		localVarQueryParams.Add("limit", common.ParameterToString(*optionalParams.Limit, ""))
	}
	if optionalParams.SortType != nil {
		localVarQueryParams.Add("sortType", common.ParameterToString(*optionalParams.SortType, ""))
	}
	if optionalParams.MinExecutionTime != nil {
		localVarQueryParams.Add("minExecutionTime", common.ParameterToString(*optionalParams.MinExecutionTime, ""))
	}
	if optionalParams.MaxExecutionTime != nil {
		localVarQueryParams.Add("maxExecutionTime", common.ParameterToString(*optionalParams.MaxExecutionTime, ""))
	}
	if optionalParams.MinLockTime != nil {
		localVarQueryParams.Add("minLockTime", common.ParameterToString(*optionalParams.MinLockTime, ""))
	}
	if optionalParams.MaxLockTime != nil {
		localVarQueryParams.Add("maxLockTime", common.ParameterToString(*optionalParams.MaxLockTime, ""))
	}
	if optionalParams.MinRowsExamined != nil {
		localVarQueryParams.Add("minRowsExamined", common.ParameterToString(*optionalParams.MinRowsExamined, ""))
	}
	if optionalParams.MaxRowsExamined != nil {
		localVarQueryParams.Add("maxRowsExamined", common.ParameterToString(*optionalParams.MaxRowsExamined, ""))
	}
	if optionalParams.MinRowsSent != nil {
		localVarQueryParams.Add("minRowsSent", common.ParameterToString(*optionalParams.MinRowsSent, ""))
	}
	if optionalParams.MaxRowsSent != nil {
		localVarQueryParams.Add("maxRowsSent", common.ParameterToString(*optionalParams.MaxRowsSent, ""))
	}
	if optionalParams.DbName != nil {
		localVarQueryParams.Add("dbName", common.ParameterToString(*optionalParams.DbName, ""))
	}
	if optionalParams.UserName != nil {
		localVarQueryParams.Add("userName", common.ParameterToString(*optionalParams.UserName, ""))
	}
	if optionalParams.ClientIp != nil {
		localVarQueryParams.Add("clientIp", common.ParameterToString(*optionalParams.ClientIp, ""))
	}
	if optionalParams.AppName != nil {
		localVarQueryParams.Add("appName", common.ParameterToString(*optionalParams.AppName, ""))
	}
	if optionalParams.UnclassifiedOnly != nil {
		localVarQueryParams.Add("unclassifiedOnly", common.ParameterToString(*optionalParams.UnclassifiedOnly, ""))
	}
	localVarHeaderParams["Accept"] = "application/json"

	common.SetAuthKeys(
		ctx,
		&localVarHeaderParams,
		[2]string{"DigestAuth", "Authorization"},
	)
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := common.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 401 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 {
			var v APIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// QuerySlowLogTemplatesOptionalParameters holds optional parameters for QuerySlowLogTemplates.
type QuerySlowLogTemplatesOptionalParameters struct {
	ComponentName    *string
	InstanceName     *string
	Query            *string
	TopN             *int32
	SortBy           *string
	SortType         *SortType
	MinExecutionTime *float64
	MaxExecutionTime *float64
	MinLockTime      *float64
	MaxLockTime      *float64
	MinRowsExamined  *int64
	MaxRowsExamined  *int64
	MinRowsSent      *int64
	MaxRowsSent      *int64
	DbName           *string
	UserName         *string
	ClientIp         *string
	AppName          *string
}

// NewQuerySlowLogTemplatesOptionalParameters creates an empty struct for parameters.
func NewQuerySlowLogTemplatesOptionalParameters() *QuerySlowLogTemplatesOptionalParameters {
	this := QuerySlowLogTemplatesOptionalParameters{}
	return &this
}

// WithComponentName sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogTemplatesOptionalParameters) WithComponentName(componentName string) *QuerySlowLogTemplatesOptionalParameters {
	r.ComponentName = &componentName
	return r
}

// WithInstanceName sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogTemplatesOptionalParameters) WithInstanceName(instanceName string) *QuerySlowLogTemplatesOptionalParameters {
	r.InstanceName = &instanceName
	return r
}

// WithQuery sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogTemplatesOptionalParameters) WithQuery(query string) *QuerySlowLogTemplatesOptionalParameters {
	r.Query = &query
	return r
}

// WithTopN sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogTemplatesOptionalParameters) WithTopN(topN int32) *QuerySlowLogTemplatesOptionalParameters {
	r.TopN = &topN
	return r
}

// WithSortBy sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogTemplatesOptionalParameters) WithSortBy(sortBy string) *QuerySlowLogTemplatesOptionalParameters {
	r.SortBy = &sortBy
	return r
}

// WithSortType sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogTemplatesOptionalParameters) WithSortType(sortType SortType) *QuerySlowLogTemplatesOptionalParameters {
	r.SortType = &sortType
	return r
}

// WithMinExecutionTime sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogTemplatesOptionalParameters) WithMinExecutionTime(minExecutionTime float64) *QuerySlowLogTemplatesOptionalParameters {
	r.MinExecutionTime = &minExecutionTime
	return r
}

// WithMaxExecutionTime sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogTemplatesOptionalParameters) WithMaxExecutionTime(maxExecutionTime float64) *QuerySlowLogTemplatesOptionalParameters {
	r.MaxExecutionTime = &maxExecutionTime
	return r
}

// WithMinLockTime sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogTemplatesOptionalParameters) WithMinLockTime(minLockTime float64) *QuerySlowLogTemplatesOptionalParameters {
	r.MinLockTime = &minLockTime
	return r
}

// WithMaxLockTime sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogTemplatesOptionalParameters) WithMaxLockTime(maxLockTime float64) *QuerySlowLogTemplatesOptionalParameters {
	r.MaxLockTime = &maxLockTime
	return r
}

// WithMinRowsExamined sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogTemplatesOptionalParameters) WithMinRowsExamined(minRowsExamined int64) *QuerySlowLogTemplatesOptionalParameters {
	r.MinRowsExamined = &minRowsExamined
	return r
}

// WithMaxRowsExamined sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogTemplatesOptionalParameters) WithMaxRowsExamined(maxRowsExamined int64) *QuerySlowLogTemplatesOptionalParameters {
	r.MaxRowsExamined = &maxRowsExamined
	return r
}

// WithMinRowsSent sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogTemplatesOptionalParameters) WithMinRowsSent(minRowsSent int64) *QuerySlowLogTemplatesOptionalParameters {
	r.MinRowsSent = &minRowsSent
	return r
}

// WithMaxRowsSent sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogTemplatesOptionalParameters) WithMaxRowsSent(maxRowsSent int64) *QuerySlowLogTemplatesOptionalParameters {
	r.MaxRowsSent = &maxRowsSent
	return r
}

// WithDbName sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogTemplatesOptionalParameters) WithDbName(dbName string) *QuerySlowLogTemplatesOptionalParameters {
	r.DbName = &dbName
	return r
}

// WithUserName sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogTemplatesOptionalParameters) WithUserName(userName string) *QuerySlowLogTemplatesOptionalParameters {
	r.UserName = &userName
	return r
}

// WithClientIp sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogTemplatesOptionalParameters) WithClientIp(clientIp string) *QuerySlowLogTemplatesOptionalParameters {
	r.ClientIp = &clientIp
	return r
}

// WithAppName sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogTemplatesOptionalParameters) WithAppName(appName string) *QuerySlowLogTemplatesOptionalParameters {
	r.AppName = &appName
	return r
}

// QuerySlowLogTemplates Query cluster slow log templates.
// Query slow log templates of a cluster (VictoriaLogs backend only)
func (a *ClusterLogApi) QuerySlowLogTemplates(ctx _context.Context, orgName string, clusterName string, startTime string, endTime string, o ...QuerySlowLogTemplatesOptionalParameters) (ClusterSlowLogTemplateList, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue ClusterSlowLogTemplateList
		optionalParams      QuerySlowLogTemplatesOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, common.ReportError("only one argument of type QuerySlowLogTemplatesOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	// Add api info to context
	apiInfo := common.APIInfo{
		Tag:         "clusterLog",
		OperationID: "querySlowLogTemplates",
		Path:        "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/slow/templates",
		Version:     "",
	}
	ctx = context.WithValue(ctx, common.APIInfoCtxKey, apiInfo)

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, ".ClusterLogApi.QuerySlowLogTemplates")
	if err != nil {
		return localVarReturnValue, nil, common.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/slow/templates"
	localVarPath = strings.Replace(localVarPath, "{"+"orgName"+"}", _neturl.PathEscape(common.ParameterToString(orgName, "")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"clusterName"+"}", _neturl.PathEscape(common.ParameterToString(clusterName, "")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarQueryParams.Add("startTime", common.ParameterToString(startTime, ""))
	localVarQueryParams.Add("endTime", common.ParameterToString(endTime, ""))
	if optionalParams.ComponentName != nil {
		localVarQueryParams.Add("componentName", common.ParameterToString(*optionalParams.ComponentName, ""))
	}
	if optionalParams.InstanceName != nil {
		localVarQueryParams.Add("instanceName", common.ParameterToString(*optionalParams.InstanceName, ""))
	}
	if optionalParams.Query != nil {
		localVarQueryParams.Add("query", common.ParameterToString(*optionalParams.Query, ""))
	}
	if optionalParams.TopN != nil {
		localVarQueryParams.Add("topN", common.ParameterToString(*optionalParams.TopN, ""))
	}
	if optionalParams.SortBy != nil {
		localVarQueryParams.Add("sortBy", common.ParameterToString(*optionalParams.SortBy, ""))
	}
	if optionalParams.SortType != nil {
		localVarQueryParams.Add("sortType", common.ParameterToString(*optionalParams.SortType, ""))
	}
	if optionalParams.MinExecutionTime != nil {
		localVarQueryParams.Add("minExecutionTime", common.ParameterToString(*optionalParams.MinExecutionTime, ""))
	}
	if optionalParams.MaxExecutionTime != nil {
		localVarQueryParams.Add("maxExecutionTime", common.ParameterToString(*optionalParams.MaxExecutionTime, ""))
	}
	if optionalParams.MinLockTime != nil {
		localVarQueryParams.Add("minLockTime", common.ParameterToString(*optionalParams.MinLockTime, ""))
	}
	if optionalParams.MaxLockTime != nil {
		localVarQueryParams.Add("maxLockTime", common.ParameterToString(*optionalParams.MaxLockTime, ""))
	}
	if optionalParams.MinRowsExamined != nil {
		localVarQueryParams.Add("minRowsExamined", common.ParameterToString(*optionalParams.MinRowsExamined, ""))
	}
	if optionalParams.MaxRowsExamined != nil {
		localVarQueryParams.Add("maxRowsExamined", common.ParameterToString(*optionalParams.MaxRowsExamined, ""))
	}
	if optionalParams.MinRowsSent != nil {
		localVarQueryParams.Add("minRowsSent", common.ParameterToString(*optionalParams.MinRowsSent, ""))
	}
	if optionalParams.MaxRowsSent != nil {
		localVarQueryParams.Add("maxRowsSent", common.ParameterToString(*optionalParams.MaxRowsSent, ""))
	}
	if optionalParams.DbName != nil {
		localVarQueryParams.Add("dbName", common.ParameterToString(*optionalParams.DbName, ""))
	}
	if optionalParams.UserName != nil {
		localVarQueryParams.Add("userName", common.ParameterToString(*optionalParams.UserName, ""))
	}
	if optionalParams.ClientIp != nil {
		localVarQueryParams.Add("clientIp", common.ParameterToString(*optionalParams.ClientIp, ""))
	}
	if optionalParams.AppName != nil {
		localVarQueryParams.Add("appName", common.ParameterToString(*optionalParams.AppName, ""))
	}
	localVarHeaderParams["Accept"] = "application/json"

	common.SetAuthKeys(
		ctx,
		&localVarHeaderParams,
		[2]string{"DigestAuth", "Authorization"},
	)
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := common.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 401 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 {
			var v APIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// QuerySlowLogsOptionalParameters holds optional parameters for QuerySlowLogs.
type QuerySlowLogsOptionalParameters struct {
	ComponentName    *string
	InstanceName     *string
	Query            *string
	Limit            *string
	SortType         *SortType
	MinExecutionTime *float64
	MaxExecutionTime *float64
	MinLockTime      *float64
	MaxLockTime      *float64
	MinRowsExamined  *int64
	MaxRowsExamined  *int64
	MinRowsSent      *int64
	MaxRowsSent      *int64
	DbName           *string
	UserName         *string
	ClientIp         *string
	AppName          *string
	TemplateId       *string
	UnclassifiedOnly *bool
}

// NewQuerySlowLogsOptionalParameters creates an empty struct for parameters.
func NewQuerySlowLogsOptionalParameters() *QuerySlowLogsOptionalParameters {
	this := QuerySlowLogsOptionalParameters{}
	return &this
}

// WithComponentName sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogsOptionalParameters) WithComponentName(componentName string) *QuerySlowLogsOptionalParameters {
	r.ComponentName = &componentName
	return r
}

// WithInstanceName sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogsOptionalParameters) WithInstanceName(instanceName string) *QuerySlowLogsOptionalParameters {
	r.InstanceName = &instanceName
	return r
}

// WithQuery sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogsOptionalParameters) WithQuery(query string) *QuerySlowLogsOptionalParameters {
	r.Query = &query
	return r
}

// WithLimit sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogsOptionalParameters) WithLimit(limit string) *QuerySlowLogsOptionalParameters {
	r.Limit = &limit
	return r
}

// WithSortType sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogsOptionalParameters) WithSortType(sortType SortType) *QuerySlowLogsOptionalParameters {
	r.SortType = &sortType
	return r
}

// WithMinExecutionTime sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogsOptionalParameters) WithMinExecutionTime(minExecutionTime float64) *QuerySlowLogsOptionalParameters {
	r.MinExecutionTime = &minExecutionTime
	return r
}

// WithMaxExecutionTime sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogsOptionalParameters) WithMaxExecutionTime(maxExecutionTime float64) *QuerySlowLogsOptionalParameters {
	r.MaxExecutionTime = &maxExecutionTime
	return r
}

// WithMinLockTime sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogsOptionalParameters) WithMinLockTime(minLockTime float64) *QuerySlowLogsOptionalParameters {
	r.MinLockTime = &minLockTime
	return r
}

// WithMaxLockTime sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogsOptionalParameters) WithMaxLockTime(maxLockTime float64) *QuerySlowLogsOptionalParameters {
	r.MaxLockTime = &maxLockTime
	return r
}

// WithMinRowsExamined sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogsOptionalParameters) WithMinRowsExamined(minRowsExamined int64) *QuerySlowLogsOptionalParameters {
	r.MinRowsExamined = &minRowsExamined
	return r
}

// WithMaxRowsExamined sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogsOptionalParameters) WithMaxRowsExamined(maxRowsExamined int64) *QuerySlowLogsOptionalParameters {
	r.MaxRowsExamined = &maxRowsExamined
	return r
}

// WithMinRowsSent sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogsOptionalParameters) WithMinRowsSent(minRowsSent int64) *QuerySlowLogsOptionalParameters {
	r.MinRowsSent = &minRowsSent
	return r
}

// WithMaxRowsSent sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogsOptionalParameters) WithMaxRowsSent(maxRowsSent int64) *QuerySlowLogsOptionalParameters {
	r.MaxRowsSent = &maxRowsSent
	return r
}

// WithDbName sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogsOptionalParameters) WithDbName(dbName string) *QuerySlowLogsOptionalParameters {
	r.DbName = &dbName
	return r
}

// WithUserName sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogsOptionalParameters) WithUserName(userName string) *QuerySlowLogsOptionalParameters {
	r.UserName = &userName
	return r
}

// WithClientIp sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogsOptionalParameters) WithClientIp(clientIp string) *QuerySlowLogsOptionalParameters {
	r.ClientIp = &clientIp
	return r
}

// WithAppName sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogsOptionalParameters) WithAppName(appName string) *QuerySlowLogsOptionalParameters {
	r.AppName = &appName
	return r
}

// WithTemplateId sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogsOptionalParameters) WithTemplateId(templateId string) *QuerySlowLogsOptionalParameters {
	r.TemplateId = &templateId
	return r
}

// WithUnclassifiedOnly sets the corresponding parameter name and returns the struct.
func (r *QuerySlowLogsOptionalParameters) WithUnclassifiedOnly(unclassifiedOnly bool) *QuerySlowLogsOptionalParameters {
	r.UnclassifiedOnly = &unclassifiedOnly
	return r
}

// QuerySlowLogs Query cluster slow logs.
// Query slow logs of a cluster
func (a *ClusterLogApi) QuerySlowLogs(ctx _context.Context, orgName string, clusterName string, startTime string, endTime string, o ...QuerySlowLogsOptionalParameters) (ClusterExecutionLog, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue ClusterExecutionLog
		optionalParams      QuerySlowLogsOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, common.ReportError("only one argument of type QuerySlowLogsOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	// Add api info to context
	apiInfo := common.APIInfo{
		Tag:         "clusterLog",
		OperationID: "querySlowLogs",
		Path:        "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/slow",
		Version:     "",
	}
	ctx = context.WithValue(ctx, common.APIInfoCtxKey, apiInfo)

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, ".ClusterLogApi.QuerySlowLogs")
	if err != nil {
		return localVarReturnValue, nil, common.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/api/v1/organizations/{orgName}/clusters/{clusterName}/logs/slow"
	localVarPath = strings.Replace(localVarPath, "{"+"orgName"+"}", _neturl.PathEscape(common.ParameterToString(orgName, "")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"clusterName"+"}", _neturl.PathEscape(common.ParameterToString(clusterName, "")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarQueryParams.Add("startTime", common.ParameterToString(startTime, ""))
	localVarQueryParams.Add("endTime", common.ParameterToString(endTime, ""))
	if optionalParams.ComponentName != nil {
		localVarQueryParams.Add("componentName", common.ParameterToString(*optionalParams.ComponentName, ""))
	}
	if optionalParams.InstanceName != nil {
		localVarQueryParams.Add("instanceName", common.ParameterToString(*optionalParams.InstanceName, ""))
	}
	if optionalParams.Query != nil {
		localVarQueryParams.Add("query", common.ParameterToString(*optionalParams.Query, ""))
	}
	if optionalParams.Limit != nil {
		localVarQueryParams.Add("limit", common.ParameterToString(*optionalParams.Limit, ""))
	}
	if optionalParams.SortType != nil {
		localVarQueryParams.Add("sortType", common.ParameterToString(*optionalParams.SortType, ""))
	}
	if optionalParams.MinExecutionTime != nil {
		localVarQueryParams.Add("minExecutionTime", common.ParameterToString(*optionalParams.MinExecutionTime, ""))
	}
	if optionalParams.MaxExecutionTime != nil {
		localVarQueryParams.Add("maxExecutionTime", common.ParameterToString(*optionalParams.MaxExecutionTime, ""))
	}
	if optionalParams.MinLockTime != nil {
		localVarQueryParams.Add("minLockTime", common.ParameterToString(*optionalParams.MinLockTime, ""))
	}
	if optionalParams.MaxLockTime != nil {
		localVarQueryParams.Add("maxLockTime", common.ParameterToString(*optionalParams.MaxLockTime, ""))
	}
	if optionalParams.MinRowsExamined != nil {
		localVarQueryParams.Add("minRowsExamined", common.ParameterToString(*optionalParams.MinRowsExamined, ""))
	}
	if optionalParams.MaxRowsExamined != nil {
		localVarQueryParams.Add("maxRowsExamined", common.ParameterToString(*optionalParams.MaxRowsExamined, ""))
	}
	if optionalParams.MinRowsSent != nil {
		localVarQueryParams.Add("minRowsSent", common.ParameterToString(*optionalParams.MinRowsSent, ""))
	}
	if optionalParams.MaxRowsSent != nil {
		localVarQueryParams.Add("maxRowsSent", common.ParameterToString(*optionalParams.MaxRowsSent, ""))
	}
	if optionalParams.DbName != nil {
		localVarQueryParams.Add("dbName", common.ParameterToString(*optionalParams.DbName, ""))
	}
	if optionalParams.UserName != nil {
		localVarQueryParams.Add("userName", common.ParameterToString(*optionalParams.UserName, ""))
	}
	if optionalParams.ClientIp != nil {
		localVarQueryParams.Add("clientIp", common.ParameterToString(*optionalParams.ClientIp, ""))
	}
	if optionalParams.AppName != nil {
		localVarQueryParams.Add("appName", common.ParameterToString(*optionalParams.AppName, ""))
	}
	if optionalParams.TemplateId != nil {
		localVarQueryParams.Add("templateId", common.ParameterToString(*optionalParams.TemplateId, ""))
	}
	if optionalParams.UnclassifiedOnly != nil {
		localVarQueryParams.Add("unclassifiedOnly", common.ParameterToString(*optionalParams.UnclassifiedOnly, ""))
	}
	localVarHeaderParams["Accept"] = "application/json"

	common.SetAuthKeys(
		ctx,
		&localVarHeaderParams,
		[2]string{"DigestAuth", "Authorization"},
	)
	req, err := a.Client.PrepareRequest(ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, nil)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.Client.CallAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	localVarBody, err := common.ReadBody(localVarHTTPResponse)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 401 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 {
			var v APIErrorResponse
			err = a.Client.Decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				return localVarReturnValue, localVarHTTPResponse, newErr
			}
			newErr.ErrorModel = v
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.Client.Decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := common.GenericOpenAPIError{
			ErrorBody:    localVarBody,
			ErrorMessage: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// NewClusterLogApi Returns NewClusterLogApi.
func NewClusterLogApi(client *common.APIClient) *ClusterLogApi {
	return &ClusterLogApi{
		Client: client,
	}
}
