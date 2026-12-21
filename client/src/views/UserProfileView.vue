<script setup lang="ts">
import { onMounted, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { ArrowLeft } from "lucide-vue-next";
import { auth } from "@/stores/auth";
import { refreshNotifications, loadNotifications } from "@/stores/notifications";
import { api } from "@/api";
import { confirmDialog } from "@/stores/confirm";
import { notify } from "@/stores/toast";
import type { PublicProfile } from "@/types";
import Avatar from "@/components/Avatar.vue";
import LoadingBlock from "@/components/LoadingBlock.vue";
import EmptyState from "@/components/EmptyState.vue";
import PostCard from "@/components/PostCard.vue";
import MateCard from "@/components/MateCard.vue";
import { formatDateTime } from "@/utils/date";

const route = useRoute();
const router = useRouter();
const loading = ref(true);
const profile = ref<PublicProfile | null>(null);
const busy = ref(false);
async function restrict(kind: "block" | "mute") {
  if (!profile.value || busy.value) return;
  const message = kind === "block"
    ? "拉黑后，双方将无法查看彼此的主页、帖子和会话，也无法申请对方的搭子。可在个人中心解除。"
    : "屏蔽后，列表和评论区将隐藏对方的内容，私信不受影响。可在个人中心解除。";
  const ok = await confirmDialog({
    title: kind === "block" ? "拉黑该用户" : "屏蔽该用户",
    message,
    confirmText: kind === "block" ? "确认拉黑" : "确认屏蔽",
    danger: kind === "block",
  });
  if (!ok) return;
  busy.value = true;
  try {
    await api(`/api/me/restrictions/${profile.value.user.id}`, {
      method: "PUT", body: JSON.stringify({ kind }),
    });
    notify(kind === "block" ? "已拉黑" : "已屏蔽");
    void refreshNotifications();
    void loadNotifications();
    await router.replace("/");
  } catch (error) {
    notify(error instanceof Error ? error.message : "操作失败", "error");
  } finally {
    busy.value = false;
  }
}
const activeTab = ref<"posts" | "mates">("posts");

async function load() {
  loading.value = true;
  try {
    profile.value = await api<PublicProfile>(`/api/users/${route.params.id}/profile`);
    if (profile.value.posts.length === 0 && profile.value.mates.length > 0) {
      activeTab.value = "mates";
    }
  } catch (error) {
    notify(error instanceof Error ? error.message : "无法读取该同学的主页", "error");
    router.replace("/");
  } finally {
    loading.value = false;
  }
}

watch(() => route.params.id, load);
onMounted(load);
</script>

<template>
  <div class="profile-page page-shell">
    <button class="back-link ui-inline" @click="router.back()">
      <ArrowLeft :size="17" /> 返回
    </button>

    <LoadingBlock v-if="loading" variant="grid" />
    <template v-else-if="profile">
      <section class="profile-hero ui-between">
        <div class="profile-identity ui-row">
          <Avatar :user="profile.user" :size="82" />
          <div>
            <span class="eyebrow ui-inline">校园同好名片</span>
            <h1>{{ profile.user.nickname }}</h1>
            <p>@{{ profile.user.username }} · {{ profile.bio || "这位同学很神秘，还没有写简介" }}</p>
            <small class="muted">加入于 {{ formatDateTime(profile.createdAt) }}</small>
            <div v-if="auth.state.user && auth.state.user.id !== profile.user.id" class="ui-wrap restriction-actions">
              <button class="button secondary button-small" :disabled="busy" @click="restrict('mute')">屏蔽内容</button>
              <button class="button secondary button-small danger-text" :disabled="busy" @click="restrict('block')">拉黑</button>
            </div>
          </div>
        </div>
        <div class="public-profile-stats ui-row">
          <div>
            <strong>{{ profile.exchangeCount }}</strong>
            <span>篇分享</span>
          </div>
          <div>
            <strong>{{ profile.mateCount }}</strong>
            <span>个搭子</span>
          </div>
        </div>
      </section>

      <div class="xhs-feed-toolbar">
        <div class="xhs-channel-tabs" role="tablist" aria-label="Ta 的内容">
          <button
            type="button"
            role="tab"
            :aria-selected="activeTab === 'posts'"
            :class="{ active: activeTab === 'posts' }"
            @click="activeTab = 'posts'"
          >
            发布的分享 ({{ profile.posts.length }})
          </button>
          <button
            type="button"
            role="tab"
            :aria-selected="activeTab === 'mates'"
            :class="{ active: activeTab === 'mates' }"
            @click="activeTab = 'mates'"
          >
            发起的搭子 ({{ profile.mates.length }})
          </button>
        </div>
      </div>

      <template v-if="activeTab === 'posts'">
        <div v-if="profile.posts.length" class="post-grid">
          <PostCard v-for="post in profile.posts" :key="post.id" :post="post" />
        </div>
        <EmptyState v-else title="暂无公开分享" text="这位同学还没有发布过同好交流。" />
      </template>

      <template v-else>
        <div v-if="profile.mates.length" class="mate-grid">
          <MateCard v-for="mate in profile.mates" :key="mate.id" :mate="mate" />
        </div>
        <EmptyState v-else title="暂无公开搭子" text="这位同学还没有发起过搭子招募。" />
      </template>
    </template>
  </div>
</template>

<style scoped>
.restriction-actions { gap: 8px; margin-top: 12px; }
</style>
