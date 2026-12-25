<script setup lang="ts">
import { ref, onMounted, nextTick } from "vue";
import { useRoute } from "vue-router";
import { api } from "@/api";
import TagInput from "./TagInput.vue";
import { notify } from "@/stores/toast";
import { refreshNotifications, loadNotifications } from "@/stores/notifications";

type Restriction = { id: number; username: string; nickname: string; kind: "mute" | "block" };
const route = useRoute();
const tags = ref<string[]>([]);
const restrictions = ref<Restriction[]>([]);
const input = ref<InstanceType<typeof TagInput>>();
const ready = ref(false);
const failed = ref(false);
const busy = ref(false);
const emit = defineEmits<{ changed: [] }>();

const presetInterests = [
  "运动健身",
  "摄影旅行",
  "学习自习",
  "音乐乐器",
  "美食探店",
  "科研竞赛",
  "游戏娱乐",
  "羽毛球",
  "桌游",
  "英语口语",
];

function togglePresetInterest(tag: string) {
  const index = tags.value.indexOf(tag);
  if (index >= 0) {
    tags.value = tags.value.filter((item) => item !== tag);
    return;
  }
  if (tags.value.length >= 6) {
    notify("最多选择 6 个兴趣标签", "error");
    return;
  }
  tags.value = [...tags.value, tag];
}

async function load() {
  failed.value = false;
  try {
    [tags.value, restrictions.value] = await Promise.all([
      api<string[]>("/api/me/interests"),
      api<Restriction[]>("/api/me/restrictions"),
    ]);
    ready.value = true;
    await nextTick();
    if (route.hash === "#interests") document.getElementById("interests")?.scrollIntoView();
  } catch {
    failed.value = true;
  }
}
onMounted(load);

async function save(item?: Restriction) {
  if (busy.value || (!item && input.value?.add() === "invalid")) return;
  busy.value = true;
  try {
    await api(item ? `/api/me/restrictions/${item.id}` : "/api/me/interests", {
      method: "PUT",
      body: JSON.stringify(item ? { kind: "none" } : tags.value),
    });
    if (item) {
      restrictions.value = restrictions.value.filter(row => row.id !== item.id);
      void refreshNotifications();
      void loadNotifications();
      emit("changed");
    }
    notify(item ? "已解除限制" : "兴趣已保存，首页推荐已更新");
  } catch (error) {
    notify(error instanceof Error ? error.message : "保存失败", "error");
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <section id="interests" class="ui-panel settings">
    <button v-if="failed" class="button secondary" @click="load">设置加载失败，点击重试</button>
    <template v-else-if="ready">
      <div class="ui-between">
        <h2>我的兴趣</h2>
        <button class="button button-small" :disabled="busy" @click="save()">保存兴趣</button>
      </div>
      <p class="muted">最多 6 个，仅自己可见。首页优先展示相关分享和搭子，清空后恢复时间排序。</p>
      <TagInput ref="input" v-model="tags" />
      <div class="ui-wrap suggestions" role="group" aria-label="常用兴趣推荐">
        <button
          v-for="tag in presetInterests"
          :key="tag"
          type="button"
          class="tag preset-tag"
          :class="{ selected: tags.includes(tag) }"
          :aria-pressed="tags.includes(tag)"
          :disabled="!tags.includes(tag) && tags.length >= 6"
          @click="togglePresetInterest(tag)"
        >
          {{ "" }}<span class="preset-mark" aria-hidden="true">{{ tags.includes(tag) ? "✓" : "+" }}</span>{{ tag }}
        </button>
      </div>
      <details>
        <summary>屏蔽与拉黑 · {{ restrictions.length }}</summary>
        <p v-if="!restrictions.length" class="muted">暂无记录，可在其他同学的主页设置。</p>
        <div v-for="item in restrictions" :key="item.id" class="ui-between entry">
          <span>{{ item.nickname }} <small>@{{ item.username }}</small></span>
          <button class="button secondary button-small" :disabled="busy" @click="save(item)">
            解除{{ item.kind === "block" ? "拉黑" : "屏蔽" }}
          </button>
        </div>
      </details>
    </template>
  </section>
</template>

<style scoped>
.settings { padding: clamp(16px,3vw,28px); margin-top: 22px; scroll-margin-top: 100px; }
.settings h2 { font-size: 19px; margin: 0; }
.settings p { font-size: 14px; line-height: 1.7; margin: 12px 0; }
.suggestions { gap: 8px; margin-top: 12px; }
.suggestions button, summary { cursor: pointer; }
.suggestions button:hover:not(:disabled) { color: var(--primary); }
.preset-tag {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  border: 1px solid transparent;
  font-weight: 500;
  transition: background-color 0.15s ease, border-color 0.15s ease, color 0.15s ease;
}
.preset-mark {
  display: inline-block;
  width: 12px;
  text-align: center;
  flex: none;
}
.preset-tag.selected {
  background: var(--primary-soft);
  border-color: rgba(107, 50, 119, 0.34);
  color: var(--primary-dark);
  font-weight: 500;
}
.preset-tag:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}
details { margin-top: 20px; padding-top: 18px; border-top: 1px solid var(--line); }
summary { font-weight: 600; }
.entry { margin-top: 14px; gap: 8px; overflow-wrap: anywhere; }
.entry button { flex-shrink: 0; }
</style>
