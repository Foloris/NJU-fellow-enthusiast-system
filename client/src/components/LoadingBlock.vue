<script setup lang="ts">
import { LoaderCircle } from "lucide-vue-next";

withDefaults(
  defineProps<{
    text?: string;
    variant?: "inline" | "grid" | "detail" | "chat" | "bubbles";
  }>(),
  {
    text: "正在整理校园里的新动态…",
    variant: "inline",
  },
);
</script>

<template>
  <div v-if="variant === 'grid'" class="skeleton-grid" role="status" :aria-label="text">
    <div v-for="i in 3" :key="i" class="skeleton-card">
      <div class="skeleton-bar cover" />
      <div class="skeleton-bar short" />
      <div class="skeleton-bar title" />
      <div class="skeleton-bar" />
    </div>
  </div>

  <div v-else-if="variant === 'detail'" class="skeleton-detail" role="status" :aria-label="text">
    <div class="skeleton-bar back" />
    <div class="skeleton-detail-card">
      <div class="skeleton-bar short" />
      <div class="skeleton-bar title wide" />
      <div class="skeleton-author">
        <div class="skeleton-avatar" />
        <div class="skeleton-bar short" />
      </div>
      <div class="skeleton-bar cover-wide" />
      <div class="skeleton-bar" />
      <div class="skeleton-bar" />
      <div class="skeleton-bar short" />
      <div class="skeleton-bar" />
    </div>
  </div>

  <div v-else-if="variant === 'chat'" class="skeleton-chat" role="status" :aria-label="text">
    <div class="skeleton-chat-list">
      <div v-for="i in 5" :key="i" class="skeleton-chat-row">
        <div class="skeleton-avatar" />
        <div class="skeleton-chat-copy">
          <div class="skeleton-bar short" />
          <div class="skeleton-bar" />
        </div>
      </div>
    </div>
    <div class="skeleton-chat-panel">
      <div class="skeleton-chat-head">
        <div class="skeleton-avatar" />
        <div class="skeleton-bar short" />
      </div>
      <div class="skeleton-bubbles">
        <div class="skeleton-bubble" />
        <div class="skeleton-bubble mine" />
        <div class="skeleton-bubble" />
        <div class="skeleton-bubble mine wide" />
      </div>
    </div>
  </div>

  <div v-else-if="variant === 'bubbles'" class="skeleton-bubbles" role="status" :aria-label="text">
    <div v-for="i in 4" :key="i" class="skeleton-bubble" :class="{ mine: i % 2 === 0, wide: i === 3 }" />
  </div>

  <div v-else class="loading-block ui-row" role="status">
    <LoaderCircle class="spin" :size="25" />
    <span>{{ text }}</span>
  </div>
</template>
