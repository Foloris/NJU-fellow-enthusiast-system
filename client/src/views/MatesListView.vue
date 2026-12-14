<script setup lang="ts">
import { ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { Plus, X } from "lucide-vue-next";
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
const timeRange = ref("");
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
  { value: "线上", label: "线上" },
];
const timeOptions = [
  { value: "", label: "全部" },
  { value: "today", label: "今天发布" },
  { value: "week", label: "近 7 天" },
];
let request = 0;

watch(
  () => route.query,
  async (query) => {
    q.value = String(query.q ?? "");
    tags.value = (Array.isArray(query.tag) ? query.tag : query.tag ? [query.tag] : []).filter(
      (t): t is string => typeof t === "string",
    );
    campus.value = String(query.campus ?? "");
    timeRange.value = String(query.timeRange ?? "");
    openOnly.value = query.openOnly === "true";
    page.value = Math.max(1, Number(query.page) || 1);

    const params = new URLSearchParams({ page: String(page.value), pageSize: String(pageSize) });
    if (q.value) params.set("q", q.value);
    if (campus.value) params.set("campus", campus.value);
    if (timeRange.value) params.set("timeRange", timeRange.value);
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
      ...(timeRange.value ? { timeRange: timeRange.value } : {}),
      ...(openOnly.value ? { openOnly: "true" } : {}),
    },
  });
}

function selectCampus(value: string) {
  campus.value = value;
  applySearch();
}

function selectTimeRange(value: string) {
  timeRange.value = value;
  applySearch();
}

function toggleOpenOnly() {
  openOnly.value = !openOnly.value;
  applySearch();
}

function clearFilters() {
  q.value = "";
  tags.value = [];
  campus.value = "";
  timeRange.value = "";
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
      :extra-active="Boolean(campus || timeRange || openOnly)"
      @search="applySearch"
      @reset="clearFilters"
    >
      <div class="mates-filter-rows">
        <div class="mates-filter-line">
          <span class="filter-axis-label">校区</span>
          <div class="filter-pill-group campus-options ui-wrap" role="group" aria-label="按校区筛选">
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
            <span class="filter-axis-label">时间</span>
            <div class="filter-pill-group ui-wrap" role="group" aria-label="按发布时间筛选">
              <button
                v-for="item in timeOptions"
                :key="item.value || 'all'"
                type="button"
                class="filter-pill"
                :aria-pressed="timeRange === item.value"
                @click="selectTimeRange(item.value)"
              >
                {{ item.label }}
              </button>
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
          校区：{{ campus }} <X :size="12" />
        </button>
        <button v-if="timeRange" type="button" class="active-filter-chip" @click="selectTimeRange('')">
          时间：{{ timeRange === "today" ? "今天发布" : "近 7 天" }} <X :size="12" />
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
