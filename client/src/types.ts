export type User = {
  id: number;
  username: string;
  email: string | null;
  nickname: string;
  avatar: string | null;
  bio: string;
  role: "user" | "admin";
  status?: "active" | "banned";
  created_at: string;
};

export type RegistrationConfig = {
  emailDomain: string;
  codeLifetimeSeconds: number;
  resendAfterSeconds: number;
  emailDeliveryAvailable: boolean;
};

export type EmailCodeResult = {
  message: string;
  expiresIn: number;
  retryAfter: number;
};

export type Author = {
  id: number;
  username: string;
  nickname: string;
  avatar: string | null;
};

export type ExchangePost = {
  id: number;
  tags: string[];
  title: string;
  content: string;
  imageUrl: string | null;
  status: "published" | "removed";
  createdAt: string;
  updatedAt: string;
  likeCount: number;
  favoriteCount: number;
  commentCount: number;
  liked: boolean;
  favorited: boolean;
  author: Author;
};

export type Comment = {
  parentId: number | null;
  liked: boolean;
  likeCount: number;
  id: number;
  content: string;
  createdAt: string;
  author: Author;
};

export type MatePost = {
  id: number;
  title: string;
  tags: string[];
  details: string;
  imageUrl: string | null;
  location: string | null;
  campus: string | null;
  capacity: number;
  acceptedCount: number;
  contact: string | null;
  contactHint: string | null;
  duration: string;
  isLongTerm: boolean;
  eventStartAt: string | null;
  eventEndAt: string | null;
  isEnded: boolean;
  deadline: string | null;
  notes: string | null;
  teamNotice: string | null;
  status: "published" | "removed";
  closedAt: string | null;
  cancelledAt: string | null;
  cancelReason: string | null;
  isCancelled: boolean;
  isClosed: boolean;
  favoriteCount: number;
  favorited: boolean;
  createdAt: string;
  updatedAt: string;
  applicationCount: number;
  myApplicationStatus: "pending" | "accepted" | "rejected" | "left" | null;
  myConversationId: number | null;
  isOwner: boolean;
  author: Author;
};

export type NotificationSummary = {
  unreadMessages: number;
  pendingApplications: number;
  unreadNotifications: number;
  totalUnread: number;
};

export type NotificationCategory = "system" | "interaction" | "recruitment";

export type NotificationItem = {
  id: number;
  category: NotificationCategory;
  kind: string;
  title: string;
  body: string;
  link: string;
  isRead: boolean;
  createdAt: string;
  actor: Author | null;
};

export type FavoritesPayload = {
  posts: ExchangePost[];
  mates: MatePost[];
};

export type PublicProfile = {
  user: Author;
  bio: string;
  createdAt: string;
  exchangeCount: number;
  mateCount: number;
  posts: ExchangePost[];
  mates: MatePost[];
};

export type Application = {
  id: number;
  message: string;
  status: "pending" | "accepted" | "rejected" | "left";
  createdAt: string;
  respondedAt: string | null;
  conversationId: number | null;
  applicant: Author & { bio: string };
};

export type Conversation = {
  id: number;
  kind: "direct" | "group";
  matePostId: number | null;
  memberCount: number;
  otherUser: Author & { status: string };
  lastMessage: string;
  lastMessageAt: string;
  unreadCount: number;
  postTitle: string;
};

export type GroupChatInfo = {
  conversationId: number | null;
  joined: boolean;
  memberCount: number;
};

export type MateTeamInfo = {
  members: Author[];
  groupChat: GroupChatInfo;
};

export type ChatMessage = {
  id: number;
  type: "text" | "image" | "audio" | "share";
  content: string;
  mediaUrl: string | null;
  mediaDuration: number | null;
  createdAt: string;
  readAt: string | null;
  sender: Pick<Author, "id" | "nickname" | "avatar">;
};

export type Paginated<T> = {
  items: T[];
  total: number;
  page: number;
  pageSize: number;
};

