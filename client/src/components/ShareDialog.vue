<script setup lang="ts">
import { ref, watch } from "vue";
import { Check, Copy, Send, Users } from "lucide-vue-next";
import { api } from "@/api";
import { auth } from "@/stores/auth";
import { notify } from "@/stores/toast";
import type { Conversation } from "@/types";
import Avatar from "./Avatar.vue";
import Modal from "./Modal.vue";

const props = defineProps<{
  open: boolean;
  title: string;
  targetPath: string;
  shareText?: string;
}>();

const emit = defineEmits<{
  close: [];
}>();

const conversations = ref<Conversation[]>([]);
const loading = ref(false);
const selectedIds = ref<number[]>([]);
const note = ref("");
const sending = ref(false);

watch(
  () => props.open,
  async (isOpen) => {
    if (!isOpen) return;
    selectedIds.value = [];
    note.value = "";
    if (!auth.state.user) {
      conversations.value = [];
      return;
    }
    loading.value = true;
    try {
      const data = await api<{ items: Conversation[] }>("/api/messages");
      conversations.value = data.items;
    } catch {
      conversations.value = [];
    } finally {
      loading.value = false;
    }
  },
);

function toggleSelection(id: number) {
  if (selectedIds.value.includes(id)) {
    selectedIds.value = selectedIds.value.filter((item) => item !== id);
  } else {
    selectedIds.value = [...selectedIds.value, id];
  }
}

async function copyLink() {
  const fullUrl = `${window.location.origin}${props.targetPath}`;
  const text = props.shareText ? `${props.shareText}\n${fullUrl}` : `${props.title}\n${fullUrl}`;
  if (navigator.clipboard && window.isSecureContext) {
    try {
      await navigator.clipboard.writeText(text);
      notify("邀请文案和链接已复制");
      return;
    } catch {
      // Fallback below for restricted clipboard permissions
    }
  }
  const textarea = document.createElement("textarea");
  textarea.value = text;
  textarea.setAttribute("readonly", "");
  textarea.style.position = "fixed";
  textarea.style.opacity = "0";
  textarea.style.left = "-9999px";
  document.body.appendChild(textarea);
  textarea.select();
  try {
    const ok = document.execCommand("copy");
    if (ok) {
      notify("邀请文案和链接已复制");
      return;
    }
  } catch {
    // Report error below
  } finally {
    document.body.removeChild(textarea);
  }
  notify("浏览器未允许复制链接，请手动复制地址栏链接", "error");
}

async function sendShare() {
  if (!selectedIds.value.length || sending.value) return;
  sending.value = true;
  const trimmedNote = note.value.trim();
  let successCount = 0;
  try {
    for (const convId of selectedIds.value) {
      await api(`/api/messages/${convId}/messages`, {
        method: "POST",
        body: JSON.stringify({
          type: "share",
          content: props.title,
          mediaUrl: props.targetPath,
        }),
      });
      if (trimmedNote) {
        await api(`/api/messages/${convId}/messages`, {
          method: "POST",
          body: JSON.stringify({ type: "text", content: trimmedNote }),
        });
      }
      successCount += 1;
    }
    notify(`已分享到 ${successCount} 个会话`);
    emit("close");
  } catch (error) {
    notify(error instanceof Error ? error.message : "分享发送失败", "error");
  } finally {
    sending.value = false;
  }
}
</script>

<template>
  <Modal :open="open" title="分享给站内好友" @close="emit('close')">
    <div class="share-dialog">
      <div class="share-preview">
        <span class="share-preview-badge">
          {{ targetPath.startsWith("/mates/") ? "搭子邀请" : "同好交流" }}
        </span>
        <strong>{{ title }}</strong>
      </div>

      <button type="button" class="button secondary full-button share-copy-btn" @click="copyLink">
        <Copy :size="15" /> 一键复制邀请文案与链接
      </button>

      <div class="share-divider">
        <span>或转发至站内私信 / 活动群聊</span>
      </div>

      <p v-if="!auth.state.user" class="share-empty">
        登录后可转发给站内好友或已加入的活动群聊。
      </p>
      <p v-else-if="loading" class="share-empty">正在加载会话列表…</p>
      <p v-else-if="!conversations.length" class="share-empty">
        暂无可转发的私信或群聊会话，先用上方按钮复制链接吧。
      </p>
      <template v-else>
        <div class="share-conv-list">
          <button
            v-for="item in conversations"
            :key="item.id"
            type="button"
            class="share-conv-item"
            :class="{ selected: selectedIds.includes(item.id) }"
            @click="toggleSelection(item.id)"
          >
            <span v-if="item.kind === 'group'" class="share-group-avatar" aria-hidden="true">
              <Users :size="18" />
            </span>
            <Avatar v-else :user="item.otherUser" :size="36" />
            <div class="share-conv-meta">
              <strong>
                {{ item.kind === "group" ? "活动群聊" : item.otherUser.nickname }}
                <small v-if="item.kind === 'group'">{{ item.memberCount }}人</small>
              </strong>
              <span>{{ item.postTitle }}</span>
            </div>
            <span class="share-check" aria-hidden="true">
              <Check v-if="selectedIds.includes(item.id)" :size="14" />
            </span>
          </button>
        </div>

        <input
          v-model="note"
          class="share-note-input"
          maxlength="200"
          placeholder="附带一句留言（选填）"
        />

        <div class="share-actions">
          <button type="button" class="button secondary button-small" @click="emit('close')">取消</button>
          <button
            type="button"
            class="button warm-button button-small"
            :disabled="!selectedIds.length || sending"
            @click="sendShare"
          >
            <Send :size="14" />
            {{ sending ? "发送中…" : `发送${selectedIds.length ? ` (${selectedIds.length})` : ""}` }}
          </button>
        </div>
      </template>
    </div>
  </Modal>
</template>

<style scoped>
.share-dialog {
  display: grid;
  gap: 14px;
}

.share-preview {
  display: grid;
  gap: 6px;
  padding: 12px 14px;
  border-radius: var(--radius-small);
  background: var(--primary-pale);
  border: 1px solid rgba(107, 50, 119, 0.14);
}

.share-preview-badge {
  justify-self: start;
  padding: 2px 8px;
  border-radius: 999px;
  background: var(--primary-soft);
  color: var(--primary-dark);
  font-size: 11px;
  font-weight: 600;
}

.share-preview strong {
  font-size: 14px;
  color: var(--ink);
  line-height: 1.5;
}

.share-copy-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
}

.share-divider {
  display: flex;
  align-items: center;
  gap: 10px;
  color: var(--muted);
  font-size: 12px;
}

.share-divider::before,
.share-divider::after {
  content: "";
  flex: 1;
  height: 1px;
  background: var(--line);
}

.share-empty {
  margin: 0;
  padding: 18px 8px;
  text-align: center;
  color: var(--muted);
  font-size: 13px;
}

.share-conv-list {
  display: grid;
  gap: 6px;
  max-height: 240px;
  overflow-y: auto;
}

.share-conv-item {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  padding: 8px 10px;
  border: 1px solid var(--line);
  border-radius: var(--radius-small);
  background: var(--surface);
  text-align: left;
  cursor: pointer;
  transition: border-color 0.15s ease, background-color 0.15s ease;
}

.share-conv-item:hover {
  border-color: rgba(107, 50, 119, 0.35);
}

.share-conv-item.selected {
  border-color: var(--primary);
  background: var(--primary-pale);
}

.share-group-avatar {
  flex: none;
  display: inline-grid;
  place-items: center;
  width: 36px;
  height: 36px;
  border-radius: 999px;
  background: var(--primary-soft);
  color: var(--primary-dark);
}

.share-conv-meta {
  flex: 1;
  min-width: 0;
  display: grid;
  gap: 2px;
}

.share-conv-meta strong {
  font-size: 13px;
  color: var(--ink);
  display: flex;
  align-items: center;
  gap: 6px;
}

.share-conv-meta small {
  font-size: 11px;
  color: var(--muted);
  font-weight: 500;
}

.share-conv-meta span {
  font-size: 12px;
  color: var(--muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.share-check {
  flex: none;
  display: inline-grid;
  place-items: center;
  width: 20px;
  height: 20px;
  border-radius: 999px;
  border: 1.5px solid var(--line-dark);
  color: #fff;
}

.share-conv-item.selected .share-check {
  border-color: var(--primary);
  background: var(--primary);
}

.share-note-input {
  width: 100%;
  padding: 9px 12px;
  border: 1px solid var(--line);
  border-radius: var(--radius-small);
  font-size: 13px;
}

.share-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>
