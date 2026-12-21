<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  ArrowLeft,
  Bookmark,
  Flag,
  Heart,
  MessageCircle,
  Pencil,
  Send,
  Share2,
  Trash2,
} from "lucide-vue-next";
import { api } from "@/api";
import { auth } from "@/stores/auth";
import { confirmDialog } from "@/stores/confirm";
import { notify } from "@/stores/toast";
import type { Comment, ExchangePost } from "@/types";
import Avatar from "@/components/Avatar.vue";
import LoadingBlock from "@/components/LoadingBlock.vue";
import ReportDialog from "@/components/ReportDialog.vue";
import ShareDialog from "@/components/ShareDialog.vue";
import { formatDateTime } from "@/utils/date";

const route = useRoute();
const router = useRouter();
const loading = ref(true);
const post = ref<ExchangePost | null>(null);
const comments = ref<Comment[]>([]);
const commentText = ref("");
const reportOpen = ref(false);
const shareOpen = ref(false);
const sendingComment = ref(false);

const replying = ref<number | null>(null);
const replyText = ref("");
const liking = ref(new Set<number>());

// Comments arrive in ID order. Keep replies in chronological order under the first visible ancestor.
const threads = computed(() => {
  const roots = new Map<number, Comment[]>();
  const byId = new Map<number, Comment>();
  const result: Comment[][] = [];
  for (const comment of comments.value) {
    const thread = roots.get(comment.parentId ?? 0) ?? [];
    if (!thread.length) result.push(thread);
    thread.push(comment);
    roots.set(comment.id, thread);
    byId.set(comment.id, comment);
  }
  return result.flatMap(group => group.map(comment => ({
    comment, parent: byId.get(comment.parentId ?? 0),
  })));
});

async function reply(id: number) {
  if (!requireLogin()) return;
  if (replying.value !== id && replyText.value.trim()) {
    const ok = await confirmDialog({
      title: "切换回复对象",
      message: "放弃当前正在编辑的回复内容吗？",
      confirmText: "放弃并切换",
    });
    if (!ok) return;
  }
  replying.value = replying.value === id ? null : id;
  replyText.value = "";
  await nextTick();
  document.getElementById("reply-input")?.focus();
}

async function likeComment(comment: Comment) {
  if (!requireLogin() || liking.value.has(comment.id)) return;
  liking.value.add(comment.id);
  try {
    const data = await api<{ active: boolean; count: number }>(
      `/api/exchange/comments/${comment.id}/like`, { method: "POST" },
    );
    comment.liked = data.active;
    comment.likeCount = data.count;
  } catch (error) {
    notify(error instanceof Error ? error.message : "点赞失败", "error");
  } finally {
    liking.value.delete(comment.id);
  }
}

const canManage = computed(
  () =>
    post.value?.author.id === auth.state.user?.id ||
    auth.state.user?.role === "admin",
);

async function load() {
  replying.value = null;
  replyText.value = commentText.value = "";
  loading.value = true;
  try {
    const data = await api<{ post: ExchangePost; comments: Comment[] }>(
      `/api/exchange/posts/${route.params.id}`,
    );
    post.value = data.post;
    comments.value = data.comments;
  } catch (error) {
    notify(error instanceof Error ? error.message : "帖子加载失败", "error");
    router.replace("/exchange");
  } finally {
    loading.value = false;
    await nextTick();
    if (route.hash) document.getElementById(route.hash.slice(1))?.scrollIntoView({ block: "center" });
  }
}

function requireLogin() {
  if (auth.state.user) return true;
  router.push({ name: "login", query: { redirect: route.fullPath } });
  return false;
}

async function toggleLike() {
  if (!requireLogin() || !post.value) return;
  try {
    const data = await api<{ active: boolean; count: number }>(
      `/api/exchange/posts/${post.value.id}/like`,
      { method: "POST" },
    );
    post.value.liked = data.active;
    post.value.likeCount = data.count;
  } catch (error) {
    notify(error instanceof Error ? error.message : "操作失败", "error");
  }
}

async function toggleFavorite() {
  if (!requireLogin() || !post.value) return;
  try {
    const data = await api<{ active: boolean; count: number }>(
      `/api/exchange/posts/${post.value.id}/favorite`,
      { method: "POST" },
    );
    post.value.favorited = data.active;
    post.value.favoriteCount = data.count;
    notify(data.active ? "已收藏这篇分享" : "已取消收藏", "info");
  } catch (error) {
    notify(error instanceof Error ? error.message : "操作失败", "error");
  }
}

async function addComment(parentId: number | null = null) {
  const content = (parentId ? replyText : commentText).value.trim();
  if (!requireLogin() || !post.value || sendingComment.value || !content) return;
  sendingComment.value = true;
  try {
    const data = await api<{ comment: Comment }>(
      `/api/exchange/posts/${post.value.id}/comments`,
      {
        method: "POST",
        body: JSON.stringify({ content, parentId }),
      },
    );
    comments.value.push(data.comment);
    post.value.commentCount += 1;
    if (parentId) {
      replying.value = null;
      replyText.value = "";
    } else commentText.value = "";
    notify(parentId ? "回复已发布" : "评论已发布");
    await nextTick();
    document.getElementById(`comment-${data.comment.id}`)?.scrollIntoView({ block: "nearest" });
  } catch (error) {
    notify(error instanceof Error ? error.message : "评论失败", "error");
  } finally {
    sendingComment.value = false;
  }
}

async function removeComment(comment: Comment) {
  const ok = await confirmDialog({
    title: "删除评论",
    message: "确定删除这条评论吗？",
    confirmText: "确认删除",
    danger: true,
  });
  if (!ok) return;
  try {
    await api(`/api/exchange/comments/${comment.id}`, { method: "DELETE" });
    comments.value = comments.value.filter((item) => item.id !== comment.id);
    if (replying.value === comment.id) { replying.value = null; replyText.value = ""; }
    if (post.value) post.value.commentCount -= 1;
    notify("评论已删除");
  } catch (error) {
    notify(error instanceof Error ? error.message : "删除失败", "error");
  }
}

async function removePost() {
  if (!post.value) return;
  const ok = await confirmDialog({
    title: "删除分享",
    message: "删除后无法恢复，确定删除这篇内容吗？",
    confirmText: "确认删除",
    danger: true,
  });
  if (!ok) return;
  try {
    await api(`/api/exchange/posts/${post.value.id}`, { method: "DELETE" });
    notify("内容已删除");
    router.push("/exchange");
  } catch (error) {
    notify(error instanceof Error ? error.message : "删除失败", "error");
  }
}

function sharePost() {
  shareOpen.value = true;
}

function openReport() {
  if (!requireLogin()) return;
  reportOpen.value = true;
}

watch(() => route.params.id, load);
watch(() => route.hash, (hash) => {
  if (/^#comment-\d+$/.test(hash) && !document.getElementById(hash.slice(1))) void load();
});
onMounted(load);
</script>

<template>
  <div class="detail-page page-shell">
    <LoadingBlock v-if="loading" variant="detail" text="正在加载分享内容…" />
    <template v-else-if="post">
      <button class="back-link ui-inline" @click="router.back()"><ArrowLeft :size="17" /> 返回</button>
      <article class="exchange-article ui-panel">
        <header class="article-header">
          <div class="article-meta ui-row">
            <span class="eyebrow ui-inline"><span v-for="tag in post.tags" :key="tag" class="tag">{{ tag }}</span></span>
            <span>{{ formatDateTime(post.createdAt) }}</span>
            <span v-if="post.status === 'removed'" class="status-pill removed ui-inline">已下架</span>
          </div>
          <h1>{{ post.title }}</h1>
          <RouterLink :to="`/users/${post.author.id}`" class="article-author author-link ui-row">
            <Avatar :user="post.author" :size="44" />
            <div>
              <strong>{{ post.author.nickname }}</strong>
              <small>@{{ post.author.username }}</small>
            </div>
          </RouterLink>
        </header>

        <img v-if="post.imageUrl" class="article-cover" :src="post.imageUrl" :alt="post.title" />
        <div class="article-content">{{ post.content }}</div>

        <footer class="article-actions ui-row">
          <button :class="{ active: post.liked }" @click="toggleLike">
            <Heart :size="19" :fill="post.liked ? 'currentColor' : 'none'" />
            {{ post.likeCount }} 喜欢
          </button>
          <button :class="{ active: post.favorited }" @click="toggleFavorite">
            <Bookmark :size="19" :fill="post.favorited ? 'currentColor' : 'none'" />
            {{ post.favorited ? "已收藏" : "收藏" }}
          </button>
          <button @click="sharePost"><Share2 :size="19" /> 分享</button>
          <button class="action-report" @click="openReport"><Flag :size="18" /> 举报</button>
        </footer>
      </article>

      <aside v-if="canManage" class="owner-actions ui-row">
        <span>作者管理</span>
        <RouterLink class="button secondary button-small ui-inline" :to="`/exchange/${post.id}/edit`">
          <Pencil :size="15" /> 编辑
        </RouterLink>
        <button class="button secondary danger-text button-small ui-inline" @click="removePost">
          <Trash2 :size="15" /> 删除
        </button>
      </aside>

      <section class="comments-section">
        <div class="section-heading small-heading ui-heading-row">
          <div>
            <span class="eyebrow ui-inline">交流区</span>
            <h2><MessageCircle :size="20" /> {{ comments.length }} 条评论</h2>
          </div>
        </div>
        <form v-if="auth.state.user" class="comment-composer ui-panel" @submit.prevent="addComment()">
          <Avatar :user="auth.state.user" :size="36" />
          <textarea
            v-model="commentText"
            rows="2"
            maxlength="500"
            placeholder="留下你的回应…"
          />
          <button class="button button-small ui-inline" :disabled="sendingComment || !commentText.trim()">
            <Send :size="15" /> 发送
          </button>
        </form>
        <RouterLink v-else class="login-inline" :to="{ name: 'login', query: { redirect: route.fullPath } }">
          登录后参与评论
        </RouterLink>

        <div v-if="comments.length" class="comment-list">
          <article v-for="{ comment, parent } in threads" :key="comment.id" :id="`comment-${comment.id}`"
            class="comment-item" :class="{ nested: parent }">
            <Avatar :user="comment.author" :size="36" />
            <div>
              <div class="comment-head ui-row">
                <RouterLink :to="`/users/${comment.author.id}`"><strong>{{ comment.author.nickname }}</strong></RouterLink>
                <span>{{ formatDateTime(comment.createdAt) }}</span>
                <button
                  v-if="comment.author.id === auth.state.user?.id || auth.state.user?.role === 'admin'"
                  class="text-danger"
                  @click="removeComment(comment)"
                >
                  删除
                </button>
              </div>
              <p><span v-if="parent" class="recipient">回复 @{{ parent.author.nickname }}　</span>{{ comment.content }}</p>
              <div class="comment-tools ui-row">
                <button :aria-pressed="comment.liked" :aria-label="comment.liked ? '取消评论点赞' : '点赞评论'"
                  :disabled="liking.has(comment.id)" @click="likeComment(comment)">
                  <Heart :size="15" :fill="comment.liked ? 'currentColor' : 'none'" /> {{ comment.likeCount || "赞" }}
                </button>
                <button :disabled="sendingComment" @click="reply(comment.id)">
                  {{ replying === comment.id ? "取消回复" : "回复" }}
                </button>
              </div>
              <form v-if="replying === comment.id" class="inline-reply" @submit.prevent="addComment(comment.id)">
                <textarea id="reply-input" v-model="replyText" rows="2" maxlength="500" :disabled="sendingComment"
                  :placeholder="`回复 @${comment.author.nickname}`" aria-label="回复内容" />
                <button class="button button-small" :disabled="sendingComment || !replyText.trim()">发送回复</button>
              </form>
            </div>
          </article>
        </div>
        <p v-else class="empty-inline">还没有评论，来留下第一句回应吧。</p>
      </section>

      <ShareDialog
        :open="shareOpen"
        :title="post.title"
        :target-path="`/exchange/${post.id}`"
        :share-text="`【同好交流】${post.title}`"
        @close="shareOpen = false"
      />

      <ReportDialog
        :open="reportOpen"
        target-type="post"
        :target-id="post.id"
        @close="reportOpen = false"
      />
    </template>
  </div>
</template>


<style scoped>
.comment-item { scroll-margin-top: 96px; }
.comment-item:target { background: var(--primary-pale); }
.comment-item.nested { margin-left: clamp(16px,5vw,48px); padding-block: 12px; }
.comment-item > div { min-width: 0; overflow-wrap: anywhere; }
.comment-head { flex-wrap: wrap; }
.comment-item p { white-space: pre-wrap; line-height: 1.7; font-size: 14px; }
.comment-tools { gap: 16px; margin-top: 4px; }
.comment-tools button { display: inline-flex; gap: 5px; align-items: center; background: none; border: 0; padding: 8px 0; font-size: 13px; color: var(--muted); cursor: pointer; }
.comment-tools button:is(:hover,[aria-pressed=true]), .recipient { color: var(--primary); }
.inline-reply { display: grid; gap: 8px; margin-top: 6px; }
.inline-reply textarea { min-width: 0; width: 100%; resize: vertical; }
.inline-reply button { justify-self: end; }
</style>
