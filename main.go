package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"go_backend/internal/attendance"
	"go_backend/internal/leave"
	"go_backend/internal/onboarding"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {

	// Load environment variables
	_ = godotenv.Load()

	// Get database URL
	databaseURL := os.Getenv("DATABASE_URL")

	if databaseURL == "" {
		log.Fatal("DATABASE_URL is missing")
	}

	// Get AES key
	aesKey := []byte(os.Getenv("AES_KEY"))

	if len(aesKey) != 16 && len(aesKey) != 24 && len(aesKey) != 32 {
		log.Fatal("Invalid AES key length")
	}

	// Connect to Neon using GORM
	db, err := gorm.Open(
		postgres.New(postgres.Config{
			DSN:                  databaseURL,
			PreferSimpleProtocol: true,
		}),
		&gorm.Config{
			TranslateError: true,
		},
	)

	if err != nil {
		log.Fatal("Database connection failed:", err)
	}

	// Verify database connection
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}

	if err := sqlDB.Ping(); err != nil {
		log.Fatal(err)
	}

	defer sqlDB.Close()

	log.Println("Connected to Neon successfully!")

	// Initialize attendance layers
	attendanceRepo := attendance.NewAttendanceRepo(db)
	attendanceSvc := attendance.NewAttendanceService(attendanceRepo)
	attendanceHandler := attendance.NewAttendanceHandler(attendanceSvc)

	// Initialize onboarding layers
	onboardingRepo := onboarding.NewOnboardingRepo(db)
	onboardingService := onboarding.NewOnboardingService(onboardingRepo)
	onboardingHandler := onboarding.NewOnboardingHandler(
		onboardingService,
		aesKey,
	)

	// Initialize leave layers
	leaveRepo := leave.NewLeaveRepo(db)
	leaveService := leave.NewLeaveService(leaveRepo)
	leaveHandler := leave.NewLeaveHandler(leaveService)

	// Initialize Gin router
	router := gin.Default()

	err = router.SetTrustedProxies(nil)
	if err != nil {
		log.Fatal(err)
	}

	// Attendance routes
	router.POST(
		"/attendance/clock-in",
		attendance.AuthMiddleware(),
		attendanceHandler.ClockIn,
	)

	router.POST(
		"/attendance/clock-out",
		attendance.AuthMiddleware(),
		attendanceHandler.ClockOut,
	)

	router.GET(
		"/attendance/today",
		attendance.AuthMiddleware(),
		attendanceHandler.GetToday,
	)

	router.GET(
		"/attendance/regularization/balance",
		attendance.AuthMiddleware(),
		attendanceHandler.GetRegularizationBalance,
	)

	// Onboarding routes
	router.GET(
		"/onboarding/profile",
		attendance.AuthMiddleware(),
		onboardingHandler.GetFullProfile,
	)

	router.PUT(
		"/onboarding/identity",
		attendance.AuthMiddleware(),
		onboardingHandler.SaveIdentity,
	)

	router.GET(
		"/onboarding/completion",
		attendance.AuthMiddleware(),
		onboardingHandler.GetCompletion,
	)

	router.PUT(
		"/onboarding/profile/contact",
		attendance.AuthMiddleware(),
		onboardingHandler.UpdateContact,
	)

	router.PUT(
		"/onboarding/profile/primary",
		attendance.AuthMiddleware(),
		onboardingHandler.UpdatePrimaryDetails,
	)

	// Leave routes
	router.GET("/leave/types", leaveHandler.GetAllTypes)

	router.GET(
		"/leave/balance",
		attendance.AuthMiddleware(),
		leaveHandler.GetBalance,
	)

	router.GET(
		"/leave/history",
		attendance.AuthMiddleware(),
		leaveHandler.GetLeaveHistory,
	)

	router.GET(
		"/leave/pending",
		attendance.AuthMiddleware(),
		leaveHandler.GetPendingLeaves,
	)

	// Print registered routes
	for _, route := range router.Routes() {
		log.Println("REGISTERED ROUTE:", route.Method, route.Path)
	}

	// Start server
	log.Println("Server running on port 8080")

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
