package events

type ActivityRecorded struct {
	UserID       int64
	ProjectID    *int64
	TaskID       *int64
	Action       string
	SubjectType  string
	SubjectTitle string
	Details      string
}
