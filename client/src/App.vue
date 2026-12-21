<script setup lang="ts">
import { Compass, Home, LogIn, MessageCircle, UserRound, Users } from "lucide-vue-next";
import { computed, onBeforeUnmount, watch } from "vue";
import { useRoute } from "vue-router";
import AppHeader from "@/components/AppHeader.vue";
import AppFooter from "@/components/AppFooter.vue";
import ConfirmHost from "@/components/ConfirmHost.vue";
import ToastHost from "@/components/ToastHost.vue";
import { auth } from "@/stores/auth";
import {
  disconnectNotifications,
  notifications,
  refreshNotifications,
  syncNotificationStream,
} from "@/stores/notifications";

const route = useRoute();
const chapter = computed(() =>
  /-(new|edit)$/.test(String(route.name)) ? "editor" : route.path.split("/")[1] || "home",
);
const mobileProfileBadge = computed(() =>
  Math.max(notifications.unreadNotifications, notifications.pendingApplications),
);

watch(
  () => auth.state.user?.id,
  (userId) => {
    syncNotificationStream(userId);
  },
  { immediate: true },
);

watch(
  () => [auth.state.user?.id, route.fullPath],
  () => {
    void refreshNotifications();
  },
  { immediate: true },
);

onBeforeUnmount(() => {
  disconnectNotifications();
});
</script>

<template>
  <AppHeader />
  <main class="app-main" :data-chapter="chapter">
    <RouterView v-slot="{ Component }">
      <Transition name="chapter" mode="out-in">
        <component :is="Component" :key="route.path" />
      </Transition>
    </RouterView>
  </main>
  <AppFooter />

  <nav class="bottom-nav" aria-label="快捷导航">
    <RouterLink to="/">
      <Home :size="20" /><span>发现</span>
    </RouterLink>
    <RouterLink to="/exchange">
      <Compass :size="20" /><span>交流</span>
    </RouterLink>
    <RouterLink to="/mates">
      <Users :size="20" /><span>找搭子</span>
    </RouterLink>
    <RouterLink v-if="auth.state.user" to="/messages">
      <MessageCircle :size="20" />
      <span>私信<em v-if="notifications.unreadMessages > 0" class="nav-badge">{{ notifications.unreadMessages }}</em></span>
    </RouterLink>
    <RouterLink v-if="auth.state.user" to="/profile">
      <UserRound :size="20" />
      <span>我的<em v-if="mobileProfileBadge > 0" class="nav-badge">{{ mobileProfileBadge }}</em></span>
    </RouterLink>
    <RouterLink v-else to="/login">
      <LogIn :size="20" /><span>登录</span>
    </RouterLink>
  </nav>
  <ConfirmHost />
  <ToastHost />
</template>

