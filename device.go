package fingerspot

import (
	"fmt"
	"sync"
	"time"

	"github.com/farizfadian/go-fingerspot/internal/soap"
)

// Device represents a connection to a Fingerspot attendance device.
type Device struct {
	mu      sync.Mutex
	host    string
	opts    Options
	client  *soap.Client
	connected bool
}

// newDevice creates a new Device instance.
func newDevice(host string, opts Options) *Device {
	return &Device{
		host: host,
		opts: opts,
	}
}

// connect establishes communication with the device.
func (d *Device) connect() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.connected {
		return ErrAlreadyConnected
	}

	d.client = soap.NewClient(d.host, d.opts.Port, d.opts.Key, d.opts.Timeout)

	// Verify connectivity by requesting device date/time
	resp, err := d.client.Execute("GetDate", nil)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrConnectionFailed, err)
	}

	if resp == nil {
		return fmt.Errorf("%w: empty response", ErrConnectionFailed)
	}

	d.connected = true
	d.opts.Logger.Info("connected to device", "host", d.host, "port", d.opts.Port)
	return nil
}

// Disconnect closes the connection to the device.
func (d *Device) Disconnect() {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.connected = false
	d.client = nil
	d.opts.Logger.Info("disconnected from device", "host", d.host)
}

// IsConnected returns whether the device is currently connected.
func (d *Device) IsConnected() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.connected
}

// Address returns the device host address.
func (d *Device) Address() string {
	return d.host
}

// execute sends a SOAP command with mutex protection and connection check.
func (d *Device) execute(command string, args map[string]string) (*soap.Response, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if !d.connected {
		return nil, ErrNotConnected
	}

	d.opts.Logger.Debug("executing command", "command", command)
	resp, err := d.client.Execute(command, args)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// executeOrdered sends a SOAP command with ordered arguments.
func (d *Device) executeOrdered(command string, args []soap.Arg) (*soap.Response, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if !d.connected {
		return nil, ErrNotConnected
	}

	d.opts.Logger.Debug("executing command", "command", command)
	resp, err := d.client.ExecuteOrdered(command, args)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// Restart restarts the device.
func (d *Device) Restart() error {
	_, err := d.execute("Restart", nil)
	if err != nil {
		return fmt.Errorf("restart: %w", err)
	}

	d.mu.Lock()
	d.connected = false
	d.client = nil
	d.mu.Unlock()

	return nil
}

// RefreshDB refreshes the device database.
func (d *Device) RefreshDB() error {
	_, err := d.execute("RefreshDB", nil)
	if err != nil {
		return fmt.Errorf("refresh db: %w", err)
	}
	return nil
}

// GetTime returns the current device time.
func (d *Device) GetTime() (time.Time, error) {
	resp, err := d.execute("GetDate", nil)
	if err != nil {
		return time.Time{}, fmt.Errorf("get time: %w", err)
	}

	if len(resp.Rows) == 0 {
		return time.Time{}, fmt.Errorf("get time: %w", ErrNoData)
	}

	dateStr := resp.Rows[0]["Date"]
	timeStr := resp.Rows[0]["Time"]
	if dateStr == "" || timeStr == "" {
		return time.Time{}, fmt.Errorf("get time: %w: missing date or time field", ErrInvalidResponse)
	}

	t, err := time.Parse("2006-01-02 15:04:05", dateStr+" "+timeStr)
	if err != nil {
		return time.Time{}, fmt.Errorf("get time: parse: %w", err)
	}
	return t, nil
}

// SetTime sets the device clock.
func (d *Device) SetTime(t time.Time) error {
	args := []soap.Arg{
		{Name: "Date", Value: t.Format("2006-01-02"), Type: "string"},
		{Name: "Time", Value: t.Format("15:04:05"), Type: "string"},
	}
	_, err := d.executeOrdered("SetDate", args)
	if err != nil {
		return fmt.Errorf("set time: %w", err)
	}
	return nil
}

// SyncTime synchronizes the device clock with the local system time.
func (d *Device) SyncTime() error {
	return d.SetTime(time.Now())
}

// log returns the configured logger.
func (d *Device) log() Logger {
	return d.opts.Logger
}
