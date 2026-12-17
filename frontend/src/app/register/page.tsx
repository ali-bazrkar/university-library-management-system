"use client";

import type { FormEvent } from "react";
import { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { ApiError } from "@/lib/api";
import { useAuth } from "@/lib/auth";
import { useToast } from "@/components/Toast";

export default function RegisterPage() {
  const { user, loading, register } = useAuth();
  const router = useRouter();
  const toast = useToast();
  const [name, setName] = useState("");
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    if (!loading && user) router.replace("/");
  }, [user, loading, router]);

  const onSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setError("");
    if (!name.trim() || !username.trim() || password.length < 4) {
      setError("نام، نام کاربری و رمز (حداقل ۴ کاراکتر) الزامی است");
      return;
    }
    setBusy(true);
    try {
      await register(name.trim(), username.trim(), password);
      toast("ثبت‌نام با موفقیت انجام شد");
      router.push("/");
    } catch (err: unknown) {
      setError(err instanceof ApiError ? err.message : "ثبت‌نام ناموفق بود");
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="mx-auto max-w-md animate-fade-up">
      <form
        onSubmit={onSubmit}
        className="rounded-2xl bg-white/80 p-6 shadow-lg shadow-[var(--navy)]/10"
      >
        <h1 className="mb-1 text-2xl font-bold text-[var(--navy)]">ثبت‌نام عضو</h1>
        <p className="mb-6 text-sm text-[var(--navy)]/60">
          حساب جدید با نقش عضو ساخته می‌شود
        </p>
        <label className="mb-4 block text-sm">
          <span className="mb-1.5 block text-[var(--navy)]/80">نام</span>
          <input
            value={name}
            onChange={(e) => setName(e.target.value)}
            className="w-full rounded-xl border border-[var(--navy)]/15 bg-[var(--cream)] px-3 py-2.5"
          />
        </label>
        <label className="mb-4 block text-sm">
          <span className="mb-1.5 block text-[var(--navy)]/80">نام کاربری</span>
          <input
            value={username}
            onChange={(e) => setUsername(e.target.value)}
            className="w-full rounded-xl border border-[var(--navy)]/15 bg-[var(--cream)] px-3 py-2.5"
            autoComplete="username"
          />
        </label>
        <label className="mb-4 block text-sm">
          <span className="mb-1.5 block text-[var(--navy)]/80">رمز عبور</span>
          <input
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            className="w-full rounded-xl border border-[var(--navy)]/15 bg-[var(--cream)] px-3 py-2.5"
            autoComplete="new-password"
          />
        </label>
        {error && (
          <p className="mb-4 rounded-xl bg-red-50 px-3 py-2 text-sm text-red-700">
            {error}
          </p>
        )}
        <button
          type="submit"
          disabled={busy}
          className="w-full rounded-xl bg-[var(--gold)] py-2.5 font-medium text-[var(--navy)] transition hover:brightness-105 disabled:opacity-50"
        >
          ثبت‌نام
        </button>
        <p className="mt-4 text-center text-sm text-[var(--navy)]/70">
          حساب دارید؟{" "}
          <Link href="/login/" className="text-[var(--gold)] hover:underline">
            ورود
          </Link>
        </p>
      </form>
    </div>
  );
}
