"use client";

import type { FormEvent } from "react";
import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { Pencil, Plus, Trash2 } from "lucide-react";
import { ApiError, booksApi, type Book } from "@/lib/api";
import { useAuth } from "@/lib/auth";
import { ConfirmDialog, Modal } from "@/components/Modal";
import { EmptyState } from "@/components/Skeleton";
import { useToast } from "@/components/Toast";

type FormState = { title: string; author: string; isbn: string };

const emptyForm: FormState = { title: "", author: "", isbn: "" };

export default function AdminBooksPage() {
  const { user, loading } = useAuth();
  const router = useRouter();
  const toast = useToast();
  const [books, setBooks] = useState<Book[]>([]);
  const [fetching, setFetching] = useState(true);
  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<Book | null>(null);
  const [form, setForm] = useState<FormState>(emptyForm);
  const [formError, setFormError] = useState("");
  const [deleteId, setDeleteId] = useState<number | null>(null);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    if (loading) return;
    if (!user) {
      router.replace("/login/");
      return;
    }
    if (user.role !== "admin") {
      router.replace("/");
    }
  }, [user, loading, router]);

  const load = async () => {
    setFetching(true);
    try {
      setBooks(await booksApi.list());
    } catch (e: unknown) {
      toast(e instanceof ApiError ? e.message : "خطا در دریافت کتاب‌ها", "err");
    } finally {
      setFetching(false);
    }
  };

  useEffect(() => {
    if (user?.role === "admin") void load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [user]);

  const openCreate = () => {
    setEditing(null);
    setForm(emptyForm);
    setFormError("");
    setModalOpen(true);
  };

  const openEdit = (book: Book) => {
    setEditing(book);
    setForm({ title: book.title, author: book.author, isbn: book.isbn });
    setFormError("");
    setModalOpen(true);
  };

  const onSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setFormError("");
    if (!form.title.trim() || !form.author.trim() || !form.isbn.trim()) {
      setFormError("همه فیلدها الزامی هستند");
      return;
    }
    setBusy(true);
    try {
      const payload = {
        title: form.title.trim(),
        author: form.author.trim(),
        isbn: form.isbn.trim(),
      };
      if (editing) {
        await booksApi.update(editing.id, payload);
        toast("کتاب ویرایش شد");
      } else {
        await booksApi.create(payload);
        toast("کتاب افزوده شد");
      }
      setModalOpen(false);
      await load();
    } catch (err: unknown) {
      setFormError(err instanceof ApiError ? err.message : "ذخیره ناموفق بود");
    } finally {
      setBusy(false);
    }
  };

  const onDelete = async () => {
    if (deleteId == null) return;
    setBusy(true);
    try {
      await booksApi.remove(deleteId);
      toast("کتاب حذف شد");
      setDeleteId(null);
      await load();
    } catch (e: unknown) {
      toast(e instanceof ApiError ? e.message : "حذف ناموفق بود", "err");
      setDeleteId(null);
    } finally {
      setBusy(false);
    }
  };

  if (loading || !user || user.role !== "admin") return null;

  return (
    <div className="space-y-6 animate-fade-up">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h1 className="text-2xl font-bold text-[var(--navy)]">مدیریت کتاب‌ها</h1>
        <button
          type="button"
          onClick={openCreate}
          className="inline-flex items-center gap-2 rounded-xl bg-[var(--gold)] px-4 py-2 text-sm font-medium text-[var(--navy)] transition hover:brightness-105"
        >
          <Plus className="size-4" />
          افزودن کتاب
        </button>
      </div>

      {fetching && (
        <div className="h-40 animate-pulse rounded-2xl bg-[var(--navy)]/10" />
      )}
      {!fetching && books.length === 0 && (
        <EmptyState title="هنوز کتابی ثبت نشده است" />
      )}
      {!fetching && books.length > 0 && (
        <div className="overflow-x-auto rounded-2xl bg-white/80 shadow-md">
          <table className="w-full min-w-[700px] text-sm">
            <thead className="bg-[var(--navy)] text-[var(--cream)]">
              <tr>
                <th className="px-4 py-3 text-start">عنوان</th>
                <th className="px-4 py-3 text-start">نویسنده</th>
                <th className="px-4 py-3 text-start">شابک</th>
                <th className="px-4 py-3 text-start">وضعیت</th>
                <th className="px-4 py-3 text-start">عملیات</th>
              </tr>
            </thead>
            <tbody>
              {books.map((book) => (
                <tr
                  key={book.id}
                  className="border-t border-[var(--navy)]/10 text-[var(--navy)]"
                >
                  <td className="px-4 py-3">{book.title}</td>
                  <td className="px-4 py-3">{book.author}</td>
                  <td className="px-4 py-3">{book.isbn}</td>
                  <td className="px-4 py-3">
                    {book.isAvailable ? "موجود" : "امانت داده شده"}
                  </td>
                  <td className="px-4 py-3">
                    <div className="flex gap-2">
                      <button
                        type="button"
                        onClick={() => openEdit(book)}
                        className="rounded-lg p-2 text-[var(--navy)] transition hover:bg-[var(--navy)]/10"
                        aria-label="ویرایش"
                      >
                        <Pencil className="size-4" />
                      </button>
                      <button
                        type="button"
                        onClick={() => setDeleteId(book.id)}
                        className="rounded-lg p-2 text-red-700 transition hover:bg-red-50"
                        aria-label="حذف"
                      >
                        <Trash2 className="size-4" />
                      </button>
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      <Modal
        open={modalOpen}
        title={editing ? "ویرایش کتاب" : "افزودن کتاب"}
        onClose={() => setModalOpen(false)}
      >
        <form onSubmit={onSubmit} className="space-y-3">
          <label className="block text-sm">
            <span className="mb-1 block">عنوان</span>
            <input
              value={form.title}
              onChange={(e) => setForm({ ...form, title: e.target.value })}
              className="w-full rounded-xl border border-[var(--navy)]/15 bg-white px-3 py-2"
            />
          </label>
          <label className="block text-sm">
            <span className="mb-1 block">نویسنده</span>
            <input
              value={form.author}
              onChange={(e) => setForm({ ...form, author: e.target.value })}
              className="w-full rounded-xl border border-[var(--navy)]/15 bg-white px-3 py-2"
            />
          </label>
          <label className="block text-sm">
            <span className="mb-1 block">شابک</span>
            <input
              value={form.isbn}
              onChange={(e) => setForm({ ...form, isbn: e.target.value })}
              className="w-full rounded-xl border border-[var(--navy)]/15 bg-white px-3 py-2"
            />
          </label>
          {formError && (
            <p className="rounded-xl bg-red-50 px-3 py-2 text-sm text-red-700">
              {formError}
            </p>
          )}
          <button
            type="submit"
            disabled={busy}
            className="w-full rounded-xl bg-[var(--navy)] py-2.5 text-[var(--cream)] disabled:opacity-50"
          >
            ذخیره
          </button>
        </form>
      </Modal>

      <ConfirmDialog
        open={deleteId != null}
        title="حذف کتاب"
        message="آیا از حذف این کتاب مطمئن هستید؟"
        confirmLabel="حذف"
        onClose={() => setDeleteId(null)}
        onConfirm={onDelete}
      />
    </div>
  );
}
