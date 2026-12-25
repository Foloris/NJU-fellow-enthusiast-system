<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { ArrowLeft, Save } from "lucide-vue-next";
import { api } from "@/api";
import { auth } from "@/stores/auth";
import { notify } from "@/stores/toast";
import type { ExchangePost } from "@/types";
import ImageUpload from "@/components/ImageUpload.vue";
import TagInput from "@/components/TagInput.vue";
import LoadingBlock from "@/components/LoadingBlock.vue";

const route = useRoute();
const router = useRouter();
const editId = computed(() =>
  route.name === "exchange-edit" ? Number(route.params.id) : null,
);
const loading = ref(Boolean(editId.value));
const submitting = ref(false);
const touched = reactive({ title: false, content: false });
const form = reactive({
  tags: [] as string[],
  title: "",
  content: "",
  imageUrl: null as string | null,
});

const exchangeTagSuggestions = ["日常", "摄影", "自习", "攻略", "探店", "运动", "音乐", "社团"];

const titleLen = computed(() => form.title.trim().length);
const contentLen = computed(() => form.content.trim().length);
const titleError = computed(() => {
  if (!touched.title) return "";
  if (titleLen.value < 4) return "请至少输入四个字";
  return "";
});
const contentError = computed(() => {
  if (!touched.content) return "";
  if (contentLen.value < 10) return "请至少输入十个字";
  return "";
});

async function load() {
  if (!editId.value) return;
  try {
    const data = await api<{ post: ExchangePost }>(
      `/api/exchange/posts/${editId.value}`,
    );
    if (
      data.post.author.id !== auth.state.user?.id &&
      auth.state.user?.role !== "admin"
    ) {
      notify("只能编辑自己发布的内容", "error");
      router.replace("/exchange");
      return;
    }
    form.tags = data.post.tags;
    form.title = data.post.title;
    form.content = data.post.content;
    form.imageUrl = data.post.imageUrl;
  } catch (error) {
    notify(error instanceof Error ? error.message : "内容加载失败", "error");
    router.replace("/exchange");
  } finally {
    loading.value = false;
  }
}

async function submit() {
  touched.title = true;
  touched.content = true;
  if (titleError.value || contentError.value) {
    notify(titleError.value || contentError.value, "error");
    return;
  }
  submitting.value = true;
  try {
    const result = await api<{ id?: number }>(
      editId.value ? `/api/exchange/posts/${editId.value}` : "/api/exchange/posts",
      {
        method: editId.value ? "PATCH" : "POST",
        body: JSON.stringify(form),
      },
    );
    notify(editId.value ? "分享已更新" : "分享已发布");
    router.push(`/exchange/${editId.value || result.id}`);
  } catch (error) {
    notify(error instanceof Error ? error.message : "发布失败", "error");
  } finally {
    submitting.value = false;
  }
}

onMounted(load);
</script>

<template>
  <div class="editor-page page-shell narrow">
    <button class="back-link ui-inline" @click="router.back()">
      <ArrowLeft :size="17" /> 返回
    </button>
    <LoadingBlock v-if="loading" />
    <template v-else>
      <header class="page-heading compact-heading">
        <span class="eyebrow ui-inline">{{ editId ? "编辑内容" : "分享此刻" }}</span>
        <h1>{{ editId ? "编辑分享帖" : "发布分享帖" }}</h1>
      </header>
      <form class="editor-card stack-form ui-panel ui-stack" novalidate @submit.prevent="submit">
        <label>
          <span>标题</span>
          <input
            v-model="form.title"
            minlength="4"
            maxlength="100"
            required
            :class="{ 'input-invalid': Boolean(titleError) }"
            :aria-invalid="titleError ? 'true' : undefined"
            placeholder="用一句让人想点开的话"
            @blur="touched.title = true"
          />
          <div class="field-meta-row">
            <span v-if="titleError" class="field-error" role="alert">{{ titleError }}</span>
            <span v-else />
            <small class="field-help">{{ titleLen }} / 100（至少 4 字）</small>
          </div>
        </label>
        <TagInput v-model="form.tags" :suggestions="exchangeTagSuggestions" />
        <label>
          <span>正文</span>
          <textarea
            v-model="form.content"
            class="large-textarea"
            minlength="10"
            maxlength="10000"
            required
            :class="{ 'input-invalid': Boolean(contentError) }"
            :aria-invalid="contentError ? 'true' : undefined"
            placeholder="记录故事、感受，或者给读者的一个小邀请…"
            @blur="touched.content = true"
          />
          <div class="field-meta-row">
            <span v-if="contentError" class="field-error" role="alert">{{ contentError }}</span>
            <span v-else />
            <small class="field-help">{{ contentLen }} / 10000（至少 10 字）</small>
          </div>
        </label>
        <ImageUpload v-model="form.imageUrl" />
        <div class="form-actions">
          <button type="button" class="button secondary ui-inline" @click="router.back()">
            取消
          </button>
          <button class="button ui-inline" :disabled="submitting">
            <Save :size="17" />
            {{ submitting ? "正在保存…" : editId ? "保存修改" : "发布分享" }}
          </button>
        </div>
      </form>
    </template>
  </div>
</template>
