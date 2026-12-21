<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  ArrowLeft,
  Ban,
  Bookmark,
  Check,
  Clock3,
  Flag,
  GraduationCap,
  LogOut,
  MapPin,
  Users,
  LockKeyhole,
  MessageCircle,
  Pencil,
  Send,
  Share2,
  Trash2,
  UserCheck,
  X,
} from "lucide-vue-next";
import { api } from "@/api";
import { auth } from "@/stores/auth";
import { confirmDialog } from "@/stores/confirm";
import { refreshNotifications } from "@/stores/notifications";
import { notify } from "@/stores/toast";
import type { Application, MatePost, MateTeamInfo } from "@/types";
import Avatar from "@/components/Avatar.vue";
import LoadingBlock from "@/components/LoadingBlock.vue";
import Modal from "@/components/Modal.vue";
import ReportDialog from "@/components/ReportDialog.vue";
import ShareDialog from "@/components/ShareDialog.vue";
import { formatDateTime } from "@/utils/date";

const route = useRoute();
const router = useRouter();
const loading = ref(true);
const mate = ref<MatePost | null>(null);
const applications = ref<Application[]>([]);
const team = ref<MateTeamInfo | null>(null);
const applyOpen = ref(false);
const reportOpen = ref(false);
const shareOpen = ref(false);
const applicationMessage = ref("");
const submitting = ref(false);
const processingId = ref<number | null>(null);
const editingNotice = ref(false);
const noticeDraft = ref("");
const savingNotice = ref(false);
const togglingClose = ref(false);
const withdrawing = ref(false);
const leaving = ref(false);
const favoriting = ref(false);
const cancelOpen = ref(false);
const cancelReason = ref("");
const cancelling = ref(false);
const joiningGroup = ref(false);
const leavingGroup = ref(false);

const canManage = computed(
  () =>
    mate.value?.author.id === auth.state.user?.id ||
    auth.state.user?.role === "admin",
);
const canApply = computed(
  () =>
    auth.state.user &&
    mate.value &&
    !mate.value.isOwner &&
    mate.value.status === "published" &&
    !mate.value.isClosed &&
    !mate.value.isCancelled &&
    (!mate.value.myApplicationStatus || mate.value.myApplicationStatus === "left"),
);
const statusText = computed(() => {
  if (!mate.value) return "";
  if (mate.value.isCancelled) return "活动已取消";
  if (mate.value.isEnded) return "活动已结束";
  if (mate.value.isClosed) return "已满员/已截止";
  return "招募中";
});

async function loadTeam(postId: number) {
  try {
    team.value = await api<MateTeamInfo>(`/api/mates/${postId}/team`);
  } catch {
    team.value = null;
  }
}

async function load() {
  loading.value = true;
  team.value = null;
  try {
    const data = await api<{ post: MatePost }>(`/api/mates/${route.params.id}`);
    mate.value = data.post;
    const isAdmin = auth.state.user?.role === "admin";
    const isMember = data.post.isOwner || data.post.myApplicationStatus === "accepted" || isAdmin;
    const tasks: Promise<unknown>[] = [];
    if (data.post.author.id === auth.state.user?.id || isAdmin) {
      tasks.push(
        api<{ items: Application[] }>(`/api/mates/${data.post.id}/applications`).then((res) => {
          applications.value = res.items;
        }),
      );
    }
    if (auth.state.user && isMember) {
      tasks.push(loadTeam(data.post.id));
    }
    if (tasks.length) await Promise.all(tasks);
  } catch (error) {
    notify(error instanceof Error ? error.message : "搭子加载失败", "error");
    router.replace("/mates");
  } finally {
    loading.value = false;
  }
}

function openApply() {
  if (!auth.state.user) {
    router.push({ name: "login", query: { redirect: route.fullPath } });
    return;
  }
  applyOpen.value = true;
}

async function apply() {
  if (!mate.value || !applicationMessage.value.trim()) return;
  submitting.value = true;
  try {
    await api(`/api/mates/${mate.value.id}/apply`, {
      method: "POST",
      body: JSON.stringify({ message: applicationMessage.value }),
    });
    mate.value.myApplicationStatus = "pending";
    mate.value.applicationCount += 1;
    applyOpen.value = false;
    applicationMessage.value = "";
    notify("申请已发送，等待发布者回应");
  } catch (error) {
    notify(error instanceof Error ? error.message : "申请失败", "error");
  } finally {
    submitting.value = false;
  }
}

async function processApplication(application: Application, action: "accept" | "reject") {
  processingId.value = application.id;
  try {
    const data = await api<{ conversationId: number | null }>(
      `/api/mates/applications/${application.id}`,
      {
        method: "PATCH",
        body: JSON.stringify({ action }),
      },
    );
    application.status = action === "accept" ? "accepted" : "rejected";
    application.conversationId = data.conversationId;
    if (action === "accept" && mate.value) {
      mate.value.acceptedCount += 1;
      if (mate.value.acceptedCount >= mate.value.capacity) {
        mate.value.isClosed = true;
      }
      void loadTeam(mate.value.id);
    }
    void refreshNotifications();
    notify(action === "accept" ? "已同意申请，可以开始私聊" : "已拒绝这条申请");
  } catch (error) {
    notify(error instanceof Error ? error.message : "处理失败", "error");
  } finally {
    processingId.value = null;
  }
}

async function toggleClose() {
  if (!mate.value || togglingClose.value) return;
  const nextClosed = !mate.value.closedAt;
  togglingClose.value = true;
  try {
    await api(`/api/mates/${mate.value.id}/close`, {
      method: "POST",
      body: JSON.stringify({ closed: nextClosed }),
    });
    notify(nextClosed ? "已结束招募" : "已重新开放招募");
    await load();
  } catch (error) {
    notify(error instanceof Error ? error.message : "操作失败", "error");
  } finally {
    togglingClose.value = false;
  }
}

function startEditNotice() {
  noticeDraft.value = mate.value?.teamNotice ?? "";
  editingNotice.value = true;
}

async function saveNotice() {
  if (!mate.value || savingNotice.value) return;
  savingNotice.value = true;
  try {
    await api(`/api/mates/${mate.value.id}/notice`, {
      method: "PUT",
      body: JSON.stringify({ teamNotice: noticeDraft.value.trim() || null }),
    });
    mate.value.teamNotice = noticeDraft.value.trim() || null;
    editingNotice.value = false;
    notify("集合公告已更新");
  } catch (error) {
    notify(error instanceof Error ? error.message : "更新失败", "error");
  } finally {
    savingNotice.value = false;
  }
}

async function joinGroupChat() {
  if (!mate.value || joiningGroup.value) return;
  joiningGroup.value = true;
  try {
    const groupChat = await api<{ conversationId: number | null; joined: boolean; memberCount: number }>(
      `/api/mates/${mate.value.id}/group-chat/join`,
      { method: "POST" },
    );
    if (team.value) {
      team.value.groupChat = groupChat;
    } else {
      await loadTeam(mate.value.id);
    }
    void refreshNotifications();
    notify("已加入活动群聊");
  } catch (error) {
    notify(error instanceof Error ? error.message : "加入群聊失败", "error");
  } finally {
    joiningGroup.value = false;
  }
}

async function leaveGroupChat() {
  if (!mate.value || leavingGroup.value) return;
  const ok = await confirmDialog({
    title: "退出活动群聊",
    message: "退出后将不再收到群消息提醒，但不会取消你的活动报名名额，后续仍可随时重新加入。",
    confirmText: "退出群聊",
  });
  if (!ok) return;
  leavingGroup.value = true;
  try {
    await api(`/api/mates/${mate.value.id}/group-chat/leave`, { method: "POST" });
    await loadTeam(mate.value.id);
    void refreshNotifications();
    notify("已退出活动群聊，报名名额不受影响");
  } catch (error) {
    notify(error instanceof Error ? error.message : "退出群聊失败", "error");
  } finally {
    leavingGroup.value = false;
  }
}

async function withdrawMyApplication() {
  if (!mate.value || withdrawing.value) return;
  const ok = await confirmDialog({
    title: "撤回同行申请",
    message: "确定撤回这条同行申请吗？",
    confirmText: "确认撤回",
  });
  if (!ok) return;
  withdrawing.value = true;
  try {
    const sent = await api<{ items: { id: number; post: { id: number }; status: string }[] }>(
      "/api/mates/applications/mine?scope=sent",
    );
    const target = sent.items.find(
      (item) => item.post.id === mate.value?.id && item.status === "pending",
    );
    if (!target) {
      notify("未找到可撤回的待处理申请", "error");
      return;
    }
    await api(`/api/mates/applications/${target.id}`, { method: "DELETE" });
    mate.value.myApplicationStatus = null;
    mate.value.applicationCount = Math.max(0, mate.value.applicationCount - 1);
    notify("已撤回申请");
  } catch (error) {
    notify(error instanceof Error ? error.message : "撤回失败", "error");
  } finally {
    withdrawing.value = false;
  }
}

async function leaveMate() {
  if (!mate.value || leaving.value) return;
  const ok = await confirmDialog({
    title: "退出活动",
    message: "确定退出这个活动吗？退出后将自动释放 1 个招募名额，并退出对应活动群聊。",
    confirmText: "确认退出",
    danger: true,
  });
  if (!ok) return;
  leaving.value = true;
  try {
    await api(`/api/mates/${mate.value.id}/leave`, { method: "POST" });
    notify("已退出活动，名额已释放");
    void refreshNotifications();
    await load();
  } catch (error) {
    notify(error instanceof Error ? error.message : "退出失败", "error");
  } finally {
    leaving.value = false;
  }
}

async function confirmCancelMate() {
  if (!mate.value || cancelling.value) return;
  cancelling.value = true;
  try {
    await api(`/api/mates/${mate.value.id}/cancel`, {
      method: "POST",
      body: JSON.stringify({ reason: cancelReason.value.trim() || null }),
    });
    cancelOpen.value = false;
    cancelReason.value = "";
    notify("活动已取消，并通知已加入和待审核的同学");
    await load();
  } catch (error) {
    notify(error instanceof Error ? error.message : "取消失败", "error");
  } finally {
    cancelling.value = false;
  }
}

async function toggleFavorite() {
  if (!mate.value) return;
  if (!auth.state.user) {
    router.push({ name: "login", query: { redirect: route.fullPath } });
    return;
  }
  if (favoriting.value) return;
  favoriting.value = true;
  try {
    const res = await api<{ active: boolean; count: number }>(
      `/api/mates/${mate.value.id}/favorite`,
      { method: "POST" },
    );
    mate.value.favorited = res.active;
    mate.value.favoriteCount = res.count;
    notify(res.active ? "已加入我的收藏" : "已取消收藏");
  } catch (error) {
    notify(error instanceof Error ? error.message : "操作失败", "error");
  } finally {
    favoriting.value = false;
  }
}

async function removeMate() {
  if (!mate.value) return;
  const ok = await confirmDialog({
    title: "删除搭子邀请",
    message: "删除后无法恢复，确定删除这个搭子邀请吗？",
    confirmText: "确认删除",
    danger: true,
  });
  if (!ok) return;
  try {
    await api(`/api/mates/${mate.value.id}`, { method: "DELETE" });
    notify("搭子邀请已删除");
    router.push("/mates");
  } catch (error) {
    notify(error instanceof Error ? error.message : "删除失败", "error");
  }
}

function openReport() {
  if (!auth.state.user) {
    router.push({ name: "login", query: { redirect: route.fullPath } });
    return;
  }
  reportOpen.value = true;
}

watch(() => route.params.id, load);
onMounted(load);
</script>

<template>
  <div class="mate-detail-page page-shell">
    <LoadingBlock v-if="loading" variant="detail" text="正在加载搭子邀请…" />
    <template v-else-if="mate">
      <button class="back-link ui-inline" @click="router.back()"><ArrowLeft :size="17" /> 返回搭子广场</button>

      <div class="mate-detail-layout">
        <article class="mate-detail-main ui-panel">
          <header>
            <div class="tag-row ui-wrap">
              <span v-for="tag in mate.tags" :key="tag" class="tag ui-inline">{{ tag }}</span>
              <span v-if="mate.status === 'published'" class="status-pill ui-inline" :class="mate.isClosed ? 'closed-pill' : 'open-pill'">
                {{ statusText }}
              </span>
              <span v-if="mate.status === 'removed'" class="status-pill removed ui-inline">已下架</span>
            </div>
            <h1>{{ mate.title }}</h1>
            <div class="ui-between" style="flex-wrap: wrap; gap: 12px">
              <RouterLink :to="`/users/${mate.author.id}`" class="mate-author-line author-link ui-row">
                <Avatar :user="mate.author" :size="42" />
                <div>
                  <strong>{{ mate.author.nickname }}</strong>
                  <span>@{{ mate.author.username }} · 发布于 {{ formatDateTime(mate.createdAt) }}</span>
                </div>
              </RouterLink>
              <div class="ui-row" style="gap: 8px">
                <button
                  type="button"
                  class="button secondary button-small ui-inline"
                  @click="shareOpen = true"
                >
                  <Share2 :size="15" /> 分享
                </button>
                <button
                  type="button"
                  class="button secondary button-small ui-inline"
                  :class="{ active: mate.favorited }"
                  :disabled="favoriting"
                  @click="toggleFavorite"
                >
                  <Bookmark :size="15" />
                  {{ mate.favorited ? "已收藏" : "收藏" }} ({{ mate.favoriteCount }})
                </button>
              </div>
            </div>
          </header>

          <section v-if="mate.isCancelled" class="mate-cancelled-banner" role="alert">
            <strong>该搭子活动已被发起人取消</strong>
            <p v-if="mate.cancelReason">取消说明：{{ mate.cancelReason }}</p>
            <p v-else>发起人未填写具体原因，可关注发起人其他招募或私信联系。</p>
          </section>

          <dl class="mate-facts" aria-label="同行资料">
            <div>
              <dt><GraduationCap :size="17" />地点类型</dt>
              <dd>{{ mate.campus || "未限定" }}</dd>
            </div>
            <div>
              <dt><Clock3 :size="17" />活动时间</dt>
              <dd>
                <template v-if="mate.eventStartAt">
                  {{ formatDateTime(mate.eventStartAt) }}
                  <template v-if="mate.eventEndAt"> — {{ formatDateTime(mate.eventEndAt) }}</template>
                  <small style="display: block">{{ mate.isLongTerm ? `长期 · ${mate.duration}` : mate.duration }}</small>
                </template>
                <template v-else>{{ mate.isLongTerm ? `长期 · ${mate.duration}` : mate.duration }}</template>
              </dd>
            </div>
            <div>
              <dt><MapPin :size="17" />见面地点</dt>
              <dd>{{ mate.location || "线上 / 待商议" }}</dd>
            </div>
            <div>
              <dt><Users :size="17" />招募进度</dt>
              <dd>
                已通过 {{ mate.acceptedCount }} / {{ mate.capacity }} 人
                <progress aria-label="已通过人数" :value="mate.acceptedCount" :max="mate.capacity" />
                <small>共 {{ mate.applicationCount }} 人申请</small>
              </dd>
            </div>
          </dl>
          <p v-if="mate.deadline" class="mate-deadline">
            报名截止 <time :datetime="mate.deadline">{{ formatDateTime(mate.deadline) }}</time>
          </p>

          <img v-if="mate.imageUrl" class="mate-detail-cover" :src="mate.imageUrl" :alt="mate.title" />

          <div class="mate-detail-copy">
            <span class="eyebrow ui-inline">邀请详情</span>
            <p>{{ mate.details }}</p>
          </div>

          <section v-if="mate.notes" class="mate-notes">
            <strong>补充备注</strong>
            <p>{{ mate.notes }}</p>
          </section>

          <section
            v-if="mate.isOwner || mate.myApplicationStatus === 'accepted'"
            class="team-notice-card"
          >
            <div class="team-notice-head ui-wrap">
              <strong>成团小队与集合公告（仅已通过成员可见）</strong>
              <div class="ui-row" style="gap: 8px">
                <template v-if="team">
                  <button
                    v-if="!team.groupChat.joined"
                    type="button"
                    class="button button-small ui-inline"
                    :disabled="joiningGroup"
                    @click="joinGroupChat"
                  >
                    <Users :size="14" /> {{ joiningGroup ? "加入中…" : "加入活动群聊" }}
                  </button>
                  <template v-else>
                    <RouterLink
                      v-if="team.groupChat.conversationId"
                      class="button button-small ui-inline"
                      :to="`/messages?c=${team.groupChat.conversationId}`"
                    >
                      <MessageCircle :size="14" /> 进入群聊 ({{ team.groupChat.memberCount }})
                    </RouterLink>
                    <button
                      type="button"
                      class="button secondary button-small ui-inline"
                      :disabled="leavingGroup"
                      @click="leaveGroupChat"
                    >
                      退出群聊
                    </button>
                  </template>
                </template>
                <button
                  v-if="mate.isOwner && !editingNotice"
                  type="button"
                  class="button secondary button-small"
                  @click="startEditNotice"
                >
                  {{ mate.teamNotice ? "编辑公告" : "发布集合公告" }}
                </button>
              </div>
            </div>
            <div v-if="team?.members.length" class="team-members-row">
              <span class="team-members-label">已成团成员（{{ team.members.length }}）</span>
              <div class="team-members-list">
                <RouterLink
                  v-for="member in team.members"
                  :key="member.id"
                  :to="`/users/${member.id}`"
                  class="team-member-chip"
                >
                  <Avatar :user="member" :size="26" />
                  <span>{{ member.nickname }}</span>
                  <em v-if="member.id === mate.author.id">发起人</em>
                </RouterLink>
              </div>
              <small v-if="!team.groupChat.joined" class="muted">
                活动群聊遵循自主加入原则，需要交流集合细节时可点击上方「加入活动群聊」。
              </small>
            </div>
            <div v-if="editingNotice" class="team-notice-editor">
              <textarea
                v-model="noticeDraft"
                rows="3"
                maxlength="500"
                placeholder="填写集合时间、具体碰头位置、临时变动通知…"
              />
              <div class="ui-wrap" style="gap: 8px">
                <button type="button" class="button button-small" :disabled="savingNotice" @click="saveNotice">
                  {{ savingNotice ? "保存中…" : "保存公告" }}
                </button>
                <button type="button" class="button secondary button-small" @click="editingNotice = false">取消</button>
              </div>
            </div>
            <p v-else-if="mate.teamNotice">{{ mate.teamNotice }}</p>
            <p v-else class="muted">发起人暂未发布集合公告。</p>
          </section>

          <section class="contact-card">
            <div>
              <LockKeyhole :size="18" />
              <strong>联系方式</strong>
            </div>
            <p v-if="mate.contact">{{ mate.contact }}</p>
            <p v-else>{{ mate.contactHint }}</p>
          </section>
        </article>

        <aside class="mate-apply-panel ui-panel">
          <span class="eyebrow ui-inline">想一起吗？</span>
          <h2>{{ mate.isOwner ? "管理你的搭子邀请" : "发出同行申请" }}</h2>

          <template v-if="mate.isOwner || auth.state.user?.role === 'admin'">
            <p>只有你同意后，申请人才会进入私聊并看到联系方式与集合公告。</p>
            <button
              v-if="mate.isOwner && !mate.isCancelled && !mate.isEnded"
              type="button"
              class="button full-button ui-inline"
              :class="mate.closedAt ? '' : 'secondary'"
              :disabled="togglingClose"
              @click="toggleClose"
            >
              {{ mate.closedAt ? "重新开放招募" : "已找到搭子 / 结束招募" }}
            </button>
            <button
              v-if="mate.isOwner && !mate.isCancelled && !mate.isEnded"
              type="button"
              class="button secondary full-button ui-inline"
              @click="cancelOpen = true"
            >
              <Ban :size="16" /> 取消活动
            </button>
            <RouterLink class="button secondary full-button ui-inline" :to="`/mates/${mate.id}/edit`">
              <Pencil :size="16" /> 编辑邀请
            </RouterLink>
            <button class="button secondary full-button danger-text ui-inline" @click="removeMate">
              <Trash2 :size="16" /> 删除邀请
            </button>
          </template>
          <template v-else-if="mate.isCancelled">
            <span class="status-callout ui-row"><Ban :size="20" /> 活动已取消</span>
            <p>{{ mate.cancelReason ? `取消原因：${mate.cancelReason}` : "发起人已取消这次活动，已发送站内通知。" }}</p>
          </template>
          <template v-else-if="mate.myApplicationStatus === 'accepted'">
            <span class="status-callout success ui-row"><UserCheck :size="20" /> 申请已通过</span>
            <p>你们已经可以私聊，也可以查看上方联系方式与集合公告。</p>
            <RouterLink
              v-if="applications.length === 0"
              class="button full-button ui-inline"
              :to="mate.myConversationId ? `/messages?c=${mate.myConversationId}` : '/messages'"
            >
              <MessageCircle :size="17" /> 私信发起人
            </RouterLink>
            <template v-if="team">
              <button
                v-if="!team.groupChat.joined"
                type="button"
                class="button secondary full-button ui-inline"
                :disabled="joiningGroup"
                @click="joinGroupChat"
              >
                <Users :size="16" /> {{ joiningGroup ? "加入中…" : "加入活动群聊（可选）" }}
              </button>
              <RouterLink
                v-else-if="team.groupChat.conversationId"
                class="button secondary full-button ui-inline"
                :to="`/messages?c=${team.groupChat.conversationId}`"
              >
                <Users :size="16" /> 进入活动群聊 ({{ team.groupChat.memberCount }})
              </RouterLink>
            </template>
            <button
              v-if="!mate.isEnded"
              type="button"
              class="button secondary full-button ui-inline"
              :disabled="leaving"
              @click="leaveMate"
            >
              <LogOut :size="16" /> {{ leaving ? "退出中…" : "退出活动（释放名额）" }}
            </button>
          </template>
          <template v-else-if="mate.myApplicationStatus === 'pending'">
            <span class="status-callout pending ui-row"><Clock3 :size="20" /> 等待发布者回应</span>
            <p>申请已经送达。对方同意后，你的私信页面会自动出现新会话。</p>
            <button
              type="button"
              class="button secondary full-button ui-inline"
              :disabled="withdrawing"
              @click="withdrawMyApplication"
            >
              {{ withdrawing ? "撤回中…" : "撤回申请" }}
            </button>
          </template>
          <template v-else-if="mate.myApplicationStatus === 'rejected'">
            <span class="status-callout ui-row"><X :size="20" /> 这次未能同行</span>
            <p>发布者没有接受这次申请，可以继续看看其他邀请。</p>
          </template>
          <template v-else-if="mate.isClosed || mate.status !== 'published'">
            <span class="status-callout ui-row"><Clock3 :size="20" /> {{ mate.isEnded ? "活动已结束" : "招募已满或已截止" }}</span>
            <p>这个搭子邀请已经停止接收新申请，去看看其他招募吧。</p>
          </template>
          <template v-else>
            <p>
              {{ mate.myApplicationStatus === "left" ? "你此前已退出该活动，如时间重新合适可再次申请同行。" : "用一小段话介绍自己，并说明为什么适合这次活动。发布者会收到你的申请。" }}
            </p>
            <div class="mate-apply-action">
              <button class="button full-button warm-button ui-inline" @click="openApply">
                <Send :size="17" /> {{ canApply ? (mate.myApplicationStatus === "left" ? "重新申请同行" : "申请同行") : "登录后申请" }}
              </button>
            </div>
          </template>
          <button class="text-button report-link ui-inline" @click="openReport">
            <Flag :size="14" /> 举报这个邀请
          </button>
        </aside>
      </div>

      <section v-if="canManage" class="applications-section">
        <div class="section-heading small-heading ui-heading-row">
          <div>
            <span class="eyebrow ui-inline">待处理</span>
            <h2>收到的申请</h2>
          </div>
          <span class="muted">{{ applications.filter((item) => item.status === "pending").length }} 条待回应</span>
        </div>
        <div v-if="applications.length" class="application-list">
          <article v-for="application in applications" :key="application.id" class="application-card ui-panel">
            <div class="application-head ui-row">
              <Avatar :user="application.applicant" :size="42" />
              <div>
                <strong>{{ application.applicant.nickname }}</strong>
                <span>@{{ application.applicant.username }}</span>
              </div>
              <span class="status-pill ui-inline" :class="application.status">
                {{
                  application.status === "pending"
                    ? "待处理"
                    : application.status === "accepted"
                      ? "已同意"
                      : application.status === "left"
                        ? "已退出"
                        : "已拒绝"
                }}
              </span>
            </div>
            <p>{{ application.message }}</p>
            <div class="application-actions ui-wrap">
              <RouterLink
                v-if="application.conversationId"
                class="button button-small ui-inline"
                :to="`/messages?c=${application.conversationId}`"
              >
                <MessageCircle :size="15" /> 进入私聊
              </RouterLink>
              <template v-if="application.status === 'pending'">
                <button
                  class="button button-small ui-inline"
                  :disabled="processingId === application.id"
                  @click="processApplication(application, 'accept')"
                >
                  <Check :size="15" /> 同意
                </button>
                <button
                  class="button secondary button-small ui-inline"
                  :disabled="processingId === application.id"
                  @click="processApplication(application, 'reject')"
                >
                  拒绝
                </button>
              </template>
            </div>
          </article>
        </div>
        <p v-else class="empty-inline">还没有收到申请，分享出去让更多人看到吧。</p>
      </section>

      <Modal :open="applyOpen" title="申请一起同行" @close="applyOpen = false">
        <form class="stack-form ui-stack" @submit.prevent="apply">
          <label>
            <span>给发布者的话</span>
            <textarea
              v-model="applicationMessage"
              rows="5"
              maxlength="500"
              required
              placeholder="简单介绍自己，说说你为什么想参加、时间是否合适…"
            />
          </label>
          <p class="form-note">你的申请会直接发送给发布者。对方同意后，才会建立私聊会话。</p>
          <button class="button warm-button ui-inline" :disabled="submitting || !applicationMessage.trim()">
            {{ submitting ? "正在发送…" : "发送申请" }}
          </button>
        </form>
      </Modal>

      <Modal :open="cancelOpen" title="取消这次搭子活动" @close="cancelOpen = false">
        <form class="stack-form ui-stack" @submit.prevent="confirmCancelMate">
          <label>
            <span>取消原因 <small>选填，将同步通知已通过和待审核的同学</small></span>
            <textarea
              v-model="cancelReason"
              rows="4"
              maxlength="200"
              placeholder="例如：天气原因改期、临时有事无法前往…"
            />
          </label>
          <div class="ui-row" style="gap: 10px; justify-content: flex-end">
            <button type="button" class="button secondary" @click="cancelOpen = false">再想想</button>
            <button class="button warm-button" :disabled="cancelling">
              {{ cancelling ? "正在取消…" : "确认取消活动" }}
            </button>
          </div>
        </form>
      </Modal>

      <ShareDialog
        :open="shareOpen"
        :title="mate.title"
        :target-path="`/mates/${mate.id}`"
        :share-text="`【找搭子】${mate.title}${mate.location ? ' · ' + mate.location : ''}（${mate.duration}）`"
        @close="shareOpen = false"
      />

      <ReportDialog
        :open="reportOpen"
        target-type="mate"
        :target-id="mate.id"
        @close="reportOpen = false"
      />
    </template>
  </div>
</template>

<style scoped>
.mate-cancelled-banner {
  margin: 18px 0 6px;
  padding: 14px 18px;
  border-radius: var(--radius-small);
  background: #fef2f2;
  border: 1px solid #fecaca;
  color: #991b1b;
}

.mate-cancelled-banner strong {
  display: block;
  font-size: 14px;
}

.mate-cancelled-banner p {
  margin: 4px 0 0;
  font-size: 13px;
}

.team-members-row {
  display: grid;
  gap: 8px;
  margin-bottom: 12px;
  padding-bottom: 12px;
  border-bottom: 1px dashed rgba(107, 50, 119, 0.2);
}

.team-members-label {
  font-size: 12px;
  font-weight: 600;
  color: var(--primary-dark);
}

.team-members-list {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.team-member-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 3px 10px 3px 3px;
  border-radius: 999px;
  background: #ffffff;
  border: 1px solid rgba(107, 50, 119, 0.16);
  color: var(--ink);
  font-size: 12px;
  font-weight: 500;
}

.team-member-chip:hover {
  border-color: var(--primary);
  color: var(--primary);
}

.team-member-chip em {
  font-style: normal;
  font-size: 10px;
  padding: 1px 6px;
  border-radius: 999px;
  background: var(--primary-soft);
  color: var(--primary-dark);
}
</style>

