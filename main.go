// package main

// import (
// 	"fmt"
// 	"math"
// )

// const earthRadius = 6371000 // meters

// func toRadians(deg float64) float64 {
// 	return deg * math.Pi / 180
// }

// func distance(lat1, lon1, lat2, lon2 float64) float64 {
// 	dLat := toRadians(lat2 - lat1)
// 	dLon := toRadians(lon2 - lon1)

// 	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
// 		math.Cos(toRadians(lat1))*math.Cos(toRadians(lat2))*
// 			math.Sin(dLon/2)*math.Sin(dLon/2)

// 	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

// 	return earthRadius * c
// }

// func main() {
// 	officeLat := 10.7905
// 	officeLon := 78.7047
// 	radius := 200.0

// 	userLat := 10.7910
// 	userLon := 78.7050

// 	dist := distance(officeLat, officeLon, userLat, userLon)

// 	fmt.Println("Distance:", dist)

// 	if dist <= radius {
// 		fmt.Println("Inside Geofence")
// 	} else {
// 		fmt.Println("Outside Geofence")
// 	}
// }

package main

import "fmt"

func main() {

	students := map[string]int{
		"Ravi":  85,
		"Kumar": 92,
		"Anu":   78,
		"John":  88,
	}

	var highestMark int
	var firstMark string

	for name, mark := range students {
		// mark = highestMark

		if mark > highestMark {
			firstMark = name
			highestMark = mark
			// fmt.Printf("%s - %v\n", name, mark)
		}

	}
	fmt.Printf("%s - %v\n", firstMark, highestMark)

}
