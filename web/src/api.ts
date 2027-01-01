export type Article = {
  tags: string[];
  status: "draft" | "published";
  id: number;
  title: string;
  preview: string;
  content: string;
  category: string;
  author: string;
  createdAt: string;
  likes: number;
  liked: boolean;
};
export type User = { username: string; token: string; isOwner: boolean };
export function getUser(): User | null {
  return JSON.parse(sessionStorage.getItem("clickblog.user") || "null");
}
export function saveUser(user: User | null) {
  if (user) sessionStorage.setItem("clickblog.user", JSON.stringify(user));
  else sessionStorage.removeItem("clickblog.user");
  window.dispatchEvent(new Event("sessionchange"));
}
export async function api<T>(
  path: string,
  options: RequestInit = {},
): Promise<T> {
  const headers = new Headers(options.headers);
  if (options.body && !(options.body instanceof FormData))
    headers.set("Content-Type", "application/json");
  const token = getUser()?.token;
  if (token) headers.set("Authorization", "Bearer " + token);
  const response = await fetch("/api" + path, { ...options, headers });
  if (response.status === 204) return undefined as T;
  const data = await response.json().catch(() => null);
  if (!response.ok) {
    if (response.status === 401 && token) saveUser(null);
    throw new Error(data?.error || "请求失败，请稍后重试");
  }
  return data as T;
}
