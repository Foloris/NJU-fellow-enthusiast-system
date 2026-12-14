<script setup lang="ts">
import { Bookmark, Heart, MessageCircle } from "lucide-vue-next";
import Avatar from "./Avatar.vue";
import type { ExchangePost } from "@/types";
import { relativeTime } from "@/utils/date";

defineProps<{
  post: ExchangePost;
  featured?: boolean;
  compact?: boolean;
}>();
</script>

<template>
  <article class="post-card ui-panel ui-card" :class="{ 'post-card-featured': featured, 'post-card-compact': compact }">
    <RouterLink :to="`/exchange/${post.id}`" class="post-card-link">
      <div v-if="post.imageUrl?.trim()" class="post-cover">
        <img :src="post.imageUrl" alt="" loading="lazy" />
      </div>
      <div class="post-card-body ui-stack">
        <div class="post-kind-row ui-between">
          <span class="post-tags ui-wrap">
            <span v-for="tag in post.tags" :key="tag" class="tag">{{ tag }}</span>
          </span>
          <time :datetime="post.createdAt">{{ relativeTime(post.createdAt) }}</time>
        </div>
        <h3>{{ post.title }}</h3>
        <p class="ui-summary">{{ post.content }}</p>
      </div>
    </RouterLink>
    <div class="post-author-row post-card-footer ui-between">
      <RouterLink :to="`/users/${post.author.id}`" class="inline-user author-link ui-row">
        <Avatar :user="post.author" :size="28" />
        <span>{{ post.author.nickname }}</span>
      </RouterLink>
      <div class="post-metrics">
        <span :class="{ active: post.liked }">
          <Heart :size="15" /> {{ post.likeCount }}
        </span>
        <span>
          <MessageCircle :size="15" /> {{ post.commentCount }}
        </span>
        <span>
          <Bookmark :size="15" /> {{ post.favoriteCount }}
        </span>
      </div>
    </div>
  </article>
</template>

