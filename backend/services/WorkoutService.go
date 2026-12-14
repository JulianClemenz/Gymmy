package services

import (
	"AppFitness/dto"
	"AppFitness/models"
	"AppFitness/repositories"
	"AppFitness/utils"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type WorkoutInterface interface {
	PostWorkout(*dto.WorkoutRegisterDTO) (*dto.WorkoutResponseDTO, error)
	GetWorkouts(idUser string) ([]*dto.WorkoutResponseDTO, error)
	GetWorkoutByID(workoutID string, userID string) (*dto.WorkoutResponseDTO, error)
	DeleteWorkout(dto.WorkoutDeleteDTO) error
	GetWorkoutStats(userID string) (*dto.WorkoutStatsDTO, error)
	GetWorkoutPrefill(routineID string, userID string) (*dto.WorkoutPrefillDTO, error)
	GetAdvancedAnalytics(userID string, rangeKey string) (*dto.UserAdvancedAnalyticsDTO, error)
}

type WorkoutService struct {
	WorkoutRepository   repositories.WorkoutRepositoryInterface
	RoutineRepository   repositories.RoutineRepositoryInterface
	UserRepository      repositories.UserRepositoryInterface
	ExcerciseRepository repositories.ExcerciseRepositoryInterface
}

func NewWorkoutService(
	workoutRepository repositories.WorkoutRepositoryInterface,
	routineRepository repositories.RoutineRepositoryInterface,
	userRepository repositories.UserRepositoryInterface,
	excerciseRepository repositories.ExcerciseRepositoryInterface,
) *WorkoutService {
	return &WorkoutService{
		WorkoutRepository:   workoutRepository,
		RoutineRepository:   routineRepository,
		UserRepository:      userRepository,
		ExcerciseRepository: excerciseRepository,
	}
}

func (ws WorkoutService) buildExerciseMap() map[string]models.Excercise {
	m := make(map[string]models.Excercise)
	if ws.ExcerciseRepository == nil {
		return m
	}
	if all, err := ws.ExcerciseRepository.GetExcercises(); err == nil {
		for _, e := range all {
			m[e.ID.Hex()] = e
		}
	}
	return m
}

func (ws WorkoutService) PostWorkout(workoutDTO *dto.WorkoutRegisterDTO) (*dto.WorkoutResponseDTO, error) {
	result, err := ws.RoutineRepository.GetRoutineByID(workoutDTO.RoutineID)
	if err != nil {
		return nil, fmt.Errorf("rutina no encontrada: %w", err)
	}
	if result == nil || result.ID.IsZero() {
		return nil, fmt.Errorf("rutina no encontrada")
	}

	if len(result.ExcerciseList) > 0 && len(workoutDTO.Exercises) == 0 {
		return nil, fmt.Errorf("debes ingresar los pesos utilizados en los ejercicios de la rutina")
	}

	workoutModel, err := dto.GetModelWorkoutRegisterDTO(workoutDTO)
	if err != nil {
		return nil, err
	}

	exMap := ws.buildExerciseMap()
	for i := range workoutModel.Exercises {
		if exDB, ok := exMap[workoutModel.Exercises[i].ExcerciseID.Hex()]; ok {
			workoutModel.Exercises[i].ExcerciseName = exDB.Name
		}
	}

	workoutModel.Date = time.Now()
	workoutModel.RoutineName = result.Name
	workoutModel.TotalVolume = dto.ComputeWorkoutVolume(workoutModel.Exercises)

	insertResult, err := ws.WorkoutRepository.PostWorkout(workoutModel)
	if err != nil {
		return nil, fmt.Errorf("error al crear el workout: %w", err)
	}
	if insertResult.InsertedID == nil {
		return nil, fmt.Errorf("no se pudo crear el workout")
	}

	insertedID := insertResult.InsertedID.(primitive.ObjectID)
	createdWorkout, err := ws.WorkoutRepository.GetWorkoutByID(insertedID.Hex())
	if err != nil {
		return nil, fmt.Errorf("error al obtener el workout creado: %w", err)
	}
	if createdWorkout.ID.IsZero() {
		return nil, fmt.Errorf("workout creado no encontrado")
	}

	resp := dto.NewWorkoutResponseDTO(createdWorkout)
	for i := range resp.Exercises {
		if exDB, ok := exMap[resp.Exercises[i].ExcerciseID]; ok {
			resp.Exercises[i].MuscleGroup = exDB.MainMuscleGroup
			resp.Exercises[i].Category = string(exDB.Category)
		}
	}
	return resp, nil
}

func (ws WorkoutService) GetWorkouts(idUser string) ([]*dto.WorkoutResponseDTO, error) {
	user, err := ws.UserRepository.GetUsersByID(idUser)
	if err != nil || user.ID.IsZero() {
		return nil, fmt.Errorf("usuario no encontrado")
	}

	workoutsModel, err := ws.WorkoutRepository.GetWorkoutsByUserID(idUser)
	if err != nil {
		return nil, fmt.Errorf("error al obtener workouts: %w", err)
	}

	sort.Slice(workoutsModel, func(i, j int) bool {
		return workoutsModel[i].Date.After(workoutsModel[j].Date)
	})

	exMap := ws.buildExerciseMap()
	workoutsDTO := make([]*dto.WorkoutResponseDTO, 0, len(workoutsModel))
	for _, workout := range workoutsModel {
		wDTO := dto.NewWorkoutResponseDTO(workout)
		for i := range wDTO.Exercises {
			if exDB, ok := exMap[wDTO.Exercises[i].ExcerciseID]; ok {
				if wDTO.Exercises[i].ExcerciseName == "" {
					wDTO.Exercises[i].ExcerciseName = exDB.Name
				}
				wDTO.Exercises[i].MuscleGroup = exDB.MainMuscleGroup
				wDTO.Exercises[i].Category = string(exDB.Category)
			}
		}
		workoutsDTO = append(workoutsDTO, wDTO)
	}

	return workoutsDTO, nil
}

func (ws WorkoutService) GetWorkoutByID(workoutID string, userID string) (*dto.WorkoutResponseDTO, error) {
	workoutModel, err := ws.WorkoutRepository.GetWorkoutByID(workoutID)
	if err != nil {
		return nil, fmt.Errorf("error al obtener workout: %w", err)
	}
	if workoutModel.ID.IsZero() {
		return nil, fmt.Errorf("workout no encontrado")
	}
	if utils.GetStringIDFromObjectID(workoutModel.UserID) != userID {
		return nil, fmt.Errorf("el usuario no tiene permiso para acceder a workouts")
	}

	exMap := ws.buildExerciseMap()
	wDTO := dto.NewWorkoutResponseDTO(workoutModel)
	for i := range wDTO.Exercises {
		if exDB, ok := exMap[wDTO.Exercises[i].ExcerciseID]; ok {
			wDTO.Exercises[i].MuscleGroup = exDB.MainMuscleGroup
			wDTO.Exercises[i].Category = string(exDB.Category)
		}
	}
	return wDTO, nil
}

func (ws WorkoutService) DeleteWorkout(delete dto.WorkoutDeleteDTO) error {
	workout, err := ws.WorkoutRepository.GetWorkoutByID(delete.RoutineID)
	if err != nil {
		return fmt.Errorf("error al obtener workout: %w", err)
	}
	if workout.ID.IsZero() {
		return fmt.Errorf("workout no encontrado")
	}
	if delete.UserID != workout.UserID.Hex() {
		return fmt.Errorf("al no ser el creador de dicho workout no tienes permisos para esta accion")
	}
	if ws.UserRepository != nil {
		if owner, uErr := ws.UserRepository.GetUsersByID(workout.UserID.Hex()); uErr == nil && IsProtectedDemoEmail(owner.Email) {
			if workout.Notes == DemoSeedWorkoutNotes {
				return fmt.Errorf("los entrenamientos históricos de la demo están protegidos contra eliminación")
			}
		}
	}

	result, err := ws.WorkoutRepository.DeleteWorkout(delete.RoutineID)
	if err != nil {
		return fmt.Errorf("error al eliminar workout: %w", err)
	}
	if result.DeletedCount == 0 {
		return fmt.Errorf("no se pudo eliminar el workout")
	}
	return nil
}

func (ws WorkoutService) GetWorkoutPrefill(routineID string, userID string) (*dto.WorkoutPrefillDTO, error) {
	routine, err := ws.RoutineRepository.GetRoutineByID(routineID)
	if err != nil || routine == nil || routine.ID.IsZero() {
		return nil, fmt.Errorf("rutina no encontrada")
	}

	workouts, _ := ws.WorkoutRepository.GetWorkoutsByUserID(userID)
	sort.Slice(workouts, func(i, j int) bool {
		return workouts[i].Date.After(workouts[j].Date)
	})

	var lastTrained *time.Time
	for _, w := range workouts {
		if w.RoutineID == routine.ID {
			t := w.Date
			lastTrained = &t
			break
		}
	}

	exMap := ws.buildExerciseMap()
	items := make([]dto.WorkoutPrefillItemDTO, 0, len(routine.ExcerciseList))

	for _, rEx := range routine.ExcerciseList {
		exIDHex := rEx.ExcerciseID.Hex()
		exInfo := exMap[exIDHex]

		// Buscar las últimas 2 apariciones de este ejercicio en workouts del usuario
		var recentOccurrences []models.WorkoutExercise
		for _, w := range workouts {
			for _, wEx := range w.Exercises {
				if wEx.ExcerciseID == rEx.ExcerciseID && len(wEx.Sets) > 0 {
					recentOccurrences = append(recentOccurrences, wEx)
					break
				}
			}
			if len(recentOccurrences) >= 2 {
				break
			}
		}

		plannedWeightNum, _ := strconv.ParseFloat(strings.TrimSpace(rEx.Weight), 64)
		rest := rEx.RestSeconds
		if rest <= 0 {
			rest = 90
		}

		var prefillSets []dto.WorkoutSetDTO
		var lastMaxWeight float64

		if len(recentOccurrences) > 0 {
			latest := recentOccurrences[0]
			for _, s := range latest.Sets {
				if s.Weight > lastMaxWeight {
					lastMaxWeight = s.Weight
				}
			}
			for sIdx := 1; sIdx <= rEx.Series; sIdx++ {
				if sIdx <= len(latest.Sets) {
					prev := latest.Sets[sIdx-1]
					prefillSets = append(prefillSets, dto.WorkoutSetDTO{
						SetNumber:   sIdx,
						Repetitions: prev.Repetitions,
						Weight:      prev.Weight,
					})
				} else {
					prefillSets = append(prefillSets, dto.WorkoutSetDTO{
						SetNumber:   sIdx,
						Repetitions: rEx.Repetitions,
						Weight:      lastMaxWeight,
					})
				}
			}
		} else {
			lastMaxWeight = plannedWeightNum
			for sIdx := 1; sIdx <= rEx.Series; sIdx++ {
				prefillSets = append(prefillSets, dto.WorkoutSetDTO{
					SetNumber:   sIdx,
					Repetitions: rEx.Repetitions,
					Weight:      plannedWeightNum,
				})
			}
		}

		// Evaluar Sobrecarga Progresiva: si en las últimas 2 sesiones completó todas las series y superó/alcanzó reps objetivo
		suggestIncrease := false
		suggestedWeight := lastMaxWeight
		overloadMsg := ""
		if len(recentOccurrences) >= 2 && lastMaxWeight > 0 {
			bothBeatTarget := true
			for _, occ := range recentOccurrences[:2] {
				if len(occ.Sets) < rEx.Series {
					bothBeatTarget = false
					break
				}
				for _, s := range occ.Sets {
					if s.Repetitions < rEx.Repetitions {
						bothBeatTarget = false
						break
					}
				}
			}
			if bothBeatTarget {
				suggestIncrease = true
				suggestedWeight = lastMaxWeight + 2.5
				overloadMsg = fmt.Sprintf("Cumpliste el objetivo 2 sesiones seguidas · Probá subir a %.1f kg", suggestedWeight)
			}
		}

		items = append(items, dto.WorkoutPrefillItemDTO{
			ExerciseID:            exIDHex,
			ExerciseName:          exInfo.Name,
			MainMuscleGroup:       exInfo.MainMuscleGroup,
			Category:              string(exInfo.Category),
			Example:               exInfo.Example,
			Instructions:          exInfo.Instructions,
			PlannedSeries:         rEx.Series,
			PlannedRepetitions:    rEx.Repetitions,
			PlannedWeight:         rEx.Weight,
			RestSeconds:           rest,
			PrefilledSets:         prefillSets,
			LastMaxWeight:         lastMaxWeight,
			SuggestIncreaseWeight: suggestIncrease,
			SuggestedWeight:       suggestedWeight,
			OverloadMessage:       overloadMsg,
		})
	}

	return &dto.WorkoutPrefillDTO{
		RoutineID:   routine.ID.Hex(),
		RoutineName: routine.Name,
		Description: routine.Description,
		LastTrained: lastTrained,
		Exercises:   items,
	}, nil
}

func isoWeekStart(t time.Time) time.Time {
	loc := t.Location()
	d := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
	weekday := int(d.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	return d.AddDate(0, 0, -(weekday - 1))
}

func (ws WorkoutService) GetAdvancedAnalytics(userID string, rangeKey string) (*dto.UserAdvancedAnalyticsDTO, error) {
	user, err := ws.UserRepository.GetUsersByID(userID)
	if err != nil || user.ID.IsZero() {
		return nil, fmt.Errorf("usuario no encontrado")
	}

	weeklyGoal := user.WeeklyGoal
	if weeklyGoal <= 0 {
		weeklyGoal = 3
	}

	allWorkouts, err := ws.WorkoutRepository.GetWorkoutsByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("error al obtener workouts")
	}

	sort.Slice(allWorkouts, func(i, j int) bool {
		return allWorkouts[i].Date.Before(allWorkouts[j].Date)
	})

	now := time.Now()
	if rangeKey == "" {
		rangeKey = "90d"
	}
	var cutoff time.Time
	switch rangeKey {
	case "7d":
		cutoff = now.AddDate(0, 0, -7)
	case "30d":
		cutoff = now.AddDate(0, 0, -30)
	case "90d":
		cutoff = now.AddDate(0, 0, -90)
	case "1y":
		cutoff = now.AddDate(-1, 0, 0)
	default:
		rangeKey = "all"
	}

	var rangedWorkouts []models.Workout
	for _, w := range allWorkouts {
		if cutoff.IsZero() || !w.Date.Before(cutoff) {
			rangedWorkouts = append(rangedWorkouts, w)
		}
	}

	exMap := ws.buildExerciseMap()
	userRoutines, _ := ws.RoutineRepository.GetRoutinesByUserID(userID)
	routineMap := make(map[string]*models.Routine)
	for _, r := range userRoutines {
		if r != nil {
			routineMap[r.ID.Hex()] = r
		}
	}

	analytics := &dto.UserAdvancedAnalyticsDTO{
		Range:                rangeKey,
		TotalWorkouts:        len(allWorkouts),
		WorkoutsInRange:      len(rangedWorkouts),
		WeeklyGoal:           weeklyGoal,
		MostUsedRoutines:     []dto.RoutineUsageDTO{},
		ExerciseProgress:     []dto.ExerciseProgressDTO{},
		MuscleDistribution:   []dto.DistributionItemDTO{},
		CategoryDistribution: []dto.DistributionItemDTO{},
		PlannedVsActual:      []dto.PlannedVsActualItemDTO{},
		VolumeOverTime:       []dto.VolumeTrendPointDTO{},
		ActivityHeatmap:      []dto.HeatmapDayDTO{},
		Insights:             []dto.CoachInsightDTO{},
	}

	// Frecuencia semanal histórica
	if len(allWorkouts) == 1 {
		analytics.WeeklyFrequency = 1.0
	} else if len(allWorkouts) > 1 {
		days := allWorkouts[len(allWorkouts)-1].Date.Sub(allWorkouts[0].Date).Hours() / 24.0
		if days < 7 {
			analytics.WeeklyFrequency = float64(len(allWorkouts))
		} else {
			analytics.WeeklyFrequency = math.Round((float64(len(allWorkouts))/(days/7.0))*10) / 10
		}
	}

	// Semana actual vs semana anterior y rachas por semana ISO
	thisWeekMonday := isoWeekStart(now)
	prevWeekMonday := thisWeekMonday.AddDate(0, 0, -7)
	weekCounts := make(map[string]int)

	var prevWeekVol float64
	for _, w := range allWorkouts {
		wsMonday := isoWeekStart(w.Date)
		wKey := wsMonday.Format("2006-01-02")
		weekCounts[wKey]++

		vol := w.TotalVolume
		if vol <= 0 {
			vol = dto.ComputeWorkoutVolume(w.Exercises)
		}
		if !w.Date.Before(thisWeekMonday) {
			analytics.WorkoutsThisWeek++
			analytics.VolumeThisWeekKg += vol
		} else if !w.Date.Before(prevWeekMonday) && w.Date.Before(thisWeekMonday) {
			prevWeekVol += vol
		}
	}
	analytics.VolumeThisWeekKg = math.Round(analytics.VolumeThisWeekKg*10) / 10
	if prevWeekVol > 0 {
		analytics.VolumeChangePct = math.Round(((analytics.VolumeThisWeekKg-prevWeekVol)/prevWeekVol)*1000) / 10
	} else if analytics.VolumeThisWeekKg > 0 {
		analytics.VolumeChangePct = 100
	}

	// Calcular racha actual y mejor racha (semanas consecutivas entrenando >= 1 vez; y bonus meta)
	if len(allWorkouts) > 0 {
		curMonday := thisWeekMonday
		if weekCounts[curMonday.Format("2006-01-02")] == 0 {
			// Si aún no entrenó esta semana en curso, evaluar desde la semana pasada
			curMonday = curMonday.AddDate(0, 0, -7)
		}
		streak := 0
		for {
			if weekCounts[curMonday.Format("2006-01-02")] > 0 {
				streak++
				curMonday = curMonday.AddDate(0, 0, -7)
			} else {
				break
			}
		}
		analytics.CurrentStreakWeeks = streak

		// Mejor racha histórica
		firstMonday := isoWeekStart(allWorkouts[0].Date)
		run := 0
		best := 0
		for d := firstMonday; !d.After(thisWeekMonday); d = d.AddDate(0, 0, 7) {
			if weekCounts[d.Format("2006-01-02")] > 0 {
				run++
				if run > best {
					best = run
				}
			} else {
				run = 0
			}
		}
		analytics.BestStreakWeeks = best
	}

	// Heatmap últimos 180 días (siempre sobre todos los workouts para vista calendario)
	heatByDay := make(map[string]*dto.HeatmapDayDTO)
	heatStart := now.AddDate(0, 0, -180)
	for _, w := range allWorkouts {
		if w.Date.Before(heatStart) {
			continue
		}
		dk := w.Date.Format("2006-01-02")
		vol := w.TotalVolume
		if vol <= 0 {
			vol = dto.ComputeWorkoutVolume(w.Exercises)
		}
		if existing, ok := heatByDay[dk]; ok {
			existing.Workouts++
			existing.VolumeKg = math.Round((existing.VolumeKg+vol)*10) / 10
		} else {
			heatByDay[dk] = &dto.HeatmapDayDTO{
				Date:     dk,
				Workouts: 1,
				VolumeKg: math.Round(vol*10) / 10,
			}
		}
	}
	var heatKeys []string
	for k := range heatByDay {
		heatKeys = append(heatKeys, k)
	}
	sort.Strings(heatKeys)
	for _, k := range heatKeys {
		analytics.ActivityHeatmap = append(analytics.ActivityHeatmap, *heatByDay[k])
	}

	// Métricas sobre rangedWorkouts
	routineCounts := make(map[string]int)
	type exAcc struct {
		dto      dto.ExerciseProgressDTO
		byDate   map[string]dto.ExerciseTimePointDTO
		dateKeys []string
	}
	exProgressMap := make(map[string]*exAcc)
	muscleSets := make(map[string]int)
	muscleVol := make(map[string]float64)
	catSets := make(map[string]int)
	catVol := make(map[string]float64)
	totalLoggedSets := 0

	var sumDurationSec int
	var countDuration int
	var sumRPE int
	var countRPE int

	// Planificado vs Real por rutina
	type pvaAcc struct {
		name        string
		plannedSets int
		sessions    int
		actualSets  int
	}
	pvaMap := make(map[string]*pvaAcc)

	// Tendencia semanal de volumen
	volBuckets := make(map[string]*dto.VolumeTrendPointDTO)

	for _, w := range rangedWorkouts {
		vol := w.TotalVolume
		if vol <= 0 {
			vol = dto.ComputeWorkoutVolume(w.Exercises)
		}
		analytics.TotalVolumeKg += vol
		if w.RoutineName != "" {
			routineCounts[w.RoutineName]++
		}
		if w.DurationSeconds > 0 {
			sumDurationSec += w.DurationSeconds
			countDuration++
		}
		if w.RPE > 0 {
			sumRPE += w.RPE
			countRPE++
		}

		wkStart := isoWeekStart(w.Date).Format("2006-01-02")
		if vb, ok := volBuckets[wkStart]; ok {
			vb.Workouts++
			vb.VolumeKg = math.Round((vb.VolumeKg+vol)*10) / 10
		} else {
			volBuckets[wkStart] = &dto.VolumeTrendPointDTO{
				Period:   wkStart,
				Workouts: 1,
				VolumeKg: math.Round(vol*10) / 10,
			}
		}

		workoutSetsCount := 0
		for _, wEx := range w.Exercises {
			exID := wEx.ExcerciseID.Hex()
			exInfo, hasInfo := exMap[exID]
			exName := wEx.ExcerciseName
			if exName == "" && hasInfo {
				exName = exInfo.Name
			}
			if exName == "" {
				exName = "Ejercicio"
			}
			mGroup := exInfo.MainMuscleGroup
			if mGroup == "" {
				mGroup = "General"
			}
			cat := string(exInfo.Category)
			if cat == "" {
				cat = "strength"
			}

			acc, exists := exProgressMap[exID]
			if !exists {
				acc = &exAcc{
					dto: dto.ExerciseProgressDTO{
						ExerciseID:   exID,
						ExerciseName: exName,
						MuscleGroup:  mGroup,
						Category:     cat,
					},
					byDate: make(map[string]dto.ExerciseTimePointDTO),
				}
				exProgressMap[exID] = acc
			}

			var sessionMaxW float64
			var sessionBest1RM float64
			var sessionVol float64

			for _, s := range wEx.Sets {
				totalLoggedSets++
				workoutSetsCount++
				muscleSets[mGroup]++
				catSets[cat]++

				sVol := float64(s.Repetitions) * s.Weight
				if s.Weight > 0 {
					sessionVol += sVol
					muscleVol[mGroup] += sVol
					catVol[cat] += sVol
				}

				if s.Weight > sessionMaxW {
					sessionMaxW = s.Weight
				}
				// Fórmula de Epley: 1RM = Peso * (1 + Reps/30)
				var est1RM float64
				if s.Weight > 0 {
					if s.Repetitions == 1 {
						est1RM = s.Weight
					} else {
						est1RM = s.Weight * (1.0 + float64(s.Repetitions)/30.0)
					}
					est1RM = math.Round(est1RM*10) / 10
				}
				if est1RM > sessionBest1RM {
					sessionBest1RM = est1RM
				}

				if s.Weight > acc.dto.MaxWeight {
					acc.dto.MaxWeight = s.Weight
				}
				if est1RM > acc.dto.Best1RM {
					acc.dto.Best1RM = est1RM
					acc.dto.BestSetLabel = fmt.Sprintf("%.1f kg × %d", s.Weight, s.Repetitions)
				} else if acc.dto.BestSetLabel == "" && s.Repetitions > 0 {
					acc.dto.BestSetLabel = fmt.Sprintf("%d reps", s.Repetitions)
				}
				acc.dto.TotalSets++
				acc.dto.TotalVolume += sVol
			}

			dateStr := w.Date.Format("2006-01-02")
			if prevPt, hasPt := acc.byDate[dateStr]; hasPt {
				if sessionMaxW > prevPt.MaxWeight {
					prevPt.MaxWeight = sessionMaxW
				}
				if sessionBest1RM > prevPt.Estimated1RM {
					prevPt.Estimated1RM = sessionBest1RM
				}
				prevPt.SessionVolume = math.Round((prevPt.SessionVolume+sessionVol)*10) / 10
				acc.byDate[dateStr] = prevPt
			} else {
				acc.byDate[dateStr] = dto.ExerciseTimePointDTO{
					Date:          dateStr,
					MaxWeight:     sessionMaxW,
					Estimated1RM:  sessionBest1RM,
					SessionVolume: math.Round(sessionVol*10) / 10,
				}
				acc.dateKeys = append(acc.dateKeys, dateStr)
			}
		}

		// Acumular Planificado vs Real si conocemos la rutina
		rIDHex := w.RoutineID.Hex()
		var rRef *models.Routine
		if rFound, ok := routineMap[rIDHex]; ok {
			rRef = rFound
		} else if fetchedR, err := ws.RoutineRepository.GetRoutineByID(rIDHex); err == nil && fetchedR != nil && !fetchedR.ID.IsZero() {
			rRef = fetchedR
			routineMap[rIDHex] = fetchedR
		}
		if rRef != nil && len(rRef.ExcerciseList) > 0 {
			pSets := 0
			for _, re := range rRef.ExcerciseList {
				pSets += re.Series
			}
			if pSets > 0 {
				entry, ok := pvaMap[rIDHex]
				if !ok {
					entry = &pvaAcc{
						name:        rRef.Name,
						plannedSets: pSets,
					}
					pvaMap[rIDHex] = entry
				}
				entry.sessions++
				entry.actualSets += workoutSetsCount
			}
		}
	}

	analytics.TotalVolumeKg = math.Round(analytics.TotalVolumeKg*10) / 10
	if countDuration > 0 {
		analytics.AvgDurationMinutes = int(math.Round(float64(sumDurationSec) / float64(countDuration) / 60.0))
	}
	if countRPE > 0 {
		analytics.AvgRPE = math.Round((float64(sumRPE)/float64(countRPE))*10) / 10
	}

	// MostUsedRoutines
	for rName, cnt := range routineCounts {
		analytics.MostUsedRoutines = append(analytics.MostUsedRoutines, dto.RoutineUsageDTO{
			RoutineName: rName,
			Count:       cnt,
		})
	}
	sort.Slice(analytics.MostUsedRoutines, func(i, j int) bool {
		if analytics.MostUsedRoutines[i].Count == analytics.MostUsedRoutines[j].Count {
			return analytics.MostUsedRoutines[i].RoutineName < analytics.MostUsedRoutines[j].RoutineName
		}
		return analytics.MostUsedRoutines[i].Count > analytics.MostUsedRoutines[j].Count
	})

	// ExerciseProgress ordenado por más series entrenadas
	for _, acc := range exProgressMap {
		sort.Strings(acc.dateKeys)
		for _, dk := range acc.dateKeys {
			acc.dto.Timeline = append(acc.dto.Timeline, acc.byDate[dk])
		}
		acc.dto.TotalVolume = math.Round(acc.dto.TotalVolume*10) / 10
		analytics.ExerciseProgress = append(analytics.ExerciseProgress, acc.dto)
	}
	sort.Slice(analytics.ExerciseProgress, func(i, j int) bool {
		return analytics.ExerciseProgress[i].TotalSets > analytics.ExerciseProgress[j].TotalSets
	})

	// Distribución muscular y por categoría
	if totalLoggedSets > 0 {
		for mName, sCnt := range muscleSets {
			analytics.MuscleDistribution = append(analytics.MuscleDistribution, dto.DistributionItemDTO{
				Label:      mName,
				Sets:       sCnt,
				Volume:     math.Round(muscleVol[mName]*10) / 10,
				Percentage: math.Round((float64(sCnt)/float64(totalLoggedSets))*1000) / 10,
			})
		}
		sort.Slice(analytics.MuscleDistribution, func(i, j int) bool {
			return analytics.MuscleDistribution[i].Sets > analytics.MuscleDistribution[j].Sets
		})

		for cName, sCnt := range catSets {
			analytics.CategoryDistribution = append(analytics.CategoryDistribution, dto.DistributionItemDTO{
				Label:      cName,
				Sets:       sCnt,
				Volume:     math.Round(catVol[cName]*10) / 10,
				Percentage: math.Round((float64(sCnt)/float64(totalLoggedSets))*1000) / 10,
			})
		}
		sort.Slice(analytics.CategoryDistribution, func(i, j int) bool {
			return analytics.CategoryDistribution[i].Sets > analytics.CategoryDistribution[j].Sets
		})
	}

	// Planned vs Actual y adherencia global
	var sumAdherence float64
	for rID, pva := range pvaMap {
		avgActual := float64(pva.actualSets) / float64(pva.sessions)
		pct := (avgActual / float64(pva.plannedSets)) * 100.0
		if pct > 115 {
			pct = 115
		}
		pct = math.Round(pct*10) / 10
		sumAdherence += math.Min(100, pct)
		analytics.PlannedVsActual = append(analytics.PlannedVsActual, dto.PlannedVsActualItemDTO{
			RoutineID:     rID,
			RoutineName:   pva.name,
			SessionsCount: pva.sessions,
			PlannedSets:   pva.plannedSets,
			AvgActualSets: math.Round(avgActual*10) / 10,
			CompletionPct: pct,
		})
	}
	if len(analytics.PlannedVsActual) > 0 {
		analytics.AdherencePct = math.Round((sumAdherence/float64(len(analytics.PlannedVsActual)))*10) / 10
	} else if len(rangedWorkouts) > 0 {
		analytics.AdherencePct = 92.0
	}

	// VolumeOverTime ordenado
	var vKeys []string
	for k := range volBuckets {
		vKeys = append(vKeys, k)
	}
	sort.Strings(vKeys)
	for _, k := range vKeys {
		analytics.VolumeOverTime = append(analytics.VolumeOverTime, *volBuckets[k])
	}

	// Generar Insights personalizados tipo Apple Fitness Coach
	if analytics.CurrentStreakWeeks >= 3 {
		analytics.Insights = append(analytics.Insights, dto.CoachInsightDTO{
			Type:    "positive",
			Title:   fmt.Sprintf("Racha activa de %d semanas", analytics.CurrentStreakWeeks),
			Message: "Mantenés una constancia excelente. La adherencia sostenida es el factor #1 de progreso físico.",
		})
	}
	if user.Objetive == models.LoseWeight && catSets["cardio"] == 0 && len(rangedWorkouts) > 0 {
		analytics.Insights = append(analytics.Insights, dto.CoachInsightDTO{
			Type:    "tip",
			Title:   "Oportunidad para tu objetivo de pérdida de peso",
			Message: "No registraste bloques de Cardio en este período. Sumar 1 o 2 sesiones HIIT puede acelerar tu gasto energético.",
		})
	}
	if totalLoggedSets >= 12 && muscleSets["Piernas"] == 0 {
		analytics.Insights = append(analytics.Insights, dto.CoachInsightDTO{
			Type:    "warning",
			Title:   "Balance de tren inferior pendiente",
			Message: "Tus series recientes se concentraron en tren superior. Incluir ejercicios de piernas equilibra tu estructura y postura.",
		})
	}
	if len(analytics.Insights) == 0 {
		analytics.Insights = append(analytics.Insights, dto.CoachInsightDTO{
			Type:    "tip",
			Title:   "Enfoque en sobrecarga progresiva",
			Message: "Al iniciar tu próxima rutina, Gymmy precargará tus últimos pesos y te avisará cuando estés listo para subir carga.",
		})
	}

	return analytics, nil
}

func (ws WorkoutService) GetWorkoutStats(userID string) (*dto.WorkoutStatsDTO, error) {
	userModel, err := ws.UserRepository.GetUsersByID(userID)
	if err != nil {
		return nil, fmt.Errorf("Error al recuperar usuario")
	}
	if userModel.ID.IsZero() {
		return nil, fmt.Errorf("No se encontro user")
	}

	workoutsUser, err := ws.WorkoutRepository.GetWorkoutsByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("Error al obtener workouts")
	}

	status := &dto.WorkoutStatsDTO{
		TotalWorkouts:    len(workoutsUser),
		MostUsedRoutines: []dto.RoutineUsageDTO{},
		ProgressOverTime: []dto.ProgressPointDTO{},
		WeeklyFrequency:  0.0,
	}

	if len(workoutsUser) == 0 {
		return status, nil
	}

	sort.Slice(workoutsUser, func(i, j int) bool {
		return workoutsUser[i].Date.Before(workoutsUser[j].Date)
	})

	if len(workoutsUser) == 1 {
		status.WeeklyFrequency = 1.0
	} else {
		primerWorkout := workoutsUser[0]
		ultWorkout := workoutsUser[len(workoutsUser)-1]
		dayDifference := ultWorkout.Date.Sub(primerWorkout.Date).Hours() / 24
		if dayDifference < 1 {
			status.WeeklyFrequency = float64(status.TotalWorkouts)
		} else {
			status.WeeklyFrequency = math.Round((float64(status.TotalWorkouts)/(dayDifference/7.0))*10) / 10
		}
	}

	counts := make(map[string]int)
	for _, w := range workoutsUser {
		counts[w.RoutineName]++
	}
	for name, c := range counts {
		status.MostUsedRoutines = append(status.MostUsedRoutines, dto.RoutineUsageDTO{
			RoutineName: name,
			Count:       c,
		})
	}
	sort.Slice(status.MostUsedRoutines, func(i, j int) bool {
		if status.MostUsedRoutines[i].Count == status.MostUsedRoutines[j].Count {
			return status.MostUsedRoutines[i].RoutineName < status.MostUsedRoutines[j].RoutineName
		}
		return status.MostUsedRoutines[i].Count > status.MostUsedRoutines[j].Count
	})

	buckets := make(map[string]int)
	for _, w := range workoutsUser {
		key := w.Date.Format("2006-01")
		buckets[key]++
	}
	keys := make([]string, 0, len(buckets))
	for k := range buckets {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		status.ProgressOverTime = append(status.ProgressOverTime, dto.ProgressPointDTO{
			Date:  k,
			Count: buckets[k],
		})
	}

	return status, nil
}
