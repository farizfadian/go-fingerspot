# CLAUDE.md - go-fingerspot SDK

> **PENTING**: File ini adalah konteks utama untuk Claude AI. Baca dan pahami sebelum melakukan perubahan apapun.

---

## 🎯 Project Identity

| Attribute | Value |
|-----------|-------|
| **Project Name** | go-fingerspot |
| **Repository** | github.com/farizfadian/go-fingerspot |
| **Type** | Go SDK / Library |
| **Purpose** | Fingerspot/Solutions Attendance Device Communication |
| **License** | MIT (Open Source) |
| **Owner** | Fariz Fadian |

---

## 📋 Description

`go-fingerspot` is a pure Go library for communicating with Fingerspot (Solutions) attendance devices. It implements the SOAP/XML protocol over HTTP, making it simpler than the ZKTeco TCP protocol.

### Features
- Pure Go implementation (no CGO, no external SDK)
- HTTP/SOAP communication (easier than TCP)
- Read attendance logs
- Manage users
- Cross-platform (Linux, Windows, macOS, ARM)

### Supported Devices
- Fingerspot X100-C (confirmed SOAP support)
- Fingerspot X105
- Fingerspot X609 (Fariz has this for testing)
- Solution brand devices (same manufacturer)
- Most Fingerspot devices with web interface on port 80

---

## 🏗️ Architecture

```
go-fingerspot/
├── CLAUDE.md                    # AI context (this file)
├── README.md                    # Public documentation
├── LICENSE                      # MIT License
├── go.mod                       # Go module
│
├── fingerspot.go                # Main entry point (public API)
├── device.go                    # Device struct and methods
├── attendance.go                # Attendance operations
├── user.go                      # User management
├── errors.go                    # Error definitions
├── options.go                   # Configuration options
│
├── internal/
│   └── soap/
│       ├── client.go            # SOAP HTTP client
│       ├── request.go           # XML request builder
│       └── response.go          # XML response parser
│
├── cmd/
│   └── example/
│       └── main.go              # Usage example
│
└── docs/                        # SDK documentation from CD
    └── (documentation files)
```

---

## 🔌 Protocol Specification

### Connection
- **Transport**: HTTP
- **Default Port**: 80
- **Endpoint**: `/iWsService`
- **Method**: POST
- **Content-Type**: text/xml

### SOAP Request Format

```xml
POST /iWsService HTTP/1.0
Content-Type: text/xml
Content-Length: {length}

<{Command}>
    <ArgComKey xsi:type="xsd:integer">{Key}</ArgComKey>
    <Arg>
        {Arguments}
    </Arg>
</{Command}>
```

### SOAP Response Format

```xml
<{Command}Response>
    <Row>
        {Data fields}
    </Row>
    <Row>
        ...
    </Row>
</{Command}Response>
```

### Known Commands

| Command | Description | Arguments |
|---------|-------------|-----------|
| `GetAttLog` | Get attendance logs | `<PIN>All</PIN>` or specific PIN |
| `GetUserInfo` | Get user information | `<PIN>All</PIN>` or specific PIN |
| `SetUserInfo` | Create/update user | User fields |
| `DeleteUser` | Delete user | `<PIN>{pin}</PIN>` |
| `GetDeviceInfo` | Get device info | None |
| `GetDateTime` | Get device time | None |
| `SetDateTime` | Set device time | DateTime value |

### GetAttLog Response Fields

```xml
<GetAttLogResponse>
    <Row>
        <PIN>1</PIN>                          <!-- User ID/PIN -->
        <DateTime>2024-01-15 08:00:00</DateTime>  <!-- Punch time -->
        <Status>0</Status>                    <!-- 0=In, 1=Out, 2=BreakOut, 3=BreakIn -->
        <Verified>1</Verified>                <!-- Verification method -->
    </Row>
</GetAttLogResponse>
```

### Status Codes
- 0 = Check In
- 1 = Check Out
- 2 = Break Out
- 3 = Break In
- 4 = OT In
- 5 = OT Out

### Verified Codes
- 0 = Password
- 1 = Fingerprint
- 2 = Card

---

## 💻 Public API Design

### Basic Usage

```go
import "github.com/farizfadian/go-fingerspot"

// Connect to device
device, err := fingerspot.Connect("192.168.1.201")
if err != nil {
    log.Fatal(err)
}

// Get attendance logs
logs, err := device.GetAttendance()
if err != nil {
    log.Fatal(err)
}

for _, log := range logs {
    fmt.Printf("User %s punched at %s\n", log.PIN, log.Time)
}
```

### With Options

```go
device, err := fingerspot.Connect("192.168.1.201",
    fingerspot.WithPort(80),
    fingerspot.WithKey("0"),
    fingerspot.WithTimeout(10*time.Second),
)
```

---

## 📚 Documentation from CD SDK

The `docs/` folder contains official SDK documentation from the Fingerspot CD.
Claude should read these files to understand:
- Complete command list
- All request/response formats
- Error codes
- Device-specific variations

---

## 🔗 Related Projects

| Project | Purpose |
|---------|---------|
| `go-zkteco` | ZKTeco device SDK (TCP protocol) |
| `bizcore-attendance-bridge` | BizCore middleware using both SDKs |

---

## ⚠️ Development Notes

1. **SOAP is simpler** than ZKTeco TCP - just HTTP POST with XML
2. **No session management** needed - each request is independent
3. **ArgComKey** is the device password/key (usually "0")
4. **Port 80** is standard - some devices may use different ports
5. **XML parsing** - use Go's encoding/xml package

---

## 📝 Tasks for Claude Code

When implementing this SDK:

1. **Read docs/ folder** - Understand official SDK documentation
2. **Implement SOAP client** - HTTP POST with XML
3. **Parse XML responses** - Handle various response formats
4. **Create public API** - Similar to go-zkteco for consistency
5. **Write tests** - Unit tests with mock HTTP server
6. **Test with real device** - Fariz has X609 for testing

---

*Last Updated: March 2025*
*Maintained by: Fariz Fadian*
