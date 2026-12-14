package handlers

import (
	"AppFitness/dto"
	"AppFitness/services"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type WorkoutHandler struct {
	WorkoutService services.WorkoutInterface
}

func NewWorkoutHadler(workoutService services.WorkoutInterface) *WorkoutHandler {
	return &WorkoutHandler{
		WorkoutService: workoutService,
	}
}

func (h *WorkoutHandler) PostWorkout(c *gin.Context) {
	idEditor, exist := c.Get("user_id")
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no autenticado"})
		return
	}

	idRoutine := c.Param("id_routine")
	newWorkout := &dto.WorkoutRegisterDTO{}
	if err := c.ShouldBindJSON(newWorkout); err != nil && !errors.Is(err, io.EOF) {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	newWorkout.RoutineID = idRoutine
	newWorkout.UserID = idEditor.(string)
	result, err := h.WorkoutService.PostWorkout(newWorkout)
	if err != nil {
		msg := err.Error()
		switch {
		case strings.Contains(msg, "rutina no encontrada"):
			c.JSON(http.StatusNotFound, gin.H{"error": msg})
			return
		case strings.Contains(msg, "debes ingresar los pesos"),
			strings.Contains(msg, "formato inválido"):
			c.JSON(http.StatusBadRequest, gin.H{"error": msg})
			return
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": msg})
			return
		}
	}

	c.JSON(http.StatusCreated, result)
}

func (h *WorkoutHandler) GetWorkouts(c *gin.Context) {
	idEditor, exist := c.Get("user_id")
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no autenticado"})
		return
	}

	result, err := h.WorkoutService.GetWorkouts(idEditor.(string))
	if err != nil {
		if strings.Contains(err.Error(), "usuario no encontrado") {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *WorkoutHandler) GetWorkoutPrefill(c *gin.Context) {
	idEditor, exist := c.Get("user_id")
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no autenticado"})
		return
	}
	routineID := c.Param("id_routine")
	res, err := h.WorkoutService.GetWorkoutPrefill(routineID, idEditor.(string))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *WorkoutHandler) GetAdvancedAnalytics(c *gin.Context) {
	idEditor, exist := c.Get("user_id")
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no autenticado"})
		return
	}
	rangeKey := c.DefaultQuery("range", "90d")
	res, err := h.WorkoutService.GetAdvancedAnalytics(idEditor.(string), rangeKey)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *WorkoutHandler) GetWorkoutByID(c *gin.Context) {
	idEditor, exist := c.Get("user_id")
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no autenticado"})
		return
	}
	idUser, ok := idEditor.(string)
	if !ok || strings.TrimSpace(idUser) == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no autenticado"})
		return
	}

	idWork := c.Param("id")
	result, err := h.WorkoutService.GetWorkoutByID(idWork, idUser)
	if err != nil {
		if strings.Contains(err.Error(), "no encontrado") {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *WorkoutHandler) DeleteWorkout(c *gin.Context) {
	idEditor, exist := c.Get("user_id")
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no autenticado"})
		return
	}

	var delete dto.WorkoutDeleteDTO
	delete.RoutineID = c.Param("id")
	delete.UserID = idEditor.(string)

	err := h.WorkoutService.DeleteWorkout(delete)
	if err != nil {
		msg := err.Error()
		switch {
		case strings.Contains(msg, "workout no encontrado"):
			c.JSON(http.StatusNotFound, gin.H{"error": msg})
			return
		case strings.Contains(msg, "al no ser el creador"),
			strings.Contains(msg, "protegid"):
			c.JSON(http.StatusForbidden, gin.H{"error": msg})
			return
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": msg})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "Workout eliminado correctamente"})
}

func (h *WorkoutHandler) GetWorkoutStats(c *gin.Context) {
	idEditor, exist := c.Get("user_id")
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no autenticado"})
		return
	}

	result, err := h.WorkoutService.GetWorkoutStats(idEditor.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}
