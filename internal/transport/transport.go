// Package transport contains the two telemetry uplinks of the virtual
// device: MQTT (Lab 1 · Bài tập 2) and HTTP (Lab 1 · Bài tập 3).
package transport

// Sender pushes one JSON telemetry payload to ThingsBoard.
type Sender interface {
	Name() string
	Send(payload []byte) error
	Close()
}
