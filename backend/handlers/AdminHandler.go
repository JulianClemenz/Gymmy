package handlers

import (
	"AppFitness/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	AdminService services.AdminInterface
}

func NewAdminHandler(adminService services.AdminInterface) *AdminHandler {
	return &AdminHandler{
		AdminService: adminService,
	}
}

func (h *AdminHandler) GetGlobalStats(c *gin.Context) {
	_, exist := c.Get("user_id")
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no autenticado"})
		return
	}

	result, err := h.AdminService.GetGlobalStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *AdminHandler) GetLogs(c *gin.Context) {
	_, exist := c.Get("user_id")
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no autenticado"})
		return
	}

	result, count, err := h.AdminService.GetLogs()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"total": count,
		"users": result,
	})
}

func (h *AdminHandler) GetOverviewAnalytics(c *gin.Context) {
	rangeKey := c.DefaultQuery("range", "30d")
	res, err := h.AdminService.GetOverviewAnalytics(rangeKey)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *AdminHandler) GetCatalogAnalytics(c *gin.Context) {
	res, err := h.AdminService.GetCatalogAnalytics()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *AdminHandler) GetDemographicsAnalytics(c *gin.Context) {
	res, err := h.AdminService.GetDemographicsAnalytics()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *AdminHandler) PostSeed(c *gin.Context) {
	res, err := h.AdminService.RunDemoSeed()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}
