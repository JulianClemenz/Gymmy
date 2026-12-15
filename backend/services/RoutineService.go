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

type RoutineInterface interface {
	PostRoutine(routineDTO *dto.RoutineRegisterDTO) (*dto.RoutineResponseDTO, error)
	GetRoutines(userID ...string) ([]*dto.RoutineResponseDTO, error)
	GetTemplates(userID string) ([]*dto.RoutineResponseDTO, error)
	CloneTemplate(templateID string, userID string, customName string) (*dto.RoutineResponseDTO, error)
	GetRoutineByID(id string) (*dto.RoutineResponseDTO, error)
	PutRoutine(modify dto.RoutineModifyDTO) (*dto.RoutineResponseDTO, error)
	AddExcerciseToRoutine(routineID string, exercise *dto.ExcerciseInRoutineDTO, idEditor string) (*dto.RoutineResponseDTO, error)
	RemoveExcerciseFromRoutine(idEditor string, remove dto.RoutineRemoveDTO) (*dto.RoutineResponseDTO, error)
	UpdateExerciseInRoutine(idEditor string, exerciseMod *dto.ExcerciseInRoutineModifyDTO) (*dto.RoutineResponseDTO, error)
	DeleteRoutine(id string, idEditor string, isAdmin ...bool) (bool, error)
}

type RoutineService struct {
	RoutineRepository   repositories.RoutineRepositoryInterface
	ExcerciseRepository repositories.ExcerciseRepositoryInterface
	UserRepository      repositories.UserRepositoryInterface
	Cache               repositories.CacheProvider
}

func NewRoutineService(
	routineRepository repositories.RoutineRepositoryInterface,
	excerciseRepository repositories.ExcerciseRepositoryInterface,
	userRepository ...repositories.UserRepositoryInterface,
) *RoutineService {
	var uRepo repositories.UserRepositoryInterface
	if len(userRepository) > 0 {
		uRepo = userRepository[0]
	}
	return &RoutineService{
		RoutineRepository:   routineRepository,
		ExcerciseRepository: excerciseRepository,
		UserRepository:      uRepo,
	}
}

func (service *RoutineService) WithCache(cache repositories.CacheProvider) *RoutineService {
	service.Cache = cache
	return service
}

func (service *RoutineService) invalidateRoutineCaches(isTemplate bool, userID string) {
	if service.Cache == nil {
		return
	}
	if isTemplate {
		service.Cache.Delete(repositories.CacheKeyRoutineTemplates)
	}
	if strings.TrimSpace(userID) != "" {
		service.Cache.DeleteByPrefix(repositories.UserAnalyticsPrefix(userID))
	}
	service.Cache.DeleteByPrefix(repositories.CachePrefixAdminAnalytics)
}

func (service *RoutineService) enrichRoutineDTO(rDto *dto.RoutineResponseDTO, exCache map[string]models.Excercise) *dto.RoutineResponseDTO {
	if rDto == nil || service.ExcerciseRepository == nil {
		return rDto
	}
	for i := range rDto.ExcerciseList {
		exID := rDto.ExcerciseList[i].ExcerciseID
		var ex models.Excercise
		var ok bool
		if exCache != nil {
			ex, ok = exCache[exID]
		}
		if !ok {
			if fetched, err := service.ExcerciseRepository.GetExcerciseByID(exID); err == nil && !fetched.ID.IsZero() {
				ex = fetched
				if exCache != nil {
					exCache[exID] = fetched
				}
				ok = true
			}
		}
		if ok {
			rDto.ExcerciseList[i].ExerciseName = ex.Name
			rDto.ExcerciseList[i].MainMuscleGroup = ex.MainMuscleGroup
			rDto.ExcerciseList[i].Category = string(ex.Category)
			rDto.ExcerciseList[i].DifficultLevel = ex.DifficultLevel
			rDto.ExcerciseList[i].Example = ex.Example
		}
	}
	return rDto
}

func (service *RoutineService) buildExCache() map[string]models.Excercise {
	cache := make(map[string]models.Excercise)
	if service.ExcerciseRepository == nil {
		return cache
	}
	if all, err := service.ExcerciseRepository.GetExcercises(); err == nil {
		for _, e := range all {
			cache[e.ID.Hex()] = e
		}
	}
	return cache
}

func (service *RoutineService) PostRoutine(routineDTO *dto.RoutineRegisterDTO) (*dto.RoutineResponseDTO, error) {
	routineDTO.Name = strings.TrimSpace(routineDTO.Name)
	if routineDTO.Name == "" {
		return nil, fmt.Errorf("el nombre de la rutina no puede estar vacío")
	}
	if routineDTO.CreatorUserID == "" {
		return nil, fmt.Errorf("el ID del usuario creador no puede estar vacío")
	}

	creatorOID, err := utils.GetObjectIDFromStringID(routineDTO.CreatorUserID)
	if err != nil {
		return nil, fmt.Errorf("ID de creador con formato inválido: %w", err)
	}

	verificacion, err := service.RoutineRepository.ExistByRoutineNameForUser(routineDTO.Name, creatorOID, routineDTO.IsTemplate)
	if err != nil {
		return nil, fmt.Errorf("no se pudo verificar si existe una rutina con el mismo nombre: %w", err)
	}
	if verificacion {
		return nil, fmt.Errorf("dicho nombre de rutina ya existe")
	}

	model, err := dto.GetModelRoutineRegisterDTO(routineDTO)
	if err != nil {
		return nil, err
	}
	result, err := service.RoutineRepository.PostRoutine(*model)
	if err != nil {
		return nil, fmt.Errorf("error al crear la rutina en RoutineService.PostRoutine(): %v", err)
	}

	oid, ok := result.InsertedID.(primitive.ObjectID)
	if !ok {
		return nil, fmt.Errorf("no se pudo obtener el ObjectID insertado")
	}
	idStr := utils.GetStringIDFromObjectID(oid)

	routineModel, err := service.RoutineRepository.GetRoutineByID(idStr)
	if err != nil {
		return nil, fmt.Errorf("error al obtener la rutina creada en RoutineService.PostRoutine(): %v", err)
	}

	resp := dto.NewRoutineResponseDTO(*routineModel)
	service.invalidateRoutineCaches(routineModel.IsTemplate, routineDTO.CreatorUserID)
	return service.enrichRoutineDTO(resp, service.buildExCache()), nil
}

func (service *RoutineService) GetRoutines(userID ...string) ([]*dto.RoutineResponseDTO, error) {
	var routinesDB []*models.Routine
	var err error
	if len(userID) > 0 && strings.TrimSpace(userID[0]) != "" {
		routinesDB, err = service.RoutineRepository.GetRoutinesByUserID(userID[0])
	} else {
		routinesDB, err = service.RoutineRepository.GetRoutines()
	}
	if err != nil {
		return nil, fmt.Errorf("error al obtener rutinas: %v", err)
	}

	cache := service.buildExCache()
	routines := make([]*dto.RoutineResponseDTO, 0, len(routinesDB))
	for _, routineDB := range routinesDB {
		if routineDB == nil {
			continue
		}
		routine := dto.NewRoutineResponseDTO(*routineDB)
		routines = append(routines, service.enrichRoutineDTO(routine, cache))
	}

	// Ordenar más recientes primero
	sort.Slice(routines, func(i, j int) bool {
		return routines[i].CreationDate.After(routines[j].CreationDate)
	})

	return routines, nil
}

func (service *RoutineService) GetTemplates(userID string) ([]*dto.RoutineResponseDTO, error) {
	// 1. Intentar leer plantillas base enriquecidas desde caché Redis (Cache-Aside)
	var baseTemplates []dto.RoutineResponseDTO
	cacheHit := false
	if service.Cache != nil {
		cacheHit = service.Cache.GetJSON(repositories.CacheKeyRoutineTemplates, &baseTemplates) && baseTemplates != nil
	}

	if !cacheHit {
		templatesDB, err := service.RoutineRepository.GetTemplateRoutines()
		if err != nil {
			return nil, fmt.Errorf("error al obtener plantillas: %v", err)
		}
		exCache := service.buildExCache()
		baseTemplates = make([]dto.RoutineResponseDTO, 0, len(templatesDB))
		for _, t := range templatesDB {
			if t == nil {
				continue
			}
			enriched := service.enrichRoutineDTO(dto.NewRoutineResponseDTO(*t), exCache)
			baseTemplates = append(baseTemplates, *enriched)
		}
		if service.Cache != nil {
			service.Cache.SetJSON(repositories.CacheKeyRoutineTemplates, baseTemplates, repositories.CacheTTLCatalog)
		}
	}

	// 2. Personalizar badges de recomendación por usuario en memoria sin tocar MongoDB de rutinas/ejercicios
	var uExp string
	var uObj string
	if service.UserRepository != nil && userID != "" {
		if u, err := service.UserRepository.GetUsersByID(userID); err == nil && !u.ID.IsZero() {
			uExp = string(u.Experience)
			uObj = string(u.Objetive)
		}
	}

	result := make([]*dto.RoutineResponseDTO, 0, len(baseTemplates))
	for i := range baseTemplates {
		itemCopy := baseTemplates[i]
		// Clonar slice de ejercicios para no mutar memoria compartida
		if len(baseTemplates[i].ExcerciseList) > 0 {
			exSlice := make([]dto.ExcerciseInRoutineDTO, len(baseTemplates[i].ExcerciseList))
			copy(exSlice, baseTemplates[i].ExcerciseList)
			itemCopy.ExcerciseList = exSlice
		}

		var reasons []string
		if uExp != "" && itemCopy.TargetExperience == uExp {
			reasons = append(reasons, "Acorde a tu experiencia")
		}
		if uObj != "" && itemCopy.TargetObjetive == uObj {
			reasons = append(reasons, "Alineada a tu objetivo")
		}
		if len(reasons) > 0 {
			itemCopy.IsRecommended = true
			itemCopy.RecommendationReason = strings.Join(reasons, " · ")
		}
		result = append(result, &itemCopy)
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].IsRecommended != result[j].IsRecommended {
			return result[i].IsRecommended
		}
		return result[i].Name < result[j].Name
	})

	return result, nil
}

func (service *RoutineService) CloneTemplate(templateID string, userID string, customName string) (*dto.RoutineResponseDTO, error) {
	tpl, err := service.RoutineRepository.GetRoutineByID(templateID)
	if err != nil || tpl == nil || tpl.ID.IsZero() {
		return nil, fmt.Errorf("no existe ninguna plantilla con ese ID")
	}

	userOID, err := utils.GetObjectIDFromStringID(userID)
	if err != nil {
		return nil, fmt.Errorf("ID de usuario inválido: %w", err)
	}

	targetName := strings.TrimSpace(customName)
	if targetName == "" {
		targetName = tpl.Name
	}

	// Si ya tiene una rutina con ese nombre, agregar sufijo numérico amigable
	baseName := targetName
	suffix := 2
	for {
		exists, _ := service.RoutineRepository.ExistByRoutineNameForUser(targetName, userOID, false)
		if !exists {
			break
		}
		targetName = fmt.Sprintf("%s (%d)", baseName, suffix)
		suffix++
		if suffix > 20 {
			break
		}
	}

	now := time.Now()
	tplOID := tpl.ID
	cloned := models.Routine{
		ID:            primitive.NewObjectID(),
		Name:          targetName,
		Description:   tpl.Description,
		CreatorUserID: userOID,
		IsTemplate:    false,
		ClonedFromID:  &tplOID,
		ExcerciseList: tpl.ExcerciseList,
		CreationDate:  now,
		EditionDate:   now,
	}

	res, err := service.RoutineRepository.PostRoutine(cloned)
	if err != nil {
		return nil, fmt.Errorf("error al clonar plantilla: %w", err)
	}
	oid := res.InsertedID.(primitive.ObjectID)
	created, err := service.RoutineRepository.GetRoutineByID(oid.Hex())
	if err != nil {
		return nil, err
	}
	service.invalidateRoutineCaches(false, userID)
	return service.enrichRoutineDTO(dto.NewRoutineResponseDTO(*created), service.buildExCache()), nil
}

func (service *RoutineService) GetRoutineByID(id string) (*dto.RoutineResponseDTO, error) {
	routineDB, err := service.RoutineRepository.GetRoutineByID(id)
	if err != nil {
		return nil, fmt.Errorf("error al obtener la rutina por ID en RoutineService.GetRoutineByID(): %v", err)
	}
	if routineDB == nil || routineDB.ID.IsZero() {
		return nil, fmt.Errorf("no existe ninguna rutina con el ID proporcionado")
	}
	return service.enrichRoutineDTO(dto.NewRoutineResponseDTO(*routineDB), service.buildExCache()), nil
}

func (service *RoutineService) PutRoutine(modify dto.RoutineModifyDTO) (*dto.RoutineResponseDTO, error) {
	routineDB, err := service.RoutineRepository.GetRoutineByID(modify.IDRoutine)
	if err != nil {
		return nil, fmt.Errorf("error al obtener la rutina a modificar en RoutineService.PutRoutine(): %v", err)
	}
	if routineDB == nil || routineDB.ID.IsZero() {
		return nil, fmt.Errorf("no existe ninguna rutina con ese ID")
	}

	if modify.EditorID != "" && !modify.IsAdmin {
		if utils.GetStringIDFromObjectID(routineDB.CreatorUserID) != modify.EditorID {
			return nil, fmt.Errorf("Al no ser el creador de esta rutina no se brinda permisos para dicha accion")
		}
	}

	newName := strings.TrimSpace(modify.Name)
	if newName == "" {
		return nil, fmt.Errorf("el nombre de la rutina no puede estar vacío")
	}

	routineDB.Name = newName
	if modify.Description != "" || modify.ReplaceExercises {
		routineDB.Description = strings.TrimSpace(modify.Description)
	}
	if modify.TargetExperience != "" {
		routineDB.TargetExperience = models.ExperienceLevel(modify.TargetExperience)
	}
	if modify.TargetObjetive != "" {
		routineDB.TargetObjetive = models.ObjetiveLevel(modify.TargetObjetive)
	}
	if modify.ReplaceExercises {
		now := time.Now()
		var list []models.ExcerciseInRoutine
		for _, ex := range modify.Exercises {
			mEx, err := dto.GetModelExerciseInRoutineDTO(&ex)
			if err != nil {
				return nil, err
			}
			mEx.CreationDate = now
			list = append(list, mEx)
		}
		routineDB.ExcerciseList = list
	}
	routineDB.EditionDate = time.Now()

	_, err = service.RoutineRepository.PutRoutine(*routineDB)
	if err != nil {
		return nil, fmt.Errorf("error al modificar la rutina en RoutineService.PutRoutine(): %v", err)
	}

	updatedRoutineDB, err := service.RoutineRepository.GetRoutineByID(modify.IDRoutine)
	if err != nil {
		return nil, fmt.Errorf("error al obtener la rutina modificada en RoutineService.PutRoutine(): %v", err)
	}
	service.invalidateRoutineCaches(updatedRoutineDB.IsTemplate, updatedRoutineDB.CreatorUserID.Hex())
	return service.enrichRoutineDTO(dto.NewRoutineResponseDTO(*updatedRoutineDB), service.buildExCache()), nil
}

func (service *RoutineService) AddExcerciseToRoutine(routineID string, exercise *dto.ExcerciseInRoutineDTO, idEditor string) (*dto.RoutineResponseDTO, error) {
	routineDB, err := service.RoutineRepository.GetRoutineByID(routineID)
	if err != nil {
		return nil, err
	}
	if routineDB.ID.IsZero() {
		return nil, fmt.Errorf("no existe ninguna rutina con ese ID")
	}
	idCreator := utils.GetStringIDFromObjectID(routineDB.CreatorUserID)
	if idCreator != idEditor && !routineDB.IsTemplate {
		return nil, fmt.Errorf("Al no ser el creador de esta rutina no se brinda permisos para dicha accion")
	}

	exerciseDB, err := service.ExcerciseRepository.GetExcerciseByID(exercise.ExcerciseID)
	if err != nil {
		return nil, err
	}
	if exerciseDB.ID.IsZero() {
		return nil, fmt.Errorf("no existe ningún ejercicio con ese ID")
	}

	exerciseModel, err := dto.GetModelExerciseInRoutineDTO(exercise)
	if err != nil {
		return nil, err
	}
	exerciseModel.CreationDate = time.Now()

	result, err := service.RoutineRepository.AddExerciseRutine(exerciseModel, routineDB.ID)
	if err != nil {
		return nil, fmt.Errorf("error al agregar el ejercicio a la rutina: %w", err)
	}
	if result.ModifiedCount == 0 {
		return nil, fmt.Errorf("no se agregó ningún ejercicio a la rutina")
	}

	updatedRoutineDB, err := service.RoutineRepository.GetRoutineByID(routineID)
	if err != nil {
		return nil, fmt.Errorf("error al obtener la rutina modificada en RoutineService.AddExcerciseToRoutine(): %v", err)
	}
	service.invalidateRoutineCaches(updatedRoutineDB.IsTemplate, updatedRoutineDB.CreatorUserID.Hex())
	return service.enrichRoutineDTO(dto.NewRoutineResponseDTO(*updatedRoutineDB), service.buildExCache()), nil
}

func (service *RoutineService) RemoveExcerciseFromRoutine(idEditor string, remove dto.RoutineRemoveDTO) (*dto.RoutineResponseDTO, error) {
	routineDB, err := service.RoutineRepository.GetRoutineByID(remove.IDRoutine)
	if err != nil {
		return nil, fmt.Errorf("error al obtener la rutina a modificar: %w", err)
	}
	if routineDB.ID.IsZero() {
		return nil, fmt.Errorf("no existe ninguna rutina con ese ID")
	}
	idCreator := utils.GetStringIDFromObjectID(routineDB.CreatorUserID)
	if idCreator != idEditor && !routineDB.IsTemplate {
		return nil, fmt.Errorf("Al no ser el creador de esta rutina no se brinda permisos para dicha accion")
	}
	routineObjectID, err := utils.GetObjectIDFromStringID(remove.IDRoutine)
	if err != nil {
		return nil, fmt.Errorf("ID de rutina con formato inválido: %w", err)
	}

	exerciseDB, err := service.ExcerciseRepository.GetExcerciseByID(remove.IDExercise)
	if err != nil {
		return nil, err
	}
	if exerciseDB.ID.IsZero() {
		return nil, fmt.Errorf("no existe ningún ejercicio con ese ID")
	}
	exerciseObjectID, err := utils.GetObjectIDFromStringID(remove.IDExercise)
	if err != nil {
		return nil, fmt.Errorf("ID de ejercicio con formato inválido: %w", err)
	}

	result, err := service.RoutineRepository.DeleteExerciseToRutine(routineObjectID, exerciseObjectID)
	if err != nil {
		return nil, fmt.Errorf("error al eliminar el ejercicio de la rutina: %w", err)
	}
	if result.ModifiedCount == 0 {
		return nil, fmt.Errorf("no se eliminó ningún ejercicio de la rutina")
	}

	updatedRoutineDB, err := service.RoutineRepository.GetRoutineByID(remove.IDRoutine)
	if err != nil {
		return nil, fmt.Errorf("error al obtener la rutina modificada: %v", err)
	}
	service.invalidateRoutineCaches(updatedRoutineDB.IsTemplate, updatedRoutineDB.CreatorUserID.Hex())
	return service.enrichRoutineDTO(dto.NewRoutineResponseDTO(*updatedRoutineDB), service.buildExCache()), nil
}

func (service *RoutineService) UpdateExerciseInRoutine(idEditor string, exerciseMod *dto.ExcerciseInRoutineModifyDTO) (*dto.RoutineResponseDTO, error) {
	routineDB, err := service.RoutineRepository.GetRoutineByID(exerciseMod.RoutineID)
	if err != nil {
		return nil, fmt.Errorf("error al obtener la rutina a modificar: %w", err)
	}
	if routineDB.ID.IsZero() {
		return nil, fmt.Errorf("no existe ninguna rutina con ese ID")
	}
	idCreator := utils.GetStringIDFromObjectID(routineDB.CreatorUserID)
	if idCreator != idEditor && !routineDB.IsTemplate {
		return nil, fmt.Errorf("Al no ser el creador de esta rutina no se brinda permisos para dicha accion")
	}
	routineObjectID, err := utils.GetObjectIDFromStringID(exerciseMod.RoutineID)
	if err != nil {
		return nil, fmt.Errorf("ID de rutina con formato inválido: %w", err)
	}

	exerciseDB, err := service.ExcerciseRepository.GetExcerciseByID(exerciseMod.ExcerciseID)
	if err != nil {
		return nil, fmt.Errorf("error al obtener el ejercicio a modificar: %w", err)
	}
	if exerciseDB.ID.IsZero() {
		return nil, fmt.Errorf("no existe ningún ejercicio con ese ID")
	}
	exerciseObjectID, err := utils.GetObjectIDFromStringID(exerciseMod.ExcerciseID)
	if err != nil {
		return nil, fmt.Errorf("ID de ejercicio con formato inválido: %w", err)
	}

	exerciseModel := dto.GetModelFromExerciseInRoutineModifyDTO(exerciseMod)
	_, err = service.RoutineRepository.UpdateExerciseInRoutine(routineObjectID, exerciseObjectID, exerciseModel)
	if err != nil {
		return nil, fmt.Errorf("error al modificar el ejercicio de la rutina: %w", err)
	}

	updatedRoutineDB, err := service.RoutineRepository.GetRoutineByID(exerciseMod.RoutineID)
	if err != nil {
		return nil, fmt.Errorf("error al obtener la rutina modificada: %v", err)
	}
	service.invalidateRoutineCaches(updatedRoutineDB.IsTemplate, updatedRoutineDB.CreatorUserID.Hex())
	return service.enrichRoutineDTO(dto.NewRoutineResponseDTO(*updatedRoutineDB), service.buildExCache()), nil
}

func (service *RoutineService) DeleteRoutine(id string, idEditor string, isAdmin ...bool) (bool, error) {
	exist, err := service.RoutineRepository.GetRoutineByID(id)
	if err != nil {
		return false, fmt.Errorf("error al verificar la existencia de la rutina en RoutineService.DeleteRoutine(): %v", err)
	}
	if exist.ID.IsZero() {
		return false, fmt.Errorf("no existe ninguna rutina con ese ID")
	}
	if exist.IsTemplate && IsProtectedSeedTemplate(exist.Name) {
		return false, fmt.Errorf("las plantillas oficiales de la demo están protegidas contra eliminación")
	}
	if !exist.IsTemplate && service.UserRepository != nil {
		if owner, uErr := service.UserRepository.GetUsersByID(exist.CreatorUserID.Hex()); uErr == nil && IsProtectedDemoEmail(owner.Email) {
			if !exist.CreationDate.IsZero() && time.Since(exist.CreationDate) > 24*time.Hour {
				return false, fmt.Errorf("las rutinas base de la cuenta demo están protegidas contra eliminación")
			}
		}
	}
	adminBypass := len(isAdmin) > 0 && isAdmin[0]
	idCreator := utils.GetStringIDFromObjectID(exist.CreatorUserID)

	if !adminBypass && idCreator != idEditor {
		return false, fmt.Errorf("Al no ser el creador de esta rutina no se brinda permisos para dicha accion")
	}

	result, err := service.RoutineRepository.DeleteRoutine(id)
	if err != nil {
		return false, fmt.Errorf("error al eliminar la rutina en RoutineService.DeleteRoutine(): %v", err)
	}
	if result.DeletedCount == 0 {
		return false, fmt.Errorf("no se eliminó ninguna rutina")
	}
	service.invalidateRoutineCaches(exist.IsTemplate, idCreator)
	return true, nil
}
