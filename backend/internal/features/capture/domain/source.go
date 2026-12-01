package domain

// Source identifies how an item entered the capture inbox.
type Source string

const (
	SourceManual    Source = "manual"
	SourceVoice     Source = "voice"
	SourceFile      Source = "file"
	SourceLink      Source = "link"
	SourceQuickTask Source = "quick_task"
)

func (s Source) IsValid() bool {
	switch s {
	case SourceManual,
		SourceVoice,
		SourceFile,
		SourceLink,
		SourceQuickTask:
		return true
	default:
		return false
	}
}
