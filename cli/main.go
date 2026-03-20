package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

// Update with your Mac's actual IP or hostname
const serverURL = "http://mac.local:8080" 

type StatusResponse struct {
	Status    string `json:"status"`
	Track     string `json:"track,omitempty"`
	Artist    string `json:"artist,omitempty"`
	Album     string `json:"album,omitempty"`
	Message   string `json:"message,omitempty"`
}

func sendRequest(endpoint string) {
	resp, err := http.Get(serverURL + endpoint)
	if err != nil {
		fmt.Printf("Connection error: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if endpoint == "/status" {
		var s StatusResponse
		json.Unmarshal(body, &s)

		switch s.Status {
		case "playing":
			fmt.Printf("▶  %s\n👤 %s\n💿 %s\n", s.Track, s.Artist, s.Album)
		case "paused":
			fmt.Println("⏸  Paused")
		default:
			fmt.Printf("⏹  %s\n", s.Status)
		}
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: music-cli <status|toggle|next|prev>")
		os.Exit(1)
	}

	cmdMap := map[string]string{
		"status": "/status",
		"toggle": "/playpause",
		"next":   "/next",
		"prev":   "/prev",
	}

	endpoint, exists := cmdMap[os.Args[1]]
	if !exists {
		fmt.Println("Invalid command. Use: status, toggle, next, prev")
		os.Exit(1)
	}

	sendRequest(endpoint)
}
