import { useEffect, useState, type FormEvent } from "react";
import { api } from "./api";
import "./comments.css";

const labels = {
  pending: "待审核",
  approved: "已通过",
  rejected: "已拒绝",
  all: "全部",
};

type Comment = {
  id: number;
  articleId: number;
  articleTitle: string;
  author: string;
  content: string;
  createdAt: string;
  status: "pending" | "approved" | "rejected";
};

function useComments(path: string) {
  const [items, setItems] = useState<Comment[]>([]);
  const [loading, setLoading] = useState(true);
  const [failed, setFailed] = useState(false);
  const [attempt, setAttempt] = useState(0);

  useEffect(() => {
    const controller = new AbortController();
    const { signal } = controller;
    setLoading(true);
    setFailed(false);
    api<Comment[]>(path, { signal })
      .then((data) => {
        if (!signal.aborted) setItems(data);
      })
      .catch(() => {
        if (!signal.aborted) setFailed(true);
      })
      .finally(() => {
        if (!signal.aborted) setLoading(false);
      });
    return () => controller.abort();
  }, [path, attempt]);

  const notice = loading ? (
    <p role="status">正在加载评论…</p>
  ) : failed ? (
    <p role="alert">
      评论加载失败。<button onClick={() => setAttempt(attempt + 1)}>重试</button>
    </p>
  ) : null;

  return { items, setItems, notice };
}

function CommentBody({ item }: { item: Comment }) {
  return (
    <>
      <div className="comment-row">
        <strong>{item.author}</strong>
        <time className="meta" dateTime={item.createdAt}>
          {new Date(item.createdAt).toLocaleString("zh-CN", {
            dateStyle: "medium",
            timeStyle: "short",
          })}
        </time>
      </div>
      <p className="comment-text">{item.content}</p>
    </>
  );
}

function CommentForm({ path }: { path: string }) {
  const [draft, setDraft] = useState("");
  const [sending, setSending] = useState(false);
  const [sent, setSent] = useState(false);
  const [error, setError] = useState("");
  const content = draft.trim();
  const length = Array.from(content).length;
  const valid = length > 0 && length <= 500;

  async function submit(event: FormEvent) {
    event.preventDefault();
    if (sending || !valid) return;
    setSending(true);
    setError("");
    try {
      await api<Comment>(path, {
        method: "POST",
        body: JSON.stringify({ content }),
      });
      setDraft("");
      setSent(true);
    } catch {
      setError("评论提交失败，请稍后重试。");
    } finally {
      setSending(false);
    }
  }

  return (
    <form onSubmit={submit}>
      <textarea
        aria-label="评论内容"
        aria-invalid={length > 500}
        placeholder="写下你的想法…"
        rows={3}
        required
        disabled={sending}
        value={draft}
        onChange={(event) => {
          setDraft(event.target.value);
          setSent(false);
          setError("");
        }}
      />
      <div className="comment-row">
        <span className="meta">审核通过后公开 · {length}/500</span>
        <button className="primary" disabled={sending || !valid}>
          {sending ? "提交中…" : "提交评论"}
        </button>
      </div>
      {length > 500 && <p role="alert">评论不能超过 500 个字符。</p>}
      {error && <p role="alert">{error}</p>}
      {sent && <p role="status">评论已提交，等待审核。</p>}
    </form>
  );
}

type CommentsProps = {
  articleId: number;
  loggedIn: boolean;
  onLogin: () => void;
};

export function Comments(props: CommentsProps) {
  return <ArticleComments key={props.articleId} {...props} />;
}

function ArticleComments({ articleId, loggedIn, onLogin }: CommentsProps) {
  const path = `/articles/${articleId}/comments`;
  const { items, notice } = useComments(path);
  const approved = items.filter((item) => item.status === "approved");

  return (
    <section className="comments">
      <h2>评论 {notice ? null : approved.length}</h2>
      {loggedIn ? (
        <CommentForm path={path} />
      ) : (
        <button className="primary" onClick={onLogin}>登录后评论</button>
      )}
      {notice || (!approved.length && <p className="meta">暂无公开评论。</p>)}
      {approved.map((item) => (
        <div className="comment-item" key={item.id}>
          <CommentBody item={item} />
        </div>
      ))}
    </section>
  );
}

const managePath = "/manage/comments";
const filters = ["pending", "approved", "rejected", "all"] as const;

export function Moderation() {
  const { items, setItems, notice } = useComments(managePath);
  const [filter, setFilter] = useState<keyof typeof labels>("pending");
  const [busy, setBusy] = useState<number | null>(null);
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");
  const visible = items.filter((item) => filter === "all" || item.status === filter);

  async function review(id: number, action: "approved" | "rejected" | "delete") {
    if (busy !== null) return;
    if (action === "delete" && !window.confirm("确定永久删除这条评论吗？")) return;
    setBusy(id);
    setMessage("");
    setError("");
    const path = `${managePath}/${id}`;
    try {
      if (action === "delete") {
        await api<void>(path, { method: "DELETE" });
        setItems((list) => list.filter((item) => item.id !== id));
        setMessage("评论已删除。");
      } else {
        const updated = await api<Comment>(path, {
          method: "PUT",
          body: JSON.stringify({ status: action }),
        });
        setItems((list) => list.map((item) => item.id === id ? updated : item));
        setMessage(`评论${labels[updated.status]}。`);
      }
    } catch {
      setError("操作失败，请稍后重试。");
    } finally {
      setBusy(null);
    }
  }

  return (
    <div className="comments">
      <h1>评论审核</h1>
      <div className="comment-row comment-filters" role="group" aria-label="审核状态">
        {filters.map((value) => (
          <button
            key={value}
            aria-pressed={filter === value}
            onClick={() => {
              setFilter(value);
              setMessage("");
              setError("");
            }}
          >
            {labels[value]}{" "}
            {!notice && (value === "all" ? items.length :
              items.filter((item) => item.status === value).length)}
          </button>
        ))}
      </div>
      {notice}
      {error && <p role="alert">{error}</p>}
      {message && <p role="status">{message}</p>}
      {!notice && !visible.length && <p className="meta">当前没有符合条件的评论。</p>}
      {visible.map((item) => (
        <article className="comment-item" key={item.id}>
          <div className="comment-row meta comment-source">
            <span>《{item.articleTitle}》</span>
            <span>{labels[item.status]}</span>
          </div>
          <CommentBody item={item} />
          <div className="comment-row comment-actions">
            {item.status !== "approved" && (
              <button disabled={busy !== null} onClick={() => review(item.id, "approved")}>
                通过
              </button>
            )}
            {item.status !== "rejected" && (
              <button disabled={busy !== null} onClick={() => review(item.id, "rejected")}>
                拒绝
              </button>
            )}
            <button className="comment-delete" disabled={busy !== null}
              onClick={() => review(item.id, "delete")}>
              删除
            </button>
            {busy === item.id && <span role="status">处理中…</span>}
          </div>
        </article>
      ))}
    </div>
  );
}
