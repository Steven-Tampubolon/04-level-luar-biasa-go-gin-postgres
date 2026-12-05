package model
import "time"
type Job struct{ID int64 `json:"id"`; Reference string `json:"reference"`; Destination string `json:"destination"`; Status string `json:"status"`; CreatedAt time.Time `json:"created_at"`}
