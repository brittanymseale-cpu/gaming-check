package main

import (
	"html/template"
	"log"
	"net/http"
)

var targets = []Target{
	{Name: "Steam", URL: "https://store.steampowered.com"},
	{Name: "Twitch", URL: "https://www.twitch.tv"},
	{Name: "Riot Games", URL: "https://www.riotgames.com"},
	{Name: "Xbox Live", URL: "https://www.xbox.com"},
	{Name: "PlayStation Network", URL: "https://www.playstation.com"},
	{Name: "Discord", URL: "https://discord.com"},
	{Name: "itch.io", URL: "https://itch.io"},
	{Name: "GOG", URL: "https://www.gog.com"},
	{Name: "Origin", URL: "https://www.origin.com"},
	{Name: "Ubisoft Connect", URL: "https://www.ubisoft.com"},
	{Name: "Nintendo", URL: "https://www.nintendo.com"},
}

func dashboardHandler(w http.ResponseWriter, r *http.Request) {
	results := make([]CheckResult, 0, len(targets))
	upCount := 0
	for _, t := range targets {
		result := CheckTarget(t)
		results = append(results, result)
		if result.Up {
			upCount++
		}
	}

	data := struct {
		Results []CheckResult
		UpCount int
		Total   int
	}{
		Results: results,
		UpCount: upCount,
		Total:   len(results),
	}

	tmpl, err := template.ParseFiles("templates/dashboard.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, data)
}

func main() {
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))
	http.HandleFunc("/", dashboardHandler)

	log.Println("netpulse listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
