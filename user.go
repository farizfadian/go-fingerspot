package fingerspot

import (
	"fmt"

	"github.com/farizfadian/go-fingerspot/internal/soap"
)

// User represents a user registered on the device.
type User struct {
	PIN  string // User ID
	Name string // User name
}

// String returns a formatted string representation of the user.
func (u *User) String() string {
	return fmt.Sprintf("PIN=%s Name=%s", u.PIN, u.Name)
}

// GetUsers retrieves all users from the device.
func (d *Device) GetUsers() ([]User, error) {
	resp, err := d.execute("GetUserInfo", map[string]string{"PIN": "All"})
	if err != nil {
		return nil, fmt.Errorf("get users: %w", err)
	}

	if len(resp.Rows) == 0 {
		return nil, nil
	}

	users := make([]User, 0, len(resp.Rows))
	for _, row := range resp.Rows {
		user := User{
			PIN:  row["PIN"],
			Name: row["Name"],
		}
		if user.PIN != "" {
			users = append(users, user)
		}
	}

	d.log().Info("retrieved users", "count", len(users))
	return users, nil
}

// GetUser retrieves a specific user by PIN.
func (d *Device) GetUser(pin string) (*User, error) {
	resp, err := d.execute("GetUserInfo", map[string]string{"PIN": pin})
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}

	if len(resp.Rows) == 0 {
		return nil, ErrUserNotFound
	}

	row := resp.Rows[0]
	return &User{
		PIN:  row["PIN"],
		Name: row["Name"],
	}, nil
}

// SetUser creates or updates a user on the device.
func (d *Device) SetUser(user User) error {
	args := []soap.Arg{
		{Name: "PIN", Value: user.PIN},
		{Name: "Name", Value: user.Name, Type: "string"},
	}

	_, err := d.executeOrdered("SetUserInfo", args)
	if err != nil {
		return fmt.Errorf("set user: %w", err)
	}

	d.log().Info("set user", "pin", user.PIN, "name", user.Name)
	return nil
}

// DeleteUser removes a user from the device.
func (d *Device) DeleteUser(pin string) error {
	_, err := d.execute("DeleteUser", map[string]string{"PIN": pin})
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	d.log().Info("deleted user", "pin", pin)
	return nil
}

// DeleteTemplate removes fingerprint templates for a user.
func (d *Device) DeleteTemplate(pin string) error {
	_, err := d.execute("DeleteTemplate", map[string]string{"PIN": pin})
	if err != nil {
		return fmt.Errorf("delete template: %w", err)
	}
	return nil
}

// FingerprintTemplate represents a fingerprint template from the device.
type FingerprintTemplate struct {
	PIN      string
	FingerID string
	Size     string
	Valid    string
	Template string
}

// GetUserTemplate retrieves fingerprint templates for a user.
func (d *Device) GetUserTemplate(pin string, fingerID string) (*FingerprintTemplate, error) {
	args := []soap.Arg{
		{Name: "PIN", Value: pin},
		{Name: "FingerID", Value: fingerID},
	}

	resp, err := d.executeOrdered("GetUserTemplate", args)
	if err != nil {
		return nil, fmt.Errorf("get user template: %w", err)
	}

	if len(resp.Rows) == 0 {
		return nil, ErrNoData
	}

	row := resp.Rows[0]
	return &FingerprintTemplate{
		PIN:      row["PIN"],
		FingerID: row["FingerID"],
		Size:     row["Size"],
		Valid:    row["Valid"],
		Template: row["Template"],
	}, nil
}
