package handlers

import (
	"commuter-shuttle/database"
	"commuter-shuttle/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetEmployees(c *gin.Context) {
	var employees []models.Employee
	database.DB.Find(&employees)
	c.JSON(http.StatusOK, employees)
}

func GetEmployee(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var employee models.Employee
	if err := database.DB.First(&employee, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "员工不存在"})
		return
	}
	c.JSON(http.StatusOK, employee)
}

func CreateEmployee(c *gin.Context) {
	var employee models.Employee
	if err := c.ShouldBindJSON(&employee); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	database.DB.Create(&employee)
	c.JSON(http.StatusCreated, employee)
}

func UpdateEmployee(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var employee models.Employee
	if err := database.DB.First(&employee, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "员工不存在"})
		return
	}
	if err := c.ShouldBindJSON(&employee); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	employee.ID = uint(id)
	database.DB.Save(&employee)
	c.JSON(http.StatusOK, employee)
}

func DeleteEmployee(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	database.DB.Delete(&models.Employee{}, id)
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

func GetDemands(c *gin.Context) {
	status := c.Query("status")
	shiftType := c.Query("shiftType")
	var demands []models.EmployeeDemand
	db := database.DB.Preload("Employee")
	if status != "" {
		db = db.Where("status = ?", status)
	}
	if shiftType != "" {
		db = db.Where("shift_type = ?", shiftType)
	}
	db.Find(&demands)
	c.JSON(http.StatusOK, demands)
}

func GetDemand(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var demand models.EmployeeDemand
	if err := database.DB.Preload("Employee").First(&demand, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "需求不存在"})
		return
	}
	c.JSON(http.StatusOK, demand)
}

func CreateDemand(c *gin.Context) {
	var demand models.EmployeeDemand
	if err := c.ShouldBindJSON(&demand); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	demand.Status = "active"
	database.DB.Create(&demand)
	c.JSON(http.StatusCreated, demand)
}

func UpdateDemand(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var demand models.EmployeeDemand
	if err := database.DB.First(&demand, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "需求不存在"})
		return
	}
	if err := c.ShouldBindJSON(&demand); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	demand.ID = uint(id)
	database.DB.Save(&demand)
	c.JSON(http.StatusOK, demand)
}

func DeleteDemand(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	database.DB.Delete(&models.EmployeeDemand{}, id)
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}
