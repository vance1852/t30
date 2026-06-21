package handlers

import (
	"commuter-shuttle/database"
	"commuter-shuttle/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetStatistics(c *gin.Context) {
	date := c.Query("date")
	if date == "" {
		date = "2026-06-22"
	}

	var totalShifts int64
	database.DB.Model(&models.Shift{}).Where("date = ?", date).Count(&totalShifts)

	var assignments []models.Assignment
	database.DB.Preload("Employee").Where("status = ?", "confirmed").Find(&assignments)

	var shifts []models.Shift
	database.DB.Preload("Vehicle").
		Preload("Assignments", func(db *gorm.DB) *gorm.DB {
			return db.Where("status = ?", "confirmed")
		}).
		Where("date = ?", date).Find(&shifts)

	loadRates := make([]map[string]interface{}, 0)
	totalSeats := 0
	totalOccupied := 0
	emptyShifts := 0
	maxEmptyShift := ""
	maxEmptySeats := 0

	for _, shift := range shifts {
		confirmed := 0
		for _, a := range shift.Assignments {
			if a.Status == "confirmed" {
				confirmed++
			}
		}
		occupied := confirmed
		capacity := 0
		if shift.Vehicle != nil {
			capacity = shift.Vehicle.TotalSeats
		}
		if occupied > capacity {
			occupied = capacity
		}
		loadRate := 0.0
		if capacity > 0 {
			loadRate = float64(occupied) / float64(capacity)
		}
		if occupied == 0 {
			emptyShifts++
		}
		emptySeats := capacity - occupied
		if emptySeats > maxEmptySeats {
			maxEmptySeats = emptySeats
			maxEmptyShift = shift.Name
		}
		totalSeats += capacity
		totalOccupied += occupied

		loadRates = append(loadRates, map[string]interface{}{
			"shiftId":    shift.ID,
			"shiftName":  shift.Name,
			"capacity":   capacity,
			"occupied":   occupied,
			"loadRate":   loadRate,
			"isExtra":    shift.IsExtra,
		})
	}

	overallLoadRate := 0.0
	if totalSeats > 0 {
		overallLoadRate = float64(totalOccupied) / float64(totalSeats)
	}

	stopUsage := make(map[uint]int)
	for _, a := range assignments {
		stopUsage[a.PickupStopID]++
	}

	type stopStat struct {
		StopID uint   `json:"stopId"`
		Name   string `json:"name"`
		Count  int    `json:"count"`
	}
	var stopStats []stopStat
	for stopID, count := range stopUsage {
		var stop models.Stop
		database.DB.First(&stop, stopID)
		stopStats = append(stopStats, stopStat{stopID, stop.Name, count})
	}
	for i := 0; i < len(stopStats); i++ {
		for j := i + 1; j < len(stopStats); j++ {
			if stopStats[j].Count > stopStats[i].Count {
				stopStats[i], stopStats[j] = stopStats[j], stopStats[i]
			}
		}
	}

	totalDistance := 0.0
	var totalCost float64
	for _, shift := range shifts {
		var route models.Route
		database.DB.Preload("Stops").First(&route, shift.RouteID)
		maxMileage := 0.0
		for _, s := range route.Stops {
			if s.Mileage > maxMileage {
				maxMileage = s.Mileage
			}
		}
		totalDistance += maxMileage
	}
	totalCost = totalDistance * 2.5

	var totalDemands int64
	database.DB.Model(&models.EmployeeDemand{}).Where("status = ?", "active").Count(&totalDemands)

	var waitListCount int64
	database.DB.Model(&models.WaitListEntry{}).Where("status = ?", "waiting").Count(&waitListCount)

	c.JSON(http.StatusOK, gin.H{
		"totalShifts":        totalShifts,
		"totalSeats":         totalSeats,
		"totalOccupied":      totalOccupied,
		"overallLoadRate":    overallLoadRate,
		"avgLoadRate":        overallLoadRate,
		"emptyShifts":        emptyShifts,
		"maxEmptyShift":      maxEmptyShift,
		"maxEmptySeats":      maxEmptySeats,
		"shiftLoadRates":     loadRates,
		"stopStats":          stopStats,
		"hotStops":           stopStats,
		"totalDistance":      totalDistance,
		"totalCost":          totalCost,
		"totalDemands":       totalDemands,
		"assignedDemands":    len(assignments),
		"waitListCount":      waitListCount,
		"assignmentRate":     float64(len(assignments)) / float64(max(totalDemands, 1)),
	})
}

func max(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
