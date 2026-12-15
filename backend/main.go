package main

import (
	"AppFitness/config"
	"AppFitness/docs"
	"AppFitness/handlers"
	"AppFitness/middleware"
	"AppFitness/repositories"
	"AppFitness/services"
	"AppFitness/utils"
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	fmt.Println("Iniciando Gymmy Backend...")

	// 0. Configuración y Secretos
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Error de configuración: %v", err)
	}
	gin.SetMode(cfg.GinMode)
	utils.ConfigureJWT(cfg.JWTSecret, cfg.AccessTokenTTL)

	// 1. Conexión a la Base de Datos e Índices
	db, err := repositories.NewMongoDBWithConfig(cfg.MongoURI, cfg.MongoDBName)
	if err != nil {
		log.Fatalf("No se pudo conectar a MongoDB: %v", err)
	}
	log.Printf("Conectado a MongoDB exitosamente (DB: %s).", repositories.DatabaseName)

	if err := repositories.EnsureIndexes(db); err != nil {
		log.Printf("Aviso al verificar índices de MongoDB: %v", err)
	} else {
		log.Println("Índices de MongoDB verificados correctamente.")
	}

	// 1b. Caché Distribuida (Upstash Redis opcional con fallback transparente a MongoDB)
	cacheClient := repositories.NewRedisCache(cfg.RedisURL)

	// 2. Repositorios
	userRepo := repositories.NewUserRepository(db)
	sessionRepo := repositories.NewSessionRepository(db)
	exerciseRepo := repositories.NewExcerciseRepository(db)
	routineRepo := repositories.NewRoutineRepository(db)
	workoutRepo := repositories.NewWorkoutRepository(db)

	// 3. Servicios (con Cache-Aside e invalidación por eventos)
	authService := services.NewAuthService(userRepo, sessionRepo)
	userService := services.NewUserService(userRepo).WithCache(cacheClient)
	exerciseService := services.NewExcerciseService(exerciseRepo, userRepo).WithCache(cacheClient)
	routineService := services.NewRoutineService(routineRepo, exerciseRepo, userRepo).WithCache(cacheClient)
	workoutService := services.NewWorkoutService(workoutRepo, routineRepo, userRepo, exerciseRepo).WithCache(cacheClient)
	adminService := services.NewAdminService(userRepo, exerciseRepo, routineRepo, sessionRepo, workoutRepo).WithCache(cacheClient)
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
	healthHandler := handlers.NewHealthHandler(db, cacheClient)

	router := gin.Default()
	_ = router.SetTrustedProxies(nil)
	router.Use(middleware.CORSMiddleware(cfg.AllowedOrigins...))

	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"app":     "Gymmy API",
			"version": "2.0.0",
			"status":  "online",
			"health":  "/health",
			"docs":    "/swagger",
		})
	})

	router.GET("/health", healthHandler.Check)
	router.HEAD("/health", healthHandler.Check)
	docs.RegisterRoutes(router)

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

		// Analíticas avanzadas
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

	// 5. Servidor HTTP con Graceful Shutdown (SIGINT / SIGTERM para Render y Docker)
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	sigCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("Servidor Gymmy escuchando en puerto :%s (modo: %s)", cfg.Port, cfg.GinMode)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Error al iniciar el servidor HTTP: %v", err)
		}
	}()

	<-sigCtx.Done()
	log.Println("Señal de apagado recibida, drenando conexiones HTTP...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("Aviso al cerrar servidor HTTP: %v", err)
	}

	log.Println("Cerrando conexiones de Caché y MongoDB...")
	if err := cacheClient.Close(); err != nil {
		log.Printf("Aviso al cerrar caché Redis: %v", err)
	}
	if err := db.Disconnect(); err != nil {
		log.Printf("Error al desconectar MongoDB: %v", err)
	}
	log.Println("Gymmy Backend detenido correctamente.")
}
