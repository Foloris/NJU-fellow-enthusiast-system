import { reactive } from "vue";

export type ConfirmOptions = {
  title: string;
  message: string;
  confirmText?: string;
  cancelText?: string;
  danger?: boolean;
};

type ConfirmState = {
  open: boolean;
  title: string;
  message: string;
  confirmText: string;
  cancelText: string;
  danger: boolean;
};

export const confirmState = reactive<ConfirmState>({
  open: false,
  title: "确认操作",
  message: "",
  confirmText: "确认",
  cancelText: "取消",
  danger: false,
});

let resolver: ((accepted: boolean) => void) | null = null;

export function confirmDialog(options: ConfirmOptions): Promise<boolean> {
  if (resolver) {
    resolver(false);
    resolver = null;
  }
  confirmState.title = options.title;
  confirmState.message = options.message;
  confirmState.confirmText = options.confirmText ?? "确认";
  confirmState.cancelText = options.cancelText ?? "取消";
  confirmState.danger = Boolean(options.danger);
  confirmState.open = true;
  return new Promise<boolean>((resolve) => {
    resolver = resolve;
  });
}

export function resolveConfirm(accepted: boolean) {
  confirmState.open = false;
  if (resolver) {
    const done = resolver;
    resolver = null;
    done(accepted);
  }
}
