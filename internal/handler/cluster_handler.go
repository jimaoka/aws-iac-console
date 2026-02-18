package handler

import (
	"net/http"

	"github.com/jimaoka/aws-rdb-iac-console/internal/domain"
	"github.com/jimaoka/aws-rdb-iac-console/internal/service"
	"github.com/labstack/echo/v4"
)

// ClusterHandler handles HTTP requests for cluster operations.
type ClusterHandler struct {
	svc *service.ClusterService
}

// NewClusterHandler creates a new ClusterHandler.
func NewClusterHandler(svc *service.ClusterService) *ClusterHandler {
	return &ClusterHandler{svc: svc}
}

// RegisterRoutes registers cluster routes on the given Echo group.
func (h *ClusterHandler) RegisterRoutes(g *echo.Group) {
	g.GET("/clusters", h.ListClusters)
	g.GET("/clusters/:type/:identifier", h.GetCluster)
	g.POST("/clusters", h.CreateCluster)
	g.PATCH("/clusters/:type/:identifier", h.UpdateCluster)
	g.DELETE("/clusters/:type/:identifier", h.DeleteCluster)
}

// ListClusters handles GET /clusters?type=xxx
func (h *ClusterHandler) ListClusters(c echo.Context) error {
	filterType := c.QueryParam("type")

	clusters, err := h.svc.ListClusters(c.Request().Context(), filterType)
	if err != nil {
		return respondError(c, err)
	}

	return c.JSON(http.StatusOK, ClusterListResponse{Clusters: clusters})
}

// GetCluster handles GET /clusters/:type/:identifier
func (h *ClusterHandler) GetCluster(c echo.Context) error {
	ct := domain.ClusterType(c.Param("type"))
	if !ct.IsValid() {
		return respondError(c, domain.NewInvalidTypeError("invalid cluster type: "+string(ct)))
	}

	identifier := c.Param("identifier")
	detail, err := h.svc.GetCluster(c.Request().Context(), ct, identifier)
	if err != nil {
		return respondError(c, err)
	}

	return c.JSON(http.StatusOK, ClusterDetailResponse{Cluster: *detail})
}

// CreateCluster handles POST /clusters
func (h *ClusterHandler) CreateCluster(c echo.Context) error {
	var req CreateClusterRequest
	if err := c.Bind(&req); err != nil {
		return respondError(c, domain.NewInvalidRequestError("invalid request body: "+err.Error()))
	}
	if err := req.Validate(); err != nil {
		return respondError(c, domain.NewInvalidRequestError(err.Error()))
	}

	pr, err := h.svc.CreateCluster(c.Request().Context(), domain.ClusterType(req.Type), req.Identifier, req.Params)
	if err != nil {
		return respondError(c, err)
	}

	return c.JSON(http.StatusCreated, newPRResponse("cluster creation PR created", pr))
}

// UpdateCluster handles PATCH /clusters/:type/:identifier
func (h *ClusterHandler) UpdateCluster(c echo.Context) error {
	ct := domain.ClusterType(c.Param("type"))
	if !ct.IsValid() {
		return respondError(c, domain.NewInvalidTypeError("invalid cluster type: "+string(ct)))
	}
	identifier := c.Param("identifier")

	var req UpdateClusterRequest
	if err := c.Bind(&req); err != nil {
		return respondError(c, domain.NewInvalidRequestError("invalid request body: "+err.Error()))
	}
	if err := req.Validate(); err != nil {
		return respondError(c, domain.NewInvalidRequestError(err.Error()))
	}

	pr, err := h.svc.UpdateCluster(c.Request().Context(), ct, identifier, req.Params)
	if err != nil {
		return respondError(c, err)
	}

	return c.JSON(http.StatusOK, newPRResponse("cluster update PR created", pr))
}

// DeleteCluster handles DELETE /clusters/:type/:identifier
func (h *ClusterHandler) DeleteCluster(c echo.Context) error {
	ct := domain.ClusterType(c.Param("type"))
	if !ct.IsValid() {
		return respondError(c, domain.NewInvalidTypeError("invalid cluster type: "+string(ct)))
	}
	identifier := c.Param("identifier")

	pr, err := h.svc.DeleteCluster(c.Request().Context(), ct, identifier)
	if err != nil {
		return respondError(c, err)
	}

	return c.JSON(http.StatusOK, newPRResponse("cluster deletion PR created", pr))
}
