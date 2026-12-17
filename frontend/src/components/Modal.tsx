"use client";

import { X } from "lucide-react";
import type { ReactNode } from "react";

export function Modal({
  open,
  title,
  onClose,
  children,
}: {
  open: boolean;
  title: string;
  onClose: () => void;
  children: ReactNode;
}) {
  if (!open) return null;
  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-[var(--navy)]/50 p-4 backdrop-blur-sm">
      <div
        role="dialog"
        className="w-full max-w-md animate-fade-up rounded-2xl bg-[var(--cream)] p-5 shadow-2xl"
      >
        <div className="mb-4 flex items-center justify-between gap-3">
          <h2 className="text-lg font-bold text-[var(--navy)]">{title}</h2>
          <button
            type="button"
            onClick={onClose}
            className="rounded-xl p-1.5 text-[var(--navy)]/70 transition hover:bg-[var(--navy)]/10"
            aria-label="بستن"
          >
            <X className="size-5" />
          </button>
        </div>
        {children}
      </div>
    </div>
  );
}

export function ConfirmDialog({
  open,
  title,
  message,
  confirmLabel = "تأیید",
  onConfirm,
  onClose,
}: {
  open: boolean;
  title: string;
  message: string;
  confirmLabel?: string;
  onConfirm: () => void;
  onClose: () => void;
}) {
  return (
    <Modal open={open} title={title} onClose={onClose}>
      <p className="mb-5 text-sm leading-7 text-[var(--navy)]/80">{message}</p>
      <div className="flex justify-end gap-2">
        <button
          type="button"
          onClick={onClose}
          className="rounded-xl px-4 py-2 text-sm text-[var(--navy)] transition hover:bg-[var(--navy)]/10"
        >
          انصراف
        </button>
        <button
          type="button"
          onClick={onConfirm}
          className="rounded-xl bg-red-700 px-4 py-2 text-sm text-white transition hover:bg-red-800"
        >
          {confirmLabel}
        </button>
      </div>
    </Modal>
  );
}
