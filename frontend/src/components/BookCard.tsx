"use client";

import { BookMarked } from "lucide-react";
import type { Book } from "@/lib/api";

const SPINES = ["#14213D", "#1B4332", "#7F5539", "#4A1942", "#1D3557", "#3D405B"];

function hash(s: string): number {
  let h = 0;
  for (let i = 0; i < s.length; i++) h = (h * 31 + s.charCodeAt(i)) >>> 0;
  return h;
}

type Props = {
  book: Book;
  canBorrow?: boolean;
  onBorrow?: (book: Book) => void;
  busy?: boolean;
};

export function BookCard({ book, canBorrow, onBorrow, busy }: Props) {
  const spine = SPINES[hash(book.title) % SPINES.length];
  return (
    <article className="group flex flex-col overflow-hidden rounded-2xl bg-white/80 shadow-md shadow-[var(--navy)]/10 transition duration-300 hover:-translate-y-1 hover:shadow-xl">
      <div
        className="relative flex h-44 flex-col justify-end p-4 text-white"
        style={{
          background: `linear-gradient(145deg, ${spine} 0%, #00000055 100%)`,
        }}
      >
        <div className="absolute inset-y-0 start-0 w-2 bg-black/25" />
        <BookMarked className="mb-2 size-5 opacity-80 transition group-hover:scale-110" />
        <h3 className="line-clamp-2 text-lg font-bold leading-snug">{book.title}</h3>
        <p className="mt-1 text-sm text-white/85">{book.author}</p>
      </div>
      <div className="flex flex-1 flex-col gap-3 p-4">
        <p className="text-xs text-[var(--navy)]/60">شابک: {book.isbn}</p>
        <span
          className={`inline-flex w-fit rounded-full px-2.5 py-1 text-xs font-medium ${
            book.isAvailable
              ? "bg-emerald-100 text-emerald-800"
              : "bg-amber-100 text-amber-800"
          }`}
        >
          {book.isAvailable ? "موجود" : "امانت داده شده"}
        </span>
        {canBorrow && book.isAvailable && (
          <button
            type="button"
            disabled={busy}
            onClick={() => onBorrow?.(book)}
            className="mt-auto rounded-xl bg-[var(--navy)] px-3 py-2 text-sm font-medium text-[var(--cream)] transition hover:bg-[var(--navy)]/90 disabled:opacity-50"
          >
            امانت گرفتن
          </button>
        )}
      </div>
    </article>
  );
}
