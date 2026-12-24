// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at ApeCloud (https://www.apecloud.com/).
// Copyright 2022-Present ApeCloud Co., Ltd

package admin

import (
	"context"
	_context "context"
	_nethttp "net/http"
	_neturl "net/url"
	"strings"

	"github.com/apecloud/kb-cloud-client-go/api/common"
)

// AgentTaskApi service type
type AgentTaskApi common.Service

// CreateAdminOrgAgentTask Start a cluster diagnosis as a platform administrator.
// Requires the AI feature and write permission for the selected kind (alert or inspection). Use subjectKind cluster and the canonical positive decimal platform cluster ID as subjectRef. For diagnose_inspection, sourceRef is the canonical positive decimal inspection task ID. The task must belong to this organization and cluster and be terminal, regardless of result color. In v1, a single custom rule causes the entire inspection to be rejected with 400, even if it passed. Every item must reference an existing system script with an empty scope ID. An inspection absent from this organization returns 404. For diagnose_alert, sourceRef is a database alert fingerprint from the management inventory for this organization. Returns 404 if the alert is absent from the management inventory for this organization. Returns 400 with errorCode ALERT_DIAGNOSIS_UNSUPPORTED_ALERT, ALERT_DIAGNOSIS_CLUSTER_NOT_FOUND, ALERT_DIAGNOSIS_CLUSTER_DELETING or ALERT_DIAGNOSIS_CLUSTER_MISMATCH for an unsupported alert, missing cluster, cluster being deleted or mismatched identity. Failure to verify the platform record or live KubeBlocks Cluster returns 503 with ALERT_DIAGNOSIS_CLUSTER_LOOKUP_FAILED. Admission checks precede reuse. A running task of the same kind for the same organization and cluster is shared across administrator and organization requests and returned with 200, retaining its original sourceRef. A new execution returns 202.
func (a *AgentTaskApi) CreateAdminOrgAgentTask(ctx _context.Context, orgName string, body CreateAgentTaskRequest) (AgentTask, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodPost
		localVarPostBody    interface{}
		localVarReturnValue AgentTask
	)

	// Add api info to context
	apiInfo := common.APIInfo{
		Tag:         "agentTask",
		OperationID: "createAdminOrgAgentTask",
		Path:        "/admin/v1/organizations/{orgName}/agent-tasks",
		Version:     "",
	}
	ctx = context.WithValue(ctx, common.APIInfoCtxKey, apiInfo)

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, ".AgentTaskApi.CreateAdminOrgAgentTask")
	if err != nil {
		return localVarReturnValue, nil, common.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/admin/v1/organizations/{orgName}/agent-tasks"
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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 401 || localVarHTTPResponse.StatusCode == 403 || localVarHTTPResponse.StatusCode == 404 || localVarHTTPResponse.StatusCode == 503 {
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

// GetAdminAgentTask Get the latest agent task record for one platform subject.
// Returns the most recently created execution for the subject across organizations, including a running execution. Returns 404 when no task exists.
func (a *AgentTaskApi) GetAdminAgentTask(ctx _context.Context, kind AgentTaskKind, subjectKind AgentTaskSubjectKind, subjectRef string) (AgentTask, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue AgentTask
	)

	// Add api info to context
	apiInfo := common.APIInfo{
		Tag:         "agentTask",
		OperationID: "getAdminAgentTask",
		Path:        "/admin/v1/agent-tasks",
		Version:     "",
	}
	ctx = context.WithValue(ctx, common.APIInfoCtxKey, apiInfo)

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, ".AgentTaskApi.GetAdminAgentTask")
	if err != nil {
		return localVarReturnValue, nil, common.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/admin/v1/agent-tasks"

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarQueryParams.Add("kind", common.ParameterToString(kind, ""))
	localVarQueryParams.Add("subjectKind", common.ParameterToString(subjectKind, ""))
	localVarQueryParams.Add("subjectRef", common.ParameterToString(subjectRef, ""))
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

// GetAdminOrgAgentTask Get the latest agent task record for one subject in the given organization.
// Returns the most recently created execution for the subject in the organization, including a running execution. Returns 404 when no task exists.
func (a *AgentTaskApi) GetAdminOrgAgentTask(ctx _context.Context, orgName string, kind AgentTaskKind, subjectKind AgentTaskSubjectKind, subjectRef string) (AgentTask, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue AgentTask
	)

	// Add api info to context
	apiInfo := common.APIInfo{
		Tag:         "agentTask",
		OperationID: "getAdminOrgAgentTask",
		Path:        "/admin/v1/organizations/{orgName}/agent-tasks",
		Version:     "",
	}
	ctx = context.WithValue(ctx, common.APIInfoCtxKey, apiInfo)

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, ".AgentTaskApi.GetAdminOrgAgentTask")
	if err != nil {
		return localVarReturnValue, nil, common.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/admin/v1/organizations/{orgName}/agent-tasks"
	localVarPath = strings.Replace(localVarPath, "{"+"orgName"+"}", _neturl.PathEscape(common.ParameterToString(orgName, "")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarQueryParams.Add("kind", common.ParameterToString(kind, ""))
	localVarQueryParams.Add("subjectKind", common.ParameterToString(subjectKind, ""))
	localVarQueryParams.Add("subjectRef", common.ParameterToString(subjectRef, ""))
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

// GetAdminOrgAgentTaskExecution Get a historical diagnosis report by organization and execution ID.
// Reads a successful diagnosis using the stored scenario's read policy. Returns 403 for another organization or a denied scenario, and 404 for a missing execution or unavailable conclusion.
func (a *AgentTaskApi) GetAdminOrgAgentTaskExecution(ctx _context.Context, orgName string, taskId string) (AgentTaskReport, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue AgentTaskReport
	)

	// Add api info to context
	apiInfo := common.APIInfo{
		Tag:         "agentTask",
		OperationID: "getAdminOrgAgentTaskExecution",
		Path:        "/admin/v1/organizations/{orgName}/agent-tasks/executions/{taskId}",
		Version:     "",
	}
	ctx = context.WithValue(ctx, common.APIInfoCtxKey, apiInfo)

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, ".AgentTaskApi.GetAdminOrgAgentTaskExecution")
	if err != nil {
		return localVarReturnValue, nil, common.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/admin/v1/organizations/{orgName}/agent-tasks/executions/{taskId}"
	localVarPath = strings.Replace(localVarPath, "{"+"orgName"+"}", _neturl.PathEscape(common.ParameterToString(orgName, "")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"taskId"+"}", _neturl.PathEscape(common.ParameterToString(taskId, "")), -1)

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

// ListAdminAgentTaskHistoryOptionalParameters holds optional parameters for ListAdminAgentTaskHistory.
type ListAdminAgentTaskHistoryOptionalParameters struct {
	PageNumber *int32
	PageSize   *int32
}

// NewListAdminAgentTaskHistoryOptionalParameters creates an empty struct for parameters.
func NewListAdminAgentTaskHistoryOptionalParameters() *ListAdminAgentTaskHistoryOptionalParameters {
	this := ListAdminAgentTaskHistoryOptionalParameters{}
	return &this
}

// WithPageNumber sets the corresponding parameter name and returns the struct.
func (r *ListAdminAgentTaskHistoryOptionalParameters) WithPageNumber(pageNumber int32) *ListAdminAgentTaskHistoryOptionalParameters {
	r.PageNumber = &pageNumber
	return r
}

// WithPageSize sets the corresponding parameter name and returns the struct.
func (r *ListAdminAgentTaskHistoryOptionalParameters) WithPageSize(pageSize int32) *ListAdminAgentTaskHistoryOptionalParameters {
	r.PageSize = &pageSize
	return r
}

// ListAdminAgentTaskHistory List agent task executions for one subject across organizations.
// Returns complete reports, including ongoing executions, newest first by creation time and then internal ID.
func (a *AgentTaskApi) ListAdminAgentTaskHistory(ctx _context.Context, kind AgentTaskKind, subjectKind AgentTaskSubjectKind, subjectRef string, o ...ListAdminAgentTaskHistoryOptionalParameters) (AgentTaskList, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue AgentTaskList
		optionalParams      ListAdminAgentTaskHistoryOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, common.ReportError("only one argument of type ListAdminAgentTaskHistoryOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	// Add api info to context
	apiInfo := common.APIInfo{
		Tag:         "agentTask",
		OperationID: "listAdminAgentTaskHistory",
		Path:        "/admin/v1/agent-tasks/history",
		Version:     "",
	}
	ctx = context.WithValue(ctx, common.APIInfoCtxKey, apiInfo)

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, ".AgentTaskApi.ListAdminAgentTaskHistory")
	if err != nil {
		return localVarReturnValue, nil, common.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/admin/v1/agent-tasks/history"

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarQueryParams.Add("kind", common.ParameterToString(kind, ""))
	localVarQueryParams.Add("subjectKind", common.ParameterToString(subjectKind, ""))
	localVarQueryParams.Add("subjectRef", common.ParameterToString(subjectRef, ""))
	if optionalParams.PageNumber != nil {
		localVarQueryParams.Add("pageNumber", common.ParameterToString(*optionalParams.PageNumber, ""))
	}
	if optionalParams.PageSize != nil {
		localVarQueryParams.Add("pageSize", common.ParameterToString(*optionalParams.PageSize, ""))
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

// ListAdminAgentTasksOptionalParameters holds optional parameters for ListAdminAgentTasks.
type ListAdminAgentTasksOptionalParameters struct {
	PageNumber *int32
	PageSize   *int32
	OrgName    *string
	Phase      *AgentTaskPhase
}

// NewListAdminAgentTasksOptionalParameters creates an empty struct for parameters.
func NewListAdminAgentTasksOptionalParameters() *ListAdminAgentTasksOptionalParameters {
	this := ListAdminAgentTasksOptionalParameters{}
	return &this
}

// WithPageNumber sets the corresponding parameter name and returns the struct.
func (r *ListAdminAgentTasksOptionalParameters) WithPageNumber(pageNumber int32) *ListAdminAgentTasksOptionalParameters {
	r.PageNumber = &pageNumber
	return r
}

// WithPageSize sets the corresponding parameter name and returns the struct.
func (r *ListAdminAgentTasksOptionalParameters) WithPageSize(pageSize int32) *ListAdminAgentTasksOptionalParameters {
	r.PageSize = &pageSize
	return r
}

// WithOrgName sets the corresponding parameter name and returns the struct.
func (r *ListAdminAgentTasksOptionalParameters) WithOrgName(orgName string) *ListAdminAgentTasksOptionalParameters {
	r.OrgName = &orgName
	return r
}

// WithPhase sets the corresponding parameter name and returns the struct.
func (r *ListAdminAgentTasksOptionalParameters) WithPhase(phase AgentTaskPhase) *ListAdminAgentTasksOptionalParameters {
	r.Phase = &phase
	return r
}

// ListAdminAgentTasks List agent task executions across organizations.
// Requires the AI feature. Returns executions for current organizations only for scenarios the administrator can read, newest first by creation time and then internal ID. Running executions past their deadline count as TimedOut. Trace progress is omitted.
func (a *AgentTaskApi) ListAdminAgentTasks(ctx _context.Context, o ...ListAdminAgentTasksOptionalParameters) (AgentTaskList, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue AgentTaskList
		optionalParams      ListAdminAgentTasksOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, common.ReportError("only one argument of type ListAdminAgentTasksOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	// Add api info to context
	apiInfo := common.APIInfo{
		Tag:         "agentTask",
		OperationID: "listAdminAgentTasks",
		Path:        "/admin/v1/agent-tasks/executions",
		Version:     "",
	}
	ctx = context.WithValue(ctx, common.APIInfoCtxKey, apiInfo)

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, ".AgentTaskApi.ListAdminAgentTasks")
	if err != nil {
		return localVarReturnValue, nil, common.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/admin/v1/agent-tasks/executions"

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	if optionalParams.PageNumber != nil {
		localVarQueryParams.Add("pageNumber", common.ParameterToString(*optionalParams.PageNumber, ""))
	}
	if optionalParams.PageSize != nil {
		localVarQueryParams.Add("pageSize", common.ParameterToString(*optionalParams.PageSize, ""))
	}
	if optionalParams.OrgName != nil {
		localVarQueryParams.Add("orgName", common.ParameterToString(*optionalParams.OrgName, ""))
	}
	if optionalParams.Phase != nil {
		localVarQueryParams.Add("phase", common.ParameterToString(*optionalParams.Phase, ""))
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
		if localVarHTTPResponse.StatusCode == 400 || localVarHTTPResponse.StatusCode == 401 || localVarHTTPResponse.StatusCode == 403 {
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

// ListAdminOrgAgentTaskHistoryOptionalParameters holds optional parameters for ListAdminOrgAgentTaskHistory.
type ListAdminOrgAgentTaskHistoryOptionalParameters struct {
	PageNumber *int32
	PageSize   *int32
	SourceRef  *string
}

// NewListAdminOrgAgentTaskHistoryOptionalParameters creates an empty struct for parameters.
func NewListAdminOrgAgentTaskHistoryOptionalParameters() *ListAdminOrgAgentTaskHistoryOptionalParameters {
	this := ListAdminOrgAgentTaskHistoryOptionalParameters{}
	return &this
}

// WithPageNumber sets the corresponding parameter name and returns the struct.
func (r *ListAdminOrgAgentTaskHistoryOptionalParameters) WithPageNumber(pageNumber int32) *ListAdminOrgAgentTaskHistoryOptionalParameters {
	r.PageNumber = &pageNumber
	return r
}

// WithPageSize sets the corresponding parameter name and returns the struct.
func (r *ListAdminOrgAgentTaskHistoryOptionalParameters) WithPageSize(pageSize int32) *ListAdminOrgAgentTaskHistoryOptionalParameters {
	r.PageSize = &pageSize
	return r
}

// WithSourceRef sets the corresponding parameter name and returns the struct.
func (r *ListAdminOrgAgentTaskHistoryOptionalParameters) WithSourceRef(sourceRef string) *ListAdminOrgAgentTaskHistoryOptionalParameters {
	r.SourceRef = &sourceRef
	return r
}

// ListAdminOrgAgentTaskHistory List agent task executions for one subject in the organization.
// Returns complete reports, including ongoing executions, newest first by creation time and then internal ID.
func (a *AgentTaskApi) ListAdminOrgAgentTaskHistory(ctx _context.Context, orgName string, kind AgentTaskKind, subjectKind AgentTaskSubjectKind, subjectRef string, o ...ListAdminOrgAgentTaskHistoryOptionalParameters) (AgentTaskList, *_nethttp.Response, error) {
	var (
		localVarHTTPMethod  = _nethttp.MethodGet
		localVarPostBody    interface{}
		localVarReturnValue AgentTaskList
		optionalParams      ListAdminOrgAgentTaskHistoryOptionalParameters
	)

	if len(o) > 1 {
		return localVarReturnValue, nil, common.ReportError("only one argument of type ListAdminOrgAgentTaskHistoryOptionalParameters is allowed")
	}
	if len(o) == 1 {
		optionalParams = o[0]
	}

	// Add api info to context
	apiInfo := common.APIInfo{
		Tag:         "agentTask",
		OperationID: "listAdminOrgAgentTaskHistory",
		Path:        "/admin/v1/organizations/{orgName}/agent-tasks/history",
		Version:     "",
	}
	ctx = context.WithValue(ctx, common.APIInfoCtxKey, apiInfo)

	localBasePath, err := a.Client.Cfg.ServerURLWithContext(ctx, ".AgentTaskApi.ListAdminOrgAgentTaskHistory")
	if err != nil {
		return localVarReturnValue, nil, common.GenericOpenAPIError{ErrorMessage: err.Error()}
	}

	localVarPath := localBasePath + "/admin/v1/organizations/{orgName}/agent-tasks/history"
	localVarPath = strings.Replace(localVarPath, "{"+"orgName"+"}", _neturl.PathEscape(common.ParameterToString(orgName, "")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := _neturl.Values{}
	localVarFormParams := _neturl.Values{}
	localVarQueryParams.Add("kind", common.ParameterToString(kind, ""))
	localVarQueryParams.Add("subjectKind", common.ParameterToString(subjectKind, ""))
	localVarQueryParams.Add("subjectRef", common.ParameterToString(subjectRef, ""))
	if optionalParams.PageNumber != nil {
		localVarQueryParams.Add("pageNumber", common.ParameterToString(*optionalParams.PageNumber, ""))
	}
	if optionalParams.PageSize != nil {
		localVarQueryParams.Add("pageSize", common.ParameterToString(*optionalParams.PageSize, ""))
	}
	if optionalParams.SourceRef != nil {
		localVarQueryParams.Add("sourceRef", common.ParameterToString(*optionalParams.SourceRef, ""))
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

// NewAgentTaskApi Returns NewAgentTaskApi.
func NewAgentTaskApi(client *common.APIClient) *AgentTaskApi {
	return &AgentTaskApi{
		Client: client,
	}
}
