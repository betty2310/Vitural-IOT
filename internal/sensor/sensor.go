// Package sensor simulates the physical sensors of the virtual device.
package sensor

import "math/rand/v2"

// Reading is one telemetry sample, serialized as the JSON payload
// ThingsBoard expects on its telemetry endpoints.
type Reading struct {
	Temperature float64 `json:"temperature"`
	Humidity    float64 `json:"humidity"`
}

// Next produces a random but plausible reading, mimicking a real sensor
// whose values drift between calls.
func Next() Reading {
	return Reading{
		Temperature: round1(24 + rand.Float64()*6),  // 24.0–30.0 °C
		Humidity:    round1(40 + rand.Float64()*30), // 40.0–70.0 %
	}
}

func round1(v float64) float64 {
	return float64(int(v*10+0.5)) / 10
}
