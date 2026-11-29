// Package weather provides tools for weather forecasting.
package weather

var (
    // CurrentCondition represents the current weather condition.
	CurrentCondition string
    // CurrentLocation represents the current location of the place to receive a weather forecast.
	CurrentLocation  string
)

// Forecast accepts the city name and the current condition and returns the weather forecast.
func Forecast(city, condition string) string {
	CurrentLocation, CurrentCondition = city, condition
	return CurrentLocation + " - current weather condition: " + CurrentCondition
}
