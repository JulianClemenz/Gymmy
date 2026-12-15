package dto

import (
	"AppFitness/models"
	"AppFitness/utils"
	"fmt"
	"math"
	"strings"
	"time"
)

type WeightEntryDTO struct {
	Date   time.Time `json:"date"`
	Weight float32   `json:"weight"`
	Note   string    `json:"note,omitempty"`
}

type WeightEntryRequestDTO struct {
	Weight float32 `json:"weight" binding:"required,gt=0,lte=500"`
	Note   string  `json:"note"`
}

type UserRegisterDTO struct {
	Name       string    `json:"name"`
	LastName   string    `json:"last_name"`
	UserName   string    `json:"user_name" binding:"required,min=3"`
	Email      string    `json:"email" binding:"required,email"`
	Password   string    `json:"password" binding:"required,min=6"`
	BirthDate  time.Time `json:"birth_date" binding:"required"`
	Role       string    `json:"role"`
	Weight     float32   `json:"weight"`
	Height     float32   `json:"height"`
	Experience string    `json:"experience"`
	Objetive   string    `json:"objetive"`
	WeeklyGoal int       `json:"weekly_goal"`
}

func (user UserRegisterDTO) GetModelUserRegister() models.User {
	now := time.Now()
	// El registro público siempre asigna rol Client para impedir escalación de privilegios.
	role := models.Client
	exp := models.ExperienceLevel(user.Experience)
	if exp == "" {
		exp = models.Beginner
	}
	obj := models.ObjetiveLevel(user.Objetive)
	if obj == "" {
		obj = models.Maintain
	}
	goal := user.WeeklyGoal
	if goal <= 0 {
		goal = 3
	}

	var history []models.WeightEntry
	if user.Weight > 0 {
		history = append(history, models.WeightEntry{
			Date:   now,
			Weight: user.Weight,
			Note:   "Peso inicial",
		})
	}

	return models.User{
		Name:          user.Name,
		LastName:      user.LastName,
		UserName:      user.UserName,
		Email:         user.Email,
		Password:      user.Password,
		BirthDate:     user.BirthDate,
		Role:          role,
		Weight:        user.Weight,
		Height:        user.Height,
		Experience:    exp,
		Objetive:      obj,
		WeeklyGoal:    goal,
		WeightHistory: history,
		CreationDate:  now,
		EditionDate:   now,
	}
}

type UserResponseDTO struct {
	ID            string           `json:"id"`
	Name          string           `json:"name"`
	LastName      string           `json:"last_name"`
	UserName      string           `json:"user_name"`
	Email         string           `json:"email"`
	BirthDate     time.Time        `json:"birth_date"`
	Weight        float32          `json:"weight"`
	Height        float32          `json:"height"`
	BMI           float64          `json:"bmi"`
	BMICategory   string           `json:"bmi_category"`
	Experience    string           `json:"experience"`
	Objetive      string           `json:"objetive"`
	WeeklyGoal    int              `json:"weekly_goal"`
	WeightHistory []WeightEntryDTO `json:"weight_history"`
	IsActive      bool             `json:"is_active"`
	Role          string           `json:"role"`
	CreationDate  time.Time        `json:"creation_date"`
}

func calculateBMI(weightKg float32, heightCm float32) (float64, string) {
	if weightKg <= 0 || heightCm <= 0 {
		return 0, "Sin datos"
	}
	hMeters := float64(heightCm) / 100.0
	if hMeters < 0.5 {
		// Por si algún usuario cargó altura en metros (ej. 1.75) en vez de cm
		hMeters = float64(heightCm)
	}
	if hMeters <= 0 {
		return 0, "Sin datos"
	}
	bmi := float64(weightKg) / (hMeters * hMeters)
	bmi = math.Round(bmi*10) / 10

	switch {
	case bmi < 18.5:
		return bmi, "Bajo peso"
	case bmi < 25.0:
		return bmi, " Saludable"
	case bmi < 30.0:
		return bmi, "Sobrepeso"
	default:
		return bmi, "Obesidad"
	}
}

func NewUserResponseDTO(user models.User) *UserResponseDTO {
	goal := user.WeeklyGoal
	if goal <= 0 {
		goal = 3
	}

	history := make([]WeightEntryDTO, 0, len(user.WeightHistory))
	for _, h := range user.WeightHistory {
		history = append(history, WeightEntryDTO{
			Date:   h.Date,
			Weight: h.Weight,
			Note:   h.Note,
		})
	}
	if len(history) == 0 && user.Weight > 0 {
		d := user.CreationDate
		if d.IsZero() {
			d = time.Now()
		}
		history = append(history, WeightEntryDTO{
			Date:   d,
			Weight: user.Weight,
			Note:   "Registro base",
		})
	}

	bmi, bmiCat := calculateBMI(user.Weight, user.Height)

	return &UserResponseDTO{
		ID:            utils.GetStringIDFromObjectID(user.ID),
		Name:          user.Name,
		LastName:      user.LastName,
		UserName:      user.UserName,
		Email:         user.Email,
		BirthDate:     user.BirthDate,
		Weight:        user.Weight,
		Height:        user.Height,
		BMI:           bmi,
		BMICategory:   strings.TrimSpace(bmiCat),
		Experience:    string(user.Experience),
		Objetive:      string(user.Objetive),
		WeeklyGoal:    goal,
		WeightHistory: history,
		Role:          string(user.Role),
		CreationDate:  user.CreationDate,
	}
}

type UserModifyDTO struct {
	ID         string  `json:"-"`
	Name       string  `json:"name"`
	LastName   string  `json:"last_name"`
	UserName   string  `json:"user_name"`
	Email      string  `json:"email" binding:"required,email"`
	Role       string  `json:"role"`
	Weight     float32 `json:"weight" binding:"gte=0"`
	Height     float32 `json:"height" binding:"gte=0"`
	Experience string  `json:"experience"`
	Objetive   string  `json:"objetive"`
	WeeklyGoal int     `json:"weekly_goal"`
}

func GetModelUserModify(user *UserModifyDTO) (models.User, error) {
	objectID, err := utils.GetObjectIDFromStringID(user.ID)
	if err != nil {
		return models.User{}, fmt.Errorf("ID de usuario con formato inválido: %w", err)
	}
	return models.User{
		ID:         objectID,
		Name:       user.Name,
		LastName:   user.LastName,
		UserName:   user.UserName,
		Email:      user.Email,
		Role:       models.AdminLevel(user.Role),
		Weight:     user.Weight,
		Height:     user.Height,
		Experience: models.ExperienceLevel(user.Experience),
		Objetive:   models.ObjetiveLevel(user.Objetive),
		WeeklyGoal: user.WeeklyGoal,
	}, nil
}

type UserModifyResponseDTO struct {
	Name       string  `json:"name"`
	LastName   string  `json:"last_name"`
	UserName   string  `json:"user_name"`
	Email      string  `json:"email"`
	Role       string  `json:"role"`
	Weight     float32 `json:"weight"`
	Height     float32 `json:"height"`
	Experience string  `json:"experience"`
	Objetive   string  `json:"objetive"`
	WeeklyGoal int     `json:"weekly_goal"`
}

func NewUserModifyResponseDTO(user models.User) *UserModifyResponseDTO {
	return &UserModifyResponseDTO{
		Name:       user.Name,
		LastName:   user.LastName,
		UserName:   user.UserName,
		Email:      user.Email,
		Role:       string(user.Role),
		Weight:     user.Weight,
		Height:     user.Height,
		Experience: string(user.Experience),
		Objetive:   string(user.Objetive),
		WeeklyGoal: user.WeeklyGoal,
	}
}
