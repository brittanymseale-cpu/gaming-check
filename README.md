# Gaming Check

A live network health dashboard for gaming platforms, built in Go. Pings a configurable list of gaming sites/services over HTTP and displays their status, response time, and last-checked time on an auto-refreshing web dashboard.

## Features

- HTTP health checks with timeout handling (5 second timeout per target)
- Live web dashboard that auto-refreshes every 10 seconds
- Card-based UI showing status (UP/DOWN), HTTP status code, response time, and last checked time
- Summary pill showing total services up vs total monitored
- Monitors 13 real gaming platforms: Steam, Epic Games, Twitch, Riot Games, Battle.net, Xbox Live, PlayStation Network, Discord, itch.io, GOG, Origin, Ubisoft Connect, and Nintendo
- Zero third-party dependencies - built entirely with Go's standard library

## Tech Stack

- Go (net/http, html/template)
- Plain HTML/CSS (no JS framework)

## Setup

1. Make sure Go is installed: go version
2. Run the server: go run main.go checker.go
3. Open your browser to http://localhost:8080

## Running Tests

go test ./...

## Project Structure

- main.go - HTTP server and dashboard handler
- checker.go - health check logic (Target and CheckResult types, CheckTarget function)
- checker_test.go - automated tests for the health checker
- templates/dashboard.html - Go html/template for the dashboard UI
- static/style.css - dashboard styling (card grid, badges, summary pill)

## Possible Improvements

- Make the target list configurable via a JSON/YAML file instead of hardcoded in main.go
- Add historical uptime tracking (store results in SQLite over time)
- Add email/Discord alerts when a service goes down
- Support TCP port checks in addition to HTTP checks
