<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from "vue";
import { CalendarDays, ChevronLeft, ChevronRight, X } from "lucide-vue-next";

const props = withDefaults(
  defineProps<{
    modelValue: string;
    mode?: "datetime" | "date";
    variant?: "field" | "pill";
    placeholder?: string;
    ariaLabel?: string;
  }>(),
  {
    mode: "datetime",
    variant: "field",
    placeholder: "",
    ariaLabel: "选择时间",
  },
);

const emit = defineEmits<{
  "update:modelValue": [value: string];
}>();

const open = ref(false);
const triggerRef = ref<HTMLElement | null>(null);
const popoverRef = ref<HTMLElement | null>(null);
const hourListRef = ref<HTMLElement | null>(null);
const minuteListRef = ref<HTMLElement | null>(null);
const popStyle = ref<Record<string, string>>({});

const viewYear = ref(new Date().getFullYear());
const viewMonth = ref(new Date().getMonth()); // 0-indexed
const draftDate = ref(""); // YYYY-MM-DD
const draftHour = ref("12");
const draftMinute = ref("00");

const weekdays = ["日", "一", "二", "三", "四", "五", "六"];
const hours = Array.from({ length: 24 }, (_, i) => String(i).padStart(2, "0"));
const minutes = Array.from({ length: 60 }, (_, i) => String(i).padStart(2, "0"));

const pad = (n: number) => String(n).padStart(2, "0");

function todayYMD() {
  const d = new Date();
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
}

function parseValue(val: string) {
  if (!val) return null;
  const [datePart, timePart] = val.split("T");
  const dateMatch = /^(\d{4})-(\d{2})-(\d{2})$/.exec(datePart || "");
  if (!dateMatch) return null;
  const [, y, m, d] = dateMatch;
  if (props.mode === "date") {
    return { y: Number(y), m: Number(m) - 1, d: Number(d), hh: "00", mm: "00", ymd: datePart };
  }
  const timeMatch = /^(\d{2}):(\d{2})/.exec(timePart || "");
  const hh = timeMatch ? timeMatch[1] : "12";
  const mm = timeMatch ? timeMatch[2] : "00";
  return { y: Number(y), m: Number(m) - 1, d: Number(d), hh, mm, ymd: datePart };
}

const displayText = computed(() => {
  const p = parseValue(props.modelValue);
  if (!p) return "";
  if (props.mode === "date") {
    return `${p.m + 1}月${p.d}日`;
  }
  return `${p.y}年${p.m + 1}月${p.d}日 ${p.hh}:${p.mm}`;
});

const defaultPlaceholder = computed(() =>
  props.placeholder || (props.mode === "date" ? "自选日期" : "选择时间"),
);

const calendarDays = computed(() => {
  const first = new Date(viewYear.value, viewMonth.value, 1);
  const startOffset = first.getDay();
  const daysInMonth = new Date(viewYear.value, viewMonth.value + 1, 0).getDate();
  const prevDays = new Date(viewYear.value, viewMonth.value, 0).getDate();
  const cells: { ymd: string; day: number; outside: boolean }[] = [];

  for (let i = startOffset - 1; i >= 0; i--) {
    const dt = new Date(viewYear.value, viewMonth.value - 1, prevDays - i);
    cells.push({
      ymd: `${dt.getFullYear()}-${pad(dt.getMonth() + 1)}-${pad(dt.getDate())}`,
      day: dt.getDate(),
      outside: true,
    });
  }
  for (let d = 1; d <= daysInMonth; d++) {
    cells.push({
      ymd: `${viewYear.value}-${pad(viewMonth.value + 1)}-${pad(d)}`,
      day: d,
      outside: false,
    });
  }
  const remainder = cells.length % 7;
  if (remainder > 0) {
    const add = 7 - remainder;
    for (let d = 1; d <= add; d++) {
      const dt = new Date(viewYear.value, viewMonth.value + 1, d);
      cells.push({
        ymd: `${dt.getFullYear()}-${pad(dt.getMonth() + 1)}-${pad(dt.getDate())}`,
        day: dt.getDate(),
        outside: true,
      });
    }
  }
  return cells;
});

function getHeaderBottom() {
  const header = document.querySelector(".site-header");
  if (!header) return 76;
  return Math.max(0, header.getBoundingClientRect().bottom);
}

function positionPopover() {
  const el = triggerRef.value;
  if (!el) return;
  const rect = el.getBoundingClientRect();
  const headerBottom = getHeaderBottom();
  const popWidth = props.mode === "datetime" ? 396 : 284;
  const popHeight = props.mode === "datetime" ? 344 : 332;
  const vw = window.innerWidth;
  const vh = window.innerHeight;
  let left = rect.left;
  if (left + popWidth > vw - 12) left = Math.max(12, vw - popWidth - 12);
  let top = rect.bottom + 8;
  const minTop = headerBottom + 8;
  if (top + popHeight > vh - 12 && rect.top - popHeight - 8 >= minTop) {
    top = rect.top - popHeight - 8;
  } else if (top + popHeight > vh - 12) {
    top = Math.max(minTop, vh - popHeight - 12);
  } else if (top < minTop) {
    top = minTop;
  }
  popStyle.value = {
    top: `${Math.round(top)}px`,
    left: `${Math.round(left)}px`,
    maxWidth: `calc(100vw - 24px)`,
  };
}

function scrollSelectedTime() {
  if (props.mode !== "datetime") return;
  nextTick(() => {
    const scrollCol = (container: HTMLElement | null) => {
      if (!container) return;
      const active = container.querySelector(".dtp-time-item.selected") as HTMLElement | null;
      if (active) {
        container.scrollTop = Math.max(0, active.offsetTop - container.clientHeight / 2 + active.offsetHeight / 2);
      }
    };
    scrollCol(hourListRef.value);
    scrollCol(minuteListRef.value);
  });
}

function openPicker() {
  if (open.value) {
    open.value = false;
    return;
  }
  const parsed = parseValue(props.modelValue);
  if (parsed) {
    viewYear.value = parsed.y;
    viewMonth.value = parsed.m;
    draftDate.value = parsed.ymd;
    draftHour.value = parsed.hh;
    draftMinute.value = parsed.mm;
  } else {
    const now = new Date();
    viewYear.value = now.getFullYear();
    viewMonth.value = now.getMonth();
    draftDate.value = todayYMD();
    draftHour.value = pad((now.getHours() + 1) % 24);
    draftMinute.value = "00";
  }
  open.value = true;
  nextTick(() => {
    positionPopover();
    scrollSelectedTime();
  });
}

function prevMonth() {
  if (viewMonth.value === 0) {
    viewMonth.value = 11;
    viewYear.value -= 1;
  } else {
    viewMonth.value -= 1;
  }
}

function nextMonth() {
  if (viewMonth.value === 11) {
    viewMonth.value = 0;
    viewYear.value += 1;
  } else {
    viewMonth.value += 1;
  }
}

function selectDay(cell: { ymd: string; outside: boolean }) {
  draftDate.value = cell.ymd;
  if (cell.outside) {
    const [y, m] = cell.ymd.split("-");
    viewYear.value = Number(y);
    viewMonth.value = Number(m) - 1;
  }
  if (props.mode === "date") {
    emit("update:modelValue", cell.ymd);
    open.value = false;
  }
}

function pickToday() {
  const t = todayYMD();
  const now = new Date();
  viewYear.value = now.getFullYear();
  viewMonth.value = now.getMonth();
  draftDate.value = t;
  if (props.mode === "date") {
    emit("update:modelValue", t);
    open.value = false;
  }
}

function confirm() {
  if (!draftDate.value) {
    open.value = false;
    return;
  }
  if (props.mode === "date") {
    emit("update:modelValue", draftDate.value);
  } else {
    emit("update:modelValue", `${draftDate.value}T${draftHour.value}:${draftMinute.value}`);
  }
  open.value = false;
}

function clearValue() {
  emit("update:modelValue", "");
  open.value = false;
}

function onDocMouseDown(e: MouseEvent) {
  if (!open.value) return;
  const target = e.target as Node;
  if (triggerRef.value?.contains(target) || popoverRef.value?.contains(target)) return;
  open.value = false;
}

function onDocKeyDown(e: KeyboardEvent) {
  if (open.value && e.key === "Escape") {
    e.stopPropagation();
    open.value = false;
  }
}

function onWindowReflow(event?: Event) {
  if (!open.value) return;
  if (
    event?.type === "scroll" &&
    event.target instanceof Node &&
    popoverRef.value?.contains(event.target)
  ) {
    return;
  }
  const el = triggerRef.value;
  if (el) {
    const rect = el.getBoundingClientRect();
    const headerBottom = getHeaderBottom();
    if (rect.bottom <= headerBottom || rect.top >= window.innerHeight) {
      open.value = false;
      return;
    }
  }
  positionPopover();
}

watch(open, (isOpen) => {
  if (isOpen) {
    document.addEventListener("mousedown", onDocMouseDown);
    document.addEventListener("keydown", onDocKeyDown);
    window.addEventListener("resize", onWindowReflow);
    window.addEventListener("scroll", onWindowReflow, true);
  } else {
    document.removeEventListener("mousedown", onDocMouseDown);
    document.removeEventListener("keydown", onDocKeyDown);
    window.removeEventListener("resize", onWindowReflow);
    window.removeEventListener("scroll", onWindowReflow, true);
  }
});

onBeforeUnmount(() => {
  document.removeEventListener("mousedown", onDocMouseDown);
  document.removeEventListener("keydown", onDocKeyDown);
  window.removeEventListener("resize", onWindowReflow);
  window.removeEventListener("scroll", onWindowReflow, true);
});
</script>

<template>
  <div
    ref="triggerRef"
    class="dtp-wrap"
    :class="[`dtp-${variant}`, { open, 'has-value': Boolean(modelValue) }]"
  >
    <button
      v-if="variant === 'pill'"
      type="button"
      class="filter-pill dtp-pill-trigger"
      :aria-pressed="Boolean(modelValue)"
      :aria-expanded="open"
      :aria-label="ariaLabel"
      @click="openPicker"
    >
      <CalendarDays :size="14" aria-hidden="true" />
      <span>{{ displayText || defaultPlaceholder }}</span>
    </button>

    <button
      v-else
      type="button"
      class="dtp-field-trigger"
      :aria-expanded="open"
      :aria-label="ariaLabel"
      @click="openPicker"
    >
      <span class="dtp-field-text" :class="{ placeholder: !displayText }">
        {{ displayText || defaultPlaceholder }}
      </span>
      <CalendarDays :size="16" class="dtp-field-icon" aria-hidden="true" />
    </button>

    <button
      v-if="modelValue"
      type="button"
      class="dtp-clear-btn"
      :class="{ 'dtp-clear-pill': variant === 'pill' }"
      :aria-label="`清除${ariaLabel}`"
      title="清除时间"
      @click.stop="clearValue"
    >
      <X :size="variant === 'pill' ? 13 : 16" :stroke-width="2.4" aria-hidden="true" />
    </button>
  </div>

  <Teleport to="body">
    <Transition name="menu">
      <div
        v-if="open"
        ref="popoverRef"
        class="dtp-popover"
        :class="{ 'dtp-has-time': mode === 'datetime' }"
        :style="popStyle"
        role="dialog"
        :aria-label="ariaLabel"
      >
        <div class="dtp-body">
          <div class="dtp-calendar">
            <div class="dtp-cal-head">
              <button type="button" class="dtp-nav-btn" aria-label="上个月" @click="prevMonth">
                <ChevronLeft :size="16" />
              </button>
              <strong>{{ viewYear }}年{{ viewMonth + 1 }}月</strong>
              <button type="button" class="dtp-nav-btn" aria-label="下个月" @click="nextMonth">
                <ChevronRight :size="16" />
              </button>
            </div>
            <div class="dtp-weekdays">
              <span v-for="w in weekdays" :key="w">{{ w }}</span>
            </div>
            <div class="dtp-days">
              <button
                v-for="cell in calendarDays"
                :key="cell.ymd"
                type="button"
                class="dtp-day"
                :class="{
                  outside: cell.outside,
                  today: cell.ymd === todayYMD(),
                  selected: cell.ymd === draftDate,
                }"
                @click="selectDay(cell)"
              >
                {{ cell.day }}
              </button>
            </div>
          </div>

          <div v-if="mode === 'datetime'" class="dtp-time-panel">
            <div class="dtp-time-col">
              <div class="dtp-time-label">小时</div>
              <div ref="hourListRef" class="dtp-time-list">
                <button
                  v-for="h in hours"
                  :key="h"
                  type="button"
                  class="dtp-time-item"
                  :class="{ selected: h === draftHour }"
                  @click="draftHour = h"
                >
                  {{ h }}
                </button>
              </div>
            </div>
            <div class="dtp-time-col">
              <div class="dtp-time-label">分钟</div>
              <div ref="minuteListRef" class="dtp-time-list">
                <button
                  v-for="m in minutes"
                  :key="m"
                  type="button"
                  class="dtp-time-item"
                  :class="{ selected: m === draftMinute }"
                  @click="draftMinute = m"
                >
                  {{ m }}
                </button>
              </div>
            </div>
          </div>
        </div>

        <div class="dtp-footer">
          <button type="button" class="dtp-link-btn" @click="pickToday">今天</button>
          <div class="dtp-footer-right">
            <button v-if="modelValue" type="button" class="dtp-link-btn danger" @click="clearValue">
              清空
            </button>
            <button v-if="mode === 'datetime'" type="button" class="button button-small dtp-confirm-btn" @click="confirm">
              确定
            </button>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<style scoped>
.dtp-wrap {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.dtp-field {
  display: flex;
  width: 100%;
}

.dtp-field-trigger {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  min-height: 44px;
  padding: 9px 12px;
  border: 1px solid var(--line);
  border-radius: var(--radius-small);
  background: var(--surface);
  color: var(--ink);
  font-size: 14px;
  font-weight: 400;
  text-align: left;
  cursor: pointer;
  transition: border-color 0.2s ease, box-shadow 0.2s ease;
}

.dtp-field-trigger:hover {
  border-color: var(--line-dark);
}

.dtp-field.open .dtp-field-trigger,
.dtp-field-trigger:focus-visible {
  outline: none;
  border-color: var(--primary);
  box-shadow: 0 0 0 3px rgba(107, 50, 119, 0.12);
}

.dtp-field-text {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.dtp-field-text.placeholder {
  color: #a2aaa4;
}

.dtp-field-icon {
  flex: none;
  color: var(--muted);
}

.dtp-pill {
  gap: 6px;
}

.dtp-pill.has-value .dtp-pill-trigger {
  color: var(--primary-dark);
  background: var(--primary-soft);
  border-color: rgba(107, 50, 119, 0.28);
  font-weight: 500;
}

.dtp-clear-btn {
  flex: none;
  display: inline-grid;
  place-items: center;
  width: 40px;
  height: 40px;
  padding: 0;
  border-radius: 10px;
  border: 1px solid rgba(217, 45, 32, 0.28);
  background: #fef3f2;
  color: #d92d20;
  cursor: pointer;
  transition: background-color 0.16s ease, border-color 0.16s ease, color 0.16s ease;
}

.dtp-clear-btn:hover {
  background: #fee4e2;
  border-color: rgba(217, 45, 32, 0.5);
  color: #b42318;
}

.dtp-clear-btn.dtp-clear-pill {
  width: 28px;
  height: 28px;
  border-radius: 8px;
}

.dtp-popover {
  position: fixed;
  z-index: 45;
  background: #ffffff;
  border: 1px solid #e6dce8;
  border-radius: 14px;
  box-shadow: 0 18px 42px rgba(45, 24, 52, 0.16);
  overflow: hidden;
  font-size: 13px;
  color: var(--ink);
}

.dtp-body {
  display: flex;
  align-items: stretch;
}

.dtp-calendar {
  width: 276px;
  padding: 12px 14px;
}

.dtp-cal-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 10px;
}

.dtp-cal-head strong {
  font-size: 14px;
  font-weight: 700;
  color: var(--ink);
}

.dtp-nav-btn {
  display: inline-grid;
  place-items: center;
  width: 28px;
  height: 28px;
  padding: 0;
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: var(--ink-soft);
  cursor: pointer;
}

.dtp-nav-btn:hover {
  background: var(--primary-pale);
  color: var(--primary);
}

.dtp-weekdays {
  display: grid;
  grid-template-columns: repeat(7, 1fr);
  margin-bottom: 4px;
  text-align: center;
  font-size: 11px;
  color: var(--muted);
}

.dtp-days {
  display: grid;
  grid-template-columns: repeat(7, 1fr);
  gap: 2px;
}

.dtp-day {
  height: 32px;
  padding: 0;
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: var(--ink);
  font-size: 13px;
  cursor: pointer;
  transition: background-color 0.12s ease, color 0.12s ease;
}

.dtp-day:hover {
  background: var(--primary-pale);
  color: var(--primary-dark);
}

.dtp-day.outside {
  color: #c2b8c6;
}

.dtp-day.today {
  font-weight: 700;
  color: var(--primary);
  box-shadow: inset 0 0 0 1px rgba(107, 50, 119, 0.35);
}

.dtp-day.selected {
  background: var(--primary);
  color: #ffffff;
  font-weight: 600;
  box-shadow: none;
}

.dtp-time-panel {
  display: grid;
  grid-template-columns: 60px 60px;
  border-left: 1px solid #f0e8f2;
  background: #fcfafd;
}

.dtp-time-col {
  display: flex;
  flex-direction: column;
  height: 274px;
}

.dtp-time-col + .dtp-time-col {
  border-left: 1px solid #f0e8f2;
}

.dtp-time-label {
  flex: none;
  padding: 10px 0 6px;
  text-align: center;
  font-size: 11px;
  font-weight: 700;
  color: var(--muted);
  border-bottom: 1px solid #f0e8f2;
  background: #f7f2f8;
}

.dtp-time-list {
  flex: 1;
  overflow-y: auto;
  padding: 4px;
  display: grid;
  gap: 2px;
  scrollbar-width: thin;
}

.dtp-time-item {
  height: 30px;
  min-height: 30px;
  padding: 0;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: var(--ink-soft);
  font-size: 13px;
  font-variant-numeric: tabular-nums;
  cursor: pointer;
}

.dtp-time-item:hover {
  background: var(--primary-pale);
  color: var(--primary-dark);
}

.dtp-time-item.selected {
  background: var(--primary);
  color: #ffffff;
  font-weight: 600;
}

.dtp-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 9px 14px;
  border-top: 1px solid #f0e8f2;
  background: #ffffff;
}

.dtp-footer-right {
  display: flex;
  align-items: center;
  gap: 10px;
}

.dtp-link-btn {
  padding: 4px 8px;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: var(--primary);
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
}

.dtp-link-btn:hover {
  background: var(--primary-pale);
}

.dtp-link-btn.danger {
  color: #d92d20;
}

.dtp-link-btn.danger:hover {
  background: #fef3f2;
}

.dtp-confirm-btn {
  min-height: 30px;
  padding: 4px 14px;
  font-size: 12px;
}

@media (max-width: 440px) {
  .dtp-body {
    flex-direction: column;
  }
  .dtp-calendar {
    width: 100%;
  }
  .dtp-time-panel {
    grid-template-columns: 1fr 1fr;
    border-left: 0;
    border-top: 1px solid #f0e8f2;
  }
  .dtp-time-col {
    height: 150px;
  }
}
</style>
