<script setup lang="ts">
import Modal from "./Modal.vue";
import { confirmState, resolveConfirm } from "@/stores/confirm";
</script>

<template>
  <Modal :open="confirmState.open" :title="confirmState.title" @close="resolveConfirm(false)">
    <div class="confirm-dialog-body">
      <p>{{ confirmState.message }}</p>
      <div class="confirm-dialog-actions">
        <button type="button" class="button secondary button-small" @click="resolveConfirm(false)">
          {{ confirmState.cancelText }}
        </button>
        <button
          type="button"
          class="button button-small"
          :class="confirmState.danger ? 'danger-button' : 'warm-button'"
          @click="resolveConfirm(true)"
        >
          {{ confirmState.confirmText }}
        </button>
      </div>
    </div>
  </Modal>
</template>

<style scoped>
.confirm-dialog-body {
  display: grid;
  gap: 20px;
}

.confirm-dialog-body p {
  margin: 0;
  color: var(--ink-soft);
  font-size: 14px;
  line-height: 1.7;
}

.confirm-dialog-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>
