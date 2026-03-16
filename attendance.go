package fingerspot

import (
	"fmt"
	"time"
)

// AttendanceState represents the type of attendance punch.
type AttendanceState int

const (
	StateCheckIn  AttendanceState = 0
	StateCheckOut AttendanceState = 1
	StateBreakOut AttendanceState = 2
	StateBreakIn  AttendanceState = 3
	StateOTIn     AttendanceState = 4
	StateOTOut    AttendanceState = 5
)

// VerifyMethod represents how the user was verified.
type VerifyMethod int

const (
	VerifyPassword    VerifyMethod = 0
	VerifyFingerprint VerifyMethod = 1
	VerifyCard        VerifyMethod = 2
)

// AttendanceLog represents a single attendance record.
type AttendanceLog struct {
	PIN        string          // User ID/PIN
	Time       time.Time       // Punch timestamp
	State      AttendanceState // Check in/out type
	VerifyType VerifyMethod    // Verification method
}

// StateString returns a human-readable string for the attendance state.
func (a *AttendanceLog) StateString() string {
	switch a.State {
	case StateCheckIn:
		return "Check In"
	case StateCheckOut:
		return "Check Out"
	case StateBreakOut:
		return "Break Out"
	case StateBreakIn:
		return "Break In"
	case StateOTIn:
		return "OT In"
	case StateOTOut:
		return "OT Out"
	default:
		return fmt.Sprintf("Unknown(%d)", int(a.State))
	}
}

// VerifyTypeString returns a human-readable string for the verification method.
func (a *AttendanceLog) VerifyTypeString() string {
	switch a.VerifyType {
	case VerifyPassword:
		return "Password"
	case VerifyFingerprint:
		return "Fingerprint"
	case VerifyCard:
		return "Card"
	default:
		return fmt.Sprintf("Unknown(%d)", int(a.VerifyType))
	}
}

// String returns a formatted string representation of the attendance log.
func (a *AttendanceLog) String() string {
	return fmt.Sprintf("PIN=%s Time=%s State=%s Verify=%s",
		a.PIN, a.Time.Format("2006-01-02 15:04:05"), a.StateString(), a.VerifyTypeString())
}

// GetAttendance retrieves all attendance logs from the device.
func (d *Device) GetAttendance() ([]AttendanceLog, error) {
	resp, err := d.execute("GetAttLog", map[string]string{"PIN": "All"})
	if err != nil {
		return nil, fmt.Errorf("get attendance: %w", err)
	}

	if len(resp.Rows) == 0 {
		return nil, nil
	}

	logs := make([]AttendanceLog, 0, len(resp.Rows))
	for _, row := range resp.Rows {
		log, err := parseAttendanceRow(row)
		if err != nil {
			d.log().Warn("skipping invalid attendance row", "error", err)
			continue
		}
		logs = append(logs, log)
	}

	d.log().Info("retrieved attendance logs", "count", len(logs))
	return logs, nil
}

// GetAttendanceByPIN retrieves attendance logs for a specific user.
func (d *Device) GetAttendanceByPIN(pin string) ([]AttendanceLog, error) {
	resp, err := d.execute("GetAttLog", map[string]string{"PIN": pin})
	if err != nil {
		return nil, fmt.Errorf("get attendance by pin: %w", err)
	}

	if len(resp.Rows) == 0 {
		return nil, nil
	}

	logs := make([]AttendanceLog, 0, len(resp.Rows))
	for _, row := range resp.Rows {
		log, err := parseAttendanceRow(row)
		if err != nil {
			d.log().Warn("skipping invalid attendance row", "error", err)
			continue
		}
		logs = append(logs, log)
	}

	return logs, nil
}

// GetAttendanceSince retrieves attendance logs after the given time.
func (d *Device) GetAttendanceSince(since time.Time) ([]AttendanceLog, error) {
	all, err := d.GetAttendance()
	if err != nil {
		return nil, err
	}

	var filtered []AttendanceLog
	for _, log := range all {
		if log.Time.After(since) {
			filtered = append(filtered, log)
		}
	}

	return filtered, nil
}

// ClearAttendance deletes all attendance logs from the device.
// WARNING: This operation is irreversible.
func (d *Device) ClearAttendance() error {
	_, err := d.execute("ClearData", map[string]string{"Value": "3"})
	if err != nil {
		return fmt.Errorf("clear attendance: %w", err)
	}
	d.log().Info("cleared all attendance logs")
	return nil
}

func parseAttendanceRow(row map[string]string) (AttendanceLog, error) {
	pin := row["PIN"]
	if pin == "" {
		return AttendanceLog{}, fmt.Errorf("missing PIN field")
	}

	dateTime := row["DateTime"]
	if dateTime == "" {
		return AttendanceLog{}, fmt.Errorf("missing DateTime field")
	}

	t, err := time.Parse("2006-01-02 15:04:05", dateTime)
	if err != nil {
		return AttendanceLog{}, fmt.Errorf("parse time %q: %w", dateTime, err)
	}

	state := parseIntField(row["Status"])
	verified := parseIntField(row["Verified"])

	return AttendanceLog{
		PIN:        pin,
		Time:       t,
		State:      AttendanceState(state),
		VerifyType: VerifyMethod(verified),
	}, nil
}

func parseIntField(s string) int {
	if s == "" {
		return 0
	}
	n := 0
	for _, c := range s {
		if c >= '0' && c <= '9' {
			n = n*10 + int(c-'0')
		}
	}
	return n
}
