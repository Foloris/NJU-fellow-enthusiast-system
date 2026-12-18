<script setup lang="ts">
import {
  computed,
  nextTick,
  onBeforeUnmount,
  onMounted,
  ref,
  watch,
} from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  ArrowLeft,
  Flag,
  Image as ImageIcon,
  LoaderCircle,
  MessageCircle,
  Mic,
  Pause,
  Play,
  Send,
  ShieldCheck,
} from "lucide-vue-next";
import { api, uploadAudio, uploadImage } from "@/api";
import { auth } from "@/stores/auth";
import { refreshNotifications } from "@/stores/notifications";
import { notify } from "@/stores/toast";
import type { ChatMessage, Conversation } from "@/types";
import Avatar from "@/components/Avatar.vue";
import EmptyState from "@/components/EmptyState.vue";
import LoadingBlock from "@/components/LoadingBlock.vue";
import Modal from "@/components/Modal.vue";
import ReportDialog from "@/components/ReportDialog.vue";
import { formatDateTime, relativeTime } from "@/utils/date";

type RealtimePayload = {
  type: "message" | "read" | "connected";
  conversationId?: number;
  message?: ChatMessage;
  readerId?: number;
};

type OutgoingMessage = {
  type: "text" | "image" | "audio";
  content?: string;
  mediaUrl?: string;
  mediaDuration?: number;
};

const route = useRoute();
const router = useRouter();
const conversations = ref<Conversation[]>([]);
const messages = ref<ChatMessage[]>([]);
const loading = ref(true);
const loadingMessages = ref(false);
const draft = ref("");
const sending = ref(false);
const chatBody = ref<HTMLElement | null>(null);
const selectedId = ref<number | null>(
  route.query.c ? Number(route.query.c) : null,
);
const socket = ref<WebSocket | null>(null);
const reconnectTimer = ref<number | null>(null);
const reportOpen = ref(false);
const reportMessageId = ref(0);

const imageInput = ref<HTMLInputElement | null>(null);
const uploadingImage = ref(false);
const previewImage = ref<string | null>(null);

const recording = ref(false);
const recordSeconds = ref(0);
const playingId = ref<number | null>(null);
const audioProgress = ref(0);
let recorder: MediaRecorder | null = null;
let recordStream: MediaStream | null = null;
let recordChunks: Blob[] = [];
let recordStartedAt = 0;
let recordTimer: number | null = null;
let recordingCancelled = false;
let audio: HTMLAudioElement | null = null;

const selected = computed(() =>
  conversations.value.find((item) => item.id === selectedId.value),
);

function scrollToBottom() {
  nextTick(() => {
    if (chatBody.value) chatBody.value.scrollTop = chatBody.value.scrollHeight;
  });
}

async function loadConversations(keepSelection = true) {
  const data = await api<{ items: Conversation[] }>("/api/messages");
  conversations.value = data.items;
  if (!keepSelection || !selectedId.value) {
    selectedId.value = data.items[0]?.id ?? null;
  }
  if (
    selectedId.value &&
    !data.items.some((item) => item.id === selectedId.value)
  ) {
    selectedId.value = data.items[0]?.id ?? null;
  }
}

async function openConversation(id: number) {
  selectedId.value = id;
  router.replace({ query: { c: id } });
  loadingMessages.value = true;
  try {
    const data = await api<{ items: ChatMessage[] }>(
      `/api/messages/${id}/messages`,
    );
    messages.value = data.items;
    const conversation = conversations.value.find((item) => item.id === id);
    if (conversation) conversation.unreadCount = 0;
    await api(`/api/messages/${id}/read`, { method: "POST" });
    void refreshNotifications();
    scrollToBottom();
  } catch (error) {
    notify(error instanceof Error ? error.message : "消息加载失败", "error");
  } finally {
    loadingMessages.value = false;
  }
}

async function initialize() {
  loading.value = true;
  try {
    await loadConversations();
    if (selectedId.value) await openConversation(selectedId.value);
  } catch (error) {
    notify(error instanceof Error ? error.message : "会话加载失败", "error");
  } finally {
    loading.value = false;
  }
  void refreshNotifications();
  connectSocket();
}

function connectSocket() {
  if (socket.value?.readyState === WebSocket.OPEN) return;
  const protocol = window.location.protocol === "https:" ? "wss:" : "ws:";
  const ws = new WebSocket(`${protocol}//${window.location.host}/ws`);
  socket.value = ws;
  ws.onmessage = async (event) => {
    const payload = JSON.parse(event.data) as RealtimePayload;
    if (payload.type === "message" && payload.message && payload.conversationId) {
      if (payload.conversationId === selectedId.value) {
        if (!messages.value.some((item) => item.id === payload.message!.id)) {
          messages.value.push(payload.message);
          scrollToBottom();
        }
        if (payload.message.sender.id !== auth.state.user?.id) {
          await api(`/api/messages/${payload.conversationId}/read`, {
            method: "POST",
          }).catch(() => undefined);
        }
      }
      await loadConversations(true).catch(() => undefined);
      void refreshNotifications();
    }
    if (payload.type === "read") {
      messages.value.forEach((message) => {
        if (message.sender.id === auth.state.user?.id) {
          message.readAt ||= new Date().toISOString();
        }
      });
    }
  };
  ws.onclose = () => {
    socket.value = null;
    if (reconnectTimer.value) window.clearTimeout(reconnectTimer.value);
    reconnectTimer.value = window.setTimeout(connectSocket, 2500);
  };
}

async function postMessage(payload: OutgoingMessage) {
  if (!selectedId.value) return null;
  const data = await api<{ message: ChatMessage }>(
    `/api/messages/${selectedId.value}/messages`,
    {
      method: "POST",
      body: JSON.stringify(payload),
    },
  );
  if (!messages.value.some((item) => item.id === data.message.id)) {
    messages.value.push(data.message);
  }
  scrollToBottom();
  await loadConversations(true);
  return data.message;
}

async function sendMessage() {
  if (!selectedId.value || !draft.value.trim() || sending.value) return;
  const content = draft.value.trim();
  sending.value = true;
  try {
    await postMessage({ type: "text", content });
    draft.value = "";
  } catch (error) {
    notify(error instanceof Error ? error.message : "消息发送失败", "error");
  } finally {
    sending.value = false;
  }
}

async function onImageSelected(event: Event) {
  const input = event.target as HTMLInputElement;
  const file = input.files?.[0];
  if (!file || !selectedId.value) return;
  if (file.size > 5 * 1024 * 1024) {
    notify("图片不能超过5MB", "error");
    input.value = "";
    return;
  }
  uploadingImage.value = true;
  try {
    const { url } = await uploadImage(file);
    await postMessage({ type: "image", mediaUrl: url });
  } catch (error) {
    notify(error instanceof Error ? error.message : "图片发送失败", "error");
  } finally {
    uploadingImage.value = false;
    input.value = "";
  }
}

function supportedMimeType() {
  const candidates = [
    "audio/webm;codecs=opus",
    "audio/webm",
    "audio/ogg;codecs=opus",
    "audio/mp4",
  ];
  return candidates.find((type) => MediaRecorder.isTypeSupported(type)) ?? "";
}

function clearRecordTimer() {
  if (recordTimer) {
    window.clearInterval(recordTimer);
    recordTimer = null;
  }
}

function releaseStream() {
  recordStream?.getTracks().forEach((track) => track.stop());
  recordStream = null;
}

async function startRecording() {
  if (recording.value || sending.value || !selectedId.value) return;
  if (!navigator.mediaDevices?.getUserMedia || typeof MediaRecorder === "undefined") {
    notify("当前浏览器不支持录音，请使用较新的 Chrome、Edge 或 Firefox", "error");
    return;
  }
  try {
    recordStream = await navigator.mediaDevices.getUserMedia({ audio: true });
  } catch {
    notify("无法使用麦克风，请在浏览器设置中允许录音权限", "error");
    return;
  }
  const mimeType = supportedMimeType();
  try {
    recorder = mimeType
      ? new MediaRecorder(recordStream, { mimeType })
      : new MediaRecorder(recordStream);
  } catch {
    releaseStream();
    notify("当前浏览器不支持录制语音", "error");
    return;
  }
  recordChunks = [];
  recordingCancelled = false;
  recordStartedAt = Date.now();
  recordSeconds.value = 0;
  recording.value = true;
  recorder.ondataavailable = (event) => {
    if (event.data.size) recordChunks.push(event.data);
  };
  recorder.onstop = () => {
    void finishRecording();
  };
  recorder.start();
  recordTimer = window.setInterval(() => {
    recordSeconds.value = Math.min(
      60,
      Math.floor((Date.now() - recordStartedAt) / 1000),
    );
    if (recordSeconds.value >= 60) stopRecording(false);
  }, 250);
}

function stopRecording(cancel = false) {
  if (!recording.value) return;
  recordingCancelled = cancel;
  clearRecordTimer();
  if (recorder && recorder.state !== "inactive") {
    recorder.stop();
  } else {
    void finishRecording();
  }
}

async function finishRecording() {
  const mimeType = recorder?.mimeType || "audio/webm";
  const seconds = Math.max(
    1,
    Math.min(60, Math.round((Date.now() - recordStartedAt) / 1000)),
  );
  const chunks = recordChunks;
  const cancelled = recordingCancelled;
  recorder = null;
  recordChunks = [];
  releaseStream();
  recording.value = false;
  recordSeconds.value = 0;
  if (cancelled || !chunks.length) return;
  sending.value = true;
  try {
    const blob = new Blob(chunks, { type: mimeType });
    const { url } = await uploadAudio(blob);
    await postMessage({ type: "audio", mediaUrl: url, mediaDuration: seconds });
  } catch (error) {
    notify(error instanceof Error ? error.message : "语音发送失败", "error");
  } finally {
    sending.value = false;
  }
}

function toggleAudio(message: ChatMessage) {
  if (!message.mediaUrl) return;
  if (playingId.value === message.id) {
    audio?.pause();
    playingId.value = null;
    audioProgress.value = 0;
    return;
  }
  if (audio) audio.pause();
  audio = new Audio(message.mediaUrl);
  playingId.value = message.id;
  audioProgress.value = 0;
  audio.ontimeupdate = () => {
    if (audio?.duration) {
      audioProgress.value = Math.min(
        100,
        (audio.currentTime / audio.duration) * 100,
      );
    }
  };
  audio.onended = () => {
    playingId.value = null;
    audioProgress.value = 0;
  };
  void audio.play().catch(() => {
    playingId.value = null;
    notify("语音播放失败，请稍后重试", "error");
  });
}

function openReport(message: ChatMessage) {
  reportMessageId.value = message.id;
  reportOpen.value = true;
}

function backToList() {
  selectedId.value = null;
  messages.value = [];
  router.replace({ query: {} });
}

watch(
  () => route.query.c,
  (value) => {
    const id = Number(value);
    if (id && id !== selectedId.value) openConversation(id);
  },
);

onMounted(initialize);
onBeforeUnmount(() => {
  if (reconnectTimer.value) window.clearTimeout(reconnectTimer.value);
  socket.value?.close();
  clearRecordTimer();
  if (recorder && recorder.state !== "inactive") recorder.stop();
  releaseStream();
  audio?.pause();
});
</script>

<template>
  <div class="messages-page page-shell wide-shell">

    <LoadingBlock v-if="loading" variant="chat" text="正在加载会话…" />
    <EmptyState
      v-else-if="!conversations.length"
      title="还没有私信会话"
      text="申请搭子并通过后，聊天会出现在这里。"
    >
      <RouterLink class="button button-small ui-inline" to="/mates">去找搭子</RouterLink>
    </EmptyState>
    <div v-else class="chat-shell ui-panel" :class="{ 'chat-has-selection': selectedId }">
      <aside class="conversation-list">
        <div class="conversation-head ui-between">
          <div>
            <strong>全部会话</strong>
            <span>{{ conversations.length }} 个</span>
          </div>
          <ShieldCheck :size="20" title="仅有已通过的搭子可以私聊" />
        </div>
        <button
          v-for="conversation in conversations"
          :key="conversation.id"
          class="conversation-item"
          :class="{ active: conversation.id === selectedId }"
          @click="openConversation(conversation.id)"
        >
          <Avatar :user="conversation.otherUser" :size="44" />
          <div class="conversation-copy">
            <div>
              <strong>{{ conversation.otherUser.nickname }}</strong>
              <span>{{ relativeTime(conversation.lastMessageAt) }}</span>
            </div>
            <p class="ui-ellipsis">{{ conversation.lastMessage }}</p>
            <small class="ui-ellipsis">来自：{{ conversation.postTitle }}</small>
          </div>
          <span v-if="conversation.unreadCount" class="unread-badge">
            {{ conversation.unreadCount > 99 ? "99+" : conversation.unreadCount }}
          </span>
        </button>
      </aside>

      <section v-if="selected" class="chat-panel ui-stack">
        <header class="chat-header ui-row">
          <button class="chat-back" @click="backToList"><ArrowLeft :size="20" /></button>
          <Avatar :user="selected.otherUser" :size="38" />
          <div>
            <RouterLink :to="`/users/${selected.otherUser.id}`"><strong>{{ selected.otherUser.nickname }}</strong></RouterLink>
            <span class="ui-ellipsis">{{ selected.postTitle }}</span>
          </div>
          <span class="online-dot ui-inline">实时消息</span>
        </header>

        <div ref="chatBody" class="chat-body">
          <LoadingBlock v-if="loadingMessages" variant="bubbles" text="正在加载消息…" />
          <div v-else class="chat-intro ui-row">
            <MessageCircle :size="22" />
            <p>你们的申请已通过。友善沟通，尊重彼此的时间与边界。</p>
          </div>
          <div
            v-for="message in messages"
            :key="message.id"
            class="message-row"
            :class="{ mine: message.sender.id === auth.state.user?.id }"
          >
            <Avatar
              v-if="message.sender.id !== auth.state.user?.id"
              :user="message.sender"
              :size="30"
            />
            <div class="message-bubble-wrap">
              <div class="message-bubble" :class="{ 'media-bubble': message.type !== 'text' }">
                <button
                  v-if="message.type === 'image' && message.mediaUrl"
                  type="button"
                  class="bubble-image"
                  aria-label="查看大图"
                  @click="previewImage = message.mediaUrl"
                >
                  <img :src="message.mediaUrl" alt="聊天图片" loading="lazy" />
                </button>
                <div
                  v-else-if="message.type === 'audio' && message.mediaUrl"
                  class="bubble-audio"
                >
                  <button
                    type="button"
                    class="audio-toggle"
                    :aria-label="playingId === message.id ? '暂停语音' : '播放语音'"
                    @click="toggleAudio(message)"
                  >
                    <Pause v-if="playingId === message.id" :size="15" />
                    <Play v-else :size="15" />
                  </button>
                  <span class="audio-track">
                    <span
                      class="audio-progress"
                      :style="{ width: (playingId === message.id ? audioProgress : 0) + '%' }"
                    />
                  </span>
                  <span class="audio-duration">{{ message.mediaDuration ?? 0 }}&quot;</span>
                </div>
                <p v-if="message.content">{{ message.content }}</p>
              </div>
              <div class="message-time ui-row">
                <span>{{ formatDateTime(message.createdAt) }}</span>
                <button
                  v-if="message.sender.id !== auth.state.user?.id"
                  title="举报这条消息"
                  @click="openReport(message)"
                >
                  <Flag :size="13" />
                </button>
              </div>
            </div>
          </div>
        </div>

        <form v-if="!recording" class="chat-composer" @submit.prevent="sendMessage">
          <button
            type="button"
            class="composer-tool"
            aria-label="发送图片"
            :disabled="sending || uploadingImage"
            @click="imageInput?.click()"
          >
            <LoaderCircle v-if="uploadingImage" class="spin" :size="19" />
            <ImageIcon v-else :size="19" />
          </button>
          <input
            ref="imageInput"
            class="sr-only"
            type="file"
            accept="image/*"
            @change="onImageSelected"
          />
          <textarea
            v-model="draft"
            rows="1"
            maxlength="2000"
            placeholder="写一条消息…"
            @keydown.enter.exact.prevent="sendMessage"
          />
          <button
            type="button"
            class="composer-tool"
            aria-label="录制语音"
            :disabled="sending"
            @click="startRecording"
          >
            <Mic :size="19" />
          </button>
          <button
            class="composer-send"
            :disabled="sending || !draft.trim()"
            aria-label="发送消息"
          >
            <Send :size="19" />
          </button>
        </form>

        <div v-else class="recording-bar" role="status">
          <span class="recording-dot" aria-hidden="true" />
          <span class="recording-time">{{ recordSeconds }}&quot;</span>
          <span class="recording-hint">录音中，最长 60 秒</span>
          <button type="button" class="recording-cancel" @click="stopRecording(true)">
            取消
          </button>
          <button type="button" class="recording-send" @click="stopRecording(false)">
            <Send :size="15" />发送
          </button>
        </div>
      </section>

      <ReportDialog
        :open="reportOpen"
        target-type="message"
        :target-id="reportMessageId"
        @close="reportOpen = false"
      />

      <Modal
        :open="!!previewImage"
        title="查看图片"
        width="860px"
        @close="previewImage = null"
      >
        <img v-if="previewImage" class="chat-preview-image" :src="previewImage" alt="聊天图片预览" />
      </Modal>
    </div>
  </div>
</template>
