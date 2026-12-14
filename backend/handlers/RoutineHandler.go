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

type RoutineHandler struct {
	RoutineService services.RoutineInterface
}

func NewRoutineHandler(routineService services.RoutineInterface) *RoutineHandler {
	return &RoutineHandler{
		RoutineService: routineService,
	}
}

func (h *RoutineHandler) PostRoutine(c *gin.Context) {
	idUser, exist := c.Get("user_id")
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no autenticado"})
		return
	}

	var routine dto.RoutineRegisterDTO
	if err := c.ShouldBindJSON(&routine); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	role, _ := c.Get("role")
	if routine.IsTemplate && role != "admin" {
		routine.IsTemplate = false
	}
	routine.CreatorUserID = idUser.(string)

	result, err := h.RoutineService.PostRoutine(&routine)
	if err != nil {
		msg := err.Error()
		switch {
		case strings.Contains(msg, "no puede estar vacío"),
			strings.Contains(msg, "no puede estar vacía"):
			c.JSON(http.StatusBadRequest, gin.H{"error": msg})
			return
		case strings.Contains(msg, "dicho nombre de rutina ya existe"):
			c.JSON(http.StatusConflict, gin.H{"error": msg})
			return
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": msg})
			return
		}
	}

	c.JSON(http.StatusCreated, result)
}

func (h *RoutineHandler) PostAdminTemplate(c *gin.Context) {
	idUser, exist := c.Get("user_id")
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no autenticado"})
		return
	}

	var routine dto.RoutineRegisterDTO
	if err := c.ShouldBindJSON(&routine); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	routine.IsTemplate = true
	routine.CreatorUserID = idUser.(string)

	result, err := h.RoutineService.PostRoutine(&routine)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, result)
}

func (h *RoutineHandler) GetRoutines(c *gin.Context) {
	idUser, exist := c.Get("user_id")
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no autenticado"})
		return
	}

	result, err := h.RoutineService.GetRoutines(idUser.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *RoutineHandler) GetTemplates(c *gin.Context) {
	idUser, exist := c.Get("user_id")
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no autenticado"})
		return
	}

	result, err := h.RoutineService.GetTemplates(idUser.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *RoutineHandler) CloneTemplate(c *gin.Context) {
	idUser, exist := c.Get("user_id")
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no autenticado"})
		return
	}

	tplID := c.Param("id")
	var req dto.CloneRoutineRequestDTO
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.RoutineService.CloneTemplate(tplID, idUser.(string), req.CustomName)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, res)
}

func (h *RoutineHandler) GetRoutineByID(c *gin.Context) {
	_, exist := c.Get("user_id")
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no autenticado"})
		return
	}

	id := c.Param("id")
	if strings.TrimSpace(id) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "se requiere un ID de rutina para hacer la busqueda"})
		return
	}

	result, err := h.RoutineService.GetRoutineByID(id)
	if err != nil {
		if strings.Contains(err.Error(), "no existe ninguna rutina") {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *RoutineHandler) PutRoutine(c *gin.Context) {
	idUser, exist := c.Get("user_id")
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no autenticado"})
		return
	}
	idRoutine := c.Param("id")

	var routineModify dto.RoutineModifyDTO
	if err := c.ShouldBindJSON(&routineModify); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	role, _ := c.Get("role")
	routineModify.IDRoutine = idRoutine
	routineModify.EditorID = idUser.(string)
	routineModify.IsAdmin = role == "admin"

	result, err := h.RoutineService.PutRoutine(routineModify)
	if err != nil {
		msg := err.Error()
		switch {
		case strings.Contains(msg, "no puede estar vacío"):
			c.JSON(http.StatusBadRequest, gin.H{"error": msg})
			return
		case strings.Contains(msg, "no brinda permisos"):
			c.JSON(http.StatusForbidden, gin.H{"error": msg})
			return
		case strings.Contains(msg, "no existe ninguna rutina"):
			c.JSON(http.StatusNotFound, gin.H{"error": msg})
			return
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": msg})
			return
		}
	}

	c.JSON(http.StatusOK, result)
}

func (h *RoutineHandler) AddExcerciseToRoutine(c *gin.Context) {
	idEditor, exist := c.Get("user_id")
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no autenticado"})
		return
	}

	idRoutine := c.Param("id")
	var exercise dto.ExcerciseInRoutineDTO
	if err := c.ShouldBindJSON(&exercise); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := h.RoutineService.AddExcerciseToRoutine(idRoutine, &exercise, idEditor.(string))
	if err != nil {
		msg := err.Error()
		switch {
		case strings.Contains(msg, "Al no ser el creador"),
			strings.Contains(msg, "protegid"):
			c.JSON(http.StatusForbidden, gin.H{"error": msg})
			return
		case strings.Contains(msg, "no existe"):
			c.JSON(http.StatusNotFound, gin.H{"error": msg})
			return
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": msg})
			return
		}
	}

	c.JSON(http.StatusOK, result)
}

func (h *RoutineHandler) RemoveExerciseFromRoutine(c *gin.Context) {
	idEditor, exist := c.Get("user_id")
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no autenticado"})
		return
	}

	var exerciseRem dto.RoutineRemoveDTO
	if err := c.ShouldBindJSON(&exerciseRem); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := h.RoutineService.RemoveExcerciseFromRoutine(idEditor.(string), exerciseRem)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *RoutineHandler) UpdateExerciseInRoutine(c *gin.Context) {
	idEditor, exist := c.Get("user_id")
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no autenticado"})
		return
	}
	idExercise := c.Param("exercise_id")
	idRoutine := c.Param("id")

	var exerciseUpd dto.ExcerciseInRoutineModifyDTO
	if err := c.ShouldBindJSON(&exerciseUpd); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	exerciseUpd.ExcerciseID = idExercise
	exerciseUpd.RoutineID = idRoutine
	result, err := h.RoutineService.UpdateExerciseInRoutine(idEditor.(string), &exerciseUpd)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *RoutineHandler) DeleteRoutine(c *gin.Context) {
	idEditor, exist := c.Get("user_id")
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no autenticado"})
		return
	}

	role, _ := c.Get("role")
	idRoutine := c.Param("id")
	deleted, err := h.RoutineService.DeleteRoutine(idRoutine, idEditor.(string), role == "admin")
	if err != nil {
		msg := err.Error()
		switch {
		case strings.Contains(msg, "no existe ninguna rutina"):
			c.JSON(http.StatusNotFound, gin.H{"error": msg})
			return
		case strings.Contains(msg, "Al no ser el creador"),
			strings.Contains(msg, "protegid"):
			c.JSON(http.StatusForbidden, gin.H{"error": msg})
			return
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": msg})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"deleted": deleted})
}
