package main

import (
	"AppFitness/handlers"
	"AppFitness/middleware"
	"AppFitness/repositories"
	"AppFitness/services"
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	fmt.Println("Iniciando Gymmy Backend...")

	// 1. Conexión a la Base de Datos
	db := repositories.NewMongoDB()

	defer func() {
		log.Println("Cerrando conexion con MongoDB...")
		if err := db.Disconnect(); err != nil {
			log.Fatalf("Error al desconectar MongoDB: %v", err)
		}
	}()
	log.Println("Conectado a MongoDB exitosamente.")

	// 2. Repositorios
	userRepo := repositories.NewUserRepository(db)
	sessionRepo := repositories.NewSessionRepository(db)
	exerciseRepo := repositories.NewExcerciseRepository(db)
	routineRepo := repositories.NewRoutineRepository(db)
	workoutRepo := repositories.NewWorkoutRepository(db)

	// 3. Servicios
	authService := services.NewAuthService(userRepo, sessionRepo)
	userService := services.NewUserService(userRepo)
	exerciseService := services.NewExcerciseService(exerciseRepo, userRepo)
	routineService := services.NewRoutineService(routineRepo, exerciseRepo, userRepo)
	workoutService := services.NewWorkoutService(workoutRepo, routineRepo, userRepo, exerciseRepo)
	adminService := services.NewAdminService(userRepo, exerciseRepo, routineRepo, sessionRepo, workoutRepo)
	seedService := services.NewSeedService(userRepo, exerciseRepo, routineRepo, workoutRepo, sessionRepo)

	// Semilla idempotente inicial (conserva tus datos existentes y asegura datos demo para gráficos)
	if seedRes, err := seedService.EnsureDemoSeed(); err != nil {
		log.Printf("Aviso seed inicial: %v", err)
	} else {
		log.Println(seedRes.Message)
	}

	// 4. Handlers
	authHandler := handlers.NewAuthHandler(authService)
	userHandler := handlers.NewUserHandler(userService)
	exerciseHandler := handlers.NewExerciseHandler(exerciseService)
	routineHandler := handlers.NewRoutineHandler(routineService)
	workoutHandler := handlers.NewWorkoutHadler(workoutService)
	adminHandler := handlers.NewAdminHandler(adminService)

	router := gin.Default()
	router.Use(middleware.CORSMiddleware())

	// Archivos estáticos y templates legacy preservados por compatibilidad
	router.Static("/statics", "./statics")
	router.LoadHTMLGlob("templates/*")

	router.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", nil)
	})
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "app": "Gymmy"})
	})

	// Rutas Públicas (Autenticación y Registro)
	router.POST("/register", userHandler.PostUser)
	router.POST("/login", authHandler.PostLogin)
	router.POST("/logout", authHandler.PostLogout)
	router.POST("/refresh", authHandler.PostRefresh)

	api := router.Group("/api")
	api.Use(middleware.AuthMiddleware())

	// Perfil y evolución corporal
	userRoutes := api.Group("/users")
	{
		userRoutes.GET("/:id", userHandler.GetUserByID)
		userRoutes.PUT("/:id", userHandler.PutUser)
		userRoutes.POST("/:id/weight", userHandler.PostWeightEntry)
		userRoutes.POST("/:id/password", userHandler.PasswordModify)
	}

	// Catálogo de ejercicios y recomendador
	exerciseRoutes := api.Group("/exercises")
	{
		exerciseRoutes.GET("", exerciseHandler.GetExcercises)
		exerciseRoutes.GET("/", exerciseHandler.GetExcercises)
		exerciseRoutes.GET("/filter", exerciseHandler.GetByFilters)
		exerciseRoutes.GET("/recommended", exerciseHandler.GetRecommended)
		exerciseRoutes.GET("/:id", exerciseHandler.GetExcerciseByID)

		adminExercise := exerciseRoutes.Group("")
		adminExercise.Use(middleware.CheckAdmin())
		{
			adminExercise.POST("", exerciseHandler.PostExcercise)
			adminExercise.POST("/", exerciseHandler.PostExcercise)
			adminExercise.PUT("/:id", exerciseHandler.PutExcercise)
			adminExercise.DELETE("/:id", exerciseHandler.DeleteExcercise)
		}
	}

	// Rutinas personales y plantillas oficiales clonables
	routineRoutes := api.Group("/routines")
	{
		routineRoutes.GET("/templates", routineHandler.GetTemplates)

		userRoutineRoutes := routineRoutes.Group("")
		userRoutineRoutes.Use(middleware.CheckUser())
		{
			userRoutineRoutes.POST("", routineHandler.PostRoutine)
			userRoutineRoutes.POST("/", routineHandler.PostRoutine)
			userRoutineRoutes.GET("", routineHandler.GetRoutines)
			userRoutineRoutes.GET("/", routineHandler.GetRoutines)
			userRoutineRoutes.POST("/:id/clone", routineHandler.CloneTemplate)
			userRoutineRoutes.GET("/:id", routineHandler.GetRoutineByID)
			userRoutineRoutes.PUT("/:id", routineHandler.PutRoutine)
			userRoutineRoutes.DELETE("/:id", routineHandler.DeleteRoutine)

			userRoutineRoutes.POST("/:id/exercises", routineHandler.AddExcerciseToRoutine)
			userRoutineRoutes.PUT("/:id/exercises/:exercise_id", routineHandler.UpdateExerciseInRoutine)
			userRoutineRoutes.DELETE("/exercises", routineHandler.RemoveExerciseFromRoutine)
		}
	}

	// Seguimiento de entrenamientos (Workouts) y Progreso 360°
	workoutRoutes := api.Group("/workouts")
	workoutRoutes.Use(middleware.CheckUser())
	{
		workoutRoutes.GET("", workoutHandler.GetWorkouts)
		workoutRoutes.GET("/", workoutHandler.GetWorkouts)
		workoutRoutes.GET("/stats", workoutHandler.GetWorkoutStats)
		workoutRoutes.GET("/analytics", workoutHandler.GetAdvancedAnalytics)
		workoutRoutes.GET("/prefill/:id_routine", workoutHandler.GetWorkoutPrefill)
		workoutRoutes.POST("/:id_routine", workoutHandler.PostWorkout)
		workoutRoutes.GET("/:id", workoutHandler.GetWorkoutByID)
		workoutRoutes.DELETE("/:id", workoutHandler.DeleteWorkout)
	}

	// Consola de Administración 360°
	adminRoutes := api.Group("/admin")
	adminRoutes.Use(middleware.CheckAdmin())
	{
		adminRoutes.GET("/users", userHandler.GetUsers)
		adminRoutes.GET("/stats/users", adminHandler.GetLogs)
		adminRoutes.GET("/stats/exercises", adminHandler.GetGlobalStats)

		// Nuevas analíticas avanzadas
		adminRoutes.GET("/analytics/overview", adminHandler.GetOverviewAnalytics)
		adminRoutes.GET("/analytics/catalog", adminHandler.GetCatalogAnalytics)
		adminRoutes.GET("/analytics/demographics", adminHandler.GetDemographicsAnalytics)
		adminRoutes.POST("/seed", adminHandler.PostSeed)

		// Gestión de Plantillas Oficiales de Rutinas
		adminRoutes.GET("/templates", routineHandler.GetTemplates)
		adminRoutes.POST("/templates", routineHandler.PostAdminTemplate)
		adminRoutes.PUT("/templates/:id", routineHandler.PutRoutine)
		adminRoutes.DELETE("/templates/:id", routineHandler.DeleteRoutine)
	}

	log.Println("Servidor Gymmy escuchando en http://localhost:8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatalf("Error al iniciar el servidor Gin: %v", err)
	}
}
