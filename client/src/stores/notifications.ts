import { reactive } from "vue";
import { api } from "@/api";
import type {
  NotificationCategory,
  NotificationItem,
  NotificationSummary,
  Paginated,
} from "@/types";
import { auth } from "./auth";

export const notifications = reactive<
  NotificationSummary & {
    items: NotificationItem[];
    loadingItems: boolean;
    activeCategory: "all" | NotificationCategory;
  }
>({
  unreadMessages: 0,
  pendingApplications: 0,
  unreadNotifications: 0,
  totalUnread: 0,
  items: [],
  loadingItems: false,
  activeCategory: "all",
});

let inflight: Promise<void> | null = null;
let socket: WebSocket | null = null;
let reconnectTimer: ReturnType<typeof setTimeout> | null = null;
let activeUserId: number | null = null;

export async function refreshNotifications() {
  if (!auth.state.user) {
    notifications.unreadMessages = 0;
    notifications.pendingApplications = 0;
    notifications.unreadNotifications = 0;
    notifications.totalUnread = 0;
    notifications.items = [];
    return;
  }
  if (inflight) return inflight;
  inflight = (async () => {
    try {
      const data = await api<NotificationSummary>("/api/notifications/summary");
      notifications.unreadMessages = data.unreadMessages;
      notifications.pendingApplications = data.pendingApplications;
      notifications.unreadNotifications = data.unreadNotifications;
      notifications.totalUnread = data.totalUnread;
    } catch {
      // Ignore transient network errors when polling summary
    } finally {
      inflight = null;
    }
  })();
  return inflight;
}

export async function loadNotifications(
  category: "all" | NotificationCategory = notifications.activeCategory,
) {
  if (!auth.state.user) {
    notifications.items = [];
    return;
  }
  notifications.activeCategory = category;
  notifications.loadingItems = true;
  try {
    const params = new URLSearchParams({ page: "1", pageSize: "30" });
    if (category !== "all") params.set("category", category);
    const data = await api<Paginated<NotificationItem>>(`/api/notifications?${params}`);
    notifications.items = data.items;
  } catch {
    // Keep existing items if transient request fails
  } finally {
    notifications.loadingItems = false;
  }
}

export async function markNotificationRead(id: number) {
  const target = notifications.items.find((item) => item.id === id);
  const wasUnread = target ? !target.isRead : false;
  if (target) target.isRead = true;
  if (wasUnread && notifications.unreadNotifications > 0) {
    notifications.unreadNotifications -= 1;
    notifications.totalUnread = Math.max(0, notifications.totalUnread - 1);
  }
  try {
    await api(`/api/notifications/${id}/read`, { method: "POST" });
  } catch {
    // Revert via summary refresh on failure
  }
  void refreshNotifications();
}

export async function markAllNotificationsRead() {
  notifications.items.forEach((item) => {
    item.isRead = true;
  });
  notifications.unreadNotifications = 0;
  notifications.totalUnread = notifications.unreadMessages;
  await api("/api/notifications/read-all", { method: "POST" });
  void refreshNotifications();
}

export function disconnectNotifications() {
  activeUserId = null;
  if (reconnectTimer) {
    clearTimeout(reconnectTimer);
    reconnectTimer = null;
  }
  if (socket) {
    socket.onclose = null;
    socket.close();
    socket = null;
  }
}

export function syncNotificationStream(userId: number | null | undefined) {
  if (!userId) {
    disconnectNotifications();
    return;
  }
  if (activeUserId === userId && socket && socket.readyState <= WebSocket.OPEN) {
    return;
  }
  disconnectNotifications();
  activeUserId = userId;

  const open = () => {
    if (activeUserId !== userId || typeof window === "undefined") return;
    const protocol = window.location.protocol === "https:" ? "wss:" : "ws:";
    const ws = new WebSocket(`${protocol}//${window.location.host}/ws`);
    socket = ws;
    ws.onmessage = (event) => {
      try {
        const payload = JSON.parse(event.data) as {
          type?: string;
          notification?: NotificationItem;
        };
        if (payload.type === "notification:new" && payload.notification) {
          notifications.unreadNotifications += 1;
          notifications.totalUnread += 1;
          if (
            notifications.activeCategory === "all" ||
            notifications.activeCategory === payload.notification.category
          ) {
            notifications.items = [
              payload.notification,
              ...notifications.items.filter((i) => i.id !== payload.notification!.id),
            ].slice(0, 30);
          }
          void refreshNotifications();
        } else if (payload.type === "message" || payload.type === "read") {
          void refreshNotifications();
        }
      } catch {
        // Ignore malformed websocket payload
      }
    };
    ws.onclose = () => {
      if (activeUserId !== userId) return;
      reconnectTimer = setTimeout(open, 5000);
    };
  };

  open();
}
