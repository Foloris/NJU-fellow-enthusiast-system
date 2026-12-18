<script setup lang="ts">
import { ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { CalendarDays, Plus, X } from "lucide-vue-next";
import { api } from "@/api";
import { auth } from "@/stores/auth";
import { notify } from "@/stores/toast";
import ListingFilters from "@/components/ListingFilters.vue";
import type { MatePost, Paginated } from "@/types";
import MateCard from "@/components/MateCard.vue";
import EmptyState from "@/components/EmptyState.vue";
import LoadingBlock from "@/components/LoadingBlock.vue";
import PaginationBar from "@/components/PaginationBar.vue";

const route = useRoute();
const router = useRouter();
const mates = ref<MatePost[]>([]);
const loading = ref(true);
const q = ref("");
const tags = ref<string[]>([]);
const campus = ref("");
const eventRange = ref("");
const eventDate = ref("");
const openOnly = ref(false);
const page = ref(1);
const total = ref(0);
const pageSize = 9;
const campusOptions = [
  { value: "", label: "全部" },
  { value: "仙林", label: "仙林" },
  { value: "鼓楼", label: "鼓楼" },
  { value: "浦口", label: "浦口" },
  { value: "苏州", label: "苏州" },
  { value: "校外", label: "校外" },
  { value: "线上", label: "线上" },
];
const eventTimeOptions = [
  { value: "", label: "全部" },
  { value: "today", label: "今天" },
  { value: "week", label: "近7天" },
  { value: "weekend", label: "本周末" },
  { value: "long_term", label: "长期" },
];
const dateInputRef = ref<HTMLInputElement | null>(null);
let request = 0;

watch(
  () => route.query,
  async (query) => {
    q.value = String(query.q ?? "");
    tags.value = (Array.isArray(query.tag) ? query.tag : query.tag ? [query.tag] : []).filter(
      (t): t is string => typeof t === "string",
    );
    campus.value = String(query.campus ?? "");
    eventDate.value = String(query.eventDate ?? "");
    eventRange.value = eventDate.value ? "" : String(query.eventRange ?? "");
    openOnly.value = query.openOnly === "true";
    page.value = Math.max(1, Number(query.page) || 1);

    const params = new URLSearchParams({ page: String(page.value), pageSize: String(pageSize) });
    if (q.value) params.set("q", q.value);
    if (campus.value) params.set("campus", campus.value);
    if (eventDate.value) params.set("eventDate", eventDate.value);
    else if (eventRange.value) params.set("eventRange", eventRange.value);
    if (openOnly.value) params.set("openOnly", "true");
    tags.value.forEach((tag) => params.append("tag", tag));

    const current = ++request;
    loading.value = true;
    try {
      const data = await api<Paginated<MatePost>>(`/api/mates?${params}`);
      if (current === request) {
        mates.value = data.items;
        total.value = data.total;
      }
    } catch (error) {
      if (current === request) {
        mates.value = [];
        total.value = 0;
        notify(error instanceof Error ? error.message : "读取失败", "error");
      }
    } finally {
      if (current === request) loading.value = false;
    }
  },
  { immediate: true },
);

function applySearch() {
  router.replace({
    query: {
      ...(q.value.trim() ? { q: q.value.trim() } : {}),
      ...(tags.value.length ? { tag: tags.value } : {}),
      ...(campus.value ? { campus: campus.value } : {}),
      ...(eventDate.value ? { eventDate: eventDate.value } : eventRange.value ? { eventRange: eventRange.value } : {}),
      ...(openOnly.value ? { openOnly: "true" } : {}),
    },
  });
}

function selectCampus(value: string) {
  campus.value = value;
  applySearch();
}

function selectEventRange(value: string) {
  eventDate.value = "";
  eventRange.value = value;
  applySearch();
}

function selectEventDate(value: string) {
  eventDate.value = value;
  if (value) eventRange.value = "";
  applySearch();
}

function openDatePicker() {
  const el = dateInputRef.value as (HTMLInputElement & { showPicker?: () => void }) | null;
  if (!el) return;
  if (typeof el.showPicker === "function") {
    try {
      el.showPicker();
      return;
    } catch {
      // Fallback for browsers where showPicker requires direct activation
    }
  }
  el.focus();
  el.click();
}

function formatShortDate(raw: string) {
  const [, m, d] = raw.split("-");
  if (!m || !d) return raw;
  return `${Number(m)}月${Number(d)}日`;
}

function eventRangeLabel(value: string) {
  if (value === "today") return "今天";
  if (value === "week") return "近7天";
  if (value === "weekend") return "本周末";
  if (value === "long_term") return "长期";
  return value;
}

function toggleOpenOnly() {
  openOnly.value = !openOnly.value;
  applySearch();
}

function clearFilters() {
  q.value = "";
  tags.value = [];
  campus.value = "";
  eventRange.value = "";
  eventDate.value = "";
  openOnly.value = false;
  applySearch();
}

function changePage(value: number) {
  router.replace({ query: { ...route.query, page: value } });
  window.scrollTo({ top: 0, behavior: "smooth" });
}
</script>

<template>
  <div class="page-shell mates-page listing-page">
    <header class="listing-heading mates-page-header">
      <div class="listing-heading-copy">
        <h1>找搭子</h1>
      </div>
      <RouterLink
        class="button warm-button ui-inline mates-publish-cta"
        :to="auth.state.user ? '/mates/new' : '/login?redirect=/mates/new'"
      >
        <Plus :size="17" /> 发布搭子邀请
      </RouterLink>
    </header>

    <ListingFilters
      v-model:keyword="q"
      v-model:tags="tags"
      label="筛选搭子"
      placeholder="搜活动、兴趣或地点"
      :extra-active="Boolean(campus || eventRange || eventDate || openOnly)"
      @search="applySearch"
      @reset="clearFilters"
    >
      <div class="mates-filter-rows">
        <div class="mates-filter-line">
          <span class="filter-axis-label">地点</span>
          <div class="filter-pill-group campus-options ui-wrap" role="group" aria-label="按活动地点筛选">
            <button
              v-for="item in campusOptions"
              :key="item.value || 'all'"
              type="button"
              class="filter-pill"
              :aria-pressed="campus === item.value"
              @click="selectCampus(item.value)"
            >
              {{ item.label }}
            </button>
          </div>
        </div>

        <div class="mates-filter-line mates-filter-line-split">
          <div class="mates-filter-subline">
            <span class="filter-axis-label">日期</span>
            <div class="filter-pill-group ui-wrap" role="group" aria-label="按活动日期筛选">
              <button
                v-for="item in eventTimeOptions"
                :key="item.value || 'all'"
                type="button"
                class="filter-pill"
                :aria-pressed="item.value === '' ? !eventRange && !eventDate : eventRange === item.value && !eventDate"
                @click="selectEventRange(item.value)"
              >
                {{ item.label }}
              </button>
              <div class="event-date-wrap" :class="{ active: Boolean(eventDate) }">
                <button
                  type="button"
                  class="filter-pill event-date-btn"
                  :aria-pressed="Boolean(eventDate)"
                  tabindex="-1"
                  @click="openDatePicker"
                >
                  <CalendarDays :size="14" />
                  <span>{{ eventDate ? formatShortDate(eventDate) : "自选日期" }}</span>
                </button>
                <input
                  ref="dateInputRef"
                  type="date"
                  class="event-date-native"
                  :value="eventDate"
                  aria-label="自选活动日期"
                  @click="openDatePicker"
                  @change="selectEventDate(($event.target as HTMLInputElement).value)"
                />
                <button
                  v-if="eventDate"
                  type="button"
                  class="event-date-clear"
                  aria-label="清除自选日期"
                  @click.stop="selectEventDate('')"
                >
                  <X :size="12" />
                </button>
              </div>
            </div>
          </div>

          <div class="mates-filter-tools">
            <button
              type="button"
              class="open-only-switch"
              role="switch"
              :aria-checked="openOnly"
              @click="toggleOpenOnly"
            >
              只看招募中 <span aria-hidden="true" />
            </button>
          </div>
        </div>
      </div>

      <template #conditions>
        <button v-if="campus" type="button" class="active-filter-chip" @click="selectCampus('')">
          地点：{{ campus }} <X :size="12" />
        </button>
        <button v-if="eventDate" type="button" class="active-filter-chip" @click="selectEventDate('')">
          日期：{{ formatShortDate(eventDate) }} <X :size="12" />
        </button>
        <button v-else-if="eventRange" type="button" class="active-filter-chip" @click="selectEventRange('')">
          日期：{{ eventRangeLabel(eventRange) }} <X :size="12" />
        </button>
        <button v-if="openOnly" type="button" class="active-filter-chip" @click="toggleOpenOnly">
          状态：只看招募中 <X :size="12" />
        </button>
      </template>
    </ListingFilters>

    <div class="list-summary ui-between">
      <strong>{{ total }} 条搭子邀请</strong>
      <span>请尊重彼此边界，线下见面优先选择公共场所</span>
    </div>

    <LoadingBlock v-if="loading" variant="grid" />
    <template v-else>
      <div v-if="mates.length" class="mate-grid mates-grid">
        <MateCard v-for="mate in mates" :key="mate.id" :mate="mate" />
      </div>
      <EmptyState
        v-else
        title="暂时没有匹配的搭子"
        text="换个关键词、校区或筛选条件，或者发布一个属于你的邀请。"
      >
        <RouterLink class="button button-small ui-inline" :to="auth.state.user ? '/mates/new' : '/login?redirect=/mates/new'">
          发布邀请
        </RouterLink>
      </EmptyState>
      <PaginationBar
        :page="page"
        :total="total"
        :page-size="pageSize"
        @change="changePage"
      />
    </template>
  </div>
</template>
