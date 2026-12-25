import type { MatePost } from "@/types";

function parseDate(value: string) {
  return new Date(value.includes("T") ? value : `${value.replace(" ", "T")}Z`);
}

function isSameDay(a: Date, b: Date) {
  return (
    a.getFullYear() === b.getFullYear() &&
    a.getMonth() === b.getMonth() &&
    a.getDate() === b.getDate()
  );
}

export function formatDateOnly(value: string) {
  return parseDate(value).toLocaleDateString("zh-CN", {
    month: "numeric",
    day: "numeric",
  });
}

export function formatTimeOnly(value: string) {
  return parseDate(value).toLocaleTimeString("zh-CN", {
    hour: "2-digit",
    minute: "2-digit",
  });
}

export function formatMateTime({ isLongTerm, eventStartAt, eventEndAt }: MatePost) {
  if (isLongTerm) {
    const start = eventStartAt ? formatDateOnly(eventStartAt) : "";
    const end = eventEndAt ? formatDateOnly(eventEndAt) : "";
    if (start && end) {
      const same = isSameDay(parseDate(eventStartAt!), parseDate(eventEndAt!));
      return same ? `长期 · ${start}` : `长期 · ${start} — ${end}`;
    }
    if (start) return `长期 · ${start} 起`;
    if (end) return `长期 · 截至 ${end}`;
    return "长期";
  }

  if (eventStartAt && eventEndAt) {
    const sDate = parseDate(eventStartAt);
    const eDate = parseDate(eventEndAt);
    const start = formatDateTime(eventStartAt);
    if (isSameDay(sDate, eDate)) {
      return `${start} — ${formatTimeOnly(eventEndAt)}`;
    }
    return `${start} — ${formatDateTime(eventEndAt)}`;
  }
  if (eventStartAt) return formatDateTime(eventStartAt);
  if (eventEndAt) return `截至 ${formatDateTime(eventEndAt)}`;
  return "时间待定";
}

export function relativeTime(value: string) {
  const timestamp = new Date(
    value.includes("T") ? value : `${value.replace(" ", "T")}Z`,
  ).getTime();
  const diff = Date.now() - timestamp;
  if (Number.isNaN(timestamp) || diff < 0) return "刚刚";
  const minutes = Math.floor(diff / 60000);
  if (minutes < 1) return "刚刚";
  if (minutes < 60) return `${minutes} 分钟前`;
  const hours = Math.floor(minutes / 60);
  if (hours < 24) return `${hours} 小时前`;
  const days = Math.floor(hours / 24);
  if (days < 7) return `${days} 天前`;
  return new Date(timestamp).toLocaleDateString("zh-CN", {
    month: "short",
    day: "numeric",
  });
}

export function formatDateTime(value: string) {
  const timestamp = new Date(
    value.includes("T") ? value : `${value.replace(" ", "T")}Z`,
  );
  return timestamp.toLocaleString("zh-CN", {
    month: "numeric",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
}

