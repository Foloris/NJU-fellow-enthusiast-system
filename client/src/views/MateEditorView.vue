<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { ArrowLeft, Save } from "lucide-vue-next";
import { api } from "@/api";
import { auth } from "@/stores/auth";
import { notify } from "@/stores/toast";
import type { MatePost } from "@/types";
import DateTimePicker from "@/components/DateTimePicker.vue";
import ImageUpload from "@/components/ImageUpload.vue";
import TagInput from "@/components/TagInput.vue";
import LoadingBlock from "@/components/LoadingBlock.vue";

const route = useRoute();
const router = useRouter();
const editId = computed(() =>
  route.name === "mate-edit" ? Number(route.params.id) : null,
);
const loading = ref(Boolean(editId.value));
const submitting = ref(false);
const touched = reactive({
  title: false,
  tags: false,
  details: false,
  contact: false,
});
const form = reactive({
  title: "",
  tags: [] as string[],
  details: "",
  imageUrl: null as string | null,
  location: "",
  campus: "仙林",
  capacity: 1,
  contact: "",
  isLongTerm: false,
  eventStartAt: "",
  eventEndAt: "",
  deadline: "",
  notes: "",
  teamNotice: "",
});
const campusOptions = ["仙林", "鼓楼", "浦口", "苏州", "校外", "线上"];
const mateTagSuggestions = ["运动", "自习", "羽毛球", "摄影", "散步", "美食", "桌游", "英语", "户外", "音乐"];

const titleLen = computed(() => form.title.trim().length);
const detailsLen = computed(() => form.details.trim().length);
const contactLen = computed(() => form.contact.trim().length);

const titleError = computed(() => {
  if (!touched.title) return "";
  if (titleLen.value < 4) return "请至少输入四个字";
  return "";
});
const tagsError = computed(() =>
  touched.tags && form.tags.length === 0 ? "请至少添加一个标签" : "",
);
const detailsError = computed(() => {
  if (!touched.details) return "";
  if (detailsLen.value < 10) return "请至少输入十个字";
  return "";
});
const contactError = computed(() => {
  if (!touched.contact) return "";
  if (contactLen.value < 2) return "请至少输入两个字";
  return "";
});

function toLocalInput(iso: string | null) {
  if (!iso) return "";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "";
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

function toIsoOrNull(localValue: string) {
  if (!localValue.trim()) return null;
  const d = new Date(localValue);
  return Number.isNaN(d.getTime()) ? null : d.toISOString();
}

async function load() {
  if (!editId.value) return;
  try {
    const data = await api<{ post: MatePost }>(`/api/mates/${editId.value}`);
    if (
      data.post.author.id !== auth.state.user?.id &&
      auth.state.user?.role !== "admin"
    ) {
      notify("只能编辑自己发布的搭子", "error");
      router.replace("/mates");
      return;
    }
    Object.assign(form, {
      title: data.post.title,
      tags: data.post.tags,
      details: data.post.details,
      imageUrl: data.post.imageUrl,
      location: data.post.location ?? "",
      campus: data.post.campus ?? "仙林",
      capacity: data.post.capacity || 1,
      contact: data.post.contact ?? "",
      isLongTerm: Boolean(data.post.isLongTerm),
      eventStartAt: toLocalInput(data.post.eventStartAt),
      eventEndAt: toLocalInput(data.post.eventEndAt),
      deadline: toLocalInput(data.post.deadline),
      notes: data.post.notes ?? "",
      teamNotice: data.post.teamNotice ?? "",
    });
  } catch (error) {
    notify(error instanceof Error ? error.message : "加载失败", "error");
    router.replace("/mates");
  } finally {
    loading.value = false;
  }
}

async function submit() {
  touched.title = true;
  touched.tags = true;
  touched.details = true;
  touched.contact = true;
  if (titleError.value || tagsError.value || detailsError.value || contactError.value) {
    notify(titleError.value || tagsError.value || detailsError.value || contactError.value, "error");
    return;
  }
  if (
    form.eventStartAt &&
    form.eventEndAt &&
    new Date(form.eventEndAt).getTime() <= new Date(form.eventStartAt).getTime()
  ) {
    notify("活动结束时间必须晚于开始时间", "error");
    return;
  }
  if (
    form.deadline &&
    form.eventEndAt &&
    new Date(form.deadline).getTime() > new Date(form.eventEndAt).getTime()
  ) {
    notify("招募截止时间不能晚于活动结束时间", "error");
    return;
  }
  submitting.value = true;
  try {
    const payload = {
      ...form,
      eventStartAt: toIsoOrNull(form.eventStartAt),
      eventEndAt: toIsoOrNull(form.eventEndAt),
      deadline: toIsoOrNull(form.deadline),
    };
    const result = await api<{ id?: number }>(
      editId.value ? `/api/mates/${editId.value}` : "/api/mates",
      {
        method: editId.value ? "PATCH" : "POST",
        body: JSON.stringify(payload),
      },
    );
    notify(editId.value ? "搭子邀请已更新" : "搭子邀请已发布");
    router.push(`/mates/${editId.value || result.id}`);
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
    <button class="back-link ui-inline" @click="router.back()"><ArrowLeft :size="17" /> 返回</button>
    <LoadingBlock v-if="loading" />
    <template v-else>
      <header class="page-heading compact-heading">
        <span class="eyebrow ui-inline">{{ editId ? "编辑邀请" : "发起邀请" }}</span>
        <h1>{{ editId ? "编辑搭子邀请" : "发布搭子邀请" }}</h1>
      </header>
      <form class="editor-card stack-form mate-editor ui-panel ui-stack" novalidate @submit.prevent="submit">
        <label>
          <span>标题</span>
          <input
            v-model="form.title"
            minlength="4"
            maxlength="100"
            required
            :class="{ 'input-invalid': Boolean(titleError) }"
            :aria-invalid="titleError ? 'true' : undefined"
            placeholder="例如：周末去紫金山看秋天，想找一位慢慢走路的同伴"
            @blur="touched.title = true"
          />
          <div class="field-meta-row">
            <span v-if="titleError" class="field-error" role="alert">{{ titleError }}</span>
            <span v-else />
            <small class="field-help">{{ titleLen }} / 100（至少 4 字）</small>
          </div>
        </label>

        <TagInput
          v-model="form.tags"
          :suggestions="mateTagSuggestions"
          :invalid="Boolean(tagsError)"
          :error-text="tagsError"
          @blur="touched.tags = true"
        />

        <label>
          <span>详细说明</span>
          <textarea
            v-model="form.details"
            class="large-textarea"
            minlength="10"
            maxlength="10000"
            required
            :class="{ 'input-invalid': Boolean(detailsError) }"
            :aria-invalid="detailsError ? 'true' : undefined"
            placeholder="活动安排、期待同伴具备的条件、交流方式…"
            @blur="touched.details = true"
          />
          <div class="field-meta-row">
            <span v-if="detailsError" class="field-error" role="alert">{{ detailsError }}</span>
            <span v-else />
            <small class="field-help">{{ detailsLen }} / 10000（至少 10 字）</small>
          </div>
        </label>

        <div class="form-grid">
          <label>
            <span>活动地点类型</span>
            <select v-model="form.campus">
              <option v-for="c in campusOptions" :key="c" :value="c">{{ c }}</option>
            </select>
          </label>
          <label>
            <span>招募人数（1—20人）</span>
            <input v-model.number="form.capacity" type="number" min="1" max="20" required />
          </label>
        </div>

        <label>
          <span>具体地点 <small>选填</small></span>
          <input v-model="form.location" maxlength="100" placeholder="例如：仙林校区图书馆 / 紫金山" />
        </label>

        <label class="long-term-toggle" :class="{ active: form.isLongTerm }">
          <input v-model="form.isLongTerm" type="checkbox" />
          <span class="long-term-copy">
            <span>这是长期 / 周期性搭子</span>
            <span class="long-term-sub">
              勾选后建议在详细说明中写明固定频率与时段（如每周二、四晚 19:00），方便搭子评估时间。
            </span>
          </span>
        </label>

        <div class="form-grid">
          <div class="form-field">
            <span>活动开始时间 <small>选填，支持按今天/近7天/本周末及自选日期筛选</small></span>
            <DateTimePicker
              v-model="form.eventStartAt"
              mode="datetime"
              placeholder="选择开始时间"
              aria-label="活动开始时间"
            />
          </div>
          <div class="form-field">
            <span>活动结束时间 <small>选填，到期自动标记已结束</small></span>
            <DateTimePicker
              v-model="form.eventEndAt"
              mode="datetime"
              placeholder="选择结束时间"
              aria-label="活动结束时间"
            />
          </div>
        </div>

        <div class="form-field">
          <span>招募截止时间 <small>选填，到期自动停止招募</small></span>
          <DateTimePicker
            v-model="form.deadline"
            mode="datetime"
            placeholder="选择截止时间"
            aria-label="招募截止时间"
          />
        </div>

        <label>
          <span>联系方式</span>
          <input
            v-model="form.contact"
            minlength="2"
            maxlength="100"
            required
            :class="{ 'input-invalid': Boolean(contactError) }"
            :aria-invalid="contactError ? 'true' : undefined"
            placeholder="微信号或手机号，仅在申请通过后向申请人展示"
            @blur="touched.contact = true"
          />
          <div class="field-meta-row">
            <span v-if="contactError" class="field-error" role="alert">{{ contactError }}</span>
          </div>
        </label>

        <label>
          <span>公告 <small>选填，仅已通过成员可见</small></span>
          <textarea
            v-model="form.teamNotice"
            rows="2"
            maxlength="500"
            placeholder="例如：周六早 8:20 在方肇周体育馆东门集合，穿浅色衣服"
          />
        </label>

        <label>
          <span>备注 <small>选填</small></span>
          <textarea
            v-model="form.notes"
            rows="3"
            maxlength="1000"
            placeholder="例如：雨天顺延、自带球拍、费用 AA"
          />
        </label>

        <ImageUpload v-model="form.imageUrl" />

        <div class="form-actions">
          <button type="button" class="button secondary ui-inline" @click="router.back()">取消</button>
          <button class="button warm-button ui-inline" :disabled="submitting">
            <Save :size="17" />
            {{ submitting ? "正在保存…" : editId ? "保存修改" : "发布邀请" }}
          </button>
        </div>
      </form>
    </template>
  </div>
</template>

