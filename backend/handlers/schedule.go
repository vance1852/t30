package handlers

import (
	"commuter-shuttle/database"
	"commuter-shuttle/models"
	"commuter-shuttle/scheduler"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RunScheduling(c *gin.Context) {
	date := c.Query("date")
	if date == "" {
		date = "2026-06-22"
	}
	mode := c.DefaultQuery("mode", "optimized")

	var result *scheduler.ScheduleResult
	var err error

	if mode == "baseline" {
		result, err = scheduler.RunBaselineSchedule(date)
	} else {
		result, err = scheduler.RunAutoSchedule(date)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func GetScheduleResult(c *gin.Context) {
	date := c.Query("date")
	if date == "" {
		date = "2026-06-22"
	}

	var shifts []models.Shift
	database.DB.Preload("Route").Preload("Vehicle").
		Preload("Assignments", func(db *gorm.DB) *gorm.DB {
			return db.Where("status = ?", "confirmed").Preload("Employee").Preload("Demand")
		}).
		Where("date = ?", date).Find(&shifts)

	var totalDemands int64
	database.DB.Model(&models.EmployeeDemand{}).Where("status = ?", "active").Count(&totalDemands)

	var waitListCount int64
	database.DB.Model(&models.WaitListEntry{}).Where("date = ? AND status = ?", date, "waiting").Count(&waitListCount)

	result := &scheduler.ScheduleResult{
		PreferenceTotal: int(totalDemands),
		TotalWaitList:   int(waitListCount),
	}
	totalLoad := 0.0
	activeCount := 0

	for si := range shifts {
		shift := &shifts[si]
		confirmed := make([]models.Assignment, 0, len(shift.Assignments))
		for _, a := range shift.Assignments {
			if a.Status == "confirmed" {
				confirmed = append(confirmed, a)
			}
		}
		shift.Assignments = confirmed

		detail := scheduler.ShiftScheduleDetail{
			ShiftID:    shift.ID,
			ShiftName:  shift.Name,
			UsedSeats:  len(shift.Assignments),
		}
		if shift.Vehicle != nil {
			detail.TotalSeats = shift.Vehicle.TotalSeats
			if detail.UsedSeats > detail.TotalSeats {
				detail.UsedSeats = detail.TotalSeats
			}
			if detail.TotalSeats > 0 {
				detail.LoadRate = float64(detail.UsedSeats) / float64(detail.TotalSeats)
				totalLoad += detail.LoadRate
				activeCount++
			}
		}
		if detail.UsedSeats == 0 {
			result.EmptyShifts++
		}
		for _, a := range shift.Assignments {
			if a.Demand != nil && a.Demand.SeatPreference != "" && a.Demand.SeatPreference != "any" {
				pref := a.Demand.SeatPreference
				if shift.Vehicle != nil {
					isWindow := a.SeatCol == 0 || a.SeatCol == shift.Vehicle.SeatCols-1
					mid := shift.Vehicle.SeatCols / 2
					isAisle := a.SeatCol == mid-1 || a.SeatCol == mid
					if (pref == "window" && isWindow) || (pref == "aisle" && isAisle) {
						result.PreferenceMet++
					}
				}
			} else {
				result.PreferenceMet++
			}
		}
		result.TotalAssigned += detail.UsedSeats
		result.Details = append(result.Details, detail)
	}

	if activeCount > 0 {
		result.AvgLoadRate = totalLoad / float64(activeCount)
	}
	result.TotalUnassigned = int(totalDemands) - result.TotalAssigned
	if result.TotalUnassigned < 0 {
		result.TotalUnassigned = 0
	}

	c.JSON(http.StatusOK, result)
}

func GetAssignments(c *gin.Context) {
	shiftID := c.Query("shiftId")
	employeeID := c.Query("employeeId")
	var assignments []models.Assignment
	db := database.DB.Preload("Employee").Preload("Demand")
	if shiftID != "" {
		db = db.Where("shift_id = ?", shiftID)
	}
	if employeeID != "" {
		db = db.Where("employee_id = ?", employeeID)
	}
	db.Find(&assignments)
	c.JSON(http.StatusOK, assignments)
}

type MoveEmployeeRequest struct {
	AssignmentID uint `json:"assignmentId" binding:"required"`
	ToShiftID    uint `json:"toShiftId" binding:"required"`
}

func MoveEmployee(c *gin.Context) {
	var req MoveEmployeeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var assignment models.Assignment
	if err := database.DB.First(&assignment, req.AssignmentID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "原排班记录不存在"})
		return
	}

	valid, msg := scheduler.ValidateAssignment(req.ToShiftID, assignment.EmployeeID, req.AssignmentID)
	if !valid {
		c.JSON(http.StatusBadRequest, gin.H{"error": msg})
		return
	}

	var targetShift models.Shift
	database.DB.Preload("Vehicle").Preload("Route.Stops", func(db *gorm.DB) *gorm.DB {
		return db.Order("seq ASC")
	}).First(&targetShift, req.ToShiftID)

	var demand models.EmployeeDemand
	database.DB.Preload("Employee").First(&demand, assignment.DemandID)

	seats := generateSeatList(targetShift.Vehicle.SeatRows, targetShift.Vehicle.SeatCols)
	var existing []models.Assignment
	database.DB.Where("shift_id = ? AND status = ?", req.ToShiftID, "confirmed").Find(&existing)
	seatMap := make(map[string]bool)
	for _, a := range existing {
		seatMap[a.SeatLabel] = true
	}

	var newSeatLabel string
	var newRow, newCol int
	for _, s := range seats {
		if !seatMap[s.label] {
			newSeatLabel = s.label
			newRow = s.row
			newCol = s.col
			break
		}
	}

	pickup, dropoff := scheduler.FindStops(demand, targetShift)

	database.DB.Model(&assignment).Updates(map[string]interface{}{
		"shift_id":        req.ToShiftID,
		"seat_row":        newRow,
		"seat_col":        newCol,
		"seat_label":      newSeatLabel,
		"pickup_stop_id":  pickup,
		"dropoff_stop_id": dropoff,
		"board_time":      targetShift.DepartureTime,
		"date":            targetShift.Date,
	})

	c.JSON(http.StatusOK, gin.H{"message": "调整成功", "assignment": assignment})
}

type seatData struct {
	row, col int
	label    string
}

func generateSeatList(rows, cols int) []seatData {
	result := make([]seatData, 0, rows*cols)
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			colLabel := string(rune('A' + c))
			result = append(result, seatData{r, c, strconv.Itoa(r+1) + colLabel})
		}
	}
	return result
}

func ValidateMove(c *gin.Context) {
	assignmentID, _ := strconv.Atoi(c.Query("assignmentId"))
	toShiftID, _ := strconv.Atoi(c.Query("toShiftId"))
	employeeID, _ := strconv.Atoi(c.Query("employeeId"))

	if assignmentID > 0 {
		var assignment models.Assignment
		database.DB.First(&assignment, assignmentID)
		employeeID = int(assignment.EmployeeID)
	}

	valid, msg := scheduler.ValidateAssignment(uint(toShiftID), uint(employeeID), uint(assignmentID))
	c.JSON(http.StatusOK, gin.H{"valid": valid, "message": msg})
}

func CancelAssignment(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	waitList, err := scheduler.CancelAssignment(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	result := gin.H{"message": "退订成功"}
	if waitList != nil {
		result["autoAssigned"] = waitList
	}
	c.JSON(http.StatusOK, result)
}

func GetWaitList(c *gin.Context) {
	shiftID := c.Query("shiftId")
	var entries []models.WaitListEntry
	db := database.DB.Preload("Employee").Preload("Demand")
	if shiftID != "" {
		db = db.Where("shift_id = ?", shiftID)
	}
	db.Order("seq ASC").Find(&entries)
	c.JSON(http.StatusOK, entries)
}

type AddExtraShiftRequest struct {
	RouteID       uint   `json:"routeId" binding:"required"`
	VehicleID     uint   `json:"vehicleId" binding:"required"`
	Date          string `json:"date" binding:"required"`
	DepartureTime string `json:"departureTime" binding:"required"`
	Name          string `json:"name"`
}

func AddExtraShift(c *gin.Context) {
	var req AddExtraShiftRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Name == "" {
		req.Name = "临时加班车 " + req.DepartureTime
	}
	shift := models.Shift{
		RouteID:       req.RouteID,
		VehicleID:     req.VehicleID,
		Name:          req.Name,
		ShiftType:     "extra",
		DepartureTime: req.DepartureTime,
		Date:          req.Date,
		IsExtra:       true,
		Status:        "scheduled",
	}
	database.DB.Create(&shift)
	c.JSON(http.StatusCreated, shift)
}

func GetRouteSuggestions(c *gin.Context) {
	suggestions, err := scheduler.GenerateRouteSuggestions()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, suggestions)
}
