"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { BookOpen, LogOut, Library, UserRound } from "lucide-react";
import { useAuth } from "@/lib/auth";

export function Navbar() {
  const { user, logout, loading } = useAuth();
  const pathname = usePathname();
  const router = useRouter();

  const linkClass = (href: string) =>
    `rounded-xl px-3 py-2 text-sm transition hover:bg-white/10 ${
      pathname === href ? "bg-white/15 text-[var(--gold)]" : "text-[var(--cream)]"
    }`;

  return (
    <header className="sticky top-0 z-40 border-b border-white/10 bg-[var(--navy)]/95 backdrop-blur">
      <div className="mx-auto flex max-w-6xl items-center justify-between gap-4 px-4 py-3">
        <Link
          href="/"
          className="flex items-center gap-2 text-[var(--cream)] transition hover:text-[var(--gold)]"
        >
          <BookOpen className="size-6 text-[var(--gold)]" />
          <span className="text-lg font-bold tracking-tight">کتابخانه دانشگاه</span>
        </Link>
        <nav className="flex flex-wrap items-center gap-1">
          <Link href="/" className={linkClass("/")}>
            کتاب‌ها
          </Link>
          {user && (
            <Link href="/loans/" className={linkClass("/loans/")}>
              {user.role === "admin" ? "همه امانت‌ها" : "امانت‌های من"}
            </Link>
          )}
          {user?.role === "admin" && (
            <Link href="/admin/books/" className={linkClass("/admin/books/")}>
              <span className="inline-flex items-center gap-1">
                <Library className="size-4" />
                مدیریت کتاب‌ها
              </span>
            </Link>
          )}
          {!loading && !user && (
            <>
              <Link href="/login/" className={linkClass("/login/")}>
                ورود
              </Link>
              <Link
                href="/register/"
                className="ms-1 rounded-xl bg-[var(--gold)] px-3 py-2 text-sm font-medium text-[var(--navy)] transition hover:brightness-110"
              >
                ثبت‌نام
              </Link>
            </>
          )}
          {user && (
            <div className="ms-2 flex items-center gap-2 border-s border-white/15 ps-3">
              <UserRound className="size-4 text-[var(--gold)]" />
              <span className="text-sm text-[var(--cream)]">{user.name}</span>
              <button
                type="button"
                onClick={() => {
                  logout();
                  router.push("/login/");
                }}
                className="inline-flex items-center gap-1 rounded-xl px-2 py-1.5 text-sm text-[var(--cream)]/80 transition hover:bg-white/10 hover:text-white"
              >
                <LogOut className="size-4" />
                خروج
              </button>
            </div>
          )}
        </nav>
      </div>
    </header>
  );
}
