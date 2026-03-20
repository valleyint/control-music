package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os/exec"
	"strings"
)

type ItunesResult struct {
	Results []struct {
		ArtworkUrl100 string `json:"artworkUrl100"`
	} `json:"results"`
}

func runOsascript(script string) (string, error) {
	out, err := exec.Command("osascript", "-e", script).Output()
	return strings.TrimSpace(string(out)), err
}

func fetchItunesImage(term string, entity string) string {
	query := url.QueryEscape(term)
	apiURL := fmt.Sprintf("https://itunes.apple.com/search?term=%s&entity=%s&limit=1", query, entity)

	resp, err := http.Get(apiURL)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return ""
	}

	var result ItunesResult
	if err := json.Unmarshal(body, &result); err != nil || len(result.Results) == 0 {
		return ""
	}

	// Scale resolution
	return strings.Replace(result.Results[0].ArtworkUrl100, "100x100bb.jpg", "1000x1000bb.jpg", 1)
}

func actionHandler(action string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, err := runOsascript(fmt.Sprintf(`tell application "Music" to %s`, action))
		if err != nil {
			json.NewEncoder(w).Encode(map[string]string{"status": "error", "message": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}
}

func statusHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	script := `tell application "Music" to if player state is playing then
return name of current track & "|||" & artist of current track & "|||" & album of current track
else
return "PAUSED"
end if`

	out, err := runOsascript(script)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]string{"status": "error", "message": err.Error()})
		return
	}

	if out == "PAUSED" {
		json.NewEncoder(w).Encode(map[string]string{"status": "paused"})
		return
	}

	parts := strings.Split(out, "|||")
	if len(parts) == 3 {
		track, artist, album := parts[0], parts[1], parts[2]
		
		albumArt := fetchItunesImage(artist+" "+album, "song")
		artistArt := fetchItunesImage(artist, "musicArtist")

		json.NewEncoder(w).Encode(map[string]string{
			"status":     "playing",
			"track":      track,
			"artist":     artist,
			"album":      album,
			"album_art":  albumArt,
			"artist_art": artistArt,
		})
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"status": "stopped_or_closed"})
}

func main() {
	http.HandleFunc("/playpause", actionHandler("playpause"))
	http.HandleFunc("/next", actionHandler("next track"))
	http.HandleFunc("/prev", actionHandler("previous track"))
	http.HandleFunc("/status", statusHandler)

	fmt.Println("Listening on 0.0.0.0:8080...")
	log.Fatal(http.ListenAndServe("0.0.0.0:8080", nil))
}
