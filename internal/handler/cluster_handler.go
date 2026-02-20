package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jimaoka/aws-rdb-iac-console/internal/domain"
	"github.com/jimaoka/aws-rdb-iac-console/internal/service"
)

// ClusterHandler handles HTTP requests for cluster operations.
type ClusterHandler struct {
	svc *service.ClusterService
}

// NewClusterHandler creates a new ClusterHandler.
func NewClusterHandler(svc *service.ClusterService) *ClusterHandler {
	return &ClusterHandler{svc: svc}
}

// RegisterRoutes registers cluster routes on the given Gin router group.
func (h *ClusterHandler) RegisterRoutes(g *gin.RouterGroup) {
	g.GET("/clusters", h.ListClusters)
	g.GET("/clusters/:type/:identifier", h.GetCluster)
	g.POST("/clusters", h.CreateCluster)
	g.PATCH("/clusters/:type/:identifier", h.UpdateCluster)
	g.DELETE("/clusters/:type/:identifier", h.DeleteCluster)
}

// ListClusters handles GET /clusters?type=xxx
func (h *ClusterHandler) ListClusters(c *gin.Context) {
	filterType := c.Query("type")

	clusters, err := h.svc.ListClusters(c.Request.Context(), filterType)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, ClusterListResponse{Clusters: clusters})
}

// GetCluster handles GET /clusters/:type/:identifier
func (h *ClusterHandler) GetCluster(c *gin.Context) {
	ct := domain.ClusterType(c.Param("type"))
	if !ct.IsValid() {
		respondError(c, domain.NewInvalidTypeError("invalid cluster type: "+string(ct)))
		return
	}

	identifier := c.Param("identifier")
	detail, err := h.svc.GetCluster(c.Request.Context(), ct, identifier)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, ClusterDetailResponse{Cluster: *detail})
}

// CreateCluster handles POST /clusters
func (h *ClusterHandler) CreateCluster(c *gin.Context) {
	var req CreateClusterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, domain.NewInvalidRequestError("invalid request body: "+err.Error()))
		return
	}
	if err := req.Validate(); err != nil {
		respondError(c, domain.NewInvalidRequestError(err.Error()))
		return
	}

	pr, err := h.svc.CreateCluster(c.Request.Context(), domain.ClusterType(req.Type), req.Identifier, req.Params)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, newPRResponse("cluster creation PR created", pr))
}

// UpdateCluster handles PATCH /clusters/:type/:identifier
func (h *ClusterHandler) UpdateCluster(c *gin.Context) {
	ct := domain.ClusterType(c.Param("type"))
	if !ct.IsValid() {
		respondError(c, domain.NewInvalidTypeError("invalid cluster type: "+string(ct)))
		return
	}
	identifier := c.Param("identifier")

	var req UpdateClusterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, domain.NewInvalidRequestError("invalid request body: "+err.Error()))
		return
	}
	if err := req.Validate(); err != nil {
		respondError(c, domain.NewInvalidRequestError(err.Error()))
		return
	}

	pr, err := h.svc.UpdateCluster(c.Request.Context(), ct, identifier, req.Params)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, newPRResponse("cluster update PR created", pr))
}

// DeleteCluster handles DELETE /clusters/:type/:identifier
func (h *ClusterHandler) DeleteCluster(c *gin.Context) {
	ct := domain.ClusterType(c.Param("type"))
	if !ct.IsValid() {
		respondError(c, domain.NewInvalidTypeError("invalid cluster type: "+string(ct)))
		return
	}
	identifier := c.Param("identifier")

	pr, err := h.svc.DeleteCluster(c.Request.Context(), ct, identifier)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, newPRResponse("cluster deletion PR created", pr))
}
