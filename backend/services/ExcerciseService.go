package services

import (
	"AppFitness/dto"
	"AppFitness/models"
	"AppFitness/repositories"
	"AppFitness/utils"
	"fmt"
	"sort"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ExcerciseInterface interface {
	PostExcercise(excercise *dto.ExcerciseRegisterDTO) (*dto.ExcerciseResponseDTO, error)
	PutExcercise(newData *dto.ExcerciseModifyDTO) (*dto.ExcerciseModifyResponseDTO, error)
	DeleteExcercise(id string) (bool, error)
	GetExcercises() ([]*dto.ExcerciseResponseDTO, error)
	GetExcerciseByID(id string) (*dto.ExcerciseResponseDTO, error)
	GetByFilters(filterDTO dto.ExerciseFilterDTO) ([]*dto.ExcerciseResponseDTO, error)
	GetRecommendedForUser(userID string) ([]*dto.ExcerciseResponseDTO, error)
}

type ExcerciseService struct {
	ExcerciseRepository repositories.ExcerciseRepositoryInterface
	UserRepository      repositories.UserRepositoryInterface
	Cache               repositories.CacheProvider
}

func NewExcerciseService(excerciseRepository repositories.ExcerciseRepositoryInterface, userRepository ...repositories.UserRepositoryInterface) *ExcerciseService {
	var uRepo repositories.UserRepositoryInterface
	if len(userRepository) > 0 {
		uRepo = userRepository[0]
	}
	return &ExcerciseService{
		ExcerciseRepository: excerciseRepository,
		UserRepository:      uRepo,
	}
}

func (service *ExcerciseService) WithCache(cache repositories.CacheProvider) *ExcerciseService {
	service.Cache = cache
	return service
}

func (service *ExcerciseService) invalidateExerciseCaches() {
	if service.Cache == nil {
		return
	}
	service.Cache.Delete(repositories.CacheKeyExercisesAll, repositories.CacheKeyRoutineTemplates)
	service.Cache.DeleteByPrefix(repositories.CachePrefixAdminAnalytics)
}

func (service *ExcerciseService) PostExcercise(excerciseDto *dto.ExcerciseRegisterDTO) (*dto.ExcerciseResponseDTO, error) {
	if strings.TrimSpace(excerciseDto.Name) == "" {
		return nil, fmt.Errorf("el nombre del ejercicio no puede estar vacío")
	}
	if excerciseDto.DifficultLevel == "" {
		return nil, fmt.Errorf("el nivel de dificultad no puede estar vacío")
	}
	if excerciseDto.MainMuscleGroup == "" {
		return nil, fmt.Errorf("el grupo muscular no puede estar vacío")
	}
	if excerciseDto.Description == "" {
		return nil, fmt.Errorf("la descripción del ejercicio no puede estar vacía")
	}
	if excerciseDto.Category == "" {
		return nil, fmt.Errorf("la categoría del ejercicio no puede estar vacía")
	}

	nameExist, err := service.ExcerciseRepository.ExistByName(excerciseDto.Name)
	if err != nil {
		return nil, fmt.Errorf("no se pudo verificar el nombre del ejercicio en la base de datos: %w", err)
	}
	if nameExist {
		return nil, fmt.Errorf("ya existe un ejercicio con ese nombre")
	}

	idObjCreator, err := utils.GetObjectIDFromStringID(excerciseDto.CreatorUserID)
	if err != nil {
		return nil, fmt.Errorf("ID del creador con formato inválido: %w", err)
	}

	excerciseModel := dto.GetModelExcerciseRegister(excerciseDto)
	excerciseModel.CreatorUserID = idObjCreator
	result, err := service.ExcerciseRepository.PostExcercise(*excerciseModel)
	if err != nil {
		return nil, err
	}

	excerciseModel.ID = result.InsertedID.(primitive.ObjectID)
	service.invalidateExerciseCaches()
	return dto.NewExcerciseResponseDTO(*excerciseModel), nil
}

func (service *ExcerciseService) PutExcercise(newData *dto.ExcerciseModifyDTO) (*dto.ExcerciseModifyResponseDTO, error) {
	if strings.TrimSpace(newData.Name) == "" {
		return nil, fmt.Errorf("datos vacios")
	}
	ObjetiveID, err := utils.GetObjectIDFromStringID(newData.ID)
	if err != nil {
		return nil, fmt.Errorf("formato de ID de ejercicio invalido: %w", err)
	}
	if ObjetiveID.IsZero() {
		return nil, fmt.Errorf("el id del ejercicio no puede estar vacío")
	}

	_, err = service.ExcerciseRepository.GetExcerciseByID(newData.ID)
	if err != nil {
		return nil, err
	}

	excerciseModel := dto.GetModelExcerciseModify(newData)
	excerciseModel.ID = ObjetiveID
	excerciseModel.EditionDate = time.Now()

	result, err := service.ExcerciseRepository.PutExcercise(*excerciseModel)
	if err != nil {
		return nil, err
	}
	if result.ModifiedCount == 0 {
		return nil, fmt.Errorf("no se modificó ningún ejercicio")
	}

	excerciseModify, err := service.ExcerciseRepository.GetExcerciseByID(newData.ID)
	if err != nil {
		return nil, fmt.Errorf("error al obtener el ejercicio modificado: %w", err)
	}

	service.invalidateExerciseCaches()
	return dto.NewExcerciseModifyResponseDTO(excerciseModify), nil
}

func (service *ExcerciseService) GetExcercises() ([]*dto.ExcerciseResponseDTO, error) {
	if service.Cache != nil {
		var cached []*dto.ExcerciseResponseDTO
		if service.Cache.GetJSON(repositories.CacheKeyExercisesAll, &cached) && cached != nil {
			return cached, nil
		}
	}

	excercisesDB, err := service.ExcerciseRepository.GetExcercises()
	if err != nil {
		return nil, fmt.Errorf("error al obtener ejercicios: %w", err)
	}

	excercises := make([]*dto.ExcerciseResponseDTO, 0, len(excercisesDB))
	for _, excerciseDB := range excercisesDB {
		excercises = append(excercises, dto.NewExcerciseResponseDTO(excerciseDB))
	}

	if service.Cache != nil {
		service.Cache.SetJSON(repositories.CacheKeyExercisesAll, excercises, repositories.CacheTTLCatalog)
	}
	return excercises, nil
}

func (service *ExcerciseService) GetExcerciseByID(id string) (*dto.ExcerciseResponseDTO, error) {
	exDB, err := service.ExcerciseRepository.GetExcerciseByID(id)
	if err != nil {
		return nil, fmt.Errorf("error al obtener ejercicio: %w", err)
	}
	return dto.NewExcerciseResponseDTO(exDB), nil
}

func (service *ExcerciseService) GetByFilters(filterDTO dto.ExerciseFilterDTO) ([]*dto.ExcerciseResponseDTO, error) {
	if filterDTO.Name == "" && filterDTO.Category == "" && filterDTO.MuscleGroup == "" && filterDTO.Difficulty == "" {
		return service.GetExcercises()
	}

	excercisesDB, err := service.ExcerciseRepository.GetByFilters(filterDTO)
	if err != nil {
		return nil, fmt.Errorf("error al obtener ejercicios aplicando filtros")
	}

	excercises := make([]*dto.ExcerciseResponseDTO, 0, len(excercisesDB))
	for _, excerciseDB := range excercisesDB {
		excercises = append(excercises, dto.NewExcerciseResponseDTO(*excerciseDB))
	}
	return excercises, nil
}

func (service *ExcerciseService) GetRecommendedForUser(userID string) ([]*dto.ExcerciseResponseDTO, error) {
	baseCatalog, err := service.GetExcercises()
	if err != nil {
		return nil, err
	}

	exp := models.Beginner
	obj := models.Maintain
	if service.UserRepository != nil && userID != "" {
		if u, err := service.UserRepository.GetUsersByID(userID); err == nil && !u.ID.IsZero() {
			if u.Experience != "" {
				exp = u.Experience
			}
			if u.Objetive != "" {
				obj = u.Objetive
			}
		}
	}

	normalizeDiff := func(d string) string {
		dl := strings.ToLower(strings.TrimSpace(d))
		switch {
		case strings.Contains(dl, "beg") || strings.Contains(dl, "prin") || strings.Contains(dl, "baja") || strings.Contains(dl, "fácil") || strings.Contains(dl, "facil"):
			return "beginner"
		case strings.Contains(dl, "adv") || strings.Contains(dl, "avan") || strings.Contains(dl, "alta") || strings.Contains(dl, "dif"):
			return "advanced"
		default:
			return "intermediate"
		}
	}

	var list []*dto.ExcerciseResponseDTO
	for _, baseEx := range baseCatalog {
		if baseEx == nil {
			continue
		}
		exCopy := *baseEx
		score := 50
		var reasons []string
		normDiff := normalizeDiff(exCopy.DifficultLevel)
		cat := models.CategoryLevel(exCopy.Category)

		if normDiff == string(exp) {
			score += 30
			switch exp {
			case models.Beginner:
				reasons = append(reasons, "Nivel ideal Principiante")
			case models.Intermediate:
				reasons = append(reasons, "Acorde a nivel Intermedio")
			case models.Advanced:
				reasons = append(reasons, "Desafío Avanzado")
			}
		} else if exp == models.Intermediate && normDiff == "beginner" {
			score += 10
		} else if exp == models.Advanced && normDiff == "intermediate" {
			score += 15
		} else if exp == models.Beginner && normDiff == "advanced" {
			score -= 25
		}

		switch obj {
		case models.LoseWeight:
			if cat == models.Cardio {
				score += 25
				reasons = append(reasons, "Potencia gasto calórico")
			} else if cat == models.Strength {
				score += 15
				reasons = append(reasons, "Preserva masa muscular")
			}
		case models.GainWeight:
			if cat == models.Strength {
				score += 25
				reasons = append(reasons, "Clave para hipertrofia")
			}
		case models.Maintain:
			score += 15
			if cat == models.Flexibility || cat == models.Balance {
				score += 10
				reasons = append(reasons, "Salud articular y equilibrio")
			}
		}

		exCopy.MatchScore = score
		if len(reasons) > 0 {
			exCopy.RecommendationReason = strings.Join(reasons, " · ")
		} else {
			exCopy.RecommendationReason = "Recomendado para tu perfil"
		}
		list = append(list, &exCopy)
	}

	sort.Slice(list, func(i, j int) bool {
		if list[i].MatchScore == list[j].MatchScore {
			return list[i].Name < list[j].Name
		}
		return list[i].MatchScore > list[j].MatchScore
	})

	if len(list) > 8 {
		list = list[:8]
	}
	return list, nil
}

func (service *ExcerciseService) DeleteExcercise(id string) (bool, error) {
	result, err := service.ExcerciseRepository.GetExcerciseByID(id)
	if err != nil {
		return false, fmt.Errorf("error al obtener el ejercicio a eliminar: %w", err)
	}
	if result.ID.IsZero() {
		return false, fmt.Errorf("no existe un ejercicio con el id proporcionado")
	}
	if IsProtectedSeedExercise(result.Name) {
		return false, fmt.Errorf("los ejercicios base de la demo están protegidos contra eliminación")
	}

	deleteResult, err := service.ExcerciseRepository.DeleteExcercise(id)
	if err != nil {
		return false, err
	}
	if deleteResult.DeletedCount == 0 {
		return false, fmt.Errorf("no se eliminó ningún ejercicio")
	}
	service.invalidateExerciseCaches()
	return true, nil
}
