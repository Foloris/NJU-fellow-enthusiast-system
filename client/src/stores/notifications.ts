import { reactive } from "vue";
import { api } from "@/api";
import type { NotificationSummary } from "@/types";
import { auth } from "./auth";

export const notifications = reactive<NotificationSummary>({
  unreadMessages: 0,
  pendingApplications: 0,
  totalUnread: 0,
});

let inflight: Promise<void> | null = null;

export async function refreshNotifications() {
  if (!auth.state.user) {
    notifications.unreadMessages = 0;
    notifications.pendingApplications = 0;
    notifications.totalUnread = 0;
    return;
  }
  if (inflight) return inflight;
  inflight = (async () => {
    try {
      const data = await api<NotificationSummary>("/api/notifications/summary");
      notifications.unreadMessages = data.unreadMessages;
      notifications.pendingApplications = data.pendingApplications;
      notifications.totalUnread = data.totalUnread;
    } catch {
      // Ignore transient network errors when polling summary
    } finally {
      inflight = null;
    }
  })();
  return inflight;
}
