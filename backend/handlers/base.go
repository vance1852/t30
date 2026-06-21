package handlers

import (
	"commuter-shuttle/database"
	"commuter-shuttle/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetRoutes(c *gin.Context) {
	var routes []models.Route
	database.DB.Preload("Stops", func(db *gorm.DB) *gorm.DB {
		return db.Order("seq ASC")
	}).Find(&routes)
	c.JSON(http.StatusOK, routes)
}

func GetRoute(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var route models.Route
	if err := database.DB.Preload("Stops", func(db *gorm.DB) *gorm.DB {
		return db.Order("seq ASC")
	}).Preload("Shifts.Route").Preload("Shifts.Vehicle").First(&route, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "线路不存在"})
		return
	}
	c.JSON(http.StatusOK, route)
}

func CreateRoute(c *gin.Context) {
	var route models.Route
	if err := c.ShouldBindJSON(&route); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	database.DB.Create(&route)
	c.JSON(http.StatusCreated, route)
}

func UpdateRoute(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var route models.Route
	if err := database.DB.First(&route, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "线路不存在"})
		return
	}
	if err := c.ShouldBindJSON(&route); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	route.ID = uint(id)
	database.DB.Save(&route)
	c.JSON(http.StatusOK, route)
}

func DeleteRoute(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	database.DB.Delete(&models.Route{}, id)
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

func GetStops(c *gin.Context) {
	routeId := c.Query("routeId")
	var stops []models.Stop
	db := database.DB
	if routeId != "" {
		db = db.Where("route_id = ?", routeId)
	}
	db.Order("seq ASC").Find(&stops)
	c.JSON(http.StatusOK, stops)
}

func CreateStop(c *gin.Context) {
	var stop models.Stop
	if err := c.ShouldBindJSON(&stop); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	database.DB.Create(&stop)
	c.JSON(http.StatusCreated, stop)
}

func UpdateStop(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var stop models.Stop
	if err := database.DB.First(&stop, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "站点不存在"})
		return
	}
	if err := c.ShouldBindJSON(&stop); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	stop.ID = uint(id)
	database.DB.Save(&stop)
	c.JSON(http.StatusOK, stop)
}

func DeleteStop(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	database.DB.Delete(&models.Stop{}, id)
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

func GetVehicles(c *gin.Context) {
	var vehicles []models.Vehicle
	database.DB.Find(&vehicles)
	c.JSON(http.StatusOK, vehicles)
}

func CreateVehicle(c *gin.Context) {
	var vehicle models.Vehicle
	if err := c.ShouldBindJSON(&vehicle); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if vehicle.TotalSeats == 0 {
		vehicle.TotalSeats = vehicle.SeatRows * vehicle.SeatCols
	}
	database.DB.Create(&vehicle)
	c.JSON(http.StatusCreated, vehicle)
}

func UpdateVehicle(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var vehicle models.Vehicle
	if err := database.DB.First(&vehicle, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "车辆不存在"})
		return
	}
	if err := c.ShouldBindJSON(&vehicle); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	vehicle.ID = uint(id)
	if vehicle.TotalSeats == 0 {
		vehicle.TotalSeats = vehicle.SeatRows * vehicle.SeatCols
	}
	database.DB.Save(&vehicle)
	c.JSON(http.StatusOK, vehicle)
}

func DeleteVehicle(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	database.DB.Delete(&models.Vehicle{}, id)
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

func GetShifts(c *gin.Context) {
	routeId := c.Query("routeId")
	date := c.Query("date")
	shiftType := c.Query("shiftType")
	var shifts []models.Shift
	db := database.DB.Preload("Route").Preload("Vehicle").
		Preload("Assignments", func(db *gorm.DB) *gorm.DB {
			return db.Where("status = ?", "confirmed").Preload("Employee").Preload("Demand")
		})
	if routeId != "" {
		db = db.Where("route_id = ?", routeId)
	}
	if date != "" {
		db = db.Where("date = ?", date)
	}
	if shiftType != "" {
		db = db.Where("shift_type = ?", shiftType)
	}
	db.Order("departure_time ASC").Find(&shifts)
	c.JSON(http.StatusOK, shifts)
}

func GetShift(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var shift models.Shift
	if err := database.DB.Preload("Route.Stops", func(db *gorm.DB) *gorm.DB {
		return db.Order("seq ASC")
	}).Preload("Vehicle").
		Preload("Assignments", func(db *gorm.DB) *gorm.DB {
			return db.Where("status = ?", "confirmed").Preload("Employee").Preload("Demand")
		}).
		Preload("WaitList", func(db *gorm.DB) *gorm.DB {
			return db.Where("status = ?", "waiting").Preload("Employee")
		}).First(&shift, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "班次不存在"})
		return
	}
	c.JSON(http.StatusOK, shift)
}

func CreateShift(c *gin.Context) {
	var shift models.Shift
	if err := c.ShouldBindJSON(&shift); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	database.DB.Create(&shift)
	c.JSON(http.StatusCreated, shift)
}

func UpdateShift(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var shift models.Shift
	if err := database.DB.First(&shift, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "班次不存在"})
		return
	}
	if err := c.ShouldBindJSON(&shift); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	shift.ID = uint(id)
	database.DB.Save(&shift)
	c.JSON(http.StatusOK, shift)
}

func DeleteShift(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	database.DB.Delete(&models.Shift{}, id)
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}
