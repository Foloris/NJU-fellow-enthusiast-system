<script setup lang="ts">
import { Clock3, MapPin, Users } from "lucide-vue-next";
import Avatar from "./Avatar.vue";
import type { MatePost } from "@/types";
import { relativeTime } from "@/utils/date";

defineProps<{ mate: MatePost }>();
</script>

<template>
  <article class="mate-card ui-stack ui-panel ui-card">
    <RouterLink :to="`/mates/${mate.id}`" class="mate-card-main">
      <div class="mate-card-top">
        <div class="tag-row ui-wrap">
          <span v-if="mate.campus" class="tag campus-pill ui-inline">{{ mate.campus }}</span>
          <span v-for="tag in mate.tags" :key="tag" class="tag ui-inline">{{ tag }}</span>
        </div>
        <span class="status-pill" :class="mate.isClosed ? 'closed-pill' : 'open-pill'">
          {{ mate.isClosed ? "已满/结束" : `${mate.acceptedCount}/${mate.capacity} 人` }}
        </span>
      </div>
      <h3>{{ mate.title }}</h3>
      <p class="mate-summary ui-summary">{{ mate.details }}</p>
      <div class="mate-meta ui-stack">
        <span v-if="mate.location">
          <MapPin :size="15" /> {{ mate.location }}
        </span>
        <span><Clock3 :size="15" /> {{ mate.duration }}</span>
      </div>
    </RouterLink>
    <div class="mate-card-footer ui-between">
      <RouterLink :to="`/users/${mate.author.id}`" class="inline-user author-link ui-row">
        <Avatar :user="mate.author" :size="30" />
        <div>
          <strong>{{ mate.author.nickname }}</strong>
          <small>{{ relativeTime(mate.createdAt) }}</small>
        </div>
      </RouterLink>
      <span class="application-count ui-inline">
        <Users :size="15" /> {{ mate.applicationCount }} 人申请
      </span>
    </div>
  </article>
</template>

