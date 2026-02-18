package handler

import (
	"net/http"

	"github.com/jimaoka/aws-rdb-iac-console/internal/domain"
	ghTypes "github.com/jimaoka/aws-rdb-iac-console/internal/github"
	"github.com/labstack/echo/v4"
)

// ErrorResponse is the standard error response format.
type ErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// ClusterListResponse wraps the list of cluster summaries.
type ClusterListResponse struct {
	Clusters []domain.ClusterSummary `json:"clusters"`
}

// ClusterDetailResponse wraps a single cluster detail.
type ClusterDetailResponse struct {
	Cluster domain.ClusterDetail `json:"cluster"`
}

// PRResponse wraps a PR creation result.
type PRResponse struct {
	Message string `json:"message"`
	PR      PRInfo `json:"pr"`
}

type PRInfo struct {
	Number int    `json:"number"`
	URL    string `json:"url"`
	Branch string `json:"branch"`
}

func newPRResponse(msg string, pr *ghTypes.PRResult) PRResponse {
	return PRResponse{
		Message: msg,
		PR: PRInfo{
			Number: pr.Number,
			URL:    pr.URL,
			Branch: pr.Branch,
		},
	}
}

func respondError(c echo.Context, err error) error {
	if appErr, ok := err.(*domain.AppError); ok {
		status := mapErrorCodeToStatus(appErr.Code)
		return c.JSON(status, ErrorResponse{
			Code:    string(appErr.Code),
			Message: appErr.Message,
		})
	}
	return c.JSON(http.StatusInternalServerError, ErrorResponse{
		Code:    string(domain.ErrorCodeInternal),
		Message: err.Error(),
	})
}

func mapErrorCodeToStatus(code domain.ErrorCode) int {
	switch code {
	case domain.ErrorCodeNotFound:
		return http.StatusNotFound
	case domain.ErrorCodeAlreadyExists:
		return http.StatusConflict
	case domain.ErrorCodeInvalidRequest, domain.ErrorCodeInvalidType:
		return http.StatusBadRequest
	case domain.ErrorCodeGitHub:
		return http.StatusBadGateway
	default:
		return http.StatusInternalServerError
	}
}
