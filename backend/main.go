package main

import (
	"commuter-shuttle/database"
	"commuter-shuttle/handlers"
	"commuter-shuttle/middleware"
	"commuter-shuttle/seed"
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8538"
	}

	database.InitDB()
	seed.SeedAll()

	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	r.Use(middleware.CORSMiddleware())

	api := r.Group("/api")
	{
		api.POST("/auth/login", handlers.Login)

		auth := api.Group("")
		auth.Use(middleware.AuthMiddleware())
		{
			auth.GET("/auth/me", handlers.GetCurrentUser)

			auth.GET("/routes", handlers.GetRoutes)
			auth.GET("/routes/:id", handlers.GetRoute)
			auth.POST("/routes", handlers.CreateRoute)
			auth.PUT("/routes/:id", handlers.UpdateRoute)
			auth.DELETE("/routes/:id", handlers.DeleteRoute)

			auth.GET("/stops", handlers.GetStops)
			auth.POST("/stops", handlers.CreateStop)
			auth.PUT("/stops/:id", handlers.UpdateStop)
			auth.DELETE("/stops/:id", handlers.DeleteStop)

			auth.GET("/vehicles", handlers.GetVehicles)
			auth.POST("/vehicles", handlers.CreateVehicle)
			auth.PUT("/vehicles/:id", handlers.UpdateVehicle)
			auth.DELETE("/vehicles/:id", handlers.DeleteVehicle)

			auth.GET("/shifts", handlers.GetShifts)
			auth.GET("/shifts/:id", handlers.GetShift)
			auth.POST("/shifts", handlers.CreateShift)
			auth.PUT("/shifts/:id", handlers.UpdateShift)
			auth.DELETE("/shifts/:id", handlers.DeleteShift)

			auth.GET("/employees", handlers.GetEmployees)
			auth.GET("/employees/:id", handlers.GetEmployee)
			auth.POST("/employees", handlers.CreateEmployee)
			auth.PUT("/employees/:id", handlers.UpdateEmployee)
			auth.DELETE("/employees/:id", handlers.DeleteEmployee)

			auth.GET("/demands", handlers.GetDemands)
			auth.GET("/demands/:id", handlers.GetDemand)
			auth.POST("/demands", handlers.CreateDemand)
			auth.PUT("/demands/:id", handlers.UpdateDemand)
			auth.DELETE("/demands/:id", handlers.DeleteDemand)

			auth.POST("/scheduling/run", handlers.RunScheduling)
			auth.GET("/scheduling/result", handlers.GetScheduleResult)
			auth.GET("/assignments", handlers.GetAssignments)
			auth.POST("/assignments/move", handlers.MoveEmployee)
			auth.GET("/assignments/validate", handlers.ValidateMove)
			auth.POST("/assignments/:id/cancel", handlers.CancelAssignment)
			auth.GET("/waitlist", handlers.GetWaitList)
			auth.POST("/extrashifts", handlers.AddExtraShift)
			auth.GET("/route-suggestions", handlers.GetRouteSuggestions)

			auth.GET("/statistics", handlers.GetStatistics)
		}
	}

	fmt.Printf("Server starting on port %s\n", port)
	log.Fatal(r.Run(":" + port))
}
