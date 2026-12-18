package response

import (
	"encoding/json"
	"fmt"
)

// ReleaseAsset represents a release asset
type ReleaseAsset struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Size        int64  `json:"size"`
	DownloadURL string `json:"download_url"`
}

// Release represents a Gitee release
type Release struct {
	ID              int64          `json:"id"`
	TagName         string         `json:"tag_name"`
	Name            string         `json:"name"`
	Body            string         `json:"body"`
	TargetCommitish string         `json:"target_commitish"`
	Prerelease      bool           `json:"prerelease"`
	CreatedAt       string         `json:"created_at"`
	Assets          []ReleaseAsset `json:"assets,omitempty"`
}

// CreateReleaseOptions contains options for creating a release
type CreateReleaseOptions struct {
	TagName         string `json:"tag_name"`
	Name            string `json:"name"`
	Body            string `json:"body"`
	TargetCommitish string `json:"target_commitish,omitempty"`
	Prerelease      bool   `json:"prerelease,omitempty"`
}

// UpdateReleaseOptions contains options for updating a release
type UpdateReleaseOptions struct {
	TagName    string `json:"tag_name"`
	Name       string `json:"name"`
	Body       string `json:"body"`
	Prerelease *bool  `json:"prerelease,omitempty"`
}

// Contributor represents a repository contributor
type Contributor struct {
	Email         string `json:"email"`
	Name          string `json:"name"`
	Contributions int    `json:"contributions"`
}

// GetTrafficDataOptions contains optional parameters for GetTrafficData
type GetTrafficDataOptions struct {
	StartDay string `json:"start_day,omitempty"`
	EndDay   string `json:"end_day,omitempty"`
}

// TrafficDataDesc represents daily traffic data
type TrafficDataDesc struct {
	Bucket      string `json:"bucket"`
	IP          int    `json:"ip"`
	Pull        int    `json:"pull"`
	Push        int    `json:"push"`
	DownloadZip int    `json:"download_zip"`
}

// TrafficDataSummary represents traffic data summary
type TrafficDataSummary struct {
	IP          int `json:"ip"`
	Pull        int `json:"pull"`
	Push        int `json:"push"`
	DownloadZip int `json:"download_zip"`
}

// TrafficData represents repository traffic data
type TrafficData struct {
	Counts  []TrafficDataDesc  `json:"counts"`
	Summary TrafficDataSummary `json:"summary"`
}

// Languages represents programming language bytes.
// swagger 定义为 object，但 live API 在无语言数据时会返回 {"languages":[]}.
type Languages struct {
	Languages map[string]int `json:"languages"`
}

// UnmarshalJSON 兼容空语言统计时的 null 或空数组返回，拒绝非空数组并保留对象解码原始错误。
func (l *Languages) UnmarshalJSON(data []byte) error {
	type languagesObject struct {
		Languages map[string]int `json:"languages"`
	}
	var objectValue languagesObject
	objErr := json.Unmarshal(data, &objectValue)
	if objErr == nil {
		if objectValue.Languages == nil {
			l.Languages = map[string]int{}
			return nil
		}
		l.Languages = objectValue.Languages
		return nil
	}

	type languagesArray struct {
		Languages []json.RawMessage `json:"languages"`
	}
	var arrayValue languagesArray
	if arrErr := json.Unmarshal(data, &arrayValue); arrErr == nil && arrayValue.Languages != nil {
		if len(arrayValue.Languages) == 0 {
			l.Languages = map[string]int{}
			return nil
		}
		return fmt.Errorf("unexpected non-empty languages array with %d elements", len(arrayValue.Languages))
	}

	return objErr
}

// Webhook represents a Gitee webhook
type Webhook struct {
	ID                  int64  `json:"id"`
	URL                 string `json:"url"`
	Password            string `json:"password"`
	Result              string `json:"result"`
	ProjectID           int64  `json:"project_id"`
	ResultCode          int    `json:"result_code"`
	CreatedAt           string `json:"created_at"`
	PushEvents          bool   `json:"push_events"`
	TagPushEvents       bool   `json:"tag_push_events"`
	IssuesEvents        bool   `json:"issues_events"`
	NoteEvents          bool   `json:"note_events"`
	MergeRequestsEvents bool   `json:"merge_requests_events"`
	Title               string `json:"title"`
}

// CreateWebhookOptions contains options for creating a webhook
type CreateWebhookOptions struct {
	URL                 string `json:"url"`
	Title               string `json:"title,omitempty"`
	EncryptionType      int    `json:"encryption_type,omitempty"`
	Password            string `json:"password,omitempty"`
	PushEvents          *bool  `json:"push_events,omitempty"`
	TagPushEvents       *bool  `json:"tag_push_events,omitempty"`
	IssuesEvents        *bool  `json:"issues_events,omitempty"`
	NoteEvents          *bool  `json:"note_events,omitempty"`
	MergeRequestsEvents *bool  `json:"merge_requests_events,omitempty"`
}

// UpdateWebhookOptions contains options for updating a webhook
type UpdateWebhookOptions struct {
	URL                 string `json:"url"`
	Title               string `json:"title,omitempty"`
	EncryptionType      int    `json:"encryption_type,omitempty"`
	Password            string `json:"password,omitempty"`
	PushEvents          *bool  `json:"push_events,omitempty"`
	TagPushEvents       *bool  `json:"tag_push_events,omitempty"`
	IssuesEvents        *bool  `json:"issues_events,omitempty"`
	NoteEvents          *bool  `json:"note_events,omitempty"`
	MergeRequestsEvents *bool  `json:"merge_requests_events,omitempty"`
}

// ListWebhooksOptions contains optional parameters for ListWebhooks
type ListWebhooksOptions struct {
	Page    int `json:"page,omitempty"`
	PerPage int `json:"per_page,omitempty"`
}
