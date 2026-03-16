# go-fingerspot

A pure Go library for communicating with **Fingerspot** and **Solution** attendance devices via SOAP/HTTP protocol.

## Features

- **Pure Go** — no CGO, no external DLLs
- **Cross-platform** — Linux, Windows, macOS, ARM
- **Simple HTTP/SOAP** — stateless requests, no session management
- **Read attendance logs** — all, by user, by date
- **Manage users** — create, read, update, delete
- **Fingerprint templates** — download/upload
- **Device control** — time sync, restart

## Supported Devices

- Solution X609
- Fingerspot X100-C, X105
- Solution brand devices
- Most Fingerspot/Solution devices with web interface on port 80

## Installation

```bash
go get github.com/farizfadian/go-fingerspot
```

## Quick Start

```go
package main

import (
    "fmt"
    "log"
    "time"

    "github.com/farizfadian/go-fingerspot"
)

func main() {
    // Connect to device
    device, err := fingerspot.Connect("192.168.1.201",
        fingerspot.WithPort(80),
        fingerspot.WithKey("0"),
        fingerspot.WithTimeout(10*time.Second),
    )
    if err != nil {
        log.Fatal(err)
    }
    defer device.Disconnect()

    // Get attendance logs
    logs, err := device.GetAttendance()
    if err != nil {
        log.Fatal(err)
    }

    for _, l := range logs {
        fmt.Printf("User %s punched at %s (%s via %s)\n",
            l.PIN,
            l.Time.Format("2006-01-02 15:04:05"),
            l.StateString(),
            l.VerifyTypeString(),
        )
    }
}
```

## API Reference

### Connection

```go
// Connect with options
device, err := fingerspot.Connect("192.168.1.201",
    fingerspot.WithPort(80),           // default: 80
    fingerspot.WithKey("0"),           // default: "0"
    fingerspot.WithTimeout(10*time.Second), // default: 10s
    fingerspot.WithLogger(myLogger),   // optional
)

// Quick connect (panics on error)
device := fingerspot.MustConnect("192.168.1.201")

// Check if device is reachable
err := fingerspot.Ping("192.168.1.201", 5*time.Second)

// Disconnect
device.Disconnect()
```

### Attendance

```go
// Get all attendance logs
logs, err := device.GetAttendance()

// Get logs for specific user
logs, err := device.GetAttendanceByPIN("1")

// Get logs after a specific time
logs, err := device.GetAttendanceSince(time.Now().Add(-24 * time.Hour))

// Clear all attendance logs (WARNING: irreversible)
err := device.ClearAttendance()
```

Each `AttendanceLog` contains:

| Field | Type | Description |
|-------|------|-------------|
| `PIN` | string | User ID |
| `Time` | time.Time | Punch timestamp |
| `State` | AttendanceState | 0=CheckIn, 1=CheckOut, 2=BreakOut, 3=BreakIn, 4=OTIn, 5=OTOut |
| `VerifyType` | VerifyMethod | 0=Password, 1=Fingerprint, 2=Card |

### Users

```go
// Get all users
users, err := device.GetUsers()

// Get specific user
user, err := device.GetUser("1")

// Create or update user
err := device.SetUser(fingerspot.User{
    PIN:  "10",
    Name: "John Doe",
})

// Delete user
err := device.DeleteUser("10")
```

### Fingerprint Templates

```go
// Download fingerprint template
tmpl, err := device.GetUserTemplate("1", "0") // PIN, FingerID (0-9)

// Delete fingerprint templates
err := device.DeleteTemplate("1")
```

### Device Control

```go
// Get device time
t, err := device.GetTime()

// Set device time
err := device.SetTime(time.Now())

// Sync device time with system
err := device.SyncTime()

// Restart device
err := device.Restart()

// Refresh device database
err := device.RefreshDB()
```

### Error Handling

```go
device, err := fingerspot.Connect("192.168.1.201")
if err != nil {
    if fingerspot.IsTimeout(err) {
        // Device not reachable
    }
    log.Fatal(err)
}

user, err := device.GetUser("999")
if fingerspot.IsUserNotFound(err) {
    // User does not exist
}
```

## Protocol

This library communicates via HTTP POST to the device's `/iWsService` endpoint on port 80. The protocol uses a simplified SOAP/XML format (not standard SOAP).

```
Client                          Device (port 80)
  |                                |
  |  POST /iWsService             |
  |  Content-Type: text/xml       |
  |  <GetAttLog>...</GetAttLog>   |
  |------------------------------->|
  |                                |
  |  <GetAttLogResponse>           |
  |    <Row>...</Row>              |
  |  </GetAttLogResponse>          |
  |<-------------------------------|
```

## Related Projects

| Project | Description |
|---------|-------------|
| [go-zkteco](https://github.com/farizfadian/go-zkteco) | ZKTeco attendance device SDK (TCP protocol) |

## License

MIT License - see [LICENSE](LICENSE) file.
