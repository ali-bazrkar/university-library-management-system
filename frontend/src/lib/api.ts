const API_BASE = process.env.NEXT_PUBLIC_API_BASE ?? "";

export type User = {
  id: number;
  name: string;
  username: string;
  role: "admin" | "member";
};

export type Book = {
  id: number;
  title: string;
  author: string;
  isbn: string;
  isAvailable: boolean;
};

export type Loan = {
  id: number;
  bookId: number;
  memberId: number;
  borrowDate: string;
  returnDate: string | null;
  isReturned: boolean;
  bookTitle: string;
  memberName: string;
};

export class ApiError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

function token(): string | null {
  if (typeof window === "undefined") return null;
  return localStorage.getItem("library_token");
}

export async function api<T>(
  path: string,
  options: RequestInit & { auth?: boolean } = {},
): Promise<T> {
  const headers = new Headers(options.headers);
  if (options.body && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }
  if (options.auth !== false) {
    const t = token();
    if (t) headers.set("Authorization", `Bearer ${t}`);
  }
  const res = await fetch(`${API_BASE}${path}`, { ...options, headers });
  if (res.status === 204) return undefined as T;
  const text = await res.text();
  let data: unknown = null;
  if (text) {
    try {
      data = JSON.parse(text);
    } catch {
      data = { error: text };
    }
  }
  if (!res.ok) {
    const msg =
      data && typeof data === "object" && "error" in data
        ? String((data as { error: string }).error)
        : "خطایی رخ داد";
    throw new ApiError(res.status, msg);
  }
  return data as T;
}

export const authApi = {
  register: (body: { name: string; username: string; password: string }) =>
    api<User>("/api/register", {
      method: "POST",
      body: JSON.stringify(body),
      auth: false,
    }),
  login: (body: { username: string; password: string }) =>
    api<{ token: string; user: User }>("/api/login", {
      method: "POST",
      body: JSON.stringify(body),
      auth: false,
    }),
  me: () => api<User>("/api/me"),
};

export const booksApi = {
  list: (title = "") =>
    api<Book[]>(`/api/books?title=${encodeURIComponent(title)}`),
  create: (body: { title: string; author: string; isbn: string }) =>
    api<Book>("/api/books", { method: "POST", body: JSON.stringify(body) }),
  update: (id: number, body: { title: string; author: string; isbn: string }) =>
    api<Book>(`/api/books/${id}`, {
      method: "PUT",
      body: JSON.stringify(body),
    }),
  remove: (id: number) =>
    api<void>(`/api/books/${id}`, { method: "DELETE" }),
};

export const loansApi = {
  list: () => api<Loan[]>("/api/loans"),
  borrow: (bookId: number) =>
    api<Loan>("/api/loans", {
      method: "POST",
      body: JSON.stringify({ bookId }),
    }),
  returnLoan: (id: number) =>
    api<Loan>(`/api/loans/${id}/return`, { method: "PUT" }),
};

export function formatDate(iso: string | null | undefined): string {
  if (!iso) return "—";
  const d = new Date(iso);
  return new Intl.DateTimeFormat("fa-IR-u-ca-persian", {
    year: "numeric",
    month: "long",
    day: "numeric",
  }).format(d);
}
