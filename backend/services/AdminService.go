package services

import (
	"AppFitness/dto"
	"AppFitness/models"
	"AppFitness/repositories"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

type AdminInterface interface {
	GetGlobalStats() ([]*dto.TopUsedExcerciseDTO, error)
	GetLogs() ([]*dto.UserResponseDTO, int, error)
	GetOverviewAnalytics(rangeKey string) (*dto.AdminOverviewAnalyticsDTO, error)
	GetCatalogAnalytics() (*dto.AdminCatalogAnalyticsDTO, error)
	GetDemographicsAnalytics() (*dto.AdminDemographicsDTO, error)
	RunDemoSeed() (*SeedResultDTO, error)
}

type AdminService struct {
	UserRepository      repositories.UserRepositoryInterface
	ExcerciseRepository repositories.ExcerciseRepositoryInterface
	RoutineRepository   repositories.RoutineRepositoryInterface
	WorkoutRepository   repositories.WorkoutRepositoryInterface
	SessionRepository   repositories.SessionRepositoryInterface
	SeedService         *SeedService
	Cache               repositories.CacheProvider
}

func NewAdminService(
	userRepo repositories.UserRepositoryInterface,
	exerciseRepo repositories.ExcerciseRepositoryInterface,
	routineRepo repositories.RoutineRepositoryInterface,
	sessionRepo repositories.SessionRepositoryInterface,
	workoutRepo ...repositories.WorkoutRepositoryInterface,
) *AdminService {
	var wRepo repositories.WorkoutRepositoryInterface
	if len(workoutRepo) > 0 {
		wRepo = workoutRepo[0]
	}
	var seedSvc *SeedService
	if wRepo != nil {
		seedSvc = NewSeedService(userRepo, exerciseRepo, routineRepo, wRepo, sessionRepo)
	}
	return &AdminService{
		UserRepository:      userRepo,
		ExcerciseRepository: exerciseRepo,
		RoutineRepository:   routineRepo,
		WorkoutRepository:   wRepo,
		SessionRepository:   sessionRepo,
		SeedService:         seedSvc,
	}
}

func (a *AdminService) WithCache(cache repositories.CacheProvider) *AdminService {
	a.Cache = cache
	return a
}

func (a *AdminService) RunDemoSeed() (*SeedResultDTO, error) {
	if a.SeedService == nil {
		return nil, fmt.Errorf("servicio seed no configurado")
	}
	res, err := a.SeedService.EnsureDemoSeed()
	if err == nil && a.Cache != nil {
		a.Cache.Delete(repositories.CacheKeyExercisesAll, repositories.CacheKeyRoutineTemplates)
		a.Cache.DeleteByPrefix(repositories.CachePrefixAdminAnalytics)
	}
	return res, err
}

func (a *AdminService) GetGlobalStats() ([]*dto.TopUsedExcerciseDTO, error) {
	cacheKey := repositories.AdminAnalyticsKey("global_stats")
	if a.Cache != nil {
		var cached []*dto.TopUsedExcerciseDTO
		if a.Cache.GetJSON(cacheKey, &cached) && cached != nil {
			return cached, nil
		}
	}

	topList, err := a.RoutineRepository.AggregateTopUsedExercises()
	if err != nil {
		return nil, fmt.Errorf("error al agregar ranking de ejercicios: %w", err)
	}
	if topList == nil {
		topList = []*dto.TopUsedExcerciseDTO{}
	}
	if a.Cache != nil {
		a.Cache.SetJSON(cacheKey, topList, repositories.CacheTTLAdminAnalytics)
	}
	return topList, nil
}

func (a *AdminService) GetLogs() ([]*dto.UserResponseDTO, int, error) {
	usersDB, err := a.UserRepository.GetUsers()
	if err != nil {
		return nil, 0, fmt.Errorf("error al recuperar users")
	}
	if len(usersDB) == 0 {
		return []*dto.UserResponseDTO{}, 0, nil
	}

	// 1 sola consulta agregada a sessions en vez de N consultas individuales por usuario
	activeSet, err := a.SessionRepository.GetActiveUserIDs()
	if err != nil {
		activeSet = make(map[string]bool)
	}

	usersResponse := make([]*dto.UserResponseDTO, 0, len(usersDB))
	for _, u := range usersDB {
		userDTO := dto.NewUserResponseDTO(u)
		userDTO.IsActive = activeSet[u.ID.Hex()]
		usersResponse = append(usersResponse, userDTO)
	}

	return usersResponse, len(usersResponse), nil
}

func (a *AdminService) GetOverviewAnalytics(rangeKey string) (*dto.AdminOverviewAnalyticsDTO, error) {
	now := time.Now()
	if rangeKey == "" {
		rangeKey = "30d"
	}
	var cutoff time.Time
	switch rangeKey {
	case "7d":
		cutoff = now.AddDate(0, 0, -7)
	case "30d":
		cutoff = now.AddDate(0, 0, -30)
	case "90d":
		cutoff = now.AddDate(0, 0, -90)
	default:
		rangeKey = "all"
	}

	cacheKey := repositories.AdminAnalyticsKey("overview:" + rangeKey)
	if a.Cache != nil {
		var cached dto.AdminOverviewAnalyticsDTO
		if a.Cache.GetJSON(cacheKey, &cached) {
			return &cached, nil
		}
	}

	users, err := a.UserRepository.GetUsers()
	if err != nil {
		return nil, err
	}
	routines, _ := a.RoutineRepository.GetRoutines()
	var workouts []models.Workout
	if a.WorkoutRepository != nil {
		workouts, _ = a.WorkoutRepository.GetWorkouts()
	}
	sessions, _ := a.SessionRepository.GetSessions()

	res := &dto.AdminOverviewAnalyticsDTO{
		Range:          rangeKey,
		TotalUsers:     len(users),
		TotalWorkouts:  len(workouts),
		Funnel:         []dto.FunnelStageDTO{},
		ChurnRiskUsers: []dto.ChurnRiskUserDTO{},
		ActivityTrend:  []dto.AdminActivityPointDTO{},
	}

	// Sesiones activas y último login por usuario
	lastLoginByUser := make(map[string]time.Time)
	for _, s := range sessions {
		uid := s.UserID.Hex()
		if s.IsActive && s.ExpiresAt.After(now) {
			res.LiveSessions++
		}
		if s.CreatedAt.After(lastLoginByUser[uid]) {
			lastLoginByUser[uid] = s.CreatedAt
		}
	}

	// Rutinas personales por usuario
	routinesByUser := make(map[string]int)
	for _, r := range routines {
		if r != nil && !r.IsTemplate {
			routinesByUser[r.CreatorUserID.Hex()]++
		}
	}

	// Workouts por usuario y métricas en rango
	workoutsByUser := make(map[string][]models.Workout)
	active7dSet := make(map[string]bool)
	active14dSet := make(map[string]bool)
	active30dSet := make(map[string]bool)

	var sumDurSec int
	var cntDur int
	var sumRPE int
	var cntRPE int
	var globalVolKg float64

	type weekAcc struct {
		workouts int
		users    map[string]bool
		volKg    float64
	}
	trendMap := make(map[string]*weekAcc)

	for _, w := range workouts {
		uid := w.UserID.Hex()
		workoutsByUser[uid] = append(workoutsByUser[uid], w)

		daysAgo := now.Sub(w.Date).Hours() / 24.0
		if daysAgo <= 7 {
			active7dSet[uid] = true
		}
		if daysAgo <= 14 {
			active14dSet[uid] = true
		}
		if daysAgo <= 30 {
			active30dSet[uid] = true
		}

		vol := w.TotalVolume
		if vol <= 0 {
			vol = dto.ComputeWorkoutVolume(w.Exercises)
		}

		if cutoff.IsZero() || !w.Date.Before(cutoff) {
			res.WorkoutsInRange++
			globalVolKg += vol
			if w.DurationSeconds > 0 {
				sumDurSec += w.DurationSeconds
				cntDur++
			}
			if w.RPE > 0 {
				sumRPE += w.RPE
				cntRPE++
			}
		}

		wkKey := isoWeekStart(w.Date).Format("2006-01-02")
		acc, ok := trendMap[wkKey]
		if !ok {
			acc = &weekAcc{users: make(map[string]bool)}
			trendMap[wkKey] = acc
		}
		acc.workouts++
		acc.users[uid] = true
		acc.volKg += vol
	}

	// También considerar logins recientes para MAU/WAU
	for uid, lastLog := range lastLoginByUser {
		d := now.Sub(lastLog).Hours() / 24.0
		if d <= 7 {
			active7dSet[uid] = true
		}
		if d <= 30 {
			active30dSet[uid] = true
		}
	}

	res.ActiveUsers7d = len(active7dSet)
	res.ActiveUsers30d = len(active30dSet)
	res.GlobalVolumeTons = math.Round((globalVolKg/1000.0)*100) / 100
	if cntDur > 0 {
		res.AvgWorkoutMinutes = int(math.Round(float64(sumDurSec) / float64(cntDur) / 60.0))
	}
	if cntRPE > 0 {
		res.AvgRPE = math.Round((float64(sumRPE)/float64(cntRPE))*10) / 10
	}

	// Embudo y Churn sobre clientes (excluyendo admins)
	var clients []models.User
	for _, u := range users {
		if u.Role != models.Admin {
			clients = append(clients, u)
		}
	}
	res.TotalClients = len(clients)

	createdRoutineCnt := 0
	firstWorkoutCnt := 0
	retained14dCnt := 0
	var freqSum float64
	var freqUsers int

	for _, c := range clients {
		uid := c.ID.Hex()
		uWorkouts := workoutsByUser[uid]
		hasRoutine := routinesByUser[uid] > 0 || len(uWorkouts) > 0
		if hasRoutine {
			createdRoutineCnt++
		}
		if len(uWorkouts) > 0 {
			firstWorkoutCnt++
			sort.Slice(uWorkouts, func(i, j int) bool {
				return uWorkouts[i].Date.Before(uWorkouts[j].Date)
			})
			lastW := uWorkouts[len(uWorkouts)-1].Date
			daysSinceW := int(math.Floor(now.Sub(lastW).Hours() / 24.0))
			if daysSinceW < 0 {
				daysSinceW = 0
			}

			spanDays := now.Sub(uWorkouts[0].Date).Hours() / 24.0
			if spanDays < 7 {
				freqSum += float64(len(uWorkouts))
			} else {
				freqSum += float64(len(uWorkouts)) / (spanDays / 7.0)
			}
			freqUsers++

			if active14dSet[uid] {
				retained14dCnt++
			}

			// Detectar Churn Risk (>= 14 días sin entrenar)
			if daysSinceW >= 14 {
				daysLogin := -1
				if ll, ok := lastLoginByUser[uid]; ok && !ll.IsZero() {
					daysLogin = int(math.Floor(now.Sub(ll).Hours() / 24.0))
				}
				risk := "medium"
				summary := fmt.Sprintf("Sin entrenar hace %d días", daysSinceW)
				if daysSinceW >= 21 {
					risk = "high"
				}
				if daysLogin >= 0 && daysLogin <= 7 {
					summary = fmt.Sprintf("Entró a la app hace %d d, pero lleva %d d sin entrenar", daysLogin, daysSinceW)
				}
				res.ChurnRiskUsers = append(res.ChurnRiskUsers, dto.ChurnRiskUserDTO{
					UserID:               uid,
					FullName:             strings.TrimSpace(c.Name + " " + c.LastName),
					Email:                c.Email,
					Experience:           string(c.Experience),
					Objetive:             string(c.Objetive),
					TotalWorkouts:        len(uWorkouts),
					DaysSinceLastWorkout: daysSinceW,
					DaysSinceLastLogin:   daysLogin,
					RiskLevel:            risk,
					StatusSummary:        summary,
				})
			}
		} else {
			// Registrado sin ningún entrenamiento todavía
			daysCreated := int(math.Floor(now.Sub(c.CreationDate).Hours() / 24.0))
			if daysCreated >= 5 {
				daysLogin := -1
				if ll, ok := lastLoginByUser[uid]; ok && !ll.IsZero() {
					daysLogin = int(math.Floor(now.Sub(ll).Hours() / 24.0))
				}
				res.ChurnRiskUsers = append(res.ChurnRiskUsers, dto.ChurnRiskUserDTO{
					UserID:               uid,
					FullName:             strings.TrimSpace(c.Name + " " + c.LastName),
					Email:                c.Email,
					Experience:           string(c.Experience),
					Objetive:             string(c.Objetive),
					TotalWorkouts:        0,
					DaysSinceLastWorkout: daysCreated,
					DaysSinceLastLogin:   daysLogin,
					RiskLevel:            "onboarding",
					StatusSummary:        fmt.Sprintf("Se registró hace %d días y aún no completó su 1er entrenamiento", daysCreated),
				})
			}
		}
	}

	if freqUsers > 0 {
		res.AvgWeeklyFrequency = math.Round((freqSum/float64(freqUsers))*10) / 10
	}

	denom := math.Max(1, float64(res.TotalClients))
	res.Funnel = []dto.FunnelStageDTO{
		{Stage: "Usuarios Registrados", Users: res.TotalClients, Percentage: 100},
		{Stage: "Armaron ≥ 1 Rutina", Users: createdRoutineCnt, Percentage: math.Round((float64(createdRoutineCnt)/denom)*1000) / 10},
		{Stage: "Completaron 1er Workout", Users: firstWorkoutCnt, Percentage: math.Round((float64(firstWorkoutCnt)/denom)*1000) / 10},
		{Stage: "Activos (Últimos 14 días)", Users: retained14dCnt, Percentage: math.Round((float64(retained14dCnt)/denom)*1000) / 10},
	}

	sort.Slice(res.ChurnRiskUsers, func(i, j int) bool {
		return res.ChurnRiskUsers[i].DaysSinceLastWorkout > res.ChurnRiskUsers[j].DaysSinceLastWorkout
	})

	var wkKeys []string
	for k := range trendMap {
		wkKeys = append(wkKeys, k)
	}
	sort.Strings(wkKeys)
	if len(wkKeys) > 12 {
		wkKeys = wkKeys[len(wkKeys)-12:]
	}
	for _, k := range wkKeys {
		acc := trendMap[k]
		res.ActivityTrend = append(res.ActivityTrend, dto.AdminActivityPointDTO{
			Period:      k,
			Workouts:    acc.workouts,
			ActiveUsers: len(acc.users),
			VolumeTons:  math.Round((acc.volKg/1000.0)*100) / 100,
		})
	}

	if a.Cache != nil {
		a.Cache.SetJSON(cacheKey, res, repositories.CacheTTLAdminAnalytics)
	}
	return res, nil
}

func (a *AdminService) GetCatalogAnalytics() (*dto.AdminCatalogAnalyticsDTO, error) {
	cacheKey := repositories.AdminAnalyticsKey("catalog")
	if a.Cache != nil {
		var cached dto.AdminCatalogAnalyticsDTO
		if a.Cache.GetJSON(cacheKey, &cached) {
			return &cached, nil
		}
	}
	exercises, err := a.ExcerciseRepository.GetExcercises()
	if err != nil {
		return nil, err
	}
	routines, _ := a.RoutineRepository.GetRoutines()
	var workouts []models.Workout
	if a.WorkoutRepository != nil {
		workouts, _ = a.WorkoutRepository.GetWorkouts()
	}
	users, _ := a.UserRepository.GetUsers()

	routineMap := make(map[string]*models.Routine)
	routineAppearances := make(map[string]int)
	templatesCnt := 0
	for _, r := range routines {
		if r == nil {
			continue
		}
		if r.IsTemplate {
			templatesCnt++
		}
		routineMap[r.ID.Hex()] = r
		for _, re := range r.ExcerciseList {
			routineAppearances[re.ExcerciseID.Hex()]++
		}
	}

	workoutAppearances := make(map[string]int)
	setsLogged := make(map[string]int)
	expectedAppearances := make(map[string]int)

	for _, w := range workouts {
		trainedInThisWorkout := make(map[string]bool)
		for _, we := range w.Exercises {
			exID := we.ExcerciseID.Hex()
			trainedInThisWorkout[exID] = true
			workoutAppearances[exID]++
			setsLogged[exID] += len(we.Sets)
		}
		if r, ok := routineMap[w.RoutineID.Hex()]; ok {
			for _, re := range r.ExcerciseList {
				expectedAppearances[re.ExcerciseID.Hex()]++
			}
		}
	}

	out := &dto.AdminCatalogAnalyticsDTO{
		TotalExercises: len(exercises),
		TotalTemplates: templatesCnt,
		Exercises:      make([]dto.CatalogExerciseStatDTO, 0, len(exercises)),
		ContentGaps:    []dto.ContentGapAlertDTO{},
	}

	catExCount := make(map[string]int)
	diffExCount := make(map[string]int)

	for _, ex := range exercises {
		exID := ex.ID.Hex()
		rCnt := routineAppearances[exID]
		wCnt := workoutAppearances[exID]
		sCnt := setsLogged[exID]
		expCnt := expectedAppearances[exID]

		catExCount[string(ex.Category)]++
		dl := strings.ToLower(strings.TrimSpace(ex.DifficultLevel))
		if strings.Contains(dl, "beg") || strings.Contains(dl, "prin") || strings.Contains(dl, "baja") {
			diffExCount["beginner"]++
		} else if strings.Contains(dl, "adv") || strings.Contains(dl, "avan") || strings.Contains(dl, "alta") {
			diffExCount["advanced"]++
		} else {
			diffExCount["intermediate"]++
		}

		skipPct := 0.0
		if expCnt > 0 && expCnt > wCnt {
			skipPct = math.Round((float64(expCnt-wCnt)/float64(expCnt))*1000) / 10
		}

		status := "healthy"
		if rCnt == 0 && wCnt == 0 {
			status = "orphan"
			out.OrphanCount++
		} else if expCnt >= 3 && skipPct >= 25.0 {
			status = "skipped"
			out.HighSkipCount++
		} else if wCnt >= 10 {
			status = "star"
		}

		out.Exercises = append(out.Exercises, dto.CatalogExerciseStatDTO{
			ExerciseID:          exID,
			Name:                ex.Name,
			Category:            string(ex.Category),
			MuscleGroup:         ex.MainMuscleGroup,
			Difficulty:          ex.DifficultLevel,
			RoutineAppearances:  rCnt,
			WorkoutAppearances:  wCnt,
			TotalSetsLogged:     sCnt,
			ExpectedAppearances: expCnt,
			SkipRatePct:         skipPct,
			Status:              status,
		})
	}

	sort.Slice(out.Exercises, func(i, j int) bool {
		if out.Exercises[i].WorkoutAppearances == out.Exercises[j].WorkoutAppearances {
			return out.Exercises[i].RoutineAppearances > out.Exercises[j].RoutineAppearances
		}
		return out.Exercises[i].WorkoutAppearances > out.Exercises[j].WorkoutAppearances
	})

	// Detectar brechas entre perfil de clientes y catálogo
	clientCount := 0
	begUsers := 0
	loseWeightUsers := 0
	for _, u := range users {
		if u.Role == models.Admin {
			continue
		}
		clientCount++
		if u.Experience == models.Beginner {
			begUsers++
		}
		if u.Objetive == models.LoseWeight {
			loseWeightUsers++
		}
	}

	if clientCount > 0 && len(exercises) > 0 {
		losePct := math.Round((float64(loseWeightUsers)/float64(clientCount))*1000) / 10
		cardioPct := math.Round((float64(catExCount["cardio"])/float64(len(exercises)))*1000) / 10
		if losePct-cardioPct >= 15 {
			out.ContentGaps = append(out.ContentGaps, dto.ContentGapAlertDTO{
				Severity:       "warning",
				Segment:        "Objetivo: Pérdida de Peso vs. Ejercicios Cardio",
				UsersPct:       losePct,
				CatalogPct:     cardioPct,
				Recommendation: fmt.Sprintf("El %.0f%% de los usuarios busca perder peso, pero solo el %.0f%% del catálogo es Cardio. Sumar variantes HIIT o metabólicas mejorará sus opciones.", losePct, cardioPct),
			})
		}

		begPct := math.Round((float64(begUsers)/float64(clientCount))*1000) / 10
		begCatPct := math.Round((float64(diffExCount["beginner"])/float64(len(exercises)))*1000) / 10
		if begPct > 0 {
			sev := "ok"
			rec := "Buena cobertura de ejercicios para usuarios principiantes."
			if begPct-begCatPct >= 15 {
				sev = "info"
				rec = fmt.Sprintf("Tenés %.0f%% de usuarios Principiantes frente a %.0f%% de ejercicios iniciales. Conviene ampliar ejercicios guiados o en máquina.", begPct, begCatPct)
			}
			out.ContentGaps = append(out.ContentGaps, dto.ContentGapAlertDTO{
				Severity:       sev,
				Segment:        "Nivel: Principiantes vs. Dificultad Inicial",
				UsersPct:       begPct,
				CatalogPct:     begCatPct,
				Recommendation: rec,
			})
		}
	}

	if a.Cache != nil {
		a.Cache.SetJSON(cacheKey, out, repositories.CacheTTLAdminAnalytics)
	}
	return out, nil
}

func (a *AdminService) GetDemographicsAnalytics() (*dto.AdminDemographicsDTO, error) {
	cacheKey := repositories.AdminAnalyticsKey("demographics")
	if a.Cache != nil {
		var cached dto.AdminDemographicsDTO
		if a.Cache.GetJSON(cacheKey, &cached) {
			return &cached, nil
		}
	}
	users, err := a.UserRepository.GetUsers()
	if err != nil {
		return nil, err
	}
	var workouts []models.Workout
	if a.WorkoutRepository != nil {
		workouts, _ = a.WorkoutRepository.GetWorkouts()
	}
	sessions, _ := a.SessionRepository.GetSessions()

	dayNames := []string{"Lun", "Mar", "Mié", "Jue", "Vie", "Sáb", "Dom"}
	var wGrid [7][24]int
	var sGrid [7][24]int

	toDayIdx := func(wd time.Weekday) int {
		if wd == time.Sunday {
			return 6
		}
		return int(wd) - 1
	}

	workoutsByUser := make(map[string][]models.Workout)
	for _, w := range workouts {
		dIdx := toDayIdx(w.Date.Weekday())
		hr := w.Date.Hour()
		wGrid[dIdx][hr]++
		uid := w.UserID.Hex()
		workoutsByUser[uid] = append(workoutsByUser[uid], w)
	}
	for _, s := range sessions {
		if !s.CreatedAt.IsZero() {
			dIdx := toDayIdx(s.CreatedAt.Weekday())
			sGrid[dIdx][s.CreatedAt.Hour()]++
		}
	}

	var cells []dto.PeakHourCellDTO
	bestDay := 0
	bestHour := 18
	bestScore := -1
	for d := 0; d < 7; d++ {
		for h := 0; h < 24; h++ {
			score := wGrid[d][h]*2 + sGrid[d][h]
			if score > bestScore {
				bestScore = score
				bestDay = d
				bestHour = h
			}
			cells = append(cells, dto.PeakHourCellDTO{
				DayIndex: d,
				DayName:  dayNames[d],
				Hour:     h,
				Workouts: wGrid[d][h],
				Sessions: sGrid[d][h],
			})
		}
	}

	peakSummary := fmt.Sprintf("Mayor actividad: %s entre las %02d:00 y %02d:00 hs", dayNames[bestDay], bestHour, (bestHour+2)%24)

	expCounts := map[string]int{"beginner": 0, "intermediate": 0, "advanced": 0}
	objCounts := map[string]int{"lose_weight": 0, "gain_weight": 0, "maintain": 0}
	ageCounts := map[string]int{"18-24": 0, "25-34": 0, "35-44": 0, "45+": 0}

	var bmiSum float64
	var bmiCnt int
	clientTotal := 0
	now := time.Now()

	type expPerfAcc struct {
		users     int
		freqSum   float64
		volSum    float64
		wCount    int
		rpeSum    int
		rpeCount  int
	}
	perfMap := map[string]*expPerfAcc{
		"beginner":     {},
		"intermediate": {},
		"advanced":     {},
	}

	for _, u := range users {
		if u.Role == models.Admin {
			continue
		}
		clientTotal++
		expKey := string(u.Experience)
		if expKey == "" {
			expKey = "beginner"
		}
		expCounts[expKey]++

		objKey := string(u.Objetive)
		if objKey == "" {
			objKey = "maintain"
		}
		objCounts[objKey]++

		if !u.BirthDate.IsZero() {
			age := now.Year() - u.BirthDate.Year()
			switch {
			case age < 25:
				ageCounts["18-24"]++
			case age < 35:
				ageCounts["25-34"]++
			case age < 45:
				ageCounts["35-44"]++
			default:
				ageCounts["45+"]++
			}
		}

		if u.Weight > 0 && u.Height > 0 {
			hm := float64(u.Height) / 100.0
			if hm < 0.5 {
				hm = float64(u.Height)
			}
			if hm > 0 {
				bmiSum += float64(u.Weight) / (hm * hm)
				bmiCnt++
			}
		}

		acc, ok := perfMap[expKey]
		if !ok {
			acc = &expPerfAcc{}
			perfMap[expKey] = acc
		}
		acc.users++

		uw := workoutsByUser[u.ID.Hex()]
		if len(uw) > 0 {
			sort.Slice(uw, func(i, j int) bool { return uw[i].Date.Before(uw[j].Date) })
			span := now.Sub(uw[0].Date).Hours() / 24.0
			if span < 7 {
				acc.freqSum += float64(len(uw))
			} else {
				acc.freqSum += float64(len(uw)) / (span / 7.0)
			}
			for _, w := range uw {
				v := w.TotalVolume
				if v <= 0 {
					v = dto.ComputeWorkoutVolume(w.Exercises)
				}
				acc.volSum += v
				acc.wCount++
				if w.RPE > 0 {
					acc.rpeSum += w.RPE
					acc.rpeCount++
				}
			}
		}
	}

	denom := math.Max(1, float64(clientTotal))
	avgBMI := 0.0
	if bmiCnt > 0 {
		avgBMI = math.Round((bmiSum/float64(bmiCnt))*10) / 10
	}

	byExp := []dto.SegmentCountDTO{
		{Label: "Principiante", Key: "beginner", Count: expCounts["beginner"], Percentage: math.Round((float64(expCounts["beginner"])/denom)*1000) / 10},
		{Label: "Intermedio", Key: "intermediate", Count: expCounts["intermediate"], Percentage: math.Round((float64(expCounts["intermediate"])/denom)*1000) / 10},
		{Label: "Avanzado", Key: "advanced", Count: expCounts["advanced"], Percentage: math.Round((float64(expCounts["advanced"])/denom)*1000) / 10},
	}

	byObj := []dto.SegmentCountDTO{
		{Label: "Perder Peso", Key: "lose_weight", Count: objCounts["lose_weight"], Percentage: math.Round((float64(objCounts["lose_weight"])/denom)*1000) / 10},
		{Label: "Ganar Masa", Key: "gain_weight", Count: objCounts["gain_weight"], Percentage: math.Round((float64(objCounts["gain_weight"])/denom)*1000) / 10},
		{Label: "Mantener", Key: "maintain", Count: objCounts["maintain"], Percentage: math.Round((float64(objCounts["maintain"])/denom)*1000) / 10},
	}

	byAge := []dto.SegmentCountDTO{
		{Label: "18–24 años", Key: "18-24", Count: ageCounts["18-24"], Percentage: math.Round((float64(ageCounts["18-24"])/denom)*1000) / 10},
		{Label: "25–34 años", Key: "25-34", Count: ageCounts["25-34"], Percentage: math.Round((float64(ageCounts["25-34"])/denom)*1000) / 10},
		{Label: "35–44 años", Key: "35-44", Count: ageCounts["35-44"], Percentage: math.Round((float64(ageCounts["35-44"])/denom)*1000) / 10},
		{Label: "45+ años", Key: "45+", Count: ageCounts["45+"], Percentage: math.Round((float64(ageCounts["45+"])/denom)*1000) / 10},
	}

	order := []struct{ key, label string }{
		{"beginner", "Principiante"},
		{"intermediate", "Intermedio"},
		{"advanced", "Avanzado"},
	}
	var collective []dto.ExperienceCollectiveKPI
	for _, item := range order {
		acc := perfMap[item.key]
		avgFreq := 0.0
		if acc.users > 0 {
			avgFreq = math.Round((acc.freqSum/float64(acc.users))*10) / 10
		}
		avgVol := 0.0
		if acc.wCount > 0 {
			avgVol = math.Round(acc.volSum / float64(acc.wCount))
		}
		avgRPE := 0.0
		if acc.rpeCount > 0 {
			avgRPE = math.Round((float64(acc.rpeSum)/float64(acc.rpeCount))*10) / 10
		}
		collective = append(collective, dto.ExperienceCollectiveKPI{
			Experience:          item.label,
			UsersCount:          acc.users,
			AvgWeeklyWorkouts:   avgFreq,
			AvgVolumePerWorkout: avgVol,
			AvgRPE:              avgRPE,
		})
	}

	resDemo := &dto.AdminDemographicsDTO{
		PeakWindowSummary:    peakSummary,
		AvgBMI:               avgBMI,
		PeakHeatmap:          cells,
		ByExperience:         byExp,
		ByObjetive:           byObj,
		ByAgeRange:           byAge,
		ProgressByExperience: collective,
	}
	if a.Cache != nil {
		a.Cache.SetJSON(cacheKey, resDemo, repositories.CacheTTLAdminAnalytics)
	}
	return resDemo, nil
}
