<script setup lang="ts">
import { ref } from "vue";
import { useRoute } from "vue-router";
import { RotateCcw, Search, X } from "lucide-vue-next";
import TagInput from "./TagInput.vue";

defineProps<{ label: string; placeholder: string; extraActive?: boolean }>();
const emit = defineEmits<{ search: []; reset: [] }>();
const keyword = defineModel<string>("keyword", { required: true });
const tags = defineModel<string[]>("tags", { required: true });
const route = useRoute();
const picker = ref<InstanceType<typeof TagInput>>();

function search() {
  // 新标签会通过 updateTags 触发查询。
  if (picker.value?.add() === "unchanged") emit("search");
}

function updateTags(next: string[]) {
  tags.value = next;
  emit("search");
}

function reset() {
  picker.value?.clearDraft();
  emit("reset");
}
</script>

<template>
  <form class="listing-filters" role="search" :aria-label="label" @submit.prevent="search">
    <div class="listing-search-bar">
      <div class="keyword-wrap">
        <Search :size="17" aria-hidden="true" />
        <input v-model="keyword" type="search" aria-label="搜索关键词" :placeholder="placeholder" />
        <button class="button button-small" type="submit">搜索</button>
      </div>
      <TagInput ref="picker" :model-value="tags" filter @update:model-value="updateTags" />
    </div>
    <slot />
    <div class="active-filter-bar ui-wrap" role="group" aria-label="已选条件">
      <span class="filter-axis-label">已选条件</span>
      <template v-if="route.query.q || tags.length || extraActive">
        <button v-if="route.query.q" type="button" class="active-filter-chip" @click="keyword = ''; emit('search')">
          关键词：{{ route.query.q }} <X :size="14" />
        </button>
        <slot name="conditions" />
        <button v-for="tag in tags" :key="tag" type="button" class="active-filter-chip"
          :aria-label="'移除标签 ' + tag" @click="updateTags(tags.filter(item => item !== tag))">
          #{{ tag }} <X :size="14" />
        </button>
        <button type="button" class="filter-reset-btn" @click="reset">
          <RotateCcw :size="14" /> 重置筛选
        </button>
      </template>
      <span v-else class="filter-empty-hint">未设置筛选条件</span>
    </div>
  </form>
</template>
