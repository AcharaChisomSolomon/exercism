package purchase

import "fmt"

// NeedsLicense determines whether a license is needed to drive a type of vehicle. Only "car" and "truck" require a license.
func NeedsLicense(kind string) bool {
	return kind == "car" || kind == "truck"
}

// ChooseVehicle recommends a vehicle for selection. It always recommends the vehicle that comes first in lexicographical order.
func ChooseVehicle(option1, option2 string) string {
	v1 := option1
    if (option2 < option1) {
        v1 = option2
    }
    return fmt.Sprintf("%s is clearly the better choice.", v1)
}

// CalculateResellPrice calculates how much a vehicle can resell for at a certain age.
func CalculateResellPrice(originalPrice, age float64) float64 {
	if age < float64(3.0) {
        return float64(0.8) * originalPrice
    } else if age < float64(10.0) {
        return float64(0.7) * originalPrice 
    } else {
        return float64(0.5) * originalPrice
    }
}
