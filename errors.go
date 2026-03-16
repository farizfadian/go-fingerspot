package fingerspot

import (
	"errors"
	"fmt"
)

var (
	ErrNotConnected    = errors.New("fingerspot: not connected to device")
	ErrAlreadyConnected = errors.New("fingerspot: already connected")
	ErrTimeout         = errors.New("fingerspot: connection timeout")
	ErrConnectionFailed = errors.New("fingerspot: connection failed")
	ErrCommandFailed   = errors.New("fingerspot: command failed")
	ErrUserNotFound    = errors.New("fingerspot: user not found")
	ErrNoData          = errors.New("fingerspot: no data returned")
	ErrDeviceBusy      = errors.New("fingerspot: device busy")
	ErrInvalidResponse = errors.New("fingerspot: invalid response from device")
	ErrInvalidKey      = errors.New("fingerspot: invalid communication key")
)

// DeviceError represents an error returned by the device.
type DeviceError struct {
	Code    int
	Message string
}

func (e *DeviceError) Error() string {
	return fmt.Sprintf("fingerspot: device error %d: %s", e.Code, e.Message)
}

// IsNotConnected returns true if the error indicates no connection.
func IsNotConnected(err error) bool {
	return errors.Is(err, ErrNotConnected)
}

// IsTimeout returns true if the error indicates a timeout.
func IsTimeout(err error) bool {
	return errors.Is(err, ErrTimeout)
}

// IsUserNotFound returns true if the error indicates user was not found.
func IsUserNotFound(err error) bool {
	return errors.Is(err, ErrUserNotFound)
}
