<script setup lang="ts">
import SocialSettings from "@/components/SocialSettings.vue";
import { computed, onMounted, reactive, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  ArrowLeft,
  ArrowRight,
  Bookmark,
  CalendarDays,
  ChevronRight,
  FileText,
  MessageCircle,
  Save,
  Settings,
  Users,
} from "lucide-vue-next";
import { api } from "@/api";
import { auth } from "@/stores/auth";
import { confirmDialog } from "@/stores/confirm";
import { refreshNotifications } from "@/stores/notifications";
import { notify } from "@/stores/toast";
import type { ExchangePost, FavoritesPayload, MatePost, Paginated } from "@/types";
import Avatar from "@/components/Avatar.vue";
import ImageUpload from "@/components/ImageUpload.vue";
import LoadingBlock from "@/components/LoadingBlock.vue";
import EmptyState from "@/components/EmptyState.vue";
import PostCard from "@/components/PostCard.vue";
import MateCard from "@/components/MateCard.vue";

type ApplicationSummary = {
  id: number;
  message: string;
  status: "pending" | "accepted" | "rejected" | "left";
  createdAt: string;
  post: { id: number; title: string; status: string };
  applicantNickname: string;
  ownerNickname: string;
  conversationId: number | null;
};

type ProfileTab = "overview" | "posts" | "mates" | "applications" | "favorites" | "edit";
const route = useRoute();
const router = useRouter();
const validTabs: ProfileTab[] = ["overview", "posts", "mates", "applications", "favorites", "edit"];
const activeTab = ref<ProfileTab>(validTabs.includes(route.query.tab as ProfileTab) ? route.query.tab as ProfileTab : "overview");
const loading = ref(true);
const saving = ref(false);
const changingPassword = ref(false);
const passwordForm = reactive({
  currentPassword: "",
  newPassword: "",
  confirmPassword: "",
});
const applicationFilter = ref<"all" | "sent" | "received">("all");
const favoriteFilter = ref<"all" | "posts" | "mates">("all");
const posts = ref<ExchangePost[]>([]);
const mates = ref<MatePost[]>([]);
const favoritePosts = ref<ExchangePost[]>([]);
const favoriteMates = ref<MatePost[]>([]);
const sentApplications = ref<ApplicationSummary[]>([]);
const receivedApplications = ref<ApplicationSummary[]>([]);
const profileForm = reactive({
  nickname: auth.state.user?.nickname ?? "",
  bio: auth.state.user?.bio ?? "",
  avatar: auth.state.user?.avatar ?? null,
});
const allApplications = computed(() =>
  [...receivedApplications.value, ...sentApplications.value].sort(
    (a, b) => new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime(),
  ),
);
const visibleApplications = computed(() => {
  if (applicationFilter.value === "sent") return sentApplications.value;
  if (applicationFilter.value === "received") return receivedApplications.value;
  return allApplications.value;
});

async function load() {
  loading.value = true;
  try {
    const [myPosts, myMates, sent, received, favorites] = await Promise.all([
      api<Paginated<ExchangePost>>("/api/exchange/posts?mine=true&pageSize=50"),
      api<Paginated<MatePost>>("/api/mates?mine=true&pageSize=50"),
      api<{ items: ApplicationSummary[] }>("/api/mates/applications/mine?scope=sent"),
      api<{ items: ApplicationSummary[] }>("/api/mates/applications/mine?scope=received"),
      api<FavoritesPayload>("/api/favorites/mine"),
    ]);
    posts.value = myPosts.items;
    mates.value = myMates.items;
    sentApplications.value = sent.items;
    receivedApplications.value = received.items;
    favoritePosts.value = favorites.posts;
    favoriteMates.value = favorites.mates;
  } catch (error) {
    notify(error instanceof Error ? error.message : "个人内容加载失败", "error");
  } finally {
    loading.value = false;
  }
}

async function saveProfile() {
  saving.value = true;
  try {
    const data = await api<{ user: typeof auth.state.user }>("/api/auth/me", {
      method: "PATCH",
      body: JSON.stringify(profileForm),
    });
    if (data.user) auth.updateUser(data.user);
    selectTab("overview");
    notify("个人信息已更新");
  } catch (error) {
    notify(error instanceof Error ? error.message : "保存失败", "error");
  } finally {
    saving.value = false;
  }
}

function selectTab(tab: ProfileTab) {
  activeTab.value = tab;
  void router.push({ query: { ...route.query, tab: tab === "overview" ? undefined : tab } });
}

function isReceived(application: ApplicationSummary) {
  return receivedApplications.value.some((item) => item.id === application.id);
}

async function savePassword() {
  if (changingPassword.value) return;
  if (passwordForm.newPassword.length < 8) {
    notify("新密码至少需要 8 位字符", "error");
    return;
  }
  if (passwordForm.newPassword !== passwordForm.confirmPassword) {
    notify("两次输入的新密码不一致", "error");
    return;
  }
  changingPassword.value = true;
  try {
    await auth.changePassword(passwordForm.currentPassword, passwordForm.newPassword);
    passwordForm.currentPassword = "";
    passwordForm.newPassword = "";
    passwordForm.confirmPassword = "";
    notify("密码已修改，其他设备登录态已自动失效");
  } catch (error) {
    notify(error instanceof Error ? error.message : "密码修改失败", "error");
  } finally {
    changingPassword.value = false;
  }
}

async function withdrawApplication(application: ApplicationSummary) {
  const ok = await confirmDialog({
    title: "撤回申请",
    message: `确定撤回对「${application.post.title}」的申请吗？`,
    confirmText: "确认撤回",
  });
  if (!ok) return;
  try {
    await api(`/api/mates/applications/${application.id}`, { method: "DELETE" });
    sentApplications.value = sentApplications.value.filter((item) => item.id !== application.id);
    void refreshNotifications();
    notify("已撤回申请");
  } catch (error) {
    notify(error instanceof Error ? error.message : "撤回失败", "error");
  }
}

async function leaveActivity(application: ApplicationSummary) {
  const ok = await confirmDialog({
    title: "退出活动",
    message: `确定退出「${application.post.title}」吗？退出后将释放 1 个招募名额。`,
    confirmText: "确认退出",
    danger: true,
  });
  if (!ok) return;
  try {
    await api(`/api/mates/${application.post.id}/leave`, { method: "POST" });
    application.status = "left";
    void refreshNotifications();
    notify("已退出该活动");
  } catch (error) {
    notify(error instanceof Error ? error.message : "退出失败", "error");
  }
}

watch(() => route.query.tab, (tab) => {
  activeTab.value = validTabs.includes(tab as ProfileTab) ? tab as ProfileTab : "overview";
});

const totalFavorites = computed(() => favoritePosts.value.length + favoriteMates.value.length);

const sectionMeta = computed(() => ({
  overview: { eyebrow: "YOUR CAMPUS SPACE", title: "个人资料", description: "管理你的校园名片，查看在社区中的参与记录。", action: "" },
  posts: { eyebrow: "YOUR STORIES", title: "我的分享", description: "你发布的校园动态与兴趣记录。", action: "写一篇分享" },
  mates: { eyebrow: "YOUR PLANS", title: "我的搭子", description: "查看你发起的同行计划和活动邀请。", action: "发布搭子邀请" },
  applications: { eyebrow: "REQUESTS", title: "申请记录", description: "跟进你发出的申请，以及收到的同行请求。", action: "查看私信" },
  favorites: { eyebrow: "SAVED ITEMS", title: "我的收藏", description: "收藏的校园分享与搭子邀请都在这里。", action: "去逛逛搭子" },
  edit: { eyebrow: "PROFILE SETTINGS", title: "编辑资料", description: "更新头像、昵称和个人简介。", action: "" },
}[activeTab.value]));

onMounted(load);
</script>

<template>
  <div class="profile-page page-shell">
    <section v-if="auth.state.user && activeTab === 'overview'" class="profile-hero ui-between">
      <div class="profile-identity ui-row">
        <Avatar :user="auth.state.user" :size="82" />
        <div>
          <span class="eyebrow ui-inline">{{ auth.state.user.role === "admin" ? "社区管理员" : "校园同好" }}</span>
          <h1>{{ auth.state.user.nickname }}</h1>
          <p>@{{ auth.state.user.username }} · {{ auth.state.user.bio || "还没有填写个人简介" }}</p>
        </div>
      </div>
      <div class="profile-actions ui-wrap">
        <RouterLink v-if="auth.state.user.role === 'admin'" class="button secondary button-small ui-inline" to="/admin">
          <Settings :size="15" /> 管理后台
        </RouterLink>
      </div>
    </section>

    <header v-if="activeTab !== 'overview'" class="profile-section-heading ui-between">
      <div>
        <RouterLink class="profile-back-link" to="/profile"><ArrowLeft :size="15" /> 个人概览</RouterLink>
        <span class="eyebrow">{{ sectionMeta.eyebrow }}</span>
        <h1>{{ sectionMeta.title }}</h1>
        <p>{{ sectionMeta.description }}</p>
      </div>
      <RouterLink v-if="activeTab === 'posts'" class="button ui-inline" to="/exchange/new">
        <FileText :size="16" /> {{ sectionMeta.action }}
      </RouterLink>
      <RouterLink v-else-if="activeTab === 'mates'" class="button warm-button ui-inline" to="/mates/new">
        <Users :size="16" /> {{ sectionMeta.action }}
      </RouterLink>
      <RouterLink v-else-if="activeTab === 'applications'" class="button secondary ui-inline" to="/messages">
        <MessageCircle :size="16" /> {{ sectionMeta.action }}
      </RouterLink>
      <RouterLink v-else-if="activeTab === 'favorites'" class="button secondary ui-inline" to="/mates">
        <Bookmark :size="16" /> {{ sectionMeta.action }}
      </RouterLink>
    </header>

    <div v-if="activeTab === 'overview' && !loading" class="profile-overview-grid">
      <article class="profile-overview-card">
        <img src="/images/atlas/journal.svg" alt="" /><strong>{{ posts.length }}</strong><span>篇分享</span>
        <button type="button" @click="selectTab('posts')">查看我的分享 <ArrowRight :size="15" /></button>
      </article>
      <article class="profile-overview-card">
        <img src="/images/atlas/compass.svg" alt="" /><strong>{{ mates.length }}</strong><span>个搭子计划</span>
        <button type="button" @click="selectTab('mates')">查看我的搭子 <ArrowRight :size="15" /></button>
      </article>
      <article class="profile-overview-card">
        <img src="/images/atlas/mail.svg" alt="" /><strong>{{ allApplications.length }}</strong><span>条申请记录</span>
        <button type="button" @click="selectTab('applications')">查看申请记录 <ArrowRight :size="15" /></button>
      </article>
      <article class="profile-overview-card">
        <Bookmark :size="26" /><strong>{{ totalFavorites }}</strong><span>条我的收藏</span>
        <button type="button" @click="selectTab('favorites')">查看我的收藏 <ArrowRight :size="15" /></button>
      </article>
    </div>

    <SocialSettings v-if="activeTab === 'overview'" @changed="load" />
    <LoadingBlock v-if="loading" variant="grid" />
    <template v-else>
      <template v-if="activeTab === 'posts'">
        <div v-if="posts.length" class="discussion-list">
          <PostCard v-for="post in posts" :key="post.id" :post="post" compact />
        </div>
        <EmptyState v-else title="你还没有发布分享" text="记录一个校园片段，也许会遇见想法相近的人。">
          <RouterLink class="button button-small ui-inline" to="/exchange/new">写一篇分享</RouterLink>
        </EmptyState>
      </template>

      <template v-if="activeTab === 'mates'">
        <div v-if="mates.length" class="mate-grid">
          <MateCard v-for="mate in mates" :key="mate.id" :mate="mate" />
        </div>
        <EmptyState v-else title="你还没有发布搭子邀请" text="把想做的事写下来，邀请同学一起。">
          <RouterLink class="button button-small ui-inline" to="/mates/new">发布搭子邀请</RouterLink>
        </EmptyState>
      </template>

      <template v-if="activeTab === 'applications'">
        <div class="application-filters" role="group" aria-label="筛选申请记录">
          <button :class="{ active: applicationFilter === 'all' }" @click="applicationFilter = 'all'">全部 <span>{{ allApplications.length }}</span></button>
          <button :class="{ active: applicationFilter === 'sent' }" @click="applicationFilter = 'sent'">我发出的 <span>{{ sentApplications.length }}</span></button>
          <button :class="{ active: applicationFilter === 'received' }" @click="applicationFilter = 'received'">收到的 <span>{{ receivedApplications.length }}</span></button>
        </div>
        <div v-if="visibleApplications.length" class="application-summary-list ui-stack">
          <article v-for="application in visibleApplications" :key="application.id">
            <div class="application-summary-icon ui-center">
              <CalendarDays :size="19" />
            </div>
            <div>
              <RouterLink :to="`/mates/${application.post.id}`">{{ application.post.title }}</RouterLink>
              <p>
                {{
                  receivedApplications.some((item) => item.id === application.id)
                    ? `收到 ${application.applicantNickname} 的申请`
                    : `由你向 ${application.ownerNickname} 发出`
                }}
              </p>
              <span class="status-pill ui-inline" :class="application.status">
                {{
                  application.status === "pending"
                    ? "等待回应"
                    : application.status === "accepted"
                      ? "已通过"
                      : application.status === "left"
                        ? "已退出"
                        : "未通过"
                }}
              </span>
            </div>
            <div class="ui-row" style="gap: 10px">
              <button
                v-if="!isReceived(application) && application.status === 'pending'"
                type="button"
                class="button secondary button-small"
                @click="withdrawApplication(application)"
              >
                撤回申请
              </button>
              <button
                v-if="!isReceived(application) && application.status === 'accepted'"
                type="button"
                class="button secondary button-small"
                @click="leaveActivity(application)"
              >
                退出活动
              </button>
              <RouterLink
                v-if="application.conversationId"
                class="text-link ui-inline"
                :to="`/messages?c=${application.conversationId}`"
              >
                私信 <ChevronRight :size="15" />
              </RouterLink>
            </div>
          </article>
        </div>
        <EmptyState v-else :title="applicationFilter === 'sent' ? '还没有发出申请' : applicationFilter === 'received' ? '还没有收到申请' : '还没有申请记录'" text="找到感兴趣的搭子邀请，提交同行申请后可在这里跟进进度。" />
      </template>

      <template v-if="activeTab === 'favorites'">
        <div class="application-filters" role="group" aria-label="筛选收藏内容">
          <button :class="{ active: favoriteFilter === 'all' }" @click="favoriteFilter = 'all'">
            全部 <span>{{ totalFavorites }}</span>
          </button>
          <button :class="{ active: favoriteFilter === 'posts' }" @click="favoriteFilter = 'posts'">
            同好交流 <span>{{ favoritePosts.length }}</span>
          </button>
          <button :class="{ active: favoriteFilter === 'mates' }" @click="favoriteFilter = 'mates'">
            找搭子 <span>{{ favoriteMates.length }}</span>
          </button>
        </div>
        <div v-if="totalFavorites" class="ui-stack" style="gap: 24px">
          <section v-if="(favoriteFilter === 'all' || favoriteFilter === 'mates') && favoriteMates.length" class="ui-stack" style="gap: 12px">
            <h3 style="margin: 0; font-size: 16px">收藏的搭子邀请</h3>
            <div class="mate-grid">
              <MateCard v-for="mate in favoriteMates" :key="mate.id" :mate="mate" />
            </div>
          </section>
          <section v-if="(favoriteFilter === 'all' || favoriteFilter === 'posts') && favoritePosts.length" class="ui-stack" style="gap: 12px">
            <h3 style="margin: 0; font-size: 16px">收藏的同好交流</h3>
            <div class="discussion-list">
              <PostCard v-for="post in favoritePosts" :key="post.id" :post="post" compact />
            </div>
          </section>
          <EmptyState
            v-if="(favoriteFilter === 'posts' && !favoritePosts.length) || (favoriteFilter === 'mates' && !favoriteMates.length)"
            :title="favoriteFilter === 'posts' ? '还没有收藏同好交流' : '还没有收藏搭子邀请'"
            text="遇到感兴趣的内容点一下收藏，方便随时回看。"
          />
        </div>
        <EmptyState v-else title="还没有收藏内容" text="逛逛同好交流或搭子广场，遇到感兴趣的邀请点一下收藏吧。">
          <RouterLink class="button button-small ui-inline" to="/mates">逛逛搭子广场</RouterLink>
        </EmptyState>
      </template>

      <template v-if="activeTab === 'edit' && auth.state.user">
        <form class="profile-edit-card stack-form ui-panel ui-stack" @submit.prevent="saveProfile">
          <div class="profile-edit-heading ui-between">
            <div><strong>编辑个人信息</strong><span>更新你的校园名片</span></div>
            <ImageUpload v-model="profileForm.avatar" />
          </div>
          <label>
            <span>昵称</span>
            <input v-model="profileForm.nickname" maxlength="30" required />
          </label>
          <label>
            <span>个人简介</span>
            <textarea v-model="profileForm.bio" rows="3" maxlength="200" placeholder="介绍一下你的兴趣或最近在做的事" />
          </label>
          <button class="button button-small ui-inline" :disabled="saving">
            <Save :size="15" /> {{ saving ? "保存中…" : "保存资料" }}
          </button>
        </form>

        <form class="profile-edit-card stack-form ui-panel ui-stack" style="margin-top: 20px" @submit.prevent="savePassword">
          <div class="profile-edit-heading ui-between">
            <div><strong>账号安全 · 修改密码</strong><span>修改后其他设备的登录状态会立即失效</span></div>
          </div>
          <label>
            <span>当前密码</span>
            <input v-model="passwordForm.currentPassword" type="password" required autocomplete="current-password" placeholder="请输入当前登录密码" />
          </label>
          <label>
            <span>新密码</span>
            <input v-model="passwordForm.newPassword" type="password" minlength="8" maxlength="72" required autocomplete="new-password" placeholder="至少 8 位字符" />
          </label>
          <label>
            <span>确认新密码</span>
            <input v-model="passwordForm.confirmPassword" type="password" minlength="8" maxlength="72" required autocomplete="new-password" placeholder="请再次输入新密码" />
          </label>
          <button class="button secondary button-small ui-inline" :disabled="changingPassword">
            <Save :size="15" /> {{ changingPassword ? "更新中…" : "更新密码" }}
          </button>
        </form>
      </template>
    </template>
  </div>
</template>

