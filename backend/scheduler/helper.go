package scheduler

import "commuter-shuttle/models"

func FindStops(demand models.EmployeeDemand, shift models.Shift) (uint, uint) {
	pickup, dropoff := getPickupDropoffStops(demand, &shift)
	var pID, dID uint
	if pickup != nil {
		pID = pickup.ID
	}
	if dropoff != nil {
		dID = dropoff.ID
	}
	return pID, dID
}
