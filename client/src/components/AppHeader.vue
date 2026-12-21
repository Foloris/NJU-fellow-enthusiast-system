<script setup lang="ts">
import { computed, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  Bookmark,
  ChevronDown,
  FileText,
  LogOut,
  Menu,
  MessageCircle,
  Settings,
  UserRound,
  Users,
  X,
} from "lucide-vue-next";
import Avatar from "./Avatar.vue";
import NotificationCenter from "./NotificationCenter.vue";
import { auth } from "@/stores/auth";
import { notifications } from "@/stores/notifications";
import { notify } from "@/stores/toast";

const route = useRoute();
const router = useRouter();
const mobileOpen = ref(false);
const userMenuOpen = ref(false);
const notificationCenterRef = ref<InstanceType<typeof NotificationCenter> | null>(null);

function toggleUserMenu() {
  userMenuOpen.value = !userMenuOpen.value;
  if (userMenuOpen.value) {
    notificationCenterRef.value?.close();
  }
}

const nav = computed(() => [
  { to: "/", label: "发现" },
  { to: "/exchange", label: "同好交流" },
  { to: "/mates", label: "找搭子" },
  ...(auth.state.user ? [{ to: "/messages", label: "私信" }] : []),
]);

async function logout() {
  try {
    await auth.logout();
    mobileOpen.value = false;
    userMenuOpen.value = false;
    notify("已安全退出");
    await router.replace({ name: "login" });
  } catch (error) {
    notify(error instanceof Error ? error.message : "退出失败", "error");
  }
}
</script>

<template>
  <header class="site-header">
    <div class="header-inner ui-row">
      <RouterLink class="brand ui-row" to="/" @click="mobileOpen = false">
        <img class="brand-mark" src="/images/cat_tag3.webp" alt="" width="38" height="38" />
        <span class="brand-copy ui-stack">
          <strong>搭个伴</strong>
          <small>校园同好社区</small>
        </span>
      </RouterLink>

      <nav class="desktop-nav ui-row">
        <RouterLink
          v-for="item in nav"
          :key="item.to"
          :to="item.to"
          :class="{ active: item.to === '/' ? route.path === '/' : route.path.startsWith(item.to) }"
        >
          {{ item.label }}
          <em v-if="item.to === '/messages' && notifications.unreadMessages > 0" class="nav-badge">
            {{ notifications.unreadMessages }}
          </em>
        </RouterLink>
      </nav>

      <div class="header-actions ui-row">
        <template v-if="auth.state.user">
          <NotificationCenter ref="notificationCenterRef" @open="userMenuOpen = false" />
          <div class="user-menu">
            <button
              class="user-chip user-menu-trigger ui-row ui-panel"
              type="button"
              aria-haspopup="menu"
              :aria-expanded="userMenuOpen"
              @click="toggleUserMenu"
            >
              <Avatar :user="auth.state.user" :size="32" />
              <span>{{ auth.state.user.nickname }}</span>
              <em v-if="notifications.pendingApplications > 0" class="nav-badge">
                {{ notifications.pendingApplications }}
              </em>
              <ChevronDown :size="16" :class="{ rotated: userMenuOpen }" />
            </button>
            <Transition name="menu">
              <div v-if="userMenuOpen" class="user-menu-panel" role="menu">
                <RouterLink to="/profile" role="menuitem" @click="userMenuOpen = false">
                  <UserRound :size="16" /> 个人资料
                </RouterLink>
                <RouterLink to="/profile?tab=posts" role="menuitem" @click="userMenuOpen = false">
                  <FileText :size="16" /> 我的分享
                </RouterLink>
                <RouterLink to="/profile?tab=mates" role="menuitem" @click="userMenuOpen = false">
                  <Users :size="16" /> 我的搭子
                </RouterLink>
                <RouterLink to="/profile?tab=favorites" role="menuitem" @click="userMenuOpen = false">
                  <Bookmark :size="16" /> 我的收藏
                </RouterLink>
                <RouterLink to="/profile?tab=applications" role="menuitem" @click="userMenuOpen = false">
                  <MessageCircle :size="16" /> 申请记录
                </RouterLink>
                <RouterLink to="/profile?tab=edit" role="menuitem" @click="userMenuOpen = false">
                  <Settings :size="16" /> 编辑资料
                </RouterLink>
                <RouterLink v-if="auth.state.user.role === 'admin'" to="/admin" role="menuitem" @click="userMenuOpen = false">
                  <Settings :size="16" /> 管理后台
                </RouterLink>
                <button type="button" role="menuitem" @click="logout">
                  <LogOut :size="16" /> 退出登录
                </button>
              </div>
            </Transition>
          </div>
        </template>
        <template v-else>
          <RouterLink class="text-link ui-inline" to="/login">登录</RouterLink>
          <RouterLink class="button button-small ui-inline" to="/login?tab=register">
            加入校园
          </RouterLink>
        </template>
        <button
          class="mobile-menu-button"
          :aria-label="mobileOpen ? '关闭菜单' : '打开菜单'"
          @click="mobileOpen = !mobileOpen"
        >
          <X v-if="mobileOpen" :size="22" />
          <Menu v-else :size="22" />
        </button>
      </div>
    </div>

    <Transition name="menu">
      <nav v-if="mobileOpen" class="mobile-nav">
        <RouterLink
          v-for="item in nav"
          :key="item.to"
          :to="item.to"
          @click="mobileOpen = false"
        >
          {{ item.label }}
        </RouterLink>
        <RouterLink v-if="auth.state.user" to="/profile" @click="mobileOpen = false">
          <UserRound :size="18" /> 个人中心
        </RouterLink>
        <RouterLink v-if="auth.state.user" to="/profile?tab=posts" @click="mobileOpen = false">
          <FileText :size="18" /> 我的分享
        </RouterLink>
        <RouterLink v-if="auth.state.user" to="/profile?tab=mates" @click="mobileOpen = false">
          <Users :size="18" /> 我的搭子
        </RouterLink>
        <RouterLink v-if="auth.state.user" to="/profile?tab=favorites" @click="mobileOpen = false">
          <Bookmark :size="18" /> 我的收藏
        </RouterLink>
        <RouterLink v-if="auth.state.user" to="/profile?tab=applications" @click="mobileOpen = false">
          <MessageCircle :size="18" /> 申请记录
        </RouterLink>
        <RouterLink v-if="auth.state.user" to="/profile?tab=edit" @click="mobileOpen = false">
          <Settings :size="18" /> 编辑资料
        </RouterLink>
        <RouterLink
          v-if="auth.state.user?.role === 'admin'"
          to="/admin"
          @click="mobileOpen = false"
        >
          <Settings :size="18" /> 管理后台
        </RouterLink>
      </nav>
    </Transition>
  </header>
</template>
