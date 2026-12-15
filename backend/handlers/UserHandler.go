package handlers

import (
	"AppFitness/dto"
	"AppFitness/services"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService services.UserInterface
}

func NewUserHandler(userService services.UserInterface) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

func (h *UserHandler) GetUsers(c *gin.Context) {
	_, exist := c.Get("user_id")
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no autenticado"})
		return
	}

	collection, err := h.userService.GetUsers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al obtener usuarios"})
		return
	}

	c.JSON(http.StatusOK, collection)
}

func (h *UserHandler) GetUserByID(c *gin.Context) {
	authID, exist := c.Get("user_id")
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no autenticado"})
		return
	}

	id := c.Param("id")
	role, _ := c.Get("role")
	if authID.(string) != id && role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "No tienes permiso para consultar otro perfil"})
		return
	}
	user, err := h.userService.GetUserByID(id)
	if err != nil {
		if strings.Contains(err.Error(), "no se encontró") {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error interno al obtener cliente"})
		return
	}
	c.JSON(http.StatusOK, user)
}

func (h *UserHandler) PostUser(c *gin.Context) {
	var user dto.UserRegisterDTO
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user.Role = "client"
	resultado, err := h.userService.PostUser(&user)
	if err != nil {
		msg := err.Error()
		switch {
		case strings.Contains(msg, "protegid"):
			c.JSON(http.StatusForbidden, gin.H{"error": msg})
			return
		case strings.Contains(msg, "ya existe"):
			c.JSON(http.StatusConflict, gin.H{"error": msg})
			return
		case strings.Contains(msg, "no se pudo verificar"),
			strings.Contains(msg, "error al insertar usuario"),
			strings.Contains(msg, "hashear contraseña"):
			c.JSON(http.StatusInternalServerError, gin.H{"error": "error interno al registrar usuario"})
			return
		default:
			c.JSON(http.StatusBadRequest, gin.H{"error": msg})
			return
		}
	}

	c.JSON(http.StatusCreated, resultado)
}

func (h *UserHandler) PutUser(c *gin.Context) {
	authID, exist := c.Get("user_id")
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no autenticado"})
		return
	}
	targetID := c.Param("id")
	role, _ := c.Get("role")
	if authID.(string) != targetID && role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "No tienes permiso para modificar otro perfil"})
		return
	}

	var user dto.UserModifyDTO
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if role != "admin" {
		user.Role = ""
	}
	user.ID = targetID
	result, err := h.userService.PutUser(&user)
	if err != nil {
		msg := err.Error()
		switch {
		case strings.Contains(msg, "datos vacíos"),
			strings.Contains(msg, "inválid"),
			strings.Contains(msg, "no puede ser menor a 0"):
			c.JSON(http.StatusBadRequest, gin.H{"error": msg})
			return
		case strings.Contains(msg, "protegid"):
			c.JSON(http.StatusForbidden, gin.H{"error": msg})
			return
		case strings.Contains(msg, "ya existe"):
			c.JSON(http.StatusConflict, gin.H{"error": msg})
			return
		case strings.Contains(msg, "no existe ningun usuario"):
			c.JSON(http.StatusNotFound, gin.H{"error": msg})
			return
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": msg})
			return
		}
	}

	c.JSON(http.StatusOK, result)
}

func (h *UserHandler) PostWeightEntry(c *gin.Context) {
	authID, exist := c.Get("user_id")
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no autenticado"})
		return
	}
	targetID := c.Param("id")
	role, _ := c.Get("role")
	if authID.(string) != targetID && role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "No tienes permiso para modificar otro perfil"})
		return
	}

	var req dto.WeightEntryRequestDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.userService.AddWeightEntry(targetID, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *UserHandler) PasswordModify(c *gin.Context) {
	authID, exist := c.Get("user_id")
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no autenticado"})
		return
	}
	id := c.Param("id")
	role, _ := c.Get("role")
	if authID.(string) != id && role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "No tienes permiso para modificar la contraseña de otro usuario"})
		return
	}

	var change dto.PasswordChange
	if err := c.ShouldBindJSON(&change); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := h.userService.PasswordModify(change, id)
	if err != nil {
		msg := err.Error()
		switch {
		case strings.Contains(msg, "protegid"):
			c.JSON(http.StatusForbidden, gin.H{"error": msg})
			return
		case strings.Contains(msg, "contraseña no coincide"):
			c.JSON(http.StatusUnauthorized, gin.H{"error": msg})
			return
		case strings.Contains(msg, "la nueva contraseña no pued ser igual"),
			strings.Contains(msg, "la nueva contraseña y su confirmacion no se iguales"):
			c.JSON(http.StatusBadRequest, gin.H{"error": msg})
			return
		case strings.Contains(msg, "no se encontro ningun usuario"):
			c.JSON(http.StatusNotFound, gin.H{"error": msg})
			return
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": msg})
			return
		}
	}

	if !result {
		c.JSON(http.StatusConflict, gin.H{"error": "Problema en lógica de negocio al intentar modificar contraseña"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensaje": "contraseña actualizada con exito"})
}
