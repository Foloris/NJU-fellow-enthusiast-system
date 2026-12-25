<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { ArrowRight, RefreshCw } from "lucide-vue-next";
import { AUTH_SCENES } from "@/data/authScenes";
import { auth } from "@/stores/auth";
import { notify } from "@/stores/toast";
import type { RegistrationConfig } from "@/types";

type AuthTab = "login" | "register" | "reset";

function parseTab(value: unknown): AuthTab {
  if (value === "register") return "register";
  if (value === "reset") return "reset";
  return "login";
}

const route = useRoute();
const router = useRouter();
const tab = ref<AuthTab>(parseTab(route.query.tab));
const sceneIndex = ref(Math.floor(Math.random() * AUTH_SCENES.length));
const currentScene = computed(() => AUTH_SCENES[sceneIndex.value]);
const scrimClass = computed(() =>
  currentScene.value.scrim ? `scrim-${currentScene.value.scrim}` : "",
);
const preloadedScenes = new Set<string>();
function preloadScene(index: number) {
  const src = AUTH_SCENES[index % AUTH_SCENES.length]?.image;
  if (!src || preloadedScenes.has(src)) return;
  preloadedScenes.add(src);
  const img = new Image();
  img.src = src;
}
function nextScene() {
  sceneIndex.value = (sceneIndex.value + 1) % AUTH_SCENES.length;
  preloadScene(sceneIndex.value + 1);
}
const submitting = ref(false);
const confirmPasswordInput = ref<HTMLInputElement | null>(null);
const registrationConfig = ref<RegistrationConfig | null>(null);
const configError = ref("");
const emailSending = ref(false);
const resendAt = ref(0);
const codeExpiresAt = ref(0);
const sentEmail = ref("");
const clock = ref(Date.now());
let clockTimer: ReturnType<typeof setInterval> | undefined;
const form = reactive({
  username: "",
  password: "",
  confirmPassword: "",
  nickname: "",
  email: "",
  emailCode: "",
});
const normalizedEmail = computed(() => form.email.trim().toLowerCase());
const emailValid = computed(() => {
  const parts = normalizedEmail.value.split("@");
  return parts.length === 2 && parts[0].length > 0 &&
    !/\s/.test(normalizedEmail.value) && parts[1] === registrationConfig.value?.emailDomain;
});
const resendSeconds = computed(() => Math.max(0, Math.ceil((resendAt.value - clock.value) / 1000)));
const codeExpired = computed(() => codeExpiresAt.value > 0 && clock.value >= codeExpiresAt.value);
const canSendCode = computed(() => emailValid.value && registrationConfig.value?.emailDeliveryAvailable &&
  !emailSending.value && !submitting.value && resendSeconds.value === 0);
const title = computed(() => {
  if (tab.value === "register") return "从一个校园身份开始";
  if (tab.value === "reset") return "重置校园账号密码";
  return "欢迎回来，继续遇见同好";
});
const passwordMismatch = computed(
  () =>
    (tab.value === "register" || tab.value === "reset") &&
    form.confirmPassword.length > 0 &&
    form.password !== form.confirmPassword,
);

watch(normalizedEmail, () => { form.emailCode = ""; });

function syncClock() { clock.value = Date.now(); }

async function loadRegistrationConfig() {
  configError.value = "";
  try { registrationConfig.value = await auth.registrationConfig(); }
  catch { configError.value = "邮箱配置加载失败，请刷新页面重试。"; }
}

async function sendCode() {
  if (!canSendCode.value) return;
  emailSending.value = true;
  const recipient = normalizedEmail.value;
  try {
    const result =
      tab.value === "reset"
        ? await auth.sendPasswordResetCode(recipient)
        : await auth.sendEmailCode(recipient);
    syncClock();
    resendAt.value = clock.value + result.retryAfter * 1000;
    codeExpiresAt.value = clock.value + result.expiresIn * 1000;
    sentEmail.value = recipient;
    form.emailCode = "";
    notify(result.message);
  } catch (error) {
    notify(error instanceof Error ? error.message : "验证码发送失败，请稍后重试", "error");
  } finally { emailSending.value = false; }
}

onMounted(() => {
  preloadScene(sceneIndex.value + 1);
  void loadRegistrationConfig();
  clockTimer = setInterval(syncClock, 1000);
  document.addEventListener("visibilitychange", syncClock);
});
onBeforeUnmount(() => {
  if (clockTimer) clearInterval(clockTimer);
  document.removeEventListener("visibilitychange", syncClock);
});

watch(
  () => route.query.tab,
  (value) => {
    tab.value = parseTab(value);
  },
);

function switchTab(value: AuthTab) {
  form.confirmPassword = "";
  form.emailCode = "";
  if (value === "reset") {
    form.password = "";
  }
  tab.value = value;
  router.replace({ query: { ...route.query, tab: value === "login" ? undefined : value } });
}

async function submit() {
  if (submitting.value || emailSending.value) return;
  if ((tab.value === "register" || tab.value === "reset") && !emailValid.value) {
    notify("请填写允许后缀的校园邮箱", "error");
    return;
  }
  if ((tab.value === "register" || tab.value === "reset") && form.password !== form.confirmPassword) {
    notify("两次输入的密码不一致，请重新确认", "error");
    confirmPasswordInput.value?.focus();
    return;
  }
  submitting.value = true;
  try {
    if (tab.value === "reset") {
      await auth.resetPassword(normalizedEmail.value, form.emailCode.trim(), form.password);
      form.password = "";
      form.confirmPassword = "";
      form.emailCode = "";
      notify("密码已重置，请使用新密码登录");
      switchTab("login");
      return;
    }
    if (tab.value === "login") {
      await auth.login(form.username, form.password);
      notify("欢迎回来");
    } else {
      await auth.register(form.username, form.password, form.nickname, normalizedEmail.value, form.emailCode.trim());
      notify("账号创建成功，欢迎加入");
    }
    const requestedRedirect = route.query.redirect;
    const redirect = typeof requestedRedirect === "string" &&
      requestedRedirect.startsWith("/") && !requestedRedirect.startsWith("//") &&
      router.resolve(requestedRedirect).name !== "login" ? requestedRedirect : "/";
    await router.replace(redirect);
  } catch (error) {
    notify(error instanceof Error ? error.message : "操作失败", "error");
  } finally {
    submitting.value = false;
  }
}
</script>

<template>
  <div class="auth-page">
    <section class="auth-story">
      <Transition name="auth-scene-fade">
        <img
          :key="currentScene.image"
          class="auth-scene-bg"
          :src="currentScene.image"
          :alt="currentScene.location"
          decoding="async"
        />
      </Transition>
      <div class="auth-scene-scrim" :class="scrimClass" aria-hidden="true" />

      <div class="auth-scene-top">
        <span class="auth-scene-brand">搭个伴 · NJU</span>
        <button type="button" class="auth-scene-switch" @click="nextScene" aria-label="换一幅景">
          <RefreshCw :size="13" /> 换一幅景
        </button>
      </div>

      <div class="auth-glass-card">
        <h1>{{ currentScene.quote }}</h1>
        <p class="auth-glass-sub">{{ currentScene.subtitle }}</p>
        <div class="auth-glass-tags">
          <span v-for="item in currentScene.tags" :key="item">· {{ item }}</span>
        </div>
      </div>
    </section>

    <section class="auth-form-wrap">
      <div class="auth-card">
        <div class="auth-tabs" role="tablist" aria-label="登录或注册">
          <button
            type="button"
            role="tab"
            :aria-selected="tab === 'login'"
            :class="{ active: tab === 'login' }"
            @click="switchTab('login')"
          >
            登录
          </button>
          <button
            type="button"
            role="tab"
            :aria-selected="tab === 'register'"
            :class="{ active: tab === 'register' }"
            @click="switchTab('register')"
          >
            注册
          </button>
        </div>
        <Transition name="auth-panel-fade" mode="out-in">
          <div :key="tab" class="auth-panel-body">
            <h2>{{ title }}</h2>
            <p class="muted">
          {{
            tab === "login"
              ? "输入账号密码，继续上次的对话。"
              : tab === "reset"
                ? "通过已绑定的校园邮箱接收验证码并重设密码。"
                : "创建账号即可分享和寻找搭子。"
          }}
        </p>
        <form class="stack-form ui-stack" @submit.prevent="submit">
          <label v-if="tab === 'register'">
            <span>昵称</span>
            <input v-model="form.nickname" maxlength="30" required placeholder="大家怎么称呼你？" />
          </label>
          <label v-if="tab !== 'reset'">
            <span>账号</span>
            <input
              v-model="form.username"
              minlength="3"
              maxlength="24"
              required
              autocomplete="username"
              placeholder="中英文、数字或下划线"
            />
          </label>
          <div v-if="tab === 'register' || tab === 'reset'" class="registration-email">
            <label for="registration-email">{{ tab === "reset" ? "已绑定校园邮箱" : "校园邮箱" }}</label>
            <div class="email-code-row">
              <input
                id="registration-email"
                v-model="form.email"
                type="email"
                maxlength="254"
                required
                autocomplete="email"
                :readonly="emailSending"
                :placeholder="registrationConfig ? `请输入 @${registrationConfig.emailDomain} 邮箱` : '请输入校园邮箱'"
                aria-describedby="email-domain-hint"
              />
              <button class="button secondary email-code-button ui-inline" type="button" :disabled="!canSendCode" @click="sendCode">
                {{ emailSending ? "发送中…" : resendSeconds > 0 ? `${resendSeconds}秒后重发` : "发送验证码" }}
              </button>
            </div>
            <small id="email-domain-hint" class="email-help">
              {{
                registrationConfig
                  ? `目前仅支持 @${registrationConfig.emailDomain}，验证码有效期${tab === "reset" ? "5分钟" : "60秒"}。`
                  : configError || "正在加载邮箱配置…"
              }}
            </small>
            <small v-if="registrationConfig && !registrationConfig.emailDeliveryAvailable" class="password-error" role="status">
              邮件发送服务尚未配置，请联系管理员。
            </small>
            <small v-if="sentEmail === normalizedEmail && codeExpiresAt" class="email-help" role="status">
              {{ codeExpired ? "验证码已过期，请重新发送。" : `验证码已发送至 ${sentEmail}，请检查收件箱或垃圾邮件。` }}
            </small>
          </div>
          <label v-if="tab === 'register' || tab === 'reset'">
            <span>邮箱验证码</span>
            <input
              v-model="form.emailCode"
              inputmode="numeric"
              autocomplete="one-time-code"
              pattern="[0-9]{6}"
              minlength="6"
              maxlength="6"
              required
              placeholder="请输入6位邮箱验证码"
            />
          </label>
          <label>
            <span class="password-label-row">
              <span>{{ tab === "reset" ? "新密码" : "密码" }}</span>
              <button
                v-if="tab === 'login'"
                type="button"
                class="forgot-password-link"
                @click="switchTab('reset')"
              >
                忘记密码？
              </button>
            </span>
            <input
              v-model="form.password"
              type="password"
              minlength="8"
              maxlength="72"
              required
              :autocomplete="tab === 'login' ? 'current-password' : 'new-password'"
              placeholder="至少 8 位"
            />
          </label>
          <label v-if="tab === 'register' || tab === 'reset'">
            <span>{{ tab === "reset" ? "确认新密码" : "确认密码" }}</span>
            <input
              ref="confirmPasswordInput"
              v-model="form.confirmPassword"
              type="password"
              minlength="8"
              maxlength="72"
              required
              autocomplete="new-password"
              placeholder="请再次输入密码"
              :aria-invalid="passwordMismatch ? 'true' : undefined"
              :aria-describedby="passwordMismatch ? 'confirm-password-error' : undefined"
            />
            <div class="password-error-slot">
              <small v-if="passwordMismatch" id="confirm-password-error" class="password-error" role="alert">
                两次输入的密码不一致
              </small>
            </div>
          </label>
          <button class="button auth-submit ui-inline" :disabled="submitting || emailSending">
            {{ submitting ? "请稍候…" : tab === "login" ? "登录" : tab === "reset" ? "重置密码" : "创建账号" }}
            <ArrowRight :size="18" />
          </button>
        </form>
        <p v-if="tab === 'reset'" class="demo-hint">
          想起密码了？
          <button type="button" class="forgot-password-link" @click="switchTab('login')">返回登录</button>
        </p>
            <p v-else-if="tab === 'login'" class="demo-hint">
              本地演示账号：<code>linzhi / Demo123!</code>
            </p>
          </div>
        </Transition>
      </div>
    </section>
  </div>
</template>

<style scoped>
.password-error {
  color: #b42318;
}
.password-error-slot {
  min-height: 18px;
  display: flex;
  align-items: center;
}
.registration-email { display: flex; flex-direction: column; gap: 7px; }
.email-code-row { display: flex; align-items: stretch; gap: 8px; }
.email-code-row input { flex: 1; min-width: 0; }
.email-code-button { flex-shrink: 0; padding: 10px 12px; white-space: nowrap; font-size: 12px; }
.email-help { color: var(--muted); font-size: 11px; font-weight: 400; overflow-wrap: anywhere; }
.password-label-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}
.forgot-password-link {
  border: 0;
  padding: 0;
  background: transparent;
  color: var(--primary);
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
}
.forgot-password-link:hover {
  color: var(--primary-dark);
  text-decoration: underline;
}
</style>

