package scheduler

import (
	"commuter-shuttle/database"
	"commuter-shuttle/models"
	"fmt"
	"math"
	"sort"

	"gorm.io/gorm"
)

type ScheduleResult struct {
	TotalAssigned   int     `json:"totalAssigned"`
	TotalUnassigned int     `json:"totalUnassigned"`
	TotalWaitList   int     `json:"totalWaitList"`
	AvgLoadRate     float64 `json:"avgLoadRate"`
	EmptyShifts     int     `json:"emptyShifts"`
	PreferenceMet   int     `json:"preferenceMet"`
	PreferenceTotal int     `json:"preferenceTotal"`
	Details         []ShiftScheduleDetail `json:"details"`
}

type ShiftScheduleDetail struct {
	ShiftID     uint    `json:"shiftId"`
	ShiftName   string  `json:"shiftName"`
	TotalSeats  int     `json:"totalSeats"`
	UsedSeats   int     `json:"usedSeats"`
	LoadRate    float64 `json:"loadRate"`
}

type seatInfo struct {
	row, col int
	label    string
	assigned bool
}

type clusterPoint struct {
	lat, lng float64
	empID     uint
	name       string
}

func RunAutoSchedule(date string) (*ScheduleResult, error) {
	database.DB.Where("date = ?", date).Delete(&models.Assignment{})
	database.DB.Where("date = ?", date).Delete(&models.WaitListEntry{})

	var shifts []models.Shift
	database.DB.Preload("Route.Stops", func(db *gorm.DB) *gorm.DB {
		return db.Order("seq ASC")
	}).Preload("Vehicle").Where("date = ?", date).Find(&shifts)

	var demands []models.EmployeeDemand
	database.DB.Preload("Employee").Where("status = ?", "active").Find(&demands)

	result := &ScheduleResult{
		PreferenceTotal: len(demands),
	}

	shiftCounts := make(map[uint]int)
	for _, s := range shifts {
		shiftCounts[s.ID] = 0
	}

	shiftDemandMap := make(map[uint][]models.EmployeeDemand)
	for _, shift := range shifts {
		shiftDemandMap[shift.ID] = []models.EmployeeDemand{}
	}

	assignedDemands := make(map[uint]bool)
	var unassigned []models.EmployeeDemand

	for {
		bestScore := -1.0
		bestDemandIdx := -1
		bestShiftIdx := -1
		for di := range demands {
			if assignedDemands[demands[di].ID] {
				continue
			}
			for si := range shifts {
				shift := &shifts[si]
				if shift.ShiftType != demands[di].ShiftType && demands[di].ShiftType != "" {
					continue
				}
				if shiftCounts[shift.ID] >= shift.Vehicle.TotalSeats {
					continue
				}
				sc := scoreShift(demands[di], shift, shiftCounts[shift.ID])
				if sc > bestScore {
					bestScore = sc
					bestDemandIdx = di
					bestShiftIdx = si
				}
			}
		}
		if bestScore < 0 {
			break
		}
		shiftDemandMap[shifts[bestShiftIdx].ID] = append(shiftDemandMap[shifts[bestShiftIdx].ID], demands[bestDemandIdx])
		shiftCounts[shifts[bestShiftIdx].ID]++
		assignedDemands[demands[bestDemandIdx].ID] = true
	}

	for _, d := range demands {
		if !assignedDemands[d.ID] {
			unassigned = append(unassigned, d)
		}
	}

	for _, shift := range shifts {
		demandsForShift := shiftDemandMap[shift.ID]
		detail := ShiftScheduleDetail{
			ShiftID:    shift.ID,
			ShiftName:  shift.Name,
			TotalSeats: shift.Vehicle.TotalSeats,
		}

		if len(demandsForShift) == 0 {
			result.EmptyShifts++
			result.Details = append(result.Details, detail)
			continue
		}

		sort.Slice(demandsForShift, func(i, j int) bool {
			return getDropoffSeq(demandsForShift[i], shift) < getDropoffSeq(demandsForShift[j], shift)
		})

		totalCapacity := shift.Vehicle.TotalSeats
		if len(demandsForShift) > totalCapacity {
			for i := totalCapacity; i < len(demandsForShift); i++ {
				wl := models.WaitListEntry{
					ShiftID:    shift.ID,
					DemandID:   demandsForShift[i].ID,
					EmployeeID: demandsForShift[i].EmployeeID,
					Seq:        i - totalCapacity + 1,
					Status:     "waiting",
					Date:       shift.Date,
				}
				database.DB.Create(&wl)
				result.TotalWaitList++
			}
			demandsForShift = demandsForShift[:totalCapacity]
		}

		seats := generateSeats(shift.Vehicle)
		assignedCount := 0

		for di, demand := range demandsForShift {
			pickupStopID := demand.PreferredPickup
			dropoffStopID := demand.PreferredDropoff
			if pickupStopID == 0 || dropoffStopID == 0 {
				pickupStopID, dropoffStopID = findStopsForDemand(demand, shift)
			}

			seatIdx := selectSeat(demand, seats, shift, di)
			if seatIdx >= 0 {
				seats[seatIdx].assigned = true
				seat := seats[seatIdx]

				if demand.SeatPreference != "" {
					if (demand.SeatPreference == "window" && (seat.col == 0 || seat.col == shift.Vehicle.SeatCols-1)) ||
						(demand.SeatPreference == "aisle" && (seat.col == 1 || seat.col == shift.Vehicle.SeatCols-2)) ||
						demand.SeatPreference == "any" {
						result.PreferenceMet++
					}
				} else {
					result.PreferenceMet++
				}

				assignment := models.Assignment{
					ShiftID:       shift.ID,
					DemandID:      demand.ID,
					EmployeeID:    demand.EmployeeID,
					PickupStopID:  pickupStopID,
					DropoffStopID: dropoffStopID,
					SeatRow:       seat.row,
					SeatCol:       seat.col,
					SeatLabel:     seat.label,
					Status:        "confirmed",
					BoardTime:     shift.DepartureTime,
					Date:          shift.Date,
				}
				database.DB.Create(&assignment)
				assignedCount++
			}
		}

		detail.UsedSeats = assignedCount
		if detail.TotalSeats > 0 {
			detail.LoadRate = float64(assignedCount) / float64(detail.TotalSeats)
		}
		result.TotalAssigned += assignedCount
		result.Details = append(result.Details, detail)
	}

	result.TotalUnassigned = len(unassigned)
	activeShifts := 0
	totalLoad := 0.0
	for _, d := range result.Details {
		if d.TotalSeats > 0 {
			activeShifts++
			totalLoad += d.LoadRate
		}
	}
	if activeShifts > 0 {
		result.AvgLoadRate = totalLoad / float64(activeShifts)
	}

	return result, nil
}

func findBestShift(demand models.EmployeeDemand, shifts []models.Shift, shiftCounts map[uint]int) (*models.Shift, []*models.Shift) {
	type scoredShift struct {
		shift *models.Shift
		score float64
	}
	var scored []scoredShift

	for i := range shifts {
		shift := &shifts[i]
		if shift.ShiftType != demand.ShiftType && demand.ShiftType != "" {
			continue
		}
		count := 0
		if shiftCounts != nil {
			count = shiftCounts[shift.ID]
		}
		score := scoreShift(demand, shift, count)
		if score > 0 {
			scored = append(scored, scoredShift{shift, score})
		}
	}

	sort.Slice(scored, func(i, j int) bool {
		return scored[i].score > scored[j].score
	})

	if len(scored) == 0 {
		return nil, nil
	}
	alts := make([]*models.Shift, 0, len(scored)-1)
	for i := 1; i < len(scored); i++ {
		alts = append(alts, scored[i].shift)
	}
	return scored[0].shift, alts
}

func scoreShift(demand models.EmployeeDemand, shift *models.Shift, assignedCount int) float64 {
	var score float64 = 100
	pickupStop, dropoffStop := getPickupDropoffStops(demand, shift)
	if pickupStop == nil || dropoffStop == nil {
		return 0
	}

	dist := haversine(demand.Employee.HomeLat, demand.Employee.HomeLng, pickupStop.Latitude, pickupStop.Longitude)
	if dist > 5.0 {
		return 0
	}
	score -= dist * 10

	if demand.PreferredPickup == pickupStop.ID {
		score += 20
	}
	if demand.PreferredDropoff == dropoffStop.ID {
		score += 20
	}

	if shift.Vehicle != nil && assignedCount >= shift.Vehicle.TotalSeats {
		return 0
	} else if shift.Vehicle != nil {
		loadRate := float64(assignedCount) / float64(shift.Vehicle.TotalSeats)
		if loadRate >= 0.3 {
			score += 30
		} else if loadRate >= 0.1 {
			score += 10
		} else if assignedCount > 0 {
			score += 5
		}
	}

	return score
}

func getCurrentAssignedCount(shiftID uint) int {
	var count int64
	database.DB.Model(&models.Assignment{}).Where("shift_id = ? AND status = ?", shiftID, "confirmed").Count(&count)
	return int(count)
}

func getPickupDropoffStops(demand models.EmployeeDemand, shift *models.Shift) (*models.Stop, *models.Stop) {
	if shift.Route == nil || len(shift.Route.Stops) == 0 {
		return nil, nil
	}
	pickupStops := make([]models.Stop, 0)
	dropoffStops := make([]models.Stop, 0)
	for _, s := range shift.Route.Stops {
		if s.Type == "pickup" || s.Type == "both" {
			pickupStops = append(pickupStops, s)
		}
		if s.Type == "dropoff" || s.Type == "both" {
			dropoffStops = append(dropoffStops, s)
		}
	}
	if len(pickupStops) == 0 || len(dropoffStops) == 0 {
		return nil, nil
	}

	var bestPickup *models.Stop
	minDist := math.MaxFloat64
	for i := range pickupStops {
		dist := haversine(demand.Employee.HomeLat, demand.Employee.HomeLng, pickupStops[i].Latitude, pickupStops[i].Longitude)
		if dist < minDist {
			minDist = dist
			bestPickup = &pickupStops[i]
		}
	}

	pickupIdx := -1
	for i, s := range shift.Route.Stops {
		if s.ID == bestPickup.ID {
			pickupIdx = i
			break
		}
	}

	var bestDropoff *models.Stop
	maxSeq := -1
	for i := range dropoffStops {
		dropoffIdx := -1
		for j, s := range shift.Route.Stops {
			if s.ID == dropoffStops[i].ID {
				dropoffIdx = j
				break
			}
		}
		if dropoffIdx > pickupIdx && dropoffIdx > maxSeq {
			maxSeq = dropoffIdx
			bestDropoff = &dropoffStops[i]
		}
	}
	if bestDropoff == nil && len(dropoffStops) > 0 {
		bestDropoff = &dropoffStops[len(dropoffStops)-1]
	}

	return bestPickup, bestDropoff
}

func findStopsForDemand(demand models.EmployeeDemand, shift models.Shift) (uint, uint) {
	pickup, dropoff := getPickupDropoffStops(demand, &shift)
	if pickup != nil && dropoff != nil {
		return pickup.ID, dropoff.ID
	}
	return 0, 0
}

func getDropoffSeq(demand models.EmployeeDemand, shift models.Shift) int {
	_, dropoff := getPickupDropoffStops(demand, &shift)
	if dropoff == nil {
		return math.MaxInt32
	}
	return dropoff.Seq
}

func generateSeats(vehicle *models.Vehicle) []seatInfo {
	seats := make([]seatInfo, 0, vehicle.TotalSeats)
	for r := 0; r < vehicle.SeatRows; r++ {
		for c := 0; c < vehicle.SeatCols; c++ {
			colLabel := string(rune('A' + c))
			label := fmt.Sprintf("%d%s", r+1, colLabel)
			seats = append(seats, seatInfo{row: r, col: c, label: label, assigned: false})
		}
	}
	return seats
}

func selectSeat(demand models.EmployeeDemand, seats []seatInfo, shift models.Shift, demandIdx int) int {
	dropoffSeq := getDropoffSeq(demand, shift)
	_ = shift.Vehicle.SeatCols

	earliestUnassigned := -1
	for i := range seats {
		if !seats[i].assigned {
			earliestUnassigned = i
			break
		}
	}
	if earliestUnassigned < 0 {
		return -1
	}

	type seatScore struct {
		idx   int
		score float64
	}
	var scores []seatScore

	for i := range seats {
		if seats[i].assigned {
			continue
		}
		score := 0.0

		if dropoffSeq < math.MaxInt32 {
			frontRow := seats[i].row
			score += float64(frontRow) * -2
		} else {
			score += float64(seats[i].row) * 2
		}

		if demand.SeatPreference == "window" {
			if seats[i].col == 0 || seats[i].col == shift.Vehicle.SeatCols-1 {
				score += 10
			} else {
				score -= 5
			}
		} else if demand.SeatPreference == "aisle" {
			mid := shift.Vehicle.SeatCols / 2
			if seats[i].col == mid-1 || seats[i].col == mid {
				score += 10
			} else {
				score -= 5
			}
		}

		rowSeatsTaken := 0
		for j := range seats {
			if seats[j].assigned && seats[j].row == seats[i].row {
				rowSeatsTaken++
			}
		}
		if seats[i].col > 0 {
			leftTaken := false
			for j := range seats {
				if seats[j].assigned && seats[j].row == seats[i].row && seats[j].col == seats[i].col-1 {
					leftTaken = true
					break
				}
			}
			if leftTaken {
				score -= 15
			}
		}
		if rowSeatsTaken == 0 {
			score += 5
		}

		scores = append(scores, seatScore{i, score})
	}

	sort.Slice(scores, func(i, j int) bool {
		return scores[i].score > scores[j].score
	})

	if len(scores) == 0 {
		return -1
	}
	return scores[0].idx
}

func haversine(lat1, lng1, lat2, lng2 float64) float64 {
	const R = 6371.0
	dLat := (lat2 - lat1) * math.Pi / 180
	dLng := (lng2 - lng1) * math.Pi / 180
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180)*math.Cos(lat2*math.Pi/180)*
			math.Sin(dLng/2)*math.Sin(dLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return R * c
}

func RunBaselineSchedule(date string) (*ScheduleResult, error) {
	database.DB.Where("date = ?", date).Delete(&models.Assignment{})
	database.DB.Where("date = ?", date).Delete(&models.WaitListEntry{})

	var shifts []models.Shift
	database.DB.Preload("Route.Stops").Preload("Vehicle").Where("date = ?", date).Find(&shifts)

	var demands []models.EmployeeDemand
	database.DB.Preload("Employee").Where("status = ?", "active").Find(&demands)

	result := &ScheduleResult{
		PreferenceTotal: len(demands),
	}

	for _, shift := range shifts {
		detail := ShiftScheduleDetail{
			ShiftID:    shift.ID,
			ShiftName:  shift.Name,
			TotalSeats: shift.Vehicle.TotalSeats,
		}
		if shift.Vehicle.TotalSeats == 0 {
			result.Details = append(result.Details, detail)
			continue
		}
		result.Details = append(result.Details, detail)
	}

	demandIdx := 0
	for si := range shifts {
		shift := &shifts[si]
		seats := generateSeats(shift.Vehicle)
		seatIdx := 0
		assignedCount := 0

		for demandIdx < len(demands) && seatIdx < len(seats) {
			demand := demands[demandIdx]
			pickupStopID, dropoffStopID := findStopsForDemand(demand, *shift)
			if pickupStopID == 0 {
				demandIdx++
				continue
			}

			seats[seatIdx].assigned = true
			assignment := models.Assignment{
				ShiftID:       shift.ID,
				DemandID:      demand.ID,
				EmployeeID:    demand.EmployeeID,
				PickupStopID:  pickupStopID,
				DropoffStopID: dropoffStopID,
				SeatRow:       seats[seatIdx].row,
				SeatCol:       seats[seatIdx].col,
				SeatLabel:     seats[seatIdx].label,
				Status:        "confirmed",
				BoardTime:     shift.DepartureTime,
				Date:          shift.Date,
			}
			database.DB.Create(&assignment)
			assignedCount++
			seatIdx++
			demandIdx++
		}

		for di := range result.Details {
			if result.Details[di].ShiftID == shift.ID {
				result.Details[di].UsedSeats = assignedCount
				if result.Details[di].TotalSeats > 0 {
					result.Details[di].LoadRate = float64(assignedCount) / float64(result.Details[di].TotalSeats)
				}
				break
			}
		}
		result.TotalAssigned += assignedCount
		if assignedCount == 0 {
			result.EmptyShifts++
		}
	}

	result.TotalUnassigned = len(demands) - demandIdx
	activeShifts := 0
	totalLoad := 0.0
	for _, d := range result.Details {
		if d.TotalSeats > 0 {
			activeShifts++
			totalLoad += d.LoadRate
		}
	}
	if activeShifts > 0 {
		result.AvgLoadRate = totalLoad / float64(activeShifts)
	}

	return result, nil
}

func ValidateAssignment(shiftID, employeeID, excludeAssignmentID uint) (bool, string) {
	var shift models.Shift
	database.DB.Preload("Vehicle").First(&shift, shiftID)
	if shift.ID == 0 {
		return false, "班次不存在"
	}

	var count int64
	db := database.DB.Model(&models.Assignment{}).Where("shift_id = ? AND status = ?", shiftID, "confirmed")
	if excludeAssignmentID > 0 {
		db = db.Where("id != ?", excludeAssignmentID)
	}
	db.Count(&count)

	if shift.Vehicle != nil && int(count) >= shift.Vehicle.TotalSeats {
		return false, "班次已满员"
	}

	var existing models.Assignment
	database.DB.Where("shift_id = ? AND employee_id = ? AND status = ?", shiftID, employeeID, "confirmed").First(&existing)
	if existing.ID > 0 && existing.ID != excludeAssignmentID {
		return false, "该员工已在此班次"
	}

	return true, ""
}

func GenerateRouteSuggestions() ([]models.RouteSuggestion, error) {
	database.DB.Delete(&models.RouteSuggestion{})

	var demands []models.EmployeeDemand
	database.DB.Preload("Employee").Where("status = ?", "active").Find(&demands)

	var points []clusterPoint
	seen := make(map[uint]bool)
	for _, d := range demands {
		if !seen[d.EmployeeID] && d.Employee.HomeLat != 0 {
			points = append(points, clusterPoint{d.Employee.HomeLat, d.Employee.HomeLng, d.EmployeeID, d.Employee.Name})
			seen[d.EmployeeID] = true
		}
	}

	clusters := kMeansClustering(points, 4)

	var suggestions []models.RouteSuggestion
	for i, cluster := range clusters {
		if len(cluster) == 0 {
			continue
		}
		var sumLat, sumLng float64
		for _, p := range cluster {
			sumLat += p.lat
			sumLng += p.lng
		}
		centerLat := sumLat / float64(len(cluster))
		centerLng := sumLng / float64(len(cluster))

		var totalDist float64
		for _, p := range cluster {
			totalDist += haversine(p.lat, p.lng, centerLat, centerLng)
		}
		avgDist := totalDist / float64(len(cluster))

		suggestion := models.RouteSuggestion{
			ClusterName:       fmt.Sprintf("聚集区 %d", i+1),
			CenterLat:         centerLat,
			CenterLng:         centerLng,
			EmployeeCount:     len(cluster),
			AvgDistance:       avgDist,
			SuggestedStopName: fmt.Sprintf("建议上车点-%d", i+1),
		}
		database.DB.Create(&suggestion)
		suggestions = append(suggestions, suggestion)
	}

	return suggestions, nil
}

func kMeansClustering(points []clusterPoint, k int) [][]clusterPoint {
	if len(points) <= k {
		result := make([][]clusterPoint, len(points))
		for i, p := range points {
			result[i] = []clusterPoint{p}
		}
		return result
	}

	centroids := make([]clusterPoint, k)
	for i := 0; i < k; i++ {
		centroids[i] = points[i*len(points)/k]
	}

	for iter := 0; iter < 50; iter++ {
		clusters := make([][]clusterPoint, k)
		for _, p := range points {
			best := 0
			bestDist := math.MaxFloat64
			for ci, c := range centroids {
				d := haversine(p.lat, p.lng, c.lat, c.lng)
				if d < bestDist {
					bestDist = d
					best = ci
				}
			}
			clusters[best] = append(clusters[best], p)
		}

		changed := false
		for ci := range centroids {
			if len(clusters[ci]) == 0 {
				continue
			}
			var sumLat, sumLng float64
			for _, p := range clusters[ci] {
				sumLat += p.lat
				sumLng += p.lng
			}
			newLat := sumLat / float64(len(clusters[ci]))
			newLng := sumLng / float64(len(clusters[ci]))
			if math.Abs(newLat-centroids[ci].lat) > 0.0001 || math.Abs(newLng-centroids[ci].lng) > 0.0001 {
				changed = true
			}
			centroids[ci] = clusterPoint{newLat, newLng, 0, ""}
		}

		if !changed {
			return clusters
		}
	}

	clusters := make([][]clusterPoint, k)
	for _, p := range points {
		best := 0
		bestDist := math.MaxFloat64
		for ci, c := range centroids {
			d := haversine(p.lat, p.lng, c.lat, c.lng)
			if d < bestDist {
				bestDist = d
				best = ci
			}
		}
		clusters[best] = append(clusters[best], p)
	}
	return clusters
}

func CancelAssignment(assignmentID uint) (*models.WaitListEntry, error) {
	var assignment models.Assignment
	if err := database.DB.First(&assignment, assignmentID).Error; err != nil {
		return nil, err
	}

	database.DB.Model(&assignment).Update("status", "cancelled")

	var nextWait models.WaitListEntry
	database.DB.Where("shift_id = ? AND status = ?", assignment.ShiftID, "waiting").
		Order("seq ASC").First(&nextWait)

	if nextWait.ID > 0 {
		var shift models.Shift
		database.DB.Preload("Vehicle").First(&shift, assignment.ShiftID)
		var demand models.EmployeeDemand
		database.DB.Preload("Employee").First(&demand, nextWait.DemandID)

		seats := generateSeats(shift.Vehicle)
		var existing []models.Assignment
		database.DB.Where("shift_id = ? AND status = ?", assignment.ShiftID, "confirmed").Find(&existing)
		for _, a := range existing {
			idx := a.SeatRow*shift.Vehicle.SeatCols + a.SeatCol
			if idx >= 0 && idx < len(seats) {
				seats[idx].assigned = true
			}
		}
		freeIdx := assignment.SeatRow*shift.Vehicle.SeatCols + assignment.SeatCol
		if freeIdx >= 0 && freeIdx < len(seats) {
			seats[freeIdx].assigned = false
		}

		newSeatIdx := -1
		for si := range seats {
			if !seats[si].assigned {
				newSeatIdx = si
				break
			}
		}

		if newSeatIdx >= 0 {
			seat := seats[newSeatIdx]
			pickup, dropoff := getPickupDropoffStops(demand, &shift)

			newAssignment := models.Assignment{
				ShiftID:       assignment.ShiftID,
				DemandID:      demand.ID,
				EmployeeID:    demand.EmployeeID,
				PickupStopID:  pickup.ID,
				DropoffStopID: dropoff.ID,
				SeatRow:       seat.row,
				SeatCol:       seat.col,
				SeatLabel:     seat.label,
				Status:        "confirmed",
				BoardTime:     shift.DepartureTime,
				Date:          shift.Date,
			}
			database.DB.Create(&newAssignment)
			database.DB.Model(&nextWait).Update("status", "assigned")
			return &nextWait, nil
		}
	}

	return nil, nil
}
