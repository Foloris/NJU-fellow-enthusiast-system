<script setup lang="ts">
import { onBeforeUnmount, watch } from "vue";
import { X } from "lucide-vue-next";

const props = defineProps<{
  open: boolean;
  title: string;
  width?: string;
}>();

const emit = defineEmits<{
  close: [];
}>();

function onKeyDown(e: KeyboardEvent) {
  if (e.key === "Escape" && props.open) {
    emit("close");
  }
}

watch(
  () => props.open,
  (isOpen) => {
    if (isOpen) document.addEventListener("keydown", onKeyDown);
    else document.removeEventListener("keydown", onKeyDown);
  },
  { immediate: true },
);

onBeforeUnmount(() => {
  document.removeEventListener("keydown", onKeyDown);
});
</script>

<template>
  <Teleport to="body">
    <Transition name="modal">
      <div v-if="open" class="modal-backdrop ui-center" @click.self="emit('close')">
        <section
          class="modal-card"
          :style="{ maxWidth: width || '520px' }"
          role="dialog"
          aria-modal="true"
          :aria-label="title"
        >
          <header class="modal-header ui-between">
            <h2>{{ title }}</h2>
            <button class="icon-button" aria-label="关闭" @click="emit('close')">
              <X :size="20" />
            </button>
          </header>
          <div class="modal-body">
            <slot />
          </div>
        </section>
      </div>
    </Transition>
  </Teleport>
</template>

