package models

import (
	"time"
)

type User struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Username  string    `gorm:"uniqueIndex;size:50" json:"username"`
	Password  string    `gorm:"size:255" json:"-"`
	Role      string    `gorm:"size:20;default:admin" json:"role"`
	CreatedAt time.Time `json:"createdAt"`
}

type Route struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:100" json:"name"`
	Direction   string    `gorm:"size:20" json:"direction"`
	Description string    `gorm:"size:500" json:"description"`
	Color       string    `gorm:"size:20;default:#409EFF" json:"color"`
	Stops       []Stop    `gorm:"foreignKey:RouteID" json:"stops,omitempty"`
	Shifts      []Shift   `gorm:"foreignKey:RouteID" json:"shifts,omitempty"`
	CreatedAt   time.Time `json:"createdAt"`
}

type Stop struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	RouteID   uint      `gorm:"index" json:"routeId"`
	Name      string    `gorm:"size:100" json:"name"`
	Type      string    `gorm:"size:20" json:"type"`
	Seq       int       `json:"seq"`
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
	Mileage   float64   `json:"mileage"`
	ArriveTime string   `gorm:"size:10" json:"arriveTime"`
	CreatedAt time.Time `json:"createdAt"`
}

type Vehicle struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	PlateNo   string    `gorm:"uniqueIndex;size:20" json:"plateNo"`
	Model     string    `gorm:"size:50" json:"model"`
	SeatRows  int       `json:"seatRows"`
	SeatCols  int       `json:"seatCols"`
	TotalSeats int      `json:"totalSeats"`
	CreatedAt time.Time `json:"createdAt"`
}

type Shift struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	RouteID       uint      `gorm:"index" json:"routeId"`
	VehicleID     uint      `gorm:"index" json:"vehicleId"`
	Name          string    `gorm:"size:50" json:"name"`
	ShiftType     string    `gorm:"size:20" json:"shiftType"`
	DepartureTime string    `gorm:"size:10" json:"departureTime"`
	Date          string    `gorm:"size:20;index" json:"date"`
	IsExtra       bool      `gorm:"default:false" json:"isExtra"`
	Status        string    `gorm:"size:20;default:scheduled" json:"status"`
	Route         *Route    `gorm:"foreignKey:RouteID" json:"route,omitempty"`
	Vehicle       *Vehicle  `gorm:"foreignKey:VehicleID" json:"vehicle,omitempty"`
	Assignments   []Assignment `gorm:"foreignKey:ShiftID" json:"assignments,omitempty"`
	WaitList      []WaitListEntry `gorm:"foreignKey:ShiftID" json:"waitList,omitempty"`
	CreatedAt     time.Time `json:"createdAt"`
}

type Employee struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:50" json:"name"`
	EmployeeNo  string    `gorm:"uniqueIndex;size:30" json:"employeeNo"`
	Department  string    `gorm:"size:100" json:"department"`
	Phone       string    `gorm:"size:20" json:"phone"`
	HomeAddress string    `gorm:"size:200" json:"homeAddress"`
	HomeLat     float64   `json:"homeLat"`
	HomeLng     float64   `json:"homeLng"`
	CreatedAt   time.Time `json:"createdAt"`
}

type EmployeeDemand struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	EmployeeID      uint      `gorm:"index" json:"employeeId"`
	DemandType      string    `gorm:"size:20" json:"demandType"`
	PreferredPickup uint      `json:"preferredPickup"`
	PreferredDropoff uint     `json:"preferredDropoff"`
	ShiftType       string    `gorm:"size:20" json:"shiftType"`
	SeatPreference  string    `gorm:"size:20" json:"seatPreference"`
	EffectiveStart  string    `gorm:"size:20" json:"effectiveStart"`
	EffectiveEnd    string    `gorm:"size:20" json:"effectiveEnd"`
	Status          string    `gorm:"size:20;default:active" json:"status"`
	Employee        *Employee `gorm:"foreignKey:EmployeeID" json:"employee,omitempty"`
	CreatedAt       time.Time `json:"createdAt"`
}

type Assignment struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	ShiftID         uint      `gorm:"index" json:"shiftId"`
	DemandID        uint      `gorm:"index" json:"demandId"`
	EmployeeID      uint      `gorm:"index" json:"employeeId"`
	PickupStopID    uint      `json:"pickupStopId"`
	DropoffStopID   uint      `json:"dropoffStopId"`
	SeatRow         int       `json:"seatRow"`
	SeatCol         int       `json:"seatCol"`
	SeatLabel       string    `gorm:"size:10" json:"seatLabel"`
	Status          string    `gorm:"size:20;default:confirmed" json:"status"`
	BoardTime       string    `gorm:"size:10" json:"boardTime"`
	Date            string    `gorm:"size:20;index" json:"date"`
	Employee        *Employee `gorm:"foreignKey:EmployeeID" json:"employee,omitempty"`
	Demand          *EmployeeDemand `gorm:"foreignKey:DemandID" json:"demand,omitempty"`
	CreatedAt       time.Time `json:"createdAt"`
}

type WaitListEntry struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	ShiftID    uint      `gorm:"index" json:"shiftId"`
	DemandID   uint      `gorm:"index" json:"demandId"`
	EmployeeID uint      `gorm:"index" json:"employeeId"`
	Seq        int       `json:"seq"`
	Status     string    `gorm:"size:20;default:waiting" json:"status"`
	Date       string    `gorm:"size:20;index" json:"date"`
	Employee   *Employee `gorm:"foreignKey:EmployeeID" json:"employee,omitempty"`
	Demand     *EmployeeDemand `gorm:"foreignKey:DemandID" json:"demand,omitempty"`
	CreatedAt  time.Time `json:"createdAt"`
}

type RouteSuggestion struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	ClusterName string    `gorm:"size:100" json:"clusterName"`
	CenterLat   float64   `json:"centerLat"`
	CenterLng   float64   `json:"centerLng"`
	EmployeeCount int     `json:"employeeCount"`
	AvgDistance float64   `json:"avgDistance"`
	SuggestedStopName string `gorm:"size:100" json:"suggestedStopName"`
	CreatedAt   time.Time `json:"createdAt"`
}
