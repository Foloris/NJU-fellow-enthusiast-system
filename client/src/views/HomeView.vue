<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import { ArrowRight, Images, MessagesSquare, PenLine, Search, Users } from "lucide-vue-next";
import { api } from "@/api";
import { auth } from "@/stores/auth";
import type { ExchangePost, MatePost, Paginated } from "@/types";
import EmptyState from "@/components/EmptyState.vue";
import LoadingBlock from "@/components/LoadingBlock.vue";
import PostCard from "@/components/PostCard.vue";
import MateCard from "@/components/MateCard.vue";

const router = useRouter();
const mascots = ["watermelon", "confident", "meditating"];
const homeMascot = `/images/mascots/${mascots[Math.floor(Math.random() * mascots.length)]}.webp`;
const channels = [
  { id: "photos", label: "图文分享", icon: Images },
  { id: "notes", label: "文字讨论", icon: MessagesSquare },
  { id: "mates", label: "搭子招募", icon: Users },
] as const;
type Channel = (typeof channels)[number]["id"];

const search = ref("");
const selected = ref<Channel>();
const photos = ref<ExchangePost[]>([]);
const notes = ref<ExchangePost[]>([]);
const mates = ref<MatePost[]>([]);
const recommended = ref(true);
const loading = ref(true);
const errors = ref<Record<Channel, boolean>>({ photos: false, notes: false, mates: false });
const channel = computed<Channel>(() => {
  if (selected.value) return selected.value;
  if (photos.value.length) return "photos";
  if (notes.value.length) return "notes";
  return mates.value.length ? "mates" : "photos";
});
const visiblePosts = computed(() => channel.value === "photos" ? photos.value : notes.value);
const hasError = computed(() => errors.value[channel.value]);

async function loadHome() {
  loading.value = true;
  const sort = auth.state.user && recommended.value ? "&recommended=true" : "";
  const [images, discussions, invitations] = await Promise.allSettled([
    api<Paginated<ExchangePost>>("/api/exchange/posts?pageSize=8&media=photos" + sort),
    api<Paginated<ExchangePost>>("/api/exchange/posts?pageSize=8&media=notes" + sort),
    api<Paginated<MatePost>>("/api/mates?pageSize=8" + sort),
  ]);
  errors.value = {
    photos: images.status === "rejected",
    notes: discussions.status === "rejected",
    mates: invitations.status === "rejected",
  };
  photos.value = images.status === "fulfilled" ? images.value.items : [];
  notes.value = discussions.status === "fulfilled" ? discussions.value.items : [];
  mates.value = invitations.status === "fulfilled" ? invitations.value.items : [];
  loading.value = false;
}

function searchMates() {
  router.push({ path: "/mates", query: { q: search.value.trim() || undefined } });
}

onMounted(loadHome);
</script>

<template>
  <div class="home-page">
    <header class="atlas-cover">
      <div class="atlas-cover-copy">
        <h1>欢迎来到<br /><em>搭子交流地，一起来玩吧</em></h1>
        <form class="atlas-hero-search" role="search" aria-label="搜索校园搭子" @submit.prevent="searchMates">
          <Search :size="18" aria-hidden="true" />
          <input v-model="search" type="search" aria-label="兴趣或地点" placeholder="搜兴趣、运动、自习或地点" />
          <button type="submit" class="button button-small">找搭子</button>
        </form>
        <div class="atlas-hero-actions ui-wrap">
          <RouterLink class="hero-link" :to="auth.state.user ? '/mates/new' : '/login?redirect=/mates/new'">
            <PenLine :size="15" /> 发布搭子邀请
          </RouterLink>
          <RouterLink class="hero-link" to="/exchange">逛逛同好交流 <ArrowRight :size="15" /></RouterLink>
        </div>
      </div>
      <div class="atlas-cover-art" aria-hidden="true"><img :src="homeMascot" alt="" /></div>
    </header>

    <section class="discovery" aria-labelledby="discovery-title">
      <header class="discovery-heading">
        <h2 id="discovery-title">校园发现</h2>
        <RouterLink class="hero-link" :to="channel === 'mates' ? '/mates' : '/exchange'">
          {{ channel === "mates" ? "全部邀请" : "全部交流" }} <ArrowRight :size="16" />
        </RouterLink>
        <div class="channel-picker" role="group" aria-label="选择发现栏目">
          <button v-for="item in channels" :key="item.id" type="button"
            :aria-pressed="channel === item.id" aria-controls="discovery-results" @click="selected = item.id">
            <component :is="item.icon" :size="16" aria-hidden="true" />{{ item.label }}
          </button>
        </div>
      </header>
      <div v-if="auth.state.user" class="feed-sort ui-wrap">
        <button v-for="item in [true, false]" :key="String(item)" :aria-pressed="recommended === item"
          :disabled="loading" @click="recommended = item; loadHome()">{{ item ? "兴趣优先" : "最新发布" }}</button>
        <RouterLink to="/profile#interests">设置兴趣 <ArrowRight :size="14" /></RouterLink>
      </div>
      <div id="discovery-results" :aria-busy="loading">
        <LoadingBlock v-if="loading" :variant="channel === 'notes' ? 'inline' : 'grid'" />
        <EmptyState v-else-if="hasError" title="这个栏目暂时无法加载" text="请检查网络连接后重试。">
          <button type="button" class="button button-small" @click="loadHome">重新加载</button>
        </EmptyState>
        <div v-else-if="channel === 'mates' && mates.length" class="mate-grid">
          <MateCard v-for="mate in mates" :key="mate.id" :mate="mate" />
        </div>
        <div v-else-if="channel !== 'mates' && visiblePosts.length" :class="channel === 'photos' ? 'post-grid' : 'discussion-list'">
          <PostCard v-for="post in visiblePosts" :key="post.id" :post="post" :compact="channel === 'notes'" />
        </div>
        <EmptyState v-else
          :title="channel === 'mates' ? '最近还没有搭子邀请' : channel === 'photos' ? '最近还没有图文分享' : '最近还没有文字讨论'"
          text="可以切换栏目，或去发布一篇。">
          <RouterLink class="hero-link" :to="channel === 'mates' ? '/mates/new' : '/exchange/new'">
            {{ channel === 'mates' ? '发布邀请' : '写一篇分享' }} <ArrowRight :size="15" />
          </RouterLink>
        </EmptyState>
      </div>
    </section>
  </div>
</template>

<style scoped>
.feed-sort { align-items: center; gap: 14px; margin: 0 0 18px; color: var(--muted); font-size: 14px; }
.feed-sort button {
  color: inherit;
  background: none;
  border: 0;
  border-bottom: 2px solid transparent;
  cursor: pointer;
  padding: 6px 0 4px;
  font-weight: 600;
  transition: color 0.16s ease, border-color 0.16s ease;
}
.feed-sort button[aria-pressed=true] {
  color: var(--primary);
  border-bottom-color: var(--primary);
}
.feed-sort a { display: inline-flex; align-items: center; gap: 4px; margin-left: auto; }
</style>
