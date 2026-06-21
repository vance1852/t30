package seed

import (
	"commuter-shuttle/database"
	"commuter-shuttle/models"
	"commuter-shuttle/scheduler"
	"fmt"
	"math/rand"

	"golang.org/x/crypto/bcrypt"
)

func SeedAll() {
	seedUsers()
	seedVehicles()
	seedRoutesAndStops()
	seedEmployees()
	seedDemands()
	seedShifts("2026-06-22")
	_, _ = scheduler.RunAutoSchedule("2026-06-22")
}

func seedUsers() {
	var count int64
	database.DB.Model(&models.User{}).Count(&count)
	if count > 0 {
		return
	}
	hashed, _ := bcrypt.GenerateFromPassword([]byte("12345678"), bcrypt.DefaultCost)
	admin := models.User{
		Username: "admin",
		Password: string(hashed),
		Role:     "admin",
	}
	database.DB.Create(&admin)
	fmt.Println("Created admin user: admin / 12345678")
}

func seedVehicles() {
	var count int64
	database.DB.Model(&models.Vehicle{}).Count(&count)
	if count > 0 {
		return
	}
	vehicles := []models.Vehicle{
		{PlateNo: "京A-12345", Model: "宇通ZK6128", SeatRows: 10, SeatCols: 4, TotalSeats: 40},
		{PlateNo: "京A-23456", Model: "宇通ZK6128", SeatRows: 10, SeatCols: 4, TotalSeats: 40},
		{PlateNo: "京A-34567", Model: "金龙XMQ6127", SeatRows: 10, SeatCols: 4, TotalSeats: 40},
		{PlateNo: "京A-45678", Model: "海格KLQ6129", SeatRows: 8, SeatCols: 4, TotalSeats: 32},
		{PlateNo: "京A-56789", Model: "福田BJ6127", SeatRows: 8, SeatCols: 4, TotalSeats: 32},
		{PlateNo: "京A-67890", Model: "宇通ZK6115", SeatRows: 7, SeatCols: 4, TotalSeats: 28},
	}
	for i := range vehicles {
		database.DB.Create(&vehicles[i])
	}
	fmt.Println("Created 6 vehicles")
}

func seedRoutesAndStops() {
	var count int64
	database.DB.Model(&models.Route{}).Count(&count)
	if count > 0 {
		return
	}

	r1 := models.Route{Name: "京津线1号(通州-亦庄)", Direction: "morning", Description: "通州区到亦庄经济开发区早班线", Color: "#409EFF"}
	database.DB.Create(&r1)
	stops1 := []models.Stop{
		{RouteID: r1.ID, Name: "通州北苑地铁站", Type: "pickup", Seq: 1, Latitude: 39.9097, Longitude: 116.6569, Mileage: 0, ArriveTime: "07:00"},
		{RouteID: r1.ID, Name: "九棵树地铁站", Type: "pickup", Seq: 2, Latitude: 39.8961, Longitude: 116.6604, Mileage: 3.5, ArriveTime: "07:08"},
		{RouteID: r1.ID, Name: "土桥地铁站", Type: "pickup", Seq: 3, Latitude: 39.8835, Longitude: 116.7293, Mileage: 10.2, ArriveTime: "07:20"},
		{RouteID: r1.ID, Name: "亦庄京东总部", Type: "dropoff", Seq: 4, Latitude: 39.7781, Longitude: 116.5133, Mileage: 35.0, ArriveTime: "08:00"},
		{RouteID: r1.ID, Name: "亦庄经海路地铁站", Type: "dropoff", Seq: 5, Latitude: 39.7876, Longitude: 116.4981, Mileage: 37.5, ArriveTime: "08:10"},
	}
	for i := range stops1 {
		database.DB.Create(&stops1[i])
	}

	r1e := models.Route{Name: "京津线1号(亦庄-通州)", Direction: "evening", Description: "亦庄经济开发区到通州区晚班线", Color: "#E6A23C"}
	database.DB.Create(&r1e)
	stops1e := []models.Stop{
		{RouteID: r1e.ID, Name: "亦庄经海路地铁站", Type: "pickup", Seq: 1, Latitude: 39.7876, Longitude: 116.4981, Mileage: 0, ArriveTime: "18:00"},
		{RouteID: r1e.ID, Name: "亦庄京东总部", Type: "pickup", Seq: 2, Latitude: 39.7781, Longitude: 116.5133, Mileage: 2.5, ArriveTime: "18:08"},
		{RouteID: r1e.ID, Name: "土桥地铁站", Type: "dropoff", Seq: 3, Latitude: 39.8835, Longitude: 116.7293, Mileage: 30.0, ArriveTime: "18:45"},
		{RouteID: r1e.ID, Name: "九棵树地铁站", Type: "dropoff", Seq: 4, Latitude: 39.8961, Longitude: 116.6604, Mileage: 35.5, ArriveTime: "18:55"},
		{RouteID: r1e.ID, Name: "通州北苑地铁站", Type: "dropoff", Seq: 5, Latitude: 39.9097, Longitude: 116.6569, Mileage: 38.0, ArriveTime: "19:05"},
	}
	for i := range stops1e {
		database.DB.Create(&stops1e[i])
	}

	r2 := models.Route{Name: "京津线2号(天通苑-望京)", Direction: "morning", Description: "天通苑到望京早班线", Color: "#67C23A"}
	database.DB.Create(&r2)
	stops2 := []models.Stop{
		{RouteID: r2.ID, Name: "天通苑北地铁站", Type: "pickup", Seq: 1, Latitude: 40.0839, Longitude: 116.4199, Mileage: 0, ArriveTime: "07:00"},
		{RouteID: r2.ID, Name: "回龙观东大街站", Type: "pickup", Seq: 2, Latitude: 40.0700, Longitude: 116.3450, Mileage: 8.0, ArriveTime: "07:15"},
		{RouteID: r2.ID, Name: "立水桥地铁站", Type: "pickup", Seq: 3, Latitude: 40.0418, Longitude: 116.4165, Mileage: 12.0, ArriveTime: "07:25"},
		{RouteID: r2.ID, Name: "望京SOHO", Type: "dropoff", Seq: 4, Latitude: 39.9954, Longitude: 116.4779, Mileage: 22.0, ArriveTime: "07:55"},
		{RouteID: r2.ID, Name: "望京地铁站", Type: "dropoff", Seq: 5, Latitude: 39.9889, Longitude: 116.4809, Mileage: 24.0, ArriveTime: "08:00"},
	}
	for i := range stops2 {
		database.DB.Create(&stops2[i])
	}

	r2e := models.Route{Name: "京津线2号(望京-天通苑)", Direction: "evening", Description: "望景天通苑晚班线", Color: "#F56C6C"}
	database.DB.Create(&r2e)
	stops2e := []models.Stop{
		{RouteID: r2e.ID, Name: "望京地铁站", Type: "pickup", Seq: 1, Latitude: 39.9889, Longitude: 116.4809, Mileage: 0, ArriveTime: "18:00"},
		{RouteID: r2e.ID, Name: "望京SOHO", Type: "pickup", Seq: 2, Latitude: 39.9954, Longitude: 116.4779, Mileage: 2.0, ArriveTime: "18:05"},
		{RouteID: r2e.ID, Name: "立水桥地铁站", Type: "dropoff", Seq: 3, Latitude: 40.0418, Longitude: 116.4165, Mileage: 15.0, ArriveTime: "18:35"},
		{RouteID: r2e.ID, Name: "回龙观东大街站", Type: "dropoff", Seq: 4, Latitude: 40.0700, Longitude: 116.3450, Mileage: 19.5, ArriveTime: "18:45"},
		{RouteID: r2e.ID, Name: "天通苑北地铁站", Type: "dropoff", Seq: 5, Latitude: 40.0839, Longitude: 116.4199, Mileage: 25.0, ArriveTime: "18:55"},
	}
	for i := range stops2e {
		database.DB.Create(&stops2e[i])
	}

	r3 := models.Route{Name: "京津线3号(燕郊-国贸)", Direction: "morning", Description: "燕郊到国贸早班线", Color: "#909399"}
	database.DB.Create(&r3)
	stops3 := []models.Stop{
		{RouteID: r3.ID, Name: "燕郊燕顺路", Type: "pickup", Seq: 1, Latitude: 39.9520, Longitude: 116.8300, Mileage: 0, ArriveTime: "06:40"},
		{RouteID: r3.ID, Name: "燕郊开发区", Type: "pickup", Seq: 2, Latitude: 39.9580, Longitude: 116.8050, Mileage: 3.0, ArriveTime: "06:48"},
		{RouteID: r3.ID, Name: "白庙新村", Type: "pickup", Seq: 3, Latitude: 39.9700, Longitude: 116.7500, Mileage: 8.0, ArriveTime: "07:00"},
		{RouteID: r3.ID, Name: "国贸地铁站", Type: "dropoff", Seq: 4, Latitude: 39.9087, Longitude: 116.4605, Mileage: 38.0, ArriveTime: "07:50"},
	}
	for i := range stops3 {
		database.DB.Create(&stops3[i])
	}
	fmt.Println("Created routes and stops")
}

func seedEmployees() {
	var count int64
	database.DB.Model(&models.Employee{}).Count(&count)
	if count > 0 {
		return
	}
	departments := []string{"技术部", "产品部", "运营部", "市场部", "人事部", "财务部", "设计部"}
	surnames := []string{"张", "王", "李", "赵", "刘", "陈", "杨", "黄", "周", "吴", "徐", "孙", "马", "朱", "胡"}
	givenNames := []string{"伟", "芳", "娜", "敏", "静", "丽", "强", "磊", "军", "洋", "勇", "艳", "杰", "娟", "涛", "明", "超"}

	type pt struct{ lat, lng float64 }
	tongzhou := []pt{
		{39.9097, 116.6569}, {39.8961, 116.6604}, {39.8835, 116.7293},
		{39.9200, 116.6400}, {39.9000, 116.6800},
	}
	tiantongyuan := []pt{
		{40.0839, 116.4199}, {40.0700, 116.3450}, {40.0418, 116.4165},
		{40.0900, 116.4000}, {40.0600, 116.3800},
	}
	yanjiao := []pt{
		{39.9520, 116.8300}, {39.9580, 116.8050}, {39.9700, 116.7500},
		{39.9400, 116.8500}, {39.9600, 116.8200},
	}
	allAreas := [][]pt{tongzhou, tiantongyuan, yanjiao}

	for i := 0; i < 60; i++ {
		areaIdx := i % 3
		area := allAreas[areaIdx]
		base := area[i%len(area)]
		jitterLat := base.lat + (rand.Float64()-0.5)*0.03
		jitterLng := base.lng + (rand.Float64()-0.5)*0.03
		name := surnames[i%len(surnames)] + givenNames[i%len(givenNames)]
		emp := models.Employee{
			Name:        name,
			EmployeeNo:  fmt.Sprintf("EMP%04d", i+1001),
			Department:  departments[i%len(departments)],
			Phone:       fmt.Sprintf("138%08d", 10000000+i),
			HomeAddress: fmt.Sprintf("员工住址%d号", i+1),
			HomeLat:     jitterLat,
			HomeLng:     jitterLng,
		}
		database.DB.Create(&emp)
	}
	fmt.Println("Created 60 employees")
}

func seedDemands() {
	var count int64
	database.DB.Model(&models.EmployeeDemand{}).Count(&count)
	if count > 0 {
		return
	}

	var employees []models.Employee
	database.DB.Find(&employees)

	var routes []models.Route
	database.DB.Preload("Stops").Find(&routes)

	preferences := []string{"window", "aisle", "any", "window", "any"}

	getStopsByType := func(r *models.Route, t string) []models.Stop {
		result := []models.Stop{}
		for _, s := range r.Stops {
			if s.Type == t || s.Type == "both" {
				result = append(result, s)
			}
		}
		return result
	}

	for i, emp := range employees {
		areaIdx := i % 3
		var morningRoutes, eveningRoutes []*models.Route
		for j := range routes {
			r := &routes[j]
			if r.Direction == "morning" {
				if areaIdx == 0 && r.Name == "京津线1号(通州-亦庄)" {
					morningRoutes = append(morningRoutes, r)
				}
				if areaIdx == 1 && r.Name == "京津线2号(天通苑-望京)" {
					morningRoutes = append(morningRoutes, r)
				}
				if areaIdx == 2 && r.Name == "京津线3号(燕郊-国贸)" {
					morningRoutes = append(morningRoutes, r)
				}
			}
			if r.Direction == "evening" {
				if areaIdx == 0 && r.Name == "京津线1号(亦庄-通州)" {
					eveningRoutes = append(eveningRoutes, r)
				}
				if areaIdx == 1 && r.Name == "京津线2号(望京-天通苑)" {
					eveningRoutes = append(eveningRoutes, r)
				}
			}
		}

		if i%2 == 0 && len(morningRoutes) > 0 {
			r := morningRoutes[0]
			pickups := getStopsByType(r, "pickup")
			dropoffs := getStopsByType(r, "dropoff")
			var pid, did uint
			if len(pickups) > 0 {
				pid = pickups[i%len(pickups)].ID
			}
			if len(dropoffs) > 0 {
				did = dropoffs[i%len(dropoffs)].ID
			}
			demand := models.EmployeeDemand{
				EmployeeID:       emp.ID,
				DemandType:       "morning",
				PreferredPickup:  pid,
				PreferredDropoff: did,
				ShiftType:        "morning",
				SeatPreference:   preferences[i%len(preferences)],
				EffectiveStart:   "2026-06-01",
				EffectiveEnd:     "2026-12-31",
				Status:           "active",
			}
			database.DB.Create(&demand)
		}

		if i%3 != 0 && len(eveningRoutes) > 0 {
			r := eveningRoutes[0]
			pickups := getStopsByType(r, "pickup")
			dropoffs := getStopsByType(r, "dropoff")
			var pid, did uint
			if len(pickups) > 0 {
				pid = pickups[i%len(pickups)].ID
			}
			if len(dropoffs) > 0 {
				did = dropoffs[i%len(dropoffs)].ID
			}
			demand := models.EmployeeDemand{
				EmployeeID:       emp.ID,
				DemandType:       "evening",
				PreferredPickup:  pid,
				PreferredDropoff: did,
				ShiftType:        "evening",
				SeatPreference:   preferences[(i+2)%len(preferences)],
				EffectiveStart:   "2026-06-01",
				EffectiveEnd:     "2026-12-31",
				Status:           "active",
			}
			database.DB.Create(&demand)
		}
	}
	fmt.Println("Created employee demands")
}

func seedShifts(date string) {
	var count int64
	database.DB.Model(&models.Shift{}).Where("date = ?", date).Count(&count)
	if count > 0 {
		return
	}

	var routes []models.Route
	database.DB.Find(&routes)

	var vehicles []models.Vehicle
	database.DB.Find(&vehicles)
	vIdx := 0

	for _, route := range routes {
		runes := []rune(route.Name)
		cutIdx := len(runes)
		for i, r := range runes {
			if r == '(' || r == '（' {
				cutIdx = i
				break
			}
		}
		shortRunes := runes
		if cutIdx < len(runes) {
			shortRunes = runes[:cutIdx]
		}
		if len(shortRunes) > 8 {
			shortRunes = shortRunes[:8]
		}
		shortName := string(shortRunes)
		if route.Direction == "morning" {
			times := []string{"06:50", "07:10", "07:30", "07:50"}
			for i, t := range times {
				shift := models.Shift{
					RouteID:       route.ID,
					VehicleID:     vehicles[vIdx%len(vehicles)].ID,
					Name:          fmt.Sprintf("%s-早%d", shortName, i+1),
					ShiftType:     "morning",
					DepartureTime: t,
					Date:          date,
					IsExtra:       false,
					Status:        "scheduled",
				}
				database.DB.Create(&shift)
				vIdx++
			}
		} else if route.Direction == "evening" {
			times := []string{"18:00", "18:30", "19:00", "19:30"}
			for i, t := range times {
				shift := models.Shift{
					RouteID:       route.ID,
					VehicleID:     vehicles[vIdx%len(vehicles)].ID,
					Name:          fmt.Sprintf("%s-晚%d", shortName, i+1),
					ShiftType:     "evening",
					DepartureTime: t,
					Date:          date,
					IsExtra:       false,
					Status:        "scheduled",
				}
				database.DB.Create(&shift)
				vIdx++
			}
		}
	}
	fmt.Println("Created shifts for", date)
}
