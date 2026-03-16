# CLAUDE.md - go-fingerspot SDK

> **PENTING**: File ini adalah konteks utama untuk Claude AI. Baca dan pahami sebelum melakukan perubahan apapun.

---

## 🎯 Project Identity

| Attribute | Value |
|-----------|-------|
| **Project Name** | go-fingerspot |
| **Repository** | github.com/farizfadian/go-fingerspot |
| **Type** | Go SDK / Library |
| **Purpose** | Fingerspot/Solutions Attendance Device Communication via SOAP/HTTP |
| **License** | MIT (Open Source) |
| **Owner** | Fariz Fadian (farislash@gmail.com) |
| **Status** | v0.1.0 - Initial implementation complete, pending real device testing |

---

## 👤 Owner Context

- **Fariz Fadian** - Go developer building open-source attendance device SDKs
- Owns **Solution Fingerprint X609** device for physical testing
- Building toward **BizCore Multi Portal** - a unified attendance middleware
- Prefers **Bahasa Indonesia** for communication
- Uses Claude Chat for planning, Claude CLI for implementation

---

## 📋 Description

`go-fingerspot` is a pure Go library for communicating with Fingerspot (Solutions) attendance devices. It implements the SOAP/XML protocol over HTTP.

### Key Discovery
**Solution/Fingerspot devices are confirmed ZKTeco rebrands:**
- Uses identical `zkemkeeper.dll` SDK
- UI settings identical to ZKTeco devices
- Supports BOTH TCP (port 4370) and SOAP/HTTP (port 80)
- This means `go-zkteco` can also connect to these devices via TCP

### Features (Implemented)
- Pure Go implementation (no CGO, no external SDK)
- HTTP/SOAP communication (stateless, cross-platform)
- Read attendance logs (all, by PIN, by date)
- Manage users (CRUD)
- Fingerprint template operations
- Device control (time sync, restart, refresh DB)
- Full test suite with mock HTTP server
- API consistent with go-zkteco

### Supported Devices
- Solution X609 (Fariz has this for testing)
- Fingerspot X100-C, X105
- Solution brand devices (same manufacturer as Fingerspot)
- Most Fingerspot/Solution devices with web interface on port 80

---

## 🏗️ Architecture (Current)

```
go-fingerspot/
├── CLAUDE.md                    # AI context (this file)
├── README.md                    # Public documentation
├── .gitignore                   # Excludes docs/ (proprietary SDK)
├── go.mod                       # Go module
│
├── fingerspot.go                # Entry: Connect(), MustConnect(), Ping()
├── device.go                    # Device struct, time ops, restart, RefreshDB
├── attendance.go                # GetAttendance(), GetAttendanceByPIN(), GetAttendanceSince()
├── user.go                      # GetUsers(), GetUser(), SetUser(), DeleteUser(), templates
├── errors.go                    # Sentinel errors + IsXXX() helpers
├── options.go                   # WithPort(), WithKey(), WithTimeout(), WithLogger()
├── fingerspot_test.go           # Integration tests with mock HTTP server
│
├── internal/
│   └── soap/
│       ├── client.go            # SOAP HTTP client
│       ├── request.go           # XML request builder
│       ├── response.go          # XML response parser
│       └── response_test.go     # Parser unit tests
│
├── cmd/
│   └── example/
│       └── main.go              # Usage example
│
└── docs/                        # SDK docs from CD (git-ignored, proprietary)
    └── Solution Fingerprint SDK/
        ├── SDK/NEW SDK Colour/  # TCP/zkemkeeper SDK (C#, VB demos)
        └── SDK/WEB SDK/         # SOAP/HTTP SDK (PHP demos, manual)
```

---

## 🔌 Protocol Specification

### Connection
- **Transport**: HTTP/1.0
- **Default Port**: 80
- **Endpoint**: `/iWsService`
- **Method**: POST
- **Content-Type**: text/xml
- **Session**: Stateless (no session management needed)

### SOAP Request Format
```xml
<{Command}>
    <ArgComKey xsi:type="xsd:integer">{Key}</ArgComKey>
    <Arg>
        <Field xsi:type="xsd:{type}">{value}</Field>
    </Arg>
</{Command}>
```

**Note**: NOT standard SOAP - no `<soap:Envelope>` or `<soap:Body>` wrappers.

### SOAP Response Format
```xml
<{Command}Response>
    <Row>
        {Data fields}
    </Row>
</{Command}Response>
```

Or for action commands:
```xml
<{Command}Response>
    <Information>{status message}</Information>
</{Command}Response>
```

### All Known Commands

| Command | Description | Key Arguments |
|---------|-------------|---------------|
| `GetAttLog` | Get attendance logs | `PIN=All` or specific PIN |
| `GetUserInfo` | Get user information | `PIN=All` or specific PIN |
| `SetUserInfo` | Create/update user | `PIN`, `Name` |
| `DeleteUser` | Delete user | `PIN` |
| `GetUserTemplate` | Get fingerprint template | `PIN`, `FingerID` |
| `SetUserTemplate` | Upload fingerprint template | `PIN`, `FingerID`, `Size`, `Valid`, `Template` |
| `DeleteTemplate` | Delete fingerprint template | `PIN` |
| `GetDate` | Get device date/time | None |
| `SetDate` | Set device date/time | `Date` (YYYY-MM-DD), `Time` (HH:MM:SS) |
| `ClearData` | Clear attendance logs | `Value=3` |
| `Restart` | Restart device | None |
| `RefreshDB` | Refresh device database | None |

### Status Codes (Attendance)
- 0 = Check In, 1 = Check Out, 2 = Break Out, 3 = Break In, 4 = OT In, 5 = OT Out

### Verified Codes
- 0 = Password, 1 = Fingerprint, 2 = Card

---

## 💻 Public API

```go
// Connect
device, err := fingerspot.Connect("192.168.1.201",
    fingerspot.WithPort(80),
    fingerspot.WithKey("0"),
    fingerspot.WithTimeout(10*time.Second),
    fingerspot.WithLogger(myLogger),
)
defer device.Disconnect()

// Attendance
logs, err := device.GetAttendance()
logs, err := device.GetAttendanceByPIN("1")
logs, err := device.GetAttendanceSince(time.Now().Add(-24*time.Hour))
err := device.ClearAttendance()

// Users
users, err := device.GetUsers()
user, err := device.GetUser("1")
err := device.SetUser(fingerspot.User{PIN: "1", Name: "Fariz"})
err := device.DeleteUser("1")

// Templates
tmpl, err := device.GetUserTemplate("1", "0")
err := device.DeleteTemplate("1")

// Device
t, err := device.GetTime()
err := device.SetTime(time.Now())
err := device.SyncTime()
err := device.Restart()
err := device.RefreshDB()

// Utilities
fingerspot.Ping("192.168.1.201", 5*time.Second)
device := fingerspot.MustConnect("192.168.1.201")
```

---

## 🔗 Related Projects & BizCore Vision

| Project | Purpose | Status |
|---------|---------|--------|
| `go-fingerspot` | Solution/Fingerspot SDK (SOAP/HTTP) | v0.1.0 - Implemented |
| `go-zkteco` | ZKTeco device SDK (TCP binary protocol) | Implemented |
| `bizcore-attendance-bridge` | BizCore middleware - unified API for both SDKs | Planned |

### BizCore Architecture
```
┌─────────────────────────────────────────┐
│        BizCore Attendance Bridge         │
│     (unified interface for all devices)  │
├───────────────────┬─────────────────────┤
│  go-zkteco (TCP)  │ go-fingerspot (SOAP) │
├───────────────────┼─────────────────────┤
│  ZKTeco devices   │ Solution/Fingerspot  │
│  port 4370        │ devices port 80      │
└───────────────────┴─────────────────────┘
```

**Note**: Since Solution = ZKTeco rebrand, go-zkteco can also connect to Solution devices via TCP (port 4370). The bridge can offer both protocols for redundancy.

---

## ⚠️ Development Notes

1. **SOAP is non-standard** - No SOAP envelope, just raw XML command tags
2. **No session management** - Each HTTP request is independent
3. **ArgComKey** is the device password/key (usually "0", configurable on device)
4. **Port 80** is standard - some devices may use different ports
5. **XML parsing** - Custom parser in internal/soap (not encoding/xml) because device XML is non-standard
6. **docs/ is git-ignored** - Contains proprietary SDK from Fingerspot CD (DLLs, PDFs)
7. **HTTP/1.0** - Device explicitly uses HTTP/1.0, not 1.1

---

## 📝 Next Steps

1. **Test with real X609 device** - Validate SOAP communication works
2. **Adjust based on real responses** - Device may have quirks not in docs
3. **Add more commands** if discovered during testing
4. **Build BizCore bridge** - After both SDKs are validated

---

*Last Updated: March 2026*
*Maintained by: Fariz Fadian*
