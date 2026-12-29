package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

type courseRequest struct {
	Course   string `json:"course"`
	Deadline string `json:"deadline"`
}

func main() {
	key := os.Getenv("INFRAI_API_KEY")
	if key == "" {
		log.Fatal("INFRAI_API_KEY is required")
	}
	client := &DNSClient{BaseURL: "https://api.infrai.cc", Key: key, HTTP: http.DefaultClient}
	primaryDomain := os.Getenv("COURSE_DOMAIN")
	if primaryDomain == "" {
		primaryDomain = "courses.example.com"
	}
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, "<h1>Course DNS admin</h1><form method=post action=/courses><input name=course placeholder=course><input name=deadline type=date><button>Publish deadline</button></form>")
	})
	http.HandleFunc("/courses", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST required", http.StatusMethodNotAllowed)
			return
		}
		if err := r.ParseForm(); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		deadline, err := time.Parse("2006-01-02", r.FormValue("deadline"))
		if err != nil {
			http.Error(w, "deadline must be YYYY-MM-DD", http.StatusBadRequest)
			return
		}
		zoneID, err := client.ensureZone(primaryDomain)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		if err := client.upsert(zoneID, "_course", txtForDeadline(r.FormValue("course"), deadline)); err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		records, err := client.list(zoneID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"course": r.FormValue("course"), "deadline": deadline.Format("2006-01-02"), "zone_id": zoneID, "records": records})
	})
	log.Printf("course DNS admin listening on :8080 for %s", primaryDomain)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
