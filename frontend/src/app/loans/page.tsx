"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { ApiError, formatDate, loansApi, type Loan } from "@/lib/api";
import { useAuth } from "@/lib/auth";
import { EmptyState } from "@/components/Skeleton";
import { useToast } from "@/components/Toast";

export default function LoansPage() {
  const { user, loading } = useAuth();
  const router = useRouter();
  const toast = useToast();
  const [loans, setLoans] = useState<Loan[]>([]);
  const [busy, setBusy] = useState<number | null>(null);
  const [fetching, setFetching] = useState(true);

  useEffect(() => {
    if (!loading && !user) router.replace("/login/");
  }, [user, loading, router]);

  const load = async () => {
    setFetching(true);
    try {
      setLoans(await loansApi.list());
    } catch (e: unknown) {
      toast(e instanceof ApiError ? e.message : "خطا در دریافت امانت‌ها", "err");
    } finally {
      setFetching(false);
    }
  };

  useEffect(() => {
    if (user) void load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [user]);

  const onReturn = async (id: number) => {
    setBusy(id);
    try {
      await loansApi.returnLoan(id);
      toast("کتاب بازگردانده شد");
      await load();
    } catch (e: unknown) {
      toast(e instanceof ApiError ? e.message : "بازگرداندن ناموفق بود", "err");
    } finally {
      setBusy(null);
    }
  };

  if (loading || !user) return null;

  const isAdmin = user.role === "admin";

  return (
    <div className="space-y-6 animate-fade-up">
      <h1 className="text-2xl font-bold text-[var(--navy)]">
        {isAdmin ? "همه امانت‌ها" : "امانت‌های من"}
      </h1>
      {fetching && (
        <div className="h-40 animate-pulse rounded-2xl bg-[var(--navy)]/10" />
      )}
      {!fetching && loans.length === 0 && (
        <EmptyState title="امانت‌ی ثبت نشده است" />
      )}
      {!fetching && loans.length > 0 && (
        <div className="overflow-x-auto rounded-2xl bg-white/80 shadow-md">
          <table className="w-full min-w-[640px] text-sm">
            <thead className="bg-[var(--navy)] text-[var(--cream)]">
              <tr>
                <th className="px-4 py-3 text-start font-medium">کتاب</th>
                {isAdmin && (
                  <th className="px-4 py-3 text-start font-medium">عضو</th>
                )}
                <th className="px-4 py-3 text-start font-medium">تاریخ امانت</th>
                <th className="px-4 py-3 text-start font-medium">بازگشت</th>
                <th className="px-4 py-3 text-start font-medium">وضعیت</th>
                {!isAdmin && (
                  <th className="px-4 py-3 text-start font-medium">عملیات</th>
                )}
              </tr>
            </thead>
            <tbody>
              {loans.map((loan) => (
                <tr
                  key={loan.id}
                  className="border-t border-[var(--navy)]/10 text-[var(--navy)]"
                >
                  <td className="px-4 py-3">{loan.bookTitle || `#${loan.bookId}`}</td>
                  {isAdmin && (
                    <td className="px-4 py-3">
                      {loan.memberName || `#${loan.memberId}`}
                    </td>
                  )}
                  <td className="px-4 py-3">{formatDate(loan.borrowDate)}</td>
                  <td className="px-4 py-3">{formatDate(loan.returnDate)}</td>
                  <td className="px-4 py-3">
                    <span
                      className={`rounded-full px-2.5 py-1 text-xs ${
                        loan.isReturned
                          ? "bg-emerald-100 text-emerald-800"
                          : "bg-amber-100 text-amber-800"
                      }`}
                    >
                      {loan.isReturned ? "بازگردانده شده" : "فعال"}
                    </span>
                  </td>
                  {!isAdmin && (
                    <td className="px-4 py-3">
                      {!loan.isReturned && (
                        <button
                          type="button"
                          disabled={busy === loan.id}
                          onClick={() => onReturn(loan.id)}
                          className="rounded-xl bg-[var(--navy)] px-3 py-1.5 text-xs text-[var(--cream)] disabled:opacity-50"
                        >
                          بازگرداندن
                        </button>
                      )}
                    </td>
                  )}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
