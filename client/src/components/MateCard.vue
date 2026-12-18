<script setup lang="ts">
import { computed } from "vue";
import { Bookmark, Clock3, MapPin, Users } from "lucide-vue-next";
import Avatar from "./Avatar.vue";
import type { MatePost } from "@/types";
import { formatDateTime, relativeTime } from "@/utils/date";

const props = defineProps<{ mate: MatePost }>();

const statusLabel = computed(() => {
  if (props.mate.isCancelled) return "已取消";
  if (props.mate.isEnded) return "已结束";
  if (props.mate.isClosed) return "已满/截止";
  return `${props.mate.acceptedCount}/${props.mate.capacity} 人`;
});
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
          {{ statusLabel }}
        </span>
      </div>
      <h3>{{ mate.title }}</h3>
      <p class="mate-summary ui-summary">{{ mate.details }}</p>
      <div class="mate-meta ui-stack">
        <span v-if="mate.location">
          <MapPin :size="15" /> {{ mate.location }}
        </span>
        <span>
          <Clock3 :size="15" />
          <template v-if="mate.isLongTerm">长期 · {{ mate.duration }}</template>
          <template v-else>{{ mate.eventStartAt ? `${formatDateTime(mate.eventStartAt)} · ${mate.duration}` : mate.duration }}</template>
        </span>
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
      <div class="ui-row" style="gap: 10px">
        <span v-if="mate.favoriteCount > 0" class="application-count ui-inline" title="收藏人数">
          <Bookmark :size="14" /> {{ mate.favoriteCount }}
        </span>
        <span class="application-count ui-inline">
          <Users :size="15" /> {{ mate.applicationCount }} 人申请
        </span>
      </div>
    </div>
  </article>
</template>
