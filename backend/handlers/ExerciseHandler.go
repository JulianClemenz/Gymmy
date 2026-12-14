package handlers

import (
	"AppFitness/dto"
	"AppFitness/services"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type ExerciseHandler struct {
	ExerciseService services.ExcerciseInterface
}

func NewExerciseHandler(exerciseService services.ExcerciseInterface) *ExerciseHandler {
	return &ExerciseHandler{
		ExerciseService: exerciseService,
	}
}

func (h *ExerciseHandler) GetByFilters(c *gin.Context) {
	_, exist := c.Get("user_id")
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no autenticado"})
		return
	}

	var filter dto.ExerciseFilterDTO
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	exercises, err := h.ExerciseService.GetByFilters(filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, exercises)
}

func (h *ExerciseHandler) GetRecommended(c *gin.Context) {
	userID, exist := c.Get("user_id")
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no autenticado"})
		return
	}

	exercises, err := h.ExerciseService.GetRecommendedForUser(userID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, exercises)
}

func (h *ExerciseHandler) GetExcerciseByID(c *gin.Context) {
	_, exist := c.Get("user_id")
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no autenticado"})
		return
	}

	id := c.Param("id")
	if strings.TrimSpace(id) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "se requiere un ID de ejercicio"})
		return
	}
	exercise, err := h.ExerciseService.GetExcerciseByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "No existe un ejercicio con ese ID"})
		return
	}
	c.JSON(http.StatusOK, exercise)
}

func (h *ExerciseHandler) GetExcercises(c *gin.Context) {
	_, exist := c.Get("user_id")
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no autenticado"})
		return
	}

	collection, err := h.ExerciseService.GetExcercises()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al obtener ejercicios"})
		return
	}

	c.JSON(http.StatusOK, collection)
}

func (h *ExerciseHandler) PostExcercise(c *gin.Context) {
	idUser, exist := c.Get("user_id")
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no autenticado"})
		return
	}

	var exercise dto.ExcerciseRegisterDTO
	if err := c.ShouldBindJSON(&exercise); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	exercise.CreatorUserID = idUser.(string)

	resultado, err := h.ExerciseService.PostExcercise(&exercise)
	if err != nil {
		msg := err.Error()
		switch {
		case strings.Contains(msg, "no puede estar vacío"),
			strings.Contains(msg, "no puede estar vacía"):
			c.JSON(http.StatusBadRequest, gin.H{"error": msg})
			return
		case strings.Contains(msg, "ya existe un ejercicio con ese nombre"):
			c.JSON(http.StatusConflict, gin.H{"error": msg})
			return
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": msg})
			return
		}
	}

	c.JSON(http.StatusCreated, resultado)
}

func (h *ExerciseHandler) PutExcercise(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "el id del ejercico es requerido en la url"})
		return
	}

	var exercise dto.ExcerciseModifyDTO
	if err := c.ShouldBindJSON(&exercise); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	exercise.ID = id

	res, err := h.ExerciseService.PutExcercise(&exercise)
	if err != nil {
		msg := err.Error()
		switch {
		case strings.Contains(msg, "datos vac"),
			strings.Contains(msg, "inválid"):
			c.JSON(http.StatusBadRequest, gin.H{"error": msg})
			return
		case strings.Contains(msg, "no existe"):
			c.JSON(http.StatusNotFound, gin.H{"error": msg})
			return
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": msg})
			return
		}
	}

	c.JSON(http.StatusOK, res)
}

func (h *ExerciseHandler) DeleteExcercise(c *gin.Context) {
	_, exist := c.Get("user_id")
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no autenticado"})
		return
	}

	idExcercise := c.Param("id")
	if strings.TrimSpace(idExcercise) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Se requiere id de excercise"})
		return
	}

	deleted, err := h.ExerciseService.DeleteExcercise(idExcercise)
	if err != nil && strings.Contains(err.Error(), "protegid") {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	if err != nil || !deleted {
		c.JSON(http.StatusNotFound, gin.H{"error": "No se pudo eliminar el ejercicio o no fue encontrado"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Ejercicio eliminado correctamente"})
}
