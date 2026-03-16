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
		log.Fatalf("Failed to connect: %v", err)
	}
	defer device.Disconnect()

	fmt.Println("Connected to device!")

	// Get device time
	deviceTime, err := device.GetTime()
	if err != nil {
		log.Printf("Failed to get time: %v", err)
	} else {
		fmt.Printf("Device time: %s\n", deviceTime.Format("2006-01-02 15:04:05"))
	}

	// Get all users
	users, err := device.GetUsers()
	if err != nil {
		log.Printf("Failed to get users: %v", err)
	} else {
		fmt.Printf("\nUsers (%d):\n", len(users))
		for _, u := range users {
			fmt.Printf("  %s\n", u.String())
		}
	}

	// Get attendance logs
	logs, err := device.GetAttendance()
	if err != nil {
		log.Printf("Failed to get attendance: %v", err)
	} else {
		fmt.Printf("\nAttendance Logs (%d):\n", len(logs))
		for _, l := range logs {
			fmt.Printf("  %s\n", l.String())
		}
	}

	// Get attendance since yesterday
	since := time.Now().Add(-24 * time.Hour)
	recentLogs, err := device.GetAttendanceSince(since)
	if err != nil {
		log.Printf("Failed to get recent attendance: %v", err)
	} else {
		fmt.Printf("\nRecent Logs (last 24h): %d records\n", len(recentLogs))
	}
}
