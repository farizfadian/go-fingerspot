package soap

import (
	"testing"
)

func TestParseResponse_AttendanceLogs(t *testing.T) {
	body := `<GetAttLogResponse>
<Row>
<PIN>1</PIN>
<DateTime>2024-01-15 08:00:00</DateTime>
<Status>0</Status>
<Verified>1</Verified>
</Row>
<Row>
<PIN>2</PIN>
<DateTime>2024-01-15 17:30:00</DateTime>
<Status>1</Status>
<Verified>2</Verified>
</Row>
</GetAttLogResponse>`

	resp := ParseResponse(body)

	if resp.Command != "GetAttLog" {
		t.Errorf("expected command GetAttLog, got %s", resp.Command)
	}

	if len(resp.Rows) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(resp.Rows))
	}

	// First row
	if resp.Rows[0]["PIN"] != "1" {
		t.Errorf("row 0 PIN: expected 1, got %s", resp.Rows[0]["PIN"])
	}
	if resp.Rows[0]["DateTime"] != "2024-01-15 08:00:00" {
		t.Errorf("row 0 DateTime: expected 2024-01-15 08:00:00, got %s", resp.Rows[0]["DateTime"])
	}
	if resp.Rows[0]["Status"] != "0" {
		t.Errorf("row 0 Status: expected 0, got %s", resp.Rows[0]["Status"])
	}
	if resp.Rows[0]["Verified"] != "1" {
		t.Errorf("row 0 Verified: expected 1, got %s", resp.Rows[0]["Verified"])
	}

	// Second row
	if resp.Rows[1]["PIN"] != "2" {
		t.Errorf("row 1 PIN: expected 2, got %s", resp.Rows[1]["PIN"])
	}
	if resp.Rows[1]["Status"] != "1" {
		t.Errorf("row 1 Status: expected 1, got %s", resp.Rows[1]["Status"])
	}
}

func TestParseResponse_Information(t *testing.T) {
	body := `<SetUserInfoResponse>
<Information>Successfully</Information>
</SetUserInfoResponse>`

	resp := ParseResponse(body)

	if resp.Command != "SetUserInfo" {
		t.Errorf("expected command SetUserInfo, got %s", resp.Command)
	}
	if resp.Information != "Successfully" {
		t.Errorf("expected information 'Successfully', got %s", resp.Information)
	}
}

func TestParseResponse_UserInfo(t *testing.T) {
	body := `<GetUserInfoResponse>
<Row>
<PIN>1</PIN>
<Name>John Doe</Name>
</Row>
<Row>
<PIN>2</PIN>
<Name>Jane Smith</Name>
</Row>
</GetUserInfoResponse>`

	resp := ParseResponse(body)

	if resp.Command != "GetUserInfo" {
		t.Errorf("expected command GetUserInfo, got %s", resp.Command)
	}
	if len(resp.Rows) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(resp.Rows))
	}
	if resp.Rows[0]["Name"] != "John Doe" {
		t.Errorf("expected name 'John Doe', got %s", resp.Rows[0]["Name"])
	}
}

func TestParseResponse_Empty(t *testing.T) {
	resp := ParseResponse("")
	if len(resp.Rows) != 0 {
		t.Errorf("expected 0 rows, got %d", len(resp.Rows))
	}
}

func TestBuildRequest(t *testing.T) {
	xml := BuildRequest("GetAttLog", "0", map[string]string{"PIN": "All"})

	if xml == "" {
		t.Fatal("expected non-empty XML")
	}

	// Verify structure
	if !contains(xml, "<GetAttLog>") || !contains(xml, "</GetAttLog>") {
		t.Error("missing command tags")
	}
	if !contains(xml, "<ArgComKey") {
		t.Error("missing ArgComKey")
	}
	if !contains(xml, ">0</ArgComKey>") {
		t.Error("missing key value")
	}
}

func TestBuildRequestOrdered(t *testing.T) {
	args := []Arg{
		{Name: "PIN", Value: "1"},
		{Name: "Name", Value: "Test User", Type: "string"},
	}
	xml := BuildRequestOrdered("SetUserInfo", "0", args)

	if !contains(xml, "<SetUserInfo>") {
		t.Error("missing command tag")
	}
	if !contains(xml, "<PIN") {
		t.Error("missing PIN arg")
	}
	if !contains(xml, "<Name") {
		t.Error("missing Name arg")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchString(s, substr)
}

func searchString(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
