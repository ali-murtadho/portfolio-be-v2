package domain

// DashboardCounts holds the total counts of each managed content aggregate for
// the admin dashboard summary (Req 15.1).
type DashboardCounts struct {
	Projects       int64 `json:"projects"`
	Skills         int64 `json:"skills"`
	Experiences    int64 `json:"experiences"`
	Education      int64 `json:"education"`
	Certifications int64 `json:"certifications"`
	BlogPosts      int64 `json:"blogPosts"`
	Messages       int64 `json:"messages"`
}

// DashboardSummary is the response payload for the admin dashboard endpoint. It
// reports total content counts, the number of unread Messages, and the most
// recent Messages so the Admin can see the state of their content at a glance
// (Req 15.1, 15.2, 15.3).
type DashboardSummary struct {
	Counts         DashboardCounts `json:"counts"`
	UnreadMessages int64           `json:"unreadMessages"`
	RecentMessages []Message       `json:"recentMessages"`
}
