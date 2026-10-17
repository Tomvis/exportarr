package model

import "time"

// RootFolder - Stores struct of JSON response
type RootFolder []struct {
	Path      string `json:"path"`
	FreeSpace int64  `json:"freeSpace"`
}

// SystemStatus - Stores struct of JSON response
type SystemStatus struct {
	Version string `json:"version"`
	AppData string `json:"appData"`
	Branch  string `json:"branch"`
}

// Queue - Stores struct of JSON response
type Queue struct {
	Page          int            `json:"page"`
	PageSize      int            `json:"pageSize"`
	SortKey       string         `json:"sortKey"`
	SortDirection string         `json:"sortDirection"`
	TotalRecords  int            `json:"totalRecords"`
	Records       []QueueRecords `json:"records"`
}

// QueueRecords - Stores struct of JSON response
type QueueRecords struct {
	Size                  float64 `json:"size"`
	Title                 string  `json:"title"`
	Status                string  `json:"status"`
	TrackedDownloadStatus string  `json:"trackedDownloadStatus"`
	TrackedDownloadState  string  `json:"trackedDownloadState"`
	StatusMessages        []struct {
		Title    string   `json:"title"`
		Messages []string `json:"messages"`
	} `json:"statusMessages"`
	ErrorMessage string `json:"errorMessage"`
}

// History - Stores struct of JSON response
type History struct {
	TotalRecords int `json:"totalRecords"`
}

// DiskSpace is the response from the shared diskspace endpoint.
type DiskSpace []struct {
	Path       string `json:"path"`
	Label      string `json:"label"`
	FreeSpace  int64  `json:"freeSpace"`
	TotalSpace int64  `json:"totalSpace"`
}

// SystemHealth is the response from the shared health endpoint.
type SystemHealth []SystemHealthMessage

// SystemHealthMessage is one health issue reported by an *arr instance.
type SystemHealthMessage struct {
	Source  string `json:"source"`
	Type    string `json:"type"`
	Message string `json:"message"`
	WikiURL string `json:"wikiUrl"`
}

// Qualities - Stores struct of JSON response
// https://wiki.servarr.com/en/sonarr/settings#quality-1
type Qualities []struct {
	ID             int     `json:"id"`
	Title          string  `json:"title"`
	Weight         int     `json:"weight"`
	MinSize        float32 `json:"minSize"`
	MaxSize        float32 `json:"maxSize"`
	PrefferredSize float32 `json:"preferredSize"`
	Quality        struct {
		ID         int    `json:"id"`
		Name       string `json:"name"`
		Source     string `json:"source"`
		Resolution int    `json:"resolution"`
	}
}

// SystemTasks is the response from the shared system/task endpoint.
type SystemTasks []SystemTask

// SystemTask is one scheduled task. Interval is in minutes; LastDuration is a
// .NET TimeSpan string ("[d.]hh:mm:ss[.fffffff]").
type SystemTask struct {
	Name          string    `json:"name"`
	TaskName      string    `json:"taskName"`
	Interval      int       `json:"interval"`
	LastExecution time.Time `json:"lastExecution"`
	LastStartTime time.Time `json:"lastStartTime"`
	NextExecution time.Time `json:"nextExecution"`
	LastDuration  string    `json:"lastDuration"`
}

// Commands is the response from the shared command endpoint: queued, running
// and recently finished commands.
type Commands []Command

// Command is one command. Started is zero while it is still queued.
type Command struct {
	Name    string    `json:"name"`
	Status  string    `json:"status"`
	Queued  time.Time `json:"queued"`
	Started time.Time `json:"started"`
}
