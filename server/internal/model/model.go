package model

import "encoding/json"

type User struct {
	ID           int64   `json:"id"`
	Username     string  `json:"username"`
	Email        *string `json:"email"`
	Nickname     string  `json:"nickname"`
	Avatar       *string `json:"avatar"`
	Bio          string  `json:"bio"`
	Role         string  `json:"role"`
	Status       string  `json:"status,omitempty"`
	TokenVersion int     `json:"-"`
	CreatedAt    string  `json:"created_at"`
	PasswordHash string  `json:"-"`
}

type Author struct {
	ID       int64   `json:"id"`
	Username string  `json:"username"`
	Nickname string  `json:"nickname"`
	Avatar   *string `json:"avatar"`
}

type Exchange struct {
	ID            int64    `json:"id"`
	AuthorID      int64    `json:"-"`
	Tags          []string `json:"tags"`
	Title         string   `json:"title"`
	Content       string   `json:"content"`
	ImageURL      *string  `json:"imageUrl"`
	Status        string   `json:"status"`
	CreatedAt     string   `json:"createdAt"`
	UpdatedAt     string   `json:"updatedAt"`
	LikeCount     int      `json:"likeCount"`
	FavoriteCount int      `json:"favoriteCount"`
	CommentCount  int      `json:"commentCount"`
	Liked         bool     `json:"liked"`
	Favorited     bool     `json:"favorited"`
	Author        Author   `json:"author"`
}

type Comment struct {
	ParentID  *int64 `json:"parentId"`
	Liked     bool   `json:"liked"`
	LikeCount int    `json:"likeCount"`
	ID        int64  `json:"id"`
	Content   string `json:"content"`
	CreatedAt string `json:"createdAt"`
	Author    Author `json:"author"`
}

type Mate struct {
	ID                  int64    `json:"id"`
	AuthorID            int64    `json:"-"`
	Title               string   `json:"title"`
	Tags                []string `json:"tags"`
	Details             string   `json:"details"`
	ImageURL            *string  `json:"imageUrl"`
	Location            *string  `json:"location"`
	Campus              *string  `json:"campus"`
	Capacity            int      `json:"capacity"`
	AcceptedCount       int      `json:"acceptedCount"`
	Contact             *string  `json:"contact"`
	ContactHint         *string  `json:"contactHint"`
	Duration            string   `json:"duration"`
	IsLongTerm          bool     `json:"isLongTerm"`
	EventStartAt        *string  `json:"eventStartAt"`
	EventEndAt          *string  `json:"eventEndAt"`
	IsEnded             bool     `json:"isEnded"`
	Deadline            *string  `json:"deadline"`
	Notes               *string  `json:"notes"`
	TeamNotice          *string  `json:"teamNotice"`
	Status              string   `json:"status"`
	ClosedAt            *string  `json:"closedAt"`
	CancelledAt         *string  `json:"cancelledAt"`
	CancelReason        *string  `json:"cancelReason"`
	IsCancelled         bool     `json:"isCancelled"`
	IsClosed            bool     `json:"isClosed"`
	FavoriteCount       int      `json:"favoriteCount"`
	Favorited           bool     `json:"favorited"`
	CreatedAt           string   `json:"createdAt"`
	UpdatedAt           string   `json:"updatedAt"`
	ApplicationCount    int      `json:"applicationCount"`
	MyApplicationStatus *string  `json:"myApplicationStatus"`
	MyConversationID    *int64   `json:"myConversationId"`
	IsOwner             bool     `json:"isOwner"`
	Author              Author   `json:"author"`
}

type Applicant struct {
	Author
	Bio string `json:"bio"`
}

type Application struct {
	ID             int64     `json:"id"`
	MateID         int64     `json:"-"`
	ApplicantID    int64     `json:"-"`
	OwnerID        int64     `json:"-"`
	Message        string    `json:"message"`
	Status         string    `json:"status"`
	CreatedAt      string    `json:"createdAt"`
	RespondedAt    *string   `json:"respondedAt"`
	ConversationID *int64    `json:"conversationId"`
	Applicant      Applicant `json:"applicant"`
}

type PostBrief struct {
	ID     int64  `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
}

type MyApplication struct {
	ID                int64     `json:"id"`
	Message           string    `json:"message"`
	Status            string    `json:"status"`
	CreatedAt         string    `json:"createdAt"`
	Post              PostBrief `json:"post"`
	ApplicantNickname string    `json:"applicantNickname"`
	OwnerNickname     string    `json:"ownerNickname"`
	ConversationID    *int64    `json:"conversationId"`
}

type OtherUser struct {
	Author
	Status string `json:"status"`
}

type Conversation struct {
	ID            int64     `json:"id"`
	Kind          string    `json:"kind"`
	MatePostID    *int64    `json:"matePostId"`
	MemberCount   int       `json:"memberCount"`
	MemberIDs     []int64   `json:"-"`
	UserAID       int64     `json:"-"`
	UserBID       int64     `json:"-"`
	OtherUser     OtherUser `json:"otherUser"`
	LastMessage   string    `json:"lastMessage"`
	LastMessageAt string    `json:"lastMessageAt"`
	UnreadCount   int       `json:"unreadCount"`
	PostTitle     string    `json:"postTitle"`
}

type GroupChatInfo struct {
	ConversationID *int64 `json:"conversationId"`
	Joined         bool   `json:"joined"`
	MemberCount    int    `json:"memberCount"`
}

type MateTeamInfo struct {
	Members   []Author      `json:"members"`
	GroupChat GroupChatInfo `json:"groupChat"`
}

type Sender struct {
	ID       int64   `json:"id"`
	Nickname string  `json:"nickname"`
	Avatar   *string `json:"avatar"`
}

type Message struct {
	ID            int64   `json:"id"`
	Type          string  `json:"type"`
	Content       string  `json:"content"`
	MediaURL      *string `json:"mediaUrl"`
	MediaDuration *int    `json:"mediaDuration"`
	CreatedAt     string  `json:"createdAt"`
	ReadAt        *string `json:"readAt"`
	Sender        Sender  `json:"sender"`
}

type MessageInput struct {
	Type          string  `json:"type"`
	Content       string  `json:"content"`
	MediaURL      *string `json:"mediaUrl"`
	MediaDuration *int    `json:"mediaDuration"`
}

type MessageContext struct {
	ID             int64  `json:"id"`
	Content        string `json:"content"`
	CreatedAt      string `json:"createdAt"`
	SenderID       int64  `json:"senderId"`
	SenderNickname string `json:"senderNickname"`
}

type Report struct {
	ID               int64            `json:"id"`
	TargetType       string           `json:"targetType"`
	TargetID         int64            `json:"targetId"`
	Reason           string           `json:"reason"`
	Details          string           `json:"details"`
	Snapshot         json.RawMessage  `json:"snapshot"`
	Status           string           `json:"status"`
	Action           *string          `json:"action"`
	AdminNote        *string          `json:"adminNote"`
	CreatedAt        string           `json:"createdAt"`
	ResolvedAt       *string          `json:"resolvedAt"`
	Reporter         Author           `json:"reporter"`
	ResolverNickname *string          `json:"resolverNickname"`
	MessageContext   []MessageContext `json:"messageContext"`
}

type AdminUser struct {
	User
	PostCount int `json:"postCount"`
}

type AdminContent struct {
	ID             int64  `json:"id"`
	Title          string `json:"title"`
	Content        string `json:"content"`
	Status         string `json:"status"`
	CreatedAt      string `json:"createdAt"`
	AuthorNickname string `json:"authorNickname"`
	AuthorUsername string `json:"authorUsername"`
}

type Summary struct {
	Users               int `json:"users"`
	BannedUsers         int `json:"bannedUsers"`
	ExchangePosts       int `json:"exchangePosts"`
	MatePosts           int `json:"matePosts"`
	PendingReports      int `json:"pendingReports"`
	ActiveConversations int `json:"activeConversations"`
}

type Page[T any] struct {
	Items    []T `json:"items"`
	Total    int `json:"total"`
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
}

type List[T any] struct {
	Items []T `json:"items"`
}

type ExchangeInput struct {
	Tags     []string `json:"tags"`
	Title    string   `json:"title"`
	Content  string   `json:"content"`
	ImageURL *string  `json:"imageUrl"`
}

type MateInput struct {
	Title        string   `json:"title"`
	Tags         []string `json:"tags"`
	Details      string   `json:"details"`
	ImageURL     *string  `json:"imageUrl"`
	Location     *string  `json:"location"`
	Campus       *string  `json:"campus"`
	Capacity     int      `json:"capacity"`
	Contact      string   `json:"contact"`
	Duration     string   `json:"duration"`
	IsLongTerm   bool     `json:"isLongTerm"`
	EventStartAt *string  `json:"eventStartAt"`
	EventEndAt   *string  `json:"eventEndAt"`
	Deadline     *string  `json:"deadline"`
	Notes        *string  `json:"notes"`
	TeamNotice   *string  `json:"teamNotice"`
}

type NotificationSummary struct {
	UnreadMessages      int `json:"unreadMessages"`
	PendingApplications int `json:"pendingApplications"`
	UnreadNotifications int `json:"unreadNotifications"`
	TotalUnread         int `json:"totalUnread"`
}

type Notification struct {
	ID        int64   `json:"id"`
	Category  string  `json:"category"`
	Kind      string  `json:"kind"`
	Title     string  `json:"title"`
	Body      string  `json:"body"`
	Link      string  `json:"link"`
	IsRead    bool    `json:"isRead"`
	CreatedAt string  `json:"createdAt"`
	Actor     *Author `json:"actor"`
}

type FavoritesPayload struct {
	Posts []Exchange `json:"posts"`
	Mates []Mate     `json:"mates"`
}

type PublicProfile struct {
	User          Author     `json:"user"`
	Bio           string     `json:"bio"`
	CreatedAt     string     `json:"createdAt"`
	ExchangeCount int        `json:"exchangeCount"`
	MateCount     int        `json:"mateCount"`
	Posts         []Exchange `json:"posts"`
	Mates         []Mate     `json:"mates"`
}

type ReportInput struct {
	TargetType string `json:"targetType"`
	TargetID   int64  `json:"targetId"`
	Reason     string `json:"reason"`
	Details    string `json:"details"`
}

type ReportAction struct {
	Status    string `json:"status"`
	Action    string `json:"action"`
	AdminNote string `json:"adminNote"`
}

type Filter struct {
	Media       string
	Recommended bool
	Query       string
	Tags        []string
	Campus      string
	OpenOnly    bool
	TimeRange   string
	EventRange  string
	EventDate   string
	Mine        bool
	AuthorID    int64
	Page        int
	PageSize    int
}
