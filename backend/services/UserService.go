package services

import (
	"AppFitness/dto"
	"AppFitness/models"
	"AppFitness/repositories"
	"AppFitness/utils"
	"fmt"
	"math"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

type UserInterface interface {
	PostUser(user *dto.UserRegisterDTO) (*dto.UserResponseDTO, error)
	GetUsers() ([]*dto.UserResponseDTO, error)
	GetUserByID(id string) (*dto.UserResponseDTO, error)
	PutUser(user *dto.UserModifyDTO) (*dto.UserResponseDTO, error)
	AddWeightEntry(id string, req *dto.WeightEntryRequestDTO) (*dto.UserResponseDTO, error)
	PasswordModify(dto dto.PasswordChange, id string) (bool, error)
}

type UserService struct {
	UserRepository repositories.UserRepositoryInterface
	Cache          repositories.CacheProvider
}

func NewUserService(UserRepository repositories.UserRepositoryInterface) *UserService {
	return &UserService{
		UserRepository: UserRepository,
	}
}

func (s *UserService) WithCache(cache repositories.CacheProvider) *UserService {
	s.Cache = cache
	return s
}

func (s *UserService) invalidateUserCaches(userID string) {
	if s.Cache == nil {
		return
	}
	if strings.TrimSpace(userID) != "" {
		s.Cache.DeleteByPrefix(repositories.UserAnalyticsPrefix(userID))
	}
	s.Cache.DeleteByPrefix(repositories.CachePrefixAdminAnalytics)
}

func (service *UserService) PostUser(userDto *dto.UserRegisterDTO) (*dto.UserResponseDTO, error) {
	if userDto.Weight < 0 {
		return nil, fmt.Errorf("tu peso no puede ser menor a 0")
	}

	if userDto.BirthDate.After(time.Now()) {
		return nil, fmt.Errorf("error en fecha de nacimiento")
	}

	userDto.Email = strings.ToLower(strings.TrimSpace(userDto.Email))
	userDto.UserName = strings.TrimSpace(userDto.UserName)

	verificacionEmail, err := service.UserRepository.ExistByEmail(userDto.Email)
	if err != nil {
		return nil, fmt.Errorf("no se pudo verificar email: %w", err)
	}
	if verificacionEmail {
		return nil, fmt.Errorf("dicho email ya existe")
	}

	verificacionUserName, err := service.UserRepository.ExistByUserName(userDto.UserName)
	if err != nil {
		return nil, fmt.Errorf("no se pudo verificar nombre de usuario: %w", err)
	}
	if verificacionUserName {
		return nil, fmt.Errorf("dicho nombre de usuario ya existe")
	}

	userDB := userDto.GetModelUserRegister()

	hashed, err := utils.HashPassword(userDB.Password)
	if err != nil {
		return nil, fmt.Errorf("error al hashear contraseña: %w", err)
	}
	userDB.Password = hashed

	result, err := service.UserRepository.PostUser(userDB)
	if err != nil {
		return nil, fmt.Errorf("error al insertar usuario: %w", err)
	}

	userDB.ID = result.InsertedID.(primitive.ObjectID)
	service.invalidateUserCaches(userDB.ID.Hex())
	return dto.NewUserResponseDTO(userDB), nil
}

func (services *UserService) GetUsers() ([]*dto.UserResponseDTO, error) {
	usersDB, err := services.UserRepository.GetUsers()
	if err != nil {
		return nil, fmt.Errorf("error al obtener usuarios: %w", err)
	}

	users := make([]*dto.UserResponseDTO, 0, len(usersDB))
	for _, userDB := range usersDB {
		users = append(users, dto.NewUserResponseDTO(userDB))
	}

	return users, nil
}

func (services *UserService) GetUserByID(id string) (*dto.UserResponseDTO, error) {
	userDB, err := services.UserRepository.GetUsersByID(id)
	if err != nil {
		return nil, fmt.Errorf("error al obtener usuario: %w", err)
	}
	return dto.NewUserResponseDTO(userDB), nil
}

func (s *UserService) PutUser(newData *dto.UserModifyDTO) (*dto.UserResponseDTO, error) {
	if newData == nil {
		return nil, fmt.Errorf("datos vacíos")
	}
	existingUser, err := s.UserRepository.GetUsersByID(newData.ID)
	if err != nil {
		return nil, fmt.Errorf("error al buscar usuario")
	}
	if existingUser.ID.IsZero() {
		return nil, fmt.Errorf("no existe ningun usuario con ese ID")
	}

	if IsProtectedDemoEmail(existingUser.Email) {
		if strings.TrimSpace(newData.Email) != "" && !strings.EqualFold(strings.TrimSpace(newData.Email), existingUser.Email) {
			return nil, fmt.Errorf("el email y rol de las cuentas demo están protegidos")
		}
		if strings.TrimSpace(newData.Role) != "" && strings.TrimSpace(newData.Role) != string(existingUser.Role) {
			return nil, fmt.Errorf("el email y rol de las cuentas demo están protegidos")
		}
		newData.Email = existingUser.Email
		newData.Role = string(existingUser.Role)
	}

	newData.UserName = strings.TrimSpace(newData.UserName)
	if newData.UserName == "" {
		newData.UserName = existingUser.UserName
	}

	if newData.UserName != strings.TrimSpace(existingUser.UserName) {
		exist, err := s.UserRepository.ExistByUserNameExceptID(newData.ID, newData.UserName)
		if err != nil {
			return nil, fmt.Errorf("no se pudo verificar nombre de usuario: %w", err)
		}
		if exist {
			return nil, fmt.Errorf("dicho nombre de usuario ya existe")
		}
	}

	if newData.Role == "" {
		newData.Role = string(existingUser.Role)
	}
	if newData.Experience == "" {
		newData.Experience = string(existingUser.Experience)
	}
	if newData.Objetive == "" {
		newData.Objetive = string(existingUser.Objetive)
	}
	if newData.WeeklyGoal <= 0 {
		newData.WeeklyGoal = existingUser.WeeklyGoal
	}

	userDB, err := dto.GetModelUserModify(newData)
	if err != nil {
		return nil, err
	}

	if _, err := s.UserRepository.PutUser(userDB); err != nil {
		return nil, fmt.Errorf("error al modificar usuario: %w", err)
	}

	// Si el peso cambió significativamente, lo registramos automáticamente en el historial corporal
	if newData.Weight > 0 && math.Abs(float64(newData.Weight-existingUser.Weight)) >= 0.05 {
		_, _ = s.UserRepository.AddWeightEntry(newData.ID, models.WeightEntry{
			Date:   time.Now(),
			Weight: newData.Weight,
			Note:   "Actualización de perfil",
		})
	}

	updated, err := s.UserRepository.GetUsersByID(newData.ID)
	if err != nil {
		s.invalidateUserCaches(newData.ID)
		return dto.NewUserResponseDTO(userDB), nil
	}
	s.invalidateUserCaches(newData.ID)
	return dto.NewUserResponseDTO(updated), nil
}

func (s *UserService) AddWeightEntry(id string, req *dto.WeightEntryRequestDTO) (*dto.UserResponseDTO, error) {
	if req == nil || req.Weight <= 0 {
		return nil, fmt.Errorf("el peso debe ser mayor a 0")
	}
	user, err := s.UserRepository.GetUsersByID(id)
	if err != nil || user.ID.IsZero() {
		return nil, fmt.Errorf("no existe ningun usuario con ese ID")
	}

	entry := models.WeightEntry{
		Date:   time.Now(),
		Weight: req.Weight,
		Note:   strings.TrimSpace(req.Note),
	}
	if _, err := s.UserRepository.AddWeightEntry(id, entry); err != nil {
		return nil, fmt.Errorf("error al registrar peso: %w", err)
	}

	updated, err := s.UserRepository.GetUsersByID(id)
	if err != nil {
		return nil, err
	}
	s.invalidateUserCaches(id)
	return dto.NewUserResponseDTO(updated), nil
}

func (s *UserService) PasswordModify(dto dto.PasswordChange, id string) (bool, error) {
	current := strings.TrimSpace(dto.CurrentPassword)
	newPassword := strings.TrimSpace(dto.NewPassword)
	confirm := strings.TrimSpace(dto.ConfirmPassword)

	userDB, err := s.UserRepository.GetUsersByID(id)
	if err != nil {
		return false, err
	}

	if userDB.ID.IsZero() {
		return false, fmt.Errorf("no se encontro ningun usuario con ese ID")
	}
	if IsProtectedDemoEmail(userDB.Email) {
		return false, fmt.Errorf("las cuentas demo tienen la contraseña protegida")
	}
	err = bcrypt.CompareHashAndPassword([]byte(userDB.Password), []byte(current))
	if err != nil {
		return false, fmt.Errorf("contraseña no coincide")
	}
	err = bcrypt.CompareHashAndPassword([]byte(userDB.Password), []byte(newPassword))
	if err == nil {
		return false, fmt.Errorf("la nueva contraseña no pued ser igual a la anterior")
	}
	if newPassword != confirm {
		return false, fmt.Errorf("la nueva contraseña y su confirmacion no se iguales")
	}

	hashed, err := utils.HashPassword(newPassword)
	if err != nil {
		return false, fmt.Errorf("error al hashear contraseña")
	}

	dto.NewPassword = hashed

	modified, err := s.UserRepository.UpdateNewPassword(dto, id)
	if err != nil {
		return false, err
	}

	if modified == 0 {
		return false, fmt.Errorf("no se realizaron cambios")
	}

	return true, nil
}
