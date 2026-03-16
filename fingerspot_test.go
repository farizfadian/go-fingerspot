package fingerspot

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// mockDevice creates a test HTTP server that simulates a Fingerspot device.
func mockDevice(handler http.HandlerFunc) (*httptest.Server, string, int) {
	server := httptest.NewServer(handler)
	// Parse host and port from server URL
	addr := server.URL[len("http://"):]
	parts := strings.Split(addr, ":")
	host := parts[0]
	port := 0
	for _, c := range parts[1] {
		port = port*10 + int(c-'0')
	}
	return server, host, port
}

func TestConnect(t *testing.T) {
	server, host, port := mockDevice(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/xml")
		fmt.Fprint(w, `<GetDateResponse>
<Row>
<Date>2024-01-15</Date>
<Time>08:00:00</Time>
</Row>
</GetDateResponse>`)
	})
	defer server.Close()

	device, err := Connect(host, WithPort(port), WithTimeout(5*time.Second))
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer device.Disconnect()

	if !device.IsConnected() {
		t.Error("expected device to be connected")
	}
	if device.Address() != host {
		t.Errorf("expected address %s, got %s", host, device.Address())
	}
}

func TestGetAttendance(t *testing.T) {
	server, host, port := mockDevice(func(w http.ResponseWriter, r *http.Request) {
		body := make([]byte, r.ContentLength)
		r.Body.Read(body)
		reqBody := string(body)

		if strings.Contains(reqBody, "GetDate") {
			fmt.Fprint(w, `<GetDateResponse><Row><Date>2024-01-15</Date><Time>08:00:00</Time></Row></GetDateResponse>`)
			return
		}

		w.Header().Set("Content-Type", "text/xml")
		fmt.Fprint(w, `<GetAttLogResponse>
<Row>
<PIN>1</PIN>
<DateTime>2024-01-15 08:00:00</DateTime>
<Status>0</Status>
<Verified>1</Verified>
</Row>
<Row>
<PIN>1</PIN>
<DateTime>2024-01-15 17:00:00</DateTime>
<Status>1</Status>
<Verified>1</Verified>
</Row>
</GetAttLogResponse>`)
	})
	defer server.Close()

	device, err := Connect(host, WithPort(port), WithTimeout(5*time.Second))
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer device.Disconnect()

	logs, err := device.GetAttendance()
	if err != nil {
		t.Fatalf("GetAttendance failed: %v", err)
	}

	if len(logs) != 2 {
		t.Fatalf("expected 2 logs, got %d", len(logs))
	}

	if logs[0].PIN != "1" {
		t.Errorf("expected PIN 1, got %s", logs[0].PIN)
	}
	if logs[0].State != StateCheckIn {
		t.Errorf("expected StateCheckIn, got %d", logs[0].State)
	}
	if logs[0].VerifyType != VerifyFingerprint {
		t.Errorf("expected VerifyFingerprint, got %d", logs[0].VerifyType)
	}
	if logs[0].StateString() != "Check In" {
		t.Errorf("expected 'Check In', got %s", logs[0].StateString())
	}

	if logs[1].State != StateCheckOut {
		t.Errorf("expected StateCheckOut, got %d", logs[1].State)
	}
}

func TestGetUsers(t *testing.T) {
	server, host, port := mockDevice(func(w http.ResponseWriter, r *http.Request) {
		body := make([]byte, r.ContentLength)
		r.Body.Read(body)
		reqBody := string(body)

		if strings.Contains(reqBody, "GetDate") {
			fmt.Fprint(w, `<GetDateResponse><Row><Date>2024-01-15</Date><Time>08:00:00</Time></Row></GetDateResponse>`)
			return
		}

		fmt.Fprint(w, `<GetUserInfoResponse>
<Row>
<PIN>1</PIN>
<Name>Fariz</Name>
</Row>
<Row>
<PIN>2</PIN>
<Name>Admin</Name>
</Row>
</GetUserInfoResponse>`)
	})
	defer server.Close()

	device, err := Connect(host, WithPort(port), WithTimeout(5*time.Second))
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer device.Disconnect()

	users, err := device.GetUsers()
	if err != nil {
		t.Fatalf("GetUsers failed: %v", err)
	}

	if len(users) != 2 {
		t.Fatalf("expected 2 users, got %d", len(users))
	}
	if users[0].Name != "Fariz" {
		t.Errorf("expected name Fariz, got %s", users[0].Name)
	}
}

func TestSetUser(t *testing.T) {
	var receivedBody string
	server, host, port := mockDevice(func(w http.ResponseWriter, r *http.Request) {
		body := make([]byte, r.ContentLength)
		r.Body.Read(body)
		receivedBody = string(body)

		if strings.Contains(receivedBody, "GetDate") {
			fmt.Fprint(w, `<GetDateResponse><Row><Date>2024-01-15</Date><Time>08:00:00</Time></Row></GetDateResponse>`)
			return
		}

		fmt.Fprint(w, `<SetUserInfoResponse><Information>Successfully</Information></SetUserInfoResponse>`)
	})
	defer server.Close()

	device, err := Connect(host, WithPort(port), WithTimeout(5*time.Second))
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer device.Disconnect()

	err = device.SetUser(User{PIN: "10", Name: "New User"})
	if err != nil {
		t.Fatalf("SetUser failed: %v", err)
	}

	if !strings.Contains(receivedBody, "SetUserInfo") {
		t.Error("expected SetUserInfo command in request")
	}
}

func TestDisconnect(t *testing.T) {
	server, host, port := mockDevice(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<GetDateResponse><Row><Date>2024-01-15</Date><Time>08:00:00</Time></Row></GetDateResponse>`)
	})
	defer server.Close()

	device, err := Connect(host, WithPort(port), WithTimeout(5*time.Second))
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}

	device.Disconnect()
	if device.IsConnected() {
		t.Error("expected device to be disconnected")
	}

	_, err = device.GetAttendance()
	if err == nil {
		t.Error("expected error when calling method on disconnected device")
	}
	if !IsNotConnected(err) {
		t.Errorf("expected ErrNotConnected, got %v", err)
	}
}

func TestGetTime(t *testing.T) {
	server, host, port := mockDevice(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<GetDateResponse>
<Row>
<Date>2024-06-15</Date>
<Time>14:30:00</Time>
</Row>
</GetDateResponse>`)
	})
	defer server.Close()

	device, err := Connect(host, WithPort(port), WithTimeout(5*time.Second))
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer device.Disconnect()

	deviceTime, err := device.GetTime()
	if err != nil {
		t.Fatalf("GetTime failed: %v", err)
	}

	expected := time.Date(2024, 6, 15, 14, 30, 0, 0, time.UTC)
	if !deviceTime.Equal(expected) {
		t.Errorf("expected %v, got %v", expected, deviceTime)
	}
}

func TestAttendanceLogString(t *testing.T) {
	log := AttendanceLog{
		PIN:        "1",
		Time:       time.Date(2024, 1, 15, 8, 0, 0, 0, time.UTC),
		State:      StateCheckIn,
		VerifyType: VerifyFingerprint,
	}

	s := log.String()
	if !strings.Contains(s, "PIN=1") {
		t.Errorf("expected PIN=1 in string, got %s", s)
	}
	if !strings.Contains(s, "Check In") {
		t.Errorf("expected 'Check In' in string, got %s", s)
	}
	if !strings.Contains(s, "Fingerprint") {
		t.Errorf("expected 'Fingerprint' in string, got %s", s)
	}
}
