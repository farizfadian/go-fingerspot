// Package fingerspot provides a Go SDK for communicating with
// Fingerspot (Solutions) attendance devices via SOAP/HTTP.
//
// Basic usage:
//
//	device, err := fingerspot.Connect("192.168.1.201")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	defer device.Disconnect()
//
//	logs, err := device.GetAttendance()
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	for _, l := range logs {
//	    fmt.Println(l.String())
//	}
package fingerspot

import (
	"fmt"
	"time"

	"github.com/farizfadian/go-fingerspot/internal/soap"
)

// Connect establishes a connection to a Fingerspot device.
func Connect(host string, opts ...Option) (*Device, error) {
	o := defaultOptions()
	for _, opt := range opts {
		opt(&o)
	}

	device := newDevice(host, o)
	if err := device.connect(); err != nil {
		return nil, err
	}

	return device, nil
}

// MustConnect connects to a device, panicking on error.
func MustConnect(host string, opts ...Option) *Device {
	device, err := Connect(host, opts...)
	if err != nil {
		panic(fmt.Sprintf("fingerspot: connect to %s: %v", host, err))
	}
	return device
}

// Ping checks if a Fingerspot device is reachable at the given address.
func Ping(host string, timeout time.Duration) error {
	client := soap.NewClient(host, DefaultPort, DefaultKey, timeout)
	return client.Ping()
}
