"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { Search } from "lucide-react";
import { ApiError, booksApi, loansApi, type Book } from "@/lib/api";
import { useAuth } from "@/lib/auth";
import { BookCard } from "@/components/BookCard";
import { EmptyState, SkeletonGrid } from "@/components/Skeleton";
import { useToast } from "@/components/Toast";

export default function HomePage() {
  const { user, loading: authLoading } = useAuth();
  const toast = useToast();
  const [title, setTitle] = useState("");
  const [query, setQuery] = useState("");
  const [books, setBooks] = useState<Book[]>([]);
  const [loading, setLoading] = useState(false);
  const [busyId, setBusyId] = useState<number | null>(null);

  useEffect(() => {
    const t = setTimeout(() => setQuery(title.trim()), 350);
    return () => clearTimeout(t);
  }, [title]);

  useEffect(() => {
    if (authLoading) return;
    if (!user) {
      setBooks([]);
      return;
    }
    let cancelled = false;
    setLoading(true);
    booksApi
      .list(query)
      .then((data) => {
        if (!cancelled) setBooks(data);
      })
      .catch((e: unknown) => {
        const msg = e instanceof ApiError ? e.message : "خطا در دریافت کتاب‌ها";
        toast(msg, "err");
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [user, query, authLoading, toast]);

  const onBorrow = async (book: Book) => {
    setBusyId(book.id);
    try {
      await loansApi.borrow(book.id);
      toast("کتاب با موفقیت امانت گرفته شد");
      setBooks((prev) =>
        prev.map((b) => (b.id === book.id ? { ...b, isAvailable: false } : b)),
      );
    } catch (e: unknown) {
      toast(e instanceof ApiError ? e.message : "امانت انجام نشد", "err");
    } finally {
      setBusyId(null);
    }
  };

  return (
    <div className="space-y-8">
      <section className="animate-fade-up rounded-2xl bg-[var(--navy)] px-6 py-10 text-[var(--cream)] shadow-xl shadow-[var(--navy)]/20 sm:px-10">
        <p className="mb-2 text-sm text-[var(--gold)]">سامانه امانت کتاب</p>
        <h1 className="text-3xl font-bold leading-relaxed sm:text-4xl">
          کتابخانه دانشگاه
        </h1>
        <p className="mt-3 max-w-2xl text-sm leading-7 text-[var(--cream)]/80">
          جست‌وجو کنید، موجودی را ببینید و کتاب مورد نظرتان را امانت بگیرید.
        </p>
        <div className="relative mt-6 max-w-xl">
          <Search className="pointer-events-none absolute start-3 top-1/2 size-5 -translate-y-1/2 text-[var(--navy)]/40" />
          <input
            value={title}
            onChange={(e) => setTitle(e.target.value)}
            disabled={!user}
            placeholder={user ? "جست‌وجو بر اساس عنوان…" : "برای جست‌وجو وارد شوید"}
            className="w-full rounded-2xl border-0 bg-[var(--cream)] py-3 pe-4 ps-11 text-[var(--navy)] shadow-inner placeholder:text-[var(--navy)]/40 disabled:opacity-70"
          />
        </div>
      </section>

      {!authLoading && !user && (
        <EmptyState
          title="برای مشاهده کتاب‌ها وارد شوید"
          hint="اعضای کتابخانه می‌توانند پس از ورود، کتاب امانت بگیرند."
        />
      )}

      {!authLoading && !user && (
        <div className="flex justify-center gap-3">
          <Link
            href="/login/"
            className="rounded-2xl bg-[var(--navy)] px-5 py-2.5 text-sm text-[var(--cream)] transition hover:opacity-90"
          >
            ورود
          </Link>
          <Link
            href="/register/"
            className="rounded-2xl border border-[var(--navy)]/20 bg-white/70 px-5 py-2.5 text-sm text-[var(--navy)] transition hover:bg-white"
          >
            ثبت‌نام عضو
          </Link>
        </div>
      )}

      {user && loading && <SkeletonGrid />}
      {user && !loading && books.length === 0 && (
        <EmptyState title="کتابی یافت نشد" hint="عنوان دیگری را امتحان کنید." />
      )}
      {user && !loading && books.length > 0 && (
        <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
          {books.map((book) => (
            <BookCard
              key={book.id}
              book={book}
              canBorrow={user.role === "member"}
              onBorrow={onBorrow}
              busy={busyId === book.id}
            />
          ))}
        </div>
      )}
    </div>
  );
}
