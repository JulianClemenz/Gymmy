package services

import (
	"AppFitness/models"
	"AppFitness/repositories"
	"AppFitness/utils"
	"fmt"
	"log"
	"math"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

const DemoSeedWorkoutNotes = "Excelente sesión, cuidando la técnica y controlando el tempo."

var protectedDemoEmails = map[string]bool{
	"admin@gymmy.app":     true,
	"mateo@gymmy.app":     true,
	"valentina@gymmy.app": true,
	"lucas@gymmy.app":     true,
	"camila@gymmy.app":    true,
	"tomas@gymmy.app":     true,
	"julieta@gymmy.app":   true,
}

var protectedSeedExercises = map[string]bool{
	"Press de Banca Plano":           true,
	"Sentadilla Libre con Barra":     true,
	"Peso Muerto Rumano":             true,
	"Dominadas Pronas":               true,
	"Jalón al Pecho en Polea":        true,
	"Press Militar con Mancuernas":   true,
	"Elevaciones Laterales":          true,
	"Remo con Barra":                 true,
	"Prensa de Piernas 45°":          true,
	"Curl de Bíceps con Barra Z":     true,
	"Extensión de Tríceps en Polea":  true,
	"Plancha Abdominal Isométrica":   true,
	"HIIT en Cinta o AirBike":        true,
	"Movilidad Torácica y Cadera":    true,
	"Sentadilla Pistol Asistida":     true,
	"Turkish Get-Up con Kettlebell":  true,
}

var protectedSeedTemplates = map[string]bool{
	"Full Body Esencial":        true,
	"Upper Push & Hipertrofia":  true,
	"Pierna & Cadena Posterior": true,
	"Metabolic Burn & Cardio":   true,
}

func IsProtectedDemoEmail(email string) bool {
	return protectedDemoEmails[strings.ToLower(strings.TrimSpace(email))]
}

func IsProtectedSeedExercise(name string) bool {
	return protectedSeedExercises[strings.TrimSpace(name)]
}

func IsProtectedSeedTemplate(name string) bool {
	return protectedSeedTemplates[strings.TrimSpace(name)]
}

type SeedResultDTO struct {
	CreatedUsers     int    `json:"created_users"`
	CreatedExercises int    `json:"created_exercises"`
	CreatedTemplates int    `json:"created_templates"`
	CreatedRoutines  int    `json:"created_routines"`
	CreatedWorkouts  int    `json:"created_workouts"`
	Message          string `json:"message"`
}

type SeedService struct {
	UserRepo      repositories.UserRepositoryInterface
	ExerciseRepo  repositories.ExcerciseRepositoryInterface
	RoutineRepo   repositories.RoutineRepositoryInterface
	WorkoutRepo   repositories.WorkoutRepositoryInterface
	SessionRepo   repositories.SessionRepositoryInterface
}

func NewSeedService(
	userRepo repositories.UserRepositoryInterface,
	exerciseRepo repositories.ExcerciseRepositoryInterface,
	routineRepo repositories.RoutineRepositoryInterface,
	workoutRepo repositories.WorkoutRepositoryInterface,
	sessionRepo repositories.SessionRepositoryInterface,
) *SeedService {
	return &SeedService{
		UserRepo:     userRepo,
		ExerciseRepo: exerciseRepo,
		RoutineRepo:  routineRepo,
		WorkoutRepo:  workoutRepo,
		SessionRepo:  sessionRepo,
	}
}

// EnsureDemoSeed inserta datos demo realistas de forma idempotente sin eliminar documentos previos.
func (s *SeedService) EnsureDemoSeed() (*SeedResultDTO, error) {
	now := time.Now()
	res := &SeedResultDTO{}

	// 1. Admin demo + Usuarios demo variados
	defaultPass, err := utils.HashPassword("Gymmy1234")
	if err != nil {
		return nil, fmt.Errorf("error al hashear password seed: %w", err)
	}

	adminEmail := "admin@gymmy.app"
	adminUser, err := s.UserRepo.GetUserByEmail(adminEmail)
	if err != nil || adminUser.ID.IsZero() {
		newAdmin := models.User{
			ID:           primitive.NewObjectID(),
			Name:         "Sofía",
			LastName:     "Martínez",
			UserName:     "sofia_admin",
			Email:        adminEmail,
			Password:     defaultPass,
			BirthDate:    time.Date(1994, 5, 14, 0, 0, 0, 0, time.UTC),
			Role:         models.Admin,
			Weight:       62,
			Height:       168,
			Experience:   models.Advanced,
			Objetive:     models.Maintain,
			WeeklyGoal:   4,
			CreationDate: now.AddDate(0, -6, 0),
			EditionDate:  now,
		}
		if _, err := s.UserRepo.PostUser(newAdmin); err == nil {
			adminUser = newAdmin
			res.CreatedUsers++
		}
	}

	// Catálogo enriquecido de ejercicios (incluyendo 2 ejercicios huérfanos para analítica de catálogo)
	type seedEx struct {
		Name       string
		Desc       string
		Cat        models.CategoryLevel
		Muscle     string
		Diff       string
		Video      string
		Instr      string
	}

	catalog := []seedEx{
		{"Press de Banca Plano", "Ejercicio compuesto clave para el desarrollo de fuerza e hipertrofia pectoral.", models.Strength, "Pecho", "intermediate", "https://www.youtube.com/watch?v=rT7DgCr-3pg", "Retrae escápulas, apoya pies firmes, baja la barra al esternón controlando 2 segundos y empuja explosivo."},
		{"Sentadilla Libre con Barra", "Patrón dominante de rodilla fundamental para tren inferior y core.", models.Strength, "Piernas", "intermediate", "https://www.youtube.com/watch?v=ultWZbUMPL8", "Mantén el torso firme, inicia el descenso llevando cadera y rodillas en simultáneo hasta romper paralelo."},
		{"Peso Muerto Rumano", "Enfocado en cadena posterior: isquiotibiales, glúteos y erectores espinales.", models.Strength, "Piernas", "intermediate", "https://www.youtube.com/watch?v=JCXUYuzwNrM", "Desliza la barra pegada a los muslos llevando la cadera hacia atrás con espalda neutra."},
		{"Dominadas Pronas", "Tracción vertical con peso corporal para amplitud dorsal y fuerza de agarre.", models.Strength, "Espalda", "advanced", "https://www.youtube.com/watch?v=eGo4IYlbE5g", "Inicia deprimiendo escápulas y tracciona llevando el pecho hacia la barra sin balanceo."},
		{"Jalón al Pecho en Polea", "Excelente tracción vertical guiada adaptable a todos los niveles.", models.Strength, "Espalda", "beginner", "https://www.youtube.com/watch?v=CAwf7n6Luuc", "Inclina levemente el torso, lleva la barra a la clavícula enfocándote en bajar los codos."},
		{"Press Militar con Mancuernas", "Empuje vertical para deltoides anteriores, laterales y estabilidad escapular.", models.Strength, "Hombros", "beginner", "https://www.youtube.com/watch?v=qEwKCR5JCog", "Activa el abdomen, empuja las mancuernas sobre la cabeza sin arquear la zona lumbar."},
		{"Elevaciones Laterales", "Aislamiento puro del deltoides lateral para dar amplitud a los hombros.", models.Strength, "Hombros", "beginner", "https://www.youtube.com/watch?v=3VcKaXpzqRo", "Eleva los brazos hasta la línea de los hombros con codos levemente flexionados y descenso controlado."},
		{"Remo con Barra", "Tracción horizontal pesada para densidad de espalda media y dorsal.", models.Strength, "Espalda", "intermediate", "https://www.youtube.com/watch?v=FWJR5Ve8bnQ", "Torso a 45 grados, tracciona hacia el abdomen bajo apretando escápulas 1 segundo arriba."},
		{"Prensa de Piernas 45°", "Trabajo seguro de alto volumen para cuádriceps y glúteos.", models.Strength, "Piernas", "beginner", "https://www.youtube.com/watch?v=IZxyjW7MPJQ", "Apoya toda la espalda baja en el respaldo y baja sin despegar la cadera."},
		{"Curl de Bíceps con Barra Z", "Aislamiento clásico de flexores de codo cuidando las muñecas.", models.Strength, "Brazos", "beginner", "https://www.youtube.com/watch?v=kwG2ipFRgfo", "Mantén codos pegados al costado del cuerpo evitando impulsar con la cadera."},
		{"Extensión de Tríceps en Polea", "Aislamiento de las tres cabezas del tríceps con tensión continua.", models.Strength, "Brazos", "beginner", "https://www.youtube.com/watch?v=2-LAMcpzODU", "Fija los codos y extiende por completo los antebrazos separando la cuerda al final."},
		{"Plancha Abdominal Isométrica", "Estabilidad lumbopélvica y resistencia de zona media.", models.Balance, "Core", "beginner", "https://www.youtube.com/watch?v=pSHjTRCQxIw", "Alinea hombros, cadera y tobillos contrayendo glúteos y abdomen de forma constante."},
		{"HIIT en Cinta o AirBike", "Intervalos de alta intensidad para capacidad cardiovascular y gasto calórico.", models.Cardio, "Cuerpo Completo", "intermediate", "https://www.youtube.com/watch?v=ml6cT4AZdqI", "Alterna 30 segundos a alta intensidad con 60 segundos de recuperación activa durante 12-15 minutos."},
		{"Movilidad Torácica y Cadera", "Secuencia dinámica de flexibilidad para prevención de lesiones y postura.", models.Flexibility, "Cuerpo Completo", "beginner", "https://www.youtube.com/watch?v=L_xrDAtykMI", "Realiza rotaciones suaves acompañando cada apertura con exhalaciones profundas."},
		// 2 ejercicios "huérfanos" (sin uso en rutinas ni workouts para que el Admin los detecte)
		{"Sentadilla Pistol Asistida", "Equilibrio unilateral avanzado y control articular de tobillo y cadera.", models.Balance, "Piernas", "advanced", "https://www.youtube.com/watch?v=vq5-vdgJc0I", "Baja en una sola pierna manteniendo el brazo contrario extendido al frente."},
		{"Turkish Get-Up con Kettlebell", "Estabilidad global, coordinación y fuerza de hombro en múltiples planos.", models.Balance, "Cuerpo Completo", "advanced", "https://www.youtube.com/watch?v=0bWRPC49-KI", "Mantén la vista en la pesa rusa durante cada transición desde el suelo hasta quedar de pie."},
	}

	existingExercises, _ := s.ExerciseRepo.GetExcercises()
	exByName := make(map[string]models.Excercise)
	for _, e := range existingExercises {
		exByName[e.Name] = e
	}

	for _, item := range catalog {
		if _, ok := exByName[item.Name]; !ok {
			newEx := models.Excercise{
				ID:              primitive.NewObjectID(),
				Name:            item.Name,
				Description:     item.Desc,
				CreatorUserID:   adminUser.ID,
				Category:        item.Cat,
				MainMuscleGroup: item.Muscle,
				DifficultLevel:  item.Diff,
				Example:         item.Video,
				Instructions:    item.Instr,
				CreationDate:    now.AddDate(0, -5, 0),
				EditionDate:     now.AddDate(0, -5, 0),
			}
			if _, err := s.ExerciseRepo.PostExcercise(newEx); err == nil {
				exByName[item.Name] = newEx
				res.CreatedExercises++
			}
		}
	}

	// 2. Plantillas Oficiales del Admin
	existingTemplates, _ := s.RoutineRepo.GetTemplateRoutines()
	tplByName := make(map[string]*models.Routine)
	for _, t := range existingTemplates {
		tplByName[t.Name] = t
	}

	type tplDef struct {
		Name  string
		Desc  string
		Exp   models.ExperienceLevel
		Obj   models.ObjetiveLevel
		Items []struct {
			ExName string
			Series int
			Reps   int
			Weight string
			Rest   int
		}
	}

	templates := []tplDef{
		{
			Name: "Full Body Esencial",
			Desc: "Ideal para construir base técnica, activar todo el cuerpo 3 veces por semana y ganar constancia.",
			Exp:  models.Beginner,
			Obj:  models.Maintain,
			Items: []struct {
				ExName string
				Series int
				Reps   int
				Weight string
				Rest   int
			}{
				{"Prensa de Piernas 45°", 3, 12, "60", 90},
				{"Jalón al Pecho en Polea", 3, 12, "35", 75},
				{"Press Militar con Mancuernas", 3, 10, "12", 75},
				{"Plancha Abdominal Isométrica", 3, 45, "0", 60},
				{"Movilidad Torácica y Cadera", 2, 10, "0", 45},
			},
		},
		{
			Name: "Upper Push & Hipertrofia",
			Desc: "Foco en sobrecarga progresiva de pectorales, hombros y tríceps para ganancia muscular.",
			Exp:  models.Intermediate,
			Obj:  models.GainWeight,
			Items: []struct {
				ExName string
				Series int
				Reps   int
				Weight string
				Rest   int
			}{
				{"Press de Banca Plano", 4, 8, "70", 120},
				{"Press Militar con Mancuernas", 4, 10, "18", 90},
				{"Elevaciones Laterales", 3, 15, "10", 60},
				{"Extensión de Tríceps en Polea", 3, 12, "25", 60},
			},
		},
		{
			Name: "Pierna & Cadena Posterior",
			Desc: "Sesión intensa de fuerza estructural combinando patrones de rodilla, cadera y zona media.",
			Exp:  models.Intermediate,
			Obj:  models.GainWeight,
			Items: []struct {
				ExName string
				Series int
				Reps   int
				Weight string
				Rest   int
			}{
				{"Sentadilla Libre con Barra", 4, 6, "85", 150},
				{"Peso Muerto Rumano", 4, 10, "75", 120},
				{"Prensa de Piernas 45°", 3, 12, "120", 90},
				{"Plancha Abdominal Isométrica", 3, 60, "0", 60},
			},
		},
		{
			Name: "Metabolic Burn & Cardio",
			Desc: "Circuito dinámico que combina tracción, tren inferior y HIIT para maximizar oxidación calórica.",
			Exp:  models.Beginner,
			Obj:  models.LoseWeight,
			Items: []struct {
				ExName string
				Series int
				Reps   int
				Weight string
				Rest   int
			}{
				{"Prensa de Piernas 45°", 3, 15, "50", 60},
				{"Jalón al Pecho en Polea", 3, 15, "30", 60},
				{"HIIT en Cinta o AirBike", 4, 12, "0", 60},
				{"Movilidad Torácica y Cadera", 2, 12, "0", 45},
			},
		},
	}

	for _, td := range templates {
		if _, exists := tplByName[td.Name]; !exists {
			var list []models.ExcerciseInRoutine
			for _, it := range td.Items {
				if ex, ok := exByName[it.ExName]; ok {
					list = append(list, models.ExcerciseInRoutine{
						ExcerciseID:  ex.ID,
						Series:       it.Series,
						Repetitions:  it.Reps,
						Weight:       it.Weight,
						RestSeconds:  it.Rest,
						CreationDate: now.AddDate(0, -4, 0),
					})
				}
			}
			tpl := models.Routine{
				ID:               primitive.NewObjectID(),
				Name:             td.Name,
				Description:      td.Desc,
				CreatorUserID:    adminUser.ID,
				IsTemplate:       true,
				TargetExperience: td.Exp,
				TargetObjetive:   td.Obj,
				ExcerciseList:    list,
				CreationDate:     now.AddDate(0, -4, 0),
				EditionDate:      now.AddDate(0, -2, 0),
			}
			if _, err := s.RoutineRepo.PostRoutine(tpl); err == nil {
				tplCopy := tpl
				tplByName[td.Name] = &tplCopy
				res.CreatedTemplates++
			}
		}
	}

	// 3. Usuarios clientes demo con progresos distintos (constantes, avanzados y en riesgo de abandono)
	type demoClient struct {
		Name        string
		Last        string
		User        string
		Email       string
		BirthYear   int
		StartWeight float32
		EndWeight   float32
		Height      float32
		Exp         models.ExperienceLevel
		Obj         models.ObjetiveLevel
		Goal        int
		DaysCreated int
		WorkoutDays []int // días atrás en los que entrenó
		TemplateRef string
	}

	clients := []demoClient{
		{
			Name: "Mateo", Last: "Gómez", User: "mateo_fit", Email: "mateo@gymmy.app",
			BirthYear: 1998, StartWeight: 74.0, EndWeight: 77.4, Height: 178,
			Exp: models.Intermediate, Obj: models.GainWeight, Goal: 4, DaysCreated: 85,
			WorkoutDays: []int{78, 75, 72, 69, 65, 62, 58, 55, 51, 48, 44, 41, 37, 34, 30, 27, 24, 21, 18, 15, 13, 10, 8, 6, 4, 2, 1},
			TemplateRef: "Upper Push & Hipertrofia",
		},
		{
			Name: "Valentina", Last: "Ruiz", User: "valen_active", Email: "valentina@gymmy.app",
			BirthYear: 2001, StartWeight: 68.5, EndWeight: 64.2, Height: 164,
			Exp: models.Beginner, Obj: models.LoseWeight, Goal: 3, DaysCreated: 70,
			WorkoutDays: []int{64, 60, 56, 52, 49, 45, 41, 38, 34, 30, 26, 22, 19, 15, 12, 9, 5, 2},
			TemplateRef: "Metabolic Burn & Cardio",
		},
		{
			Name: "Lucas", Last: "Fernández", User: "lucas_power", Email: "lucas@gymmy.app",
			BirthYear: 1992, StartWeight: 84.0, EndWeight: 84.6, Height: 182,
			Exp: models.Advanced, Obj: models.Maintain, Goal: 4, DaysCreated: 95,
			WorkoutDays: []int{88, 84, 80, 76, 72, 68, 64, 60, 56, 52, 48, 44, 40, 36, 32, 28, 24, 20, 16, 12, 8, 5, 3},
			TemplateRef: "Pierna & Cadena Posterior",
		},
		{
			// Usuario en riesgo de abandono (Churn Risk: entrenaba seguido pero frenó hace 22 días, aunque abrió sesión hace 3 días)
			Name: "Camila", Last: "Torres", User: "cami_torres", Email: "camila@gymmy.app",
			BirthYear: 1999, StartWeight: 61.0, EndWeight: 60.2, Height: 162,
			Exp: models.Beginner, Obj: models.LoseWeight, Goal: 3, DaysCreated: 65,
			WorkoutDays: []int{60, 56, 52, 48, 43, 39, 34, 29, 25, 22},
			TemplateRef: "Full Body Esencial",
		},
		{
			// Otro usuario en riesgo (entrenó pocas veces y frenó hace 19 días)
			Name: "Tomás", Last: "Pereyra", User: "tomas_p", Email: "tomas@gymmy.app",
			BirthYear: 1989, StartWeight: 91.0, EndWeight: 89.8, Height: 176,
			Exp: models.Beginner, Obj: models.LoseWeight, Goal: 3, DaysCreated: 45,
			WorkoutDays: []int{40, 36, 31, 24, 19},
			TemplateRef: "Full Body Esencial",
		},
		{
			// Usuario registrado que aún no completó su primer workout (para el Embudo de Activación)
			Name: "Julieta", Last: "Sosa", User: "juli_sosa", Email: "julieta@gymmy.app",
			BirthYear: 2003, StartWeight: 57.5, EndWeight: 57.5, Height: 165,
			Exp: models.Beginner, Obj: models.Maintain, Goal: 3, DaysCreated: 8,
			WorkoutDays: []int{},
			TemplateRef: "",
		},
	}

	peakHours := []int{18, 19, 20, 8, 9, 19, 18, 17, 20, 10}

	for idx, dc := range clients {
		existingU, err := s.UserRepo.GetUserByEmail(dc.Email)
		if err == nil && !existingU.ID.IsZero() {
			continue // Ya sembrado previamente, no duplicar
		}

		// Generar curva realista de WeightHistory
		var wh []models.WeightEntry
		steps := 6
		for step := 0; step <= steps; step++ {
			progress := float32(step) / float32(steps)
			daysAgo := int(float32(dc.DaysCreated) * (1.0 - progress))
			wVal := dc.StartWeight + (dc.EndWeight-dc.StartWeight)*progress
			wVal = float32(math.Round(float64(wVal)*10) / 10)
			wh = append(wh, models.WeightEntry{
				Date:   now.AddDate(0, 0, -daysAgo),
				Weight: wVal,
			})
		}

		uModel := models.User{
			ID:            primitive.NewObjectID(),
			Name:          dc.Name,
			LastName:      dc.Last,
			UserName:      dc.User,
			Email:         dc.Email,
			Password:      defaultPass,
			BirthDate:     time.Date(dc.BirthYear, time.Month((idx%12)+1), 12, 0, 0, 0, 0, time.UTC),
			Role:          models.Client,
			Weight:        dc.EndWeight,
			Height:        dc.Height,
			Experience:    dc.Exp,
			Objetive:      dc.Obj,
			WeeklyGoal:    dc.Goal,
			WeightHistory: wh,
			CreationDate:  now.AddDate(0, 0, -dc.DaysCreated),
			EditionDate:   now.AddDate(0, 0, -1),
		}

		if _, err := s.UserRepo.PostUser(uModel); err != nil {
			log.Printf("Seed warning usuario %s: %v", dc.Email, err)
			continue
		}
		res.CreatedUsers++

		// Crear sesión reciente para mostrar actividad
		sessActive := len(dc.WorkoutDays) > 0 && dc.WorkoutDays[len(dc.WorkoutDays)-1] <= 7
		lastLoginDays := 1
		if !sessActive {
			lastLoginDays = 4 + idx
		}
		_ = func() error {
			_, sErr := s.SessionRepo.PostSession(models.Session{
				ID:        primitive.NewObjectID(),
				UserID:    uModel.ID,
				CreatedAt: now.AddDate(0, 0, -lastLoginDays),
				ExpiresAt: func() time.Time {
					if sessActive {
						return now.Add(72 * time.Hour)
					}
					return now.Add(-24 * time.Hour)
				}(),
				IsActive: sessActive,
			})
			return sErr
		}()

		if dc.TemplateRef == "" {
			continue
		}
		tpl, ok := tplByName[dc.TemplateRef]
		if !ok {
			continue
		}

		// Clonar rutina personal para este usuario
		clonedID := tpl.ID
		userRoutine := models.Routine{
			ID:            primitive.NewObjectID(),
			Name:          tpl.Name,
			Description:   tpl.Description,
			CreatorUserID: uModel.ID,
			IsTemplate:    false,
			ClonedFromID:  &clonedID,
			ExcerciseList: tpl.ExcerciseList,
			CreationDate:  now.AddDate(0, 0, -(dc.DaysCreated - 1)),
			EditionDate:   now.AddDate(0, 0, -2),
		}
		if _, err := s.RoutineRepo.PostRoutine(userRoutine); err != nil {
			continue
		}
		res.CreatedRoutines++

		// Si es Mateo, darle una segunda rutina de Piernas para variedad muscular en radar
		var secondRoutine *models.Routine
		if dc.Email == "mateo@gymmy.app" {
			if legTpl, okLeg := tplByName["Pierna & Cadena Posterior"]; okLeg {
				legCloneID := legTpl.ID
				sr := models.Routine{
					ID:            primitive.NewObjectID(),
					Name:          "Día de Pierna & Fuerza",
					Description:   legTpl.Description,
					CreatorUserID: uModel.ID,
					IsTemplate:    false,
					ClonedFromID:  &legCloneID,
					ExcerciseList: legTpl.ExcerciseList,
					CreationDate:  now.AddDate(0, 0, -80),
					EditionDate:   now.AddDate(0, 0, -5),
				}
				if _, err := s.RoutineRepo.PostRoutine(sr); err == nil {
					secondRoutine = &sr
					res.CreatedRoutines++
				}
			}
		}

		// Crear Workouts históricos con sobrecarga progresiva real
		totalSessions := len(dc.WorkoutDays)
		for wIdx, dAgo := range dc.WorkoutDays {
			activeRoutine := &userRoutine
			if secondRoutine != nil && wIdx%3 == 1 {
				activeRoutine = secondRoutine
			}

			hour := peakHours[(wIdx+idx)%len(peakHours)]
			wDate := time.Date(now.Year(), now.Month(), now.Day(), hour, 15+(wIdx%30), 0, 0, now.Location()).AddDate(0, 0, -dAgo)

			progressionFactor := 1.0 + (float64(wIdx)/math.Max(1, float64(totalSessions)))*0.22
			var wExercises []models.WorkoutExercise
			var totalVol float64

			for exIdx, rEx := range activeRoutine.ExcerciseList {
				// Simular que a veces saltean el último ejercicio de movilidad/plancha (para métrica Admin "Intención vs Realidad")
				if exIdx == len(activeRoutine.ExcerciseList)-1 && wIdx%3 == 0 {
					continue
				}

				var baseW float64 = 20
				fmt.Sscanf(rEx.Weight, "%f", &baseW)

				exDB, _ := s.ExerciseRepo.GetExcerciseByID(rEx.ExcerciseID.Hex())
				var sets []models.WorkoutSet
				for sNum := 1; sNum <= rEx.Series; sNum++ {
					actualWeight := 0.0
					if baseW > 0 {
						actualWeight = math.Round((baseW*progressionFactor)/2.5) * 2.5
					}
					actualReps := rEx.Repetitions
					if wIdx >= totalSessions-2 {
						// En las últimas 2 sesiones superan objetivo para disparar sugerencia de sobrecarga progresiva!
						actualReps = rEx.Repetitions + 1
					}
					sets = append(sets, models.WorkoutSet{
						SetNumber:   sNum,
						Repetitions: actualReps,
						Weight:      actualWeight,
					})
					effectiveW := actualWeight
					if effectiveW == 0 {
						effectiveW = 1 // peso corporal simbólico mínimo o 0 para tonelaje
					}
					if actualWeight > 0 {
						totalVol += float64(actualReps) * actualWeight
					}
				}

				wExercises = append(wExercises, models.WorkoutExercise{
					ExcerciseID:   rEx.ExcerciseID,
					ExcerciseName: exDB.Name,
					Sets:          sets,
				})
			}

			workout := models.Workout{
				ID:              primitive.NewObjectID(),
				UserID:          uModel.ID,
				RoutineID:       activeRoutine.ID,
				RoutineName:     activeRoutine.Name,
				Exercises:       wExercises,
				DurationSeconds: 2700 + (wIdx%5)*300, // 45 a 65 min
				RPE:             7 + (wIdx % 3),       // RPE 7-9
				Notes:           DemoSeedWorkoutNotes,
				TotalVolume:     math.Round(totalVol*10) / 10,
				Date:            wDate,
			}
			if _, err := s.WorkoutRepo.PostWorkout(workout); err == nil {
				res.CreatedWorkouts++
			}
		}
	}

	res.Message = fmt.Sprintf(
		"Seed verificado: +%d usuarios, +%d ejercicios, +%d plantillas, +%d rutinas, +%d entrenamientos (credenciales demo: mateo@gymmy.app / admin@gymmy.app con clave Gymmy1234)",
		res.CreatedUsers, res.CreatedExercises, res.CreatedTemplates, res.CreatedRoutines, res.CreatedWorkouts,
	)
	return res, nil
}
