<script setup lang="ts">
import { ref } from "vue";
defineProps<{
  filter?: boolean;
  invalid?: boolean;
  errorText?: string;
  suggestions?: string[];
}>();
const emit = defineEmits<{ blur: [] }>();
const tags = defineModel<string[]>({ required: true });
const draft = ref("");
const error = ref("");
function add() {
  const additions = draft.value.split(/[,，\s]+/).filter(Boolean);
  error.value = "";
  if (additions.some(tag => tag.length > 16)) {
    error.value = "每个标签最多16个字符";
    return "invalid";
  }
  const next = [...tags.value];
  for (const tag of additions) {
    if (next.some(item => item.toLocaleLowerCase() === tag.toLocaleLowerCase())) continue;
    if (next.length >= 6) {
      error.value = "最多6个标签，请先移除已有标签";
      return "invalid";
    }
    next.push(tag);
  }
  clearDraft();
  if (next.length === tags.value.length) return "unchanged";
  tags.value = next;
  return "added";
}

function isSelected(tag: string) {
  const lower = tag.toLocaleLowerCase();
  return tags.value.some((item) => item.toLocaleLowerCase() === lower);
}

function toggleSuggestion(tag: string) {
  error.value = "";
  const lower = tag.toLocaleLowerCase();
  if (isSelected(tag)) {
    tags.value = tags.value.filter((item) => item.toLocaleLowerCase() !== lower);
    return;
  }
  if (tags.value.length >= 6) {
    error.value = "最多6个标签，请先移除已有标签";
    return;
  }
  tags.value = [...tags.value, tag];
}

function clearDraft() {
  draft.value = "";
  error.value = "";
}

function onBlur() {
  emit("blur");
}

defineExpose({ add, clearDraft });
</script>
<template>
 <fieldset class="tag-picker">
  <legend>标签</legend>
  <div v-if="!filter && suggestions?.length" class="tag-options ui-wrap" role="group" aria-label="常见标签">
   <button
    v-for="item in suggestions"
    :key="item"
    type="button"
    :class="{ selected: isSelected(item) }"
    :aria-pressed="isSelected(item)"
    @click="toggleSuggestion(item)"
   >
    <span class="tag-suggestion-mark" aria-hidden="true">{{ isSelected(item) ? "✓" : "+" }}</span>{{ item }}
   </button>
  </div>
  <div class="custom-tag">
   <input
    v-model="draft"
    :class="{ 'input-invalid': invalid }"
    :aria-invalid="invalid ? 'true' : undefined"
    aria-label="输入标签"
    placeholder="输入标签后按回车添加"
    @keydown.enter.prevent="!$event.isComposing && add()"
    @blur="(!filter && add(), onBlur())"
   />
   <button type="button" class="button secondary button-small" @click="add">添加</button>
  </div>
  <div v-if="!filter" class="field-error-slot">
   <p v-if="error || (invalid && errorText)" role="alert" class="field-error">{{ error || errorText }}</p>
  </div>
  <p v-else-if="error" role="alert" class="field-error">{{ error }}</p>
  <div v-if="!filter" class="selected-tags ui-wrap">
   <span v-for="tag in tags" :key="tag" class="tag ui-inline">{{ tag }}
    <button type="button" :aria-label="`移除标签 ${tag}`" @click="tags = tags.filter(t => t !== tag)">×</button>
   </span>
   <span v-if="!tags.length" class="selected-tags-empty">暂未添加标签</span>
  </div>
 </fieldset>
</template>
