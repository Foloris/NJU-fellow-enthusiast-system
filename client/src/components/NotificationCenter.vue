<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import { Bell, CheckCheck } from "lucide-vue-next";
import {
  loadNotifications,
  markAllNotificationsRead,
  markNotificationRead,
  notifications,
} from "@/stores/notifications";
import { notify } from "@/stores/toast";
import type { NotificationCategory, NotificationItem } from "@/types";
import { relativeTime } from "@/utils/date";

const emit = defineEmits<{
  open: [];
}>();

const router = useRouter();
const open = ref(false);
const rootEl = ref<HTMLElement | null>(null);
const markingAll = ref(false);

const categories: { value: "all" | NotificationCategory; label: string }[] = [
  { value: "all", label: "全部" },
  { value: "recruitment", label: "招募" },
  { value: "interaction", label: "互动" },
  { value: "system", label: "系统" },
];

const categoryLabels: Record<NotificationCategory, string> = {
  recruitment: "招募",
  interaction: "互动",
  system: "系统",
};

function close() {
  open.value = false;
}

defineExpose({ close });

function toggle() {
  open.value = !open.value;
  if (open.value) {
    emit("open");
    void loadNotifications(notifications.activeCategory);
  }
}

function selectCategory(cat: "all" | NotificationCategory) {
  void loadNotifications(cat);
}

async function handleReadAll() {
  if (markingAll.value || notifications.unreadNotifications === 0) return;
  markingAll.value = true;
  try {
    await markAllNotificationsRead();
  } catch (error) {
    notify(error instanceof Error ? error.message : "操作失败", "error");
  } finally {
    markingAll.value = false;
  }
}

async function openNotification(item: NotificationItem) {
  if (!item.isRead) {
    void markNotificationRead(item.id);
  }
  open.value = false;
  if (item.link) {
    await router.push(item.link);
  }
}

function onDocumentClick(event: MouseEvent) {
  if (!open.value || !rootEl.value) return;
  if (!rootEl.value.contains(event.target as Node)) {
    open.value = false;
  }
}

function onKeyDown(event: KeyboardEvent) {
  if (event.key === "Escape" && open.value) {
    open.value = false;
  }
}

onMounted(() => {
  document.addEventListener("click", onDocumentClick);
  document.addEventListener("keydown", onKeyDown);
});

onBeforeUnmount(() => {
  document.removeEventListener("click", onDocumentClick);
  document.removeEventListener("keydown", onKeyDown);
});
</script>

<template>
  <div ref="rootEl" class="notification-center">
    <button
      type="button"
      class="header-icon notification-trigger"
      aria-label="消息通知"
      aria-haspopup="dialog"
      :aria-expanded="open"
      @click="toggle"
    >
      <Bell :size="18" />
      <em v-if="notifications.unreadNotifications > 0" class="notification-badge">
        {{ notifications.unreadNotifications > 99 ? "99+" : notifications.unreadNotifications }}
      </em>
    </button>

    <Transition name="menu">
      <section
        v-if="open"
        class="notification-panel"
        role="dialog"
        aria-label="消息通知中心"
      >
        <header class="notification-panel-head">
          <div class="notification-panel-title">
            <strong>消息通知</strong>
            <span v-if="notifications.unreadNotifications > 0">
              {{ notifications.unreadNotifications }} 条未读
            </span>
          </div>
          <button
            type="button"
            class="notification-read-all"
            :disabled="markingAll || notifications.unreadNotifications === 0"
            @click="handleReadAll"
          >
            <CheckCheck :size="14" /> 全部已读
          </button>
        </header>

        <div class="notification-tabs" role="tablist" aria-label="通知分类">
          <button
            v-for="cat in categories"
            :key="cat.value"
            type="button"
            role="tab"
            :aria-selected="notifications.activeCategory === cat.value"
            :class="{ active: notifications.activeCategory === cat.value }"
            @click="selectCategory(cat.value)"
          >
            {{ cat.label }}
          </button>
        </div>

        <div class="notification-list">
          <p v-if="notifications.loadingItems && !notifications.items.length" class="notification-empty">
            正在加载通知…
          </p>
          <p v-else-if="!notifications.items.length" class="notification-empty">
            暂无{{ notifications.activeCategory === "all" ? "" : categoryLabels[notifications.activeCategory] }}通知
          </p>
          <button
            v-for="item in notifications.items"
            v-else
            :key="item.id"
            type="button"
            class="notification-item"
            :class="{ unread: !item.isRead }"
            @click="openNotification(item)"
          >
            <span class="notification-dot" aria-hidden="true" />
            <div class="notification-item-copy">
              <div class="notification-item-meta">
                <span class="notification-cat" :class="item.category">
                  {{ categoryLabels[item.category] }}
                </span>
                <time>{{ relativeTime(item.createdAt) }}</time>
              </div>
              <strong>{{ item.title }}</strong>
              <p>{{ item.body }}</p>
            </div>
          </button>
        </div>
      </section>
    </Transition>
  </div>
</template>

<style scoped>
.notification-center {
  position: relative;
}

.notification-trigger {
  position: relative;
  color: var(--ink);
}

.notification-badge {
  position: absolute;
  top: -4px;
  right: -5px;
  min-width: 18px;
  height: 18px;
  padding: 0 5px;
  border-radius: 999px;
  background: #d9483b;
  color: #ffffff;
  font-size: 10px;
  font-style: normal;
  font-weight: 700;
  line-height: 18px;
  text-align: center;
  box-shadow: 0 2px 6px rgba(217, 72, 59, 0.35);
}

.notification-panel {
  position: absolute;
  top: calc(100% + 10px);
  right: 0;
  z-index: 40;
  width: min(360px, calc(100vw - 24px));
  border: 1px solid rgba(71, 48, 54, 0.12);
  border-radius: 16px;
  background: rgba(255, 253, 248, 0.99);
  box-shadow: 0 18px 40px rgba(35, 52, 43, 0.16);
  overflow: hidden;
}

.notification-panel-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 13px 16px 10px;
  border-bottom: 1px solid rgba(71, 48, 54, 0.08);
}

.notification-panel-title {
  display: flex;
  align-items: baseline;
  gap: 8px;
}

.notification-panel-title strong {
  font-size: 15px;
  color: var(--ink);
}

.notification-panel-title span {
  font-size: 12px;
  color: var(--primary);
  font-weight: 600;
}

.notification-read-all {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 4px 8px;
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: var(--primary);
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
}

.notification-read-all:hover:not(:disabled) {
  background: var(--primary-pale);
}

.notification-read-all:disabled {
  color: var(--muted);
  cursor: not-allowed;
  opacity: 0.55;
}

.notification-tabs {
  display: flex;
  gap: 6px;
  padding: 9px 14px;
  border-bottom: 1px solid rgba(71, 48, 54, 0.06);
  background: #fbf8f4;
}

.notification-tabs button {
  padding: 4px 10px;
  border: 1px solid transparent;
  border-radius: 8px;
  background: transparent;
  color: var(--ink-soft);
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
  transition: background-color 0.15s ease, color 0.15s ease;
}

.notification-tabs button:hover {
  color: var(--primary);
  background: rgba(107, 50, 119, 0.06);
}

.notification-tabs button.active {
  color: var(--primary-dark);
  background: var(--primary-soft);
  border-color: rgba(107, 50, 119, 0.2);
  font-weight: 600;
}

.notification-list {
  max-height: 360px;
  overflow-y: auto;
  display: grid;
}

.notification-empty {
  margin: 0;
  padding: 36px 16px;
  text-align: center;
  color: var(--muted);
  font-size: 13px;
}

.notification-item {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  width: 100%;
  padding: 12px 16px;
  border: 0;
  border-bottom: 1px solid rgba(71, 48, 54, 0.06);
  background: transparent;
  text-align: left;
  cursor: pointer;
  transition: background-color 0.14s ease;
}

.notification-item:last-child {
  border-bottom: 0;
}

.notification-item:hover {
  background: rgba(245, 239, 246, 0.65);
}

.notification-item.unread {
  background: rgba(248, 242, 249, 0.72);
}

.notification-dot {
  flex: none;
  width: 7px;
  height: 7px;
  margin-top: 7px;
  border-radius: 999px;
  background: transparent;
}

.notification-item.unread .notification-dot {
  background: #d9483b;
}

.notification-item-copy {
  flex: 1;
  min-width: 0;
  display: grid;
  gap: 3px;
}

.notification-item-meta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.notification-item-meta time {
  color: var(--muted);
  font-size: 11px;
}

.notification-cat {
  display: inline-block;
  padding: 1px 7px;
  border-radius: 999px;
  font-size: 10px;
  font-weight: 600;
  background: #f1eaf4;
  color: var(--primary);
}

.notification-cat.interaction {
  background: #fef3e8;
  color: #b45309;
}

.notification-cat.system {
  background: #eef2ff;
  color: #4338ca;
}

.notification-item-copy strong {
  font-size: 13px;
  color: var(--ink);
  line-height: 1.4;
}

.notification-item-copy p {
  margin: 0;
  font-size: 12px;
  color: var(--ink-soft);
  line-height: 1.5;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

@media (max-width: 560px) {
  .notification-panel {
    position: fixed;
    top: 70px;
    right: 12px;
    left: 12px;
    width: auto;
  }
}
</style>
