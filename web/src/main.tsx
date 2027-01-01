import { useEffect, useState, useRef, lazy, Suspense } from "react";
import { createRoot } from "react-dom/client";
import {
  ArrowLeft,
  ArrowUpRight,
  Heart,
  PenLine,
  X,
  LogOut,
} from "lucide-react";
const Reading = lazy(() => import("./Reading"));
import { api, getUser, saveUser, type Article, type User } from "./api";
import "./style.css";
import Exchange from "./Exchange";
import { Comments, Moderation } from "./Comments";
import Stats from "./Stats";
import Reader from "./Reader";
const Studio = lazy(() => import("./Studio"));

function Login({
  close,
  success,
  registrationOpen,
}: {
  registrationOpen: boolean;
  close: () => void;
  success: () => void;
}) {
  const dialog = useRef<HTMLDialogElement>(null);
  const [register, setRegister] = useState(false);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    dialog.current?.showModal();
  }, []);
  return (
    <dialog ref={dialog} onCancel={close}>
      <button className="close" aria-label="关闭" onClick={close}>
        <X />
      </button>
      <h2>{register ? "创建账号" : "登录 ClickBlog"}</h2>
      <form
        onSubmit={async (e) => {
          e.preventDefault();
          const fields = Object.fromEntries(new FormData(e.currentTarget));
          setBusy(true);
          try {
            const u = await api<User>(
              register ? "/auth/register" : "/auth/login",
              { method: "POST", body: JSON.stringify(fields) },
            );
            saveUser(u);
            success();
          } catch (e) {
            setError((e as Error).message);
          } finally {
            setBusy(false);
          }
        }}
      >
        <label>
          用户名
          <input required name="username" autoComplete="username" />
        </label>
        <label>
          密码
          <input
            required
            type="password"
            name="password"
            autoComplete={register ? "new-password" : "current-password"}
            placeholder={register ? "至少 8 位" : undefined}
          />
        </label>
        {error && <p role="alert">{error}</p>}
        <button className="primary" disabled={busy}>
          {register ? "注册并登录" : "登录"}
        </button>
        {registrationOpen && (
          <button
            type="button"
            onClick={() => {
              setRegister(!register);
              setError("");
            }}
          >
            {register ? "已有账号？登录" : "没有账号？注册"}
          </button>
        )}
      </form>
    </dialog>
  );
}
if (
  /^#\/(?:post\/[0-9]+|archive|about|write|manage|edit\/[0-9]+)?$/.test(
    location.hash,
  )
)
  location.replace(location.hash.slice(1).replace("/post/", "/posts/"));
const go = (path: string) => {
  location.assign("/" + path);
};
const date = (a: Article) => a.createdAt.slice(0, 10).replaceAll("-", ".");
function App() {
  const [page, id] = location.pathname.slice(1).split("/");
  const tab = new URLSearchParams(location.search).get("tab");
  const panel = tab === "comments" || tab === "stats" ? tab : "articles";
  const [user, setUser] = useState(getUser);
  const [registrationOpen, setRegistrationOpen] = useState(false);
  const [managed, setManaged] = useState<Article[]>([]);
  const [login, setLogin] = useState<string | null>(null);
  const [articles, setArticles] = useState<Article[]>([]);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);
  const [revision, refresh] = useState(0);
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    function session() {
      setManaged([]);
      setLoading(true);
      setUser(getUser());
    }
    window.addEventListener("sessionchange", session);
    return () => {
      window.removeEventListener("sessionchange", session);
    };
  }, []);
  useEffect(() => {
    let active = true;
    setError("");
    Promise.all([
      page === "posts"
        ? api<Article>("/articles/" + encodeURIComponent(id)).then((a) => [a])
        : !page || page === "archive"
          ? api<Article[]>("/articles")
          : Promise.resolve([]),
      api<{ registrationOpen: boolean; isOwner: boolean }>("/site"),
    ])
      .then(async ([a, site]) => {
        if (!active) return;
        setArticles(a);
        setRegistrationOpen(site.registrationOpen);
        if (user && site.isOwner !== user.isOwner) {
          saveUser({ ...user, isOwner: site.isOwner });
          return;
        }
        const items =
          user?.isOwner &&
          (page === "edit" || (page === "manage" && panel === "articles"))
            ? await api<Article[]>("/manage/articles")
            : [];
        if (active) setManaged(items);
      })
      .catch((e) => {
        if (active) setError(e.message);
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [revision, user, page, id, panel]);
  const article = (page === "edit" ? managed : articles).find(
    (a) => String(a.id) === id,
  );
  const counted = useRef<number | null>(null);
  useEffect(() => {
    if (page !== "posts" || !article || counted.current === article.id) return;
    counted.current = article.id;
    void api("/articles/" + article.id + "/view", { method: "POST" }).catch(
      () => {},
    );
  }, [page, article]);
  const open = (id: number) => go("posts/" + id);
  const write = () => (user ? go("write") : setLogin("write"));
  const owner = user?.isOwner;
  useEffect(() => {
    document.title =
      (article?.title ||
        (
          {
            archive: "归档",
            manage: "管理",
            about: "关于",
            write: "写文章",
            edit: "编辑文章",
          } as Record<string, string>
        )[page] ||
        "首页") + " · ClickBlog";
  }, [page, article]);
  async function interact(action: "like" | "delete", target = article) {
    const article = target;
    if (!article || busy) return;
    if (!user) {
      setLogin("");
      return;
    }
    if (action === "delete" && !confirm("确定删除这篇文章？此操作无法撤销。"))
      return;
    setBusy(true);
    setError("");
    try {
      const path = "/articles/" + article.id;
      if (action === "like") {
        const { liked, likes } = await api<Pick<Article, "liked" | "likes">>(
          path + "/like",
          { method: "POST" },
        );
        setArticles((list) =>
          list.map((a) => (a.id === article.id ? { ...a, liked, likes } : a)),
        );
      } else {
        await api(path, { method: "DELETE" });
        setArticles((list) => list.filter((a) => a.id !== article.id));
        setManaged((list) => list.filter((a) => a.id !== article.id));
        if (page !== "manage") go("");
      }
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(false);
    }
  }
  function body() {
    if (loading) return <p role="status">正在加载文章…</p>;
    if (!page)
      return (
        <Reader
          articles={articles}
          onOpen={open}
          onWrite={owner ? write : undefined}
        />
      );
    if (page === "archive")
      return (
        <section className="narrow">
          <h1>文章归档</h1>
          {!articles.length && <p>还没有文章。</p>}
          {articles.map((a) => (
            <a className="entry" key={a.id} href={"/posts/" + a.id}>
              <time>{date(a)}</time>
              <strong>{a.title}</strong>
              <ArrowUpRight size={18} />
            </a>
          ))}
        </section>
      );
    if (page === "about")
      return (
        <article className="narrow prose">
          <h1>关于 ClickBlog</h1>
          <div>
            最初学 Go
            时，我跟着教程写了注册、登录、文章和点赞接口。后来这些接口有了自己的阅读和写作页面，也就有了
            ClickBlog。那个最早的练习项目叫 <Exchange />
          </div>
          <p>
            这里记录编程、设计和日常随想。你可以从
            <a href="/archive">文章归档</a>
            开始读，或通过 <a href="/rss.xml">RSS</a> 订阅更新。
          </p>
        </article>
      );
    if (["write", "manage", "edit"].includes(page) && !owner)
      return user ? (
        <p>只有博主可以管理文章。</p>
      ) : (
        <button className="primary" onClick={() => setLogin("")}>
          博主登录
        </button>
      );
    if (page === "manage" && owner)
      return (
        <section className="narrow">
          <nav className="admin-links" aria-label="管理栏目">
            {Object.entries({
              articles: "文章管理",
              comments: "评论审核",
              stats: "访问统计",
            }).map(([k, v]) => (
              <a
                key={k}
                aria-current={panel === k ? "page" : undefined}
                href={k === "articles" ? "/manage" : "/manage?tab=" + k}
              >
                {v}
              </a>
            ))}
          </nav>
          {panel === "stats" ? (
            <Stats />
          ) : panel === "comments" ? (
            <Moderation />
          ) : (
            <>
              <h1>文章管理</h1>
              <p className="meta">
                共 {managed.length} 篇 ·{" "}
                {managed.filter((a) => a.status === "draft").length} 篇草稿
              </p>
              {managed.map((a) => (
                <div className="entry" key={a.id}>
                  <span className={a.status === "draft" ? "draft" : "meta"}>
                    {a.status === "draft" ? "草稿" : "已发布"}
                  </span>
                  <strong>{a.title}</strong>
                  <a href={"/edit/" + a.id}>编辑</a>
                  <button onClick={() => interact("delete", a)}>删除</button>
                </div>
              ))}
              {!managed.length && (
                <button className="primary" onClick={write}>
                  写第一篇文章
                </button>
              )}
            </>
          )}
        </section>
      );
    if (page === "write" || (page === "edit" && article)) {
      if (user && !owner) return <p>只有博主可以编辑文章。</p>;
      if (!user)
        return (
          <button className="primary" onClick={() => setLogin("")}>
            登录后开始写作
          </button>
        );
      return (
        <Suspense fallback="加载编辑器…">
          <Studio
            key={page + id + user.username}
            article={page === "edit" ? article : undefined}
            onCancel={() => go("manage")}
            onSaved={(a) => {
              setManaged((list) => [a, ...list.filter((x) => x.id !== a.id)]);
              setArticles((list) => [
                ...(a.status === "published" ? [a] : []),
                ...list.filter((x) => x.id !== a.id),
              ]);
              refresh((n) => n + 1);
              if (a.status === "draft") go("manage");
              else open(a.id);
            }}
          />
        </Suspense>
      );
    }
    if (page === "posts" && article)
      return (
        <article className="narrow">
          <a className="back" href="/">
            <ArrowLeft size={17} /> 全部文章
          </a>
          <h1>{article.title}</h1>
          <div className="meta">
            {article.category || "随笔"}　/　{article.author || "佚名"}　/　
            {date(article)}
          </div>
          {article.tags?.length > 0 && (
            <nav className="post-tags" aria-label="文章标签">
              {article.tags.map((t) => (
                <a key={t} href={"/?tag=" + encodeURIComponent(t)}>
                  #{t}
                </a>
              ))}
            </nav>
          )}
          <Suspense fallback="正在加载正文…">
            <Reading key={article.id} content={article.content} />
          </Suspense>
          <div className="actions">
            <button
              disabled={busy}
              aria-pressed={article.liked}
              onClick={() => interact("like")}
            >
              <Heart size={19} fill={article.liked ? "currentColor" : "none"} />{" "}
              {article.liked ? "已赞" : "点赞"} {article.likes}
            </button>
            {owner && (
              <>
                <a href={"/edit/" + id}>编辑</a>
                <button disabled={busy} onClick={() => interact("delete")}>
                  删除
                </button>
              </>
            )}
          </div>
          <Comments
            articleId={article.id}
            loggedIn={!!user}
            onLogin={() => setLogin("")}
          />
        </article>
      );
    return (
      <section>
        <h1>找不到这个页面</h1>
        <a href="/">回到首页</a>
      </section>
    );
  }
  return (
    <>
      <header className="top">
        <div className="wrap bar">
          <a className="brand" href="/">
            <img src="/mark.svg" width="33" alt="" />
            ClickBlog
          </a>
          <nav>
            {[
              ["", "首页"],
              ["archive", "归档"],
              ["about", "关于"],
              ...(owner ? [["manage", "管理"]] : []),
            ].map(([k, v]) => (
              <a
                key={k}
                href={"/" + k}
                aria-current={page === k ? "page" : undefined}
              >
                {v}
              </a>
            ))}
          </nav>
          <div className="account">
            {user ? (
              <button title="退出登录" onClick={() => saveUser(null)}>
                <span>{user.username}</span>
                <LogOut size={16} />
              </button>
            ) : (
              <button onClick={() => setLogin("")}>登录</button>
            )}
            {owner && (
              <button className="primary" onClick={write}>
                <PenLine size={16} />
                写文章
              </button>
            )}
          </div>
        </div>
      </header>
      <main className="wrap">
        {error && (
          <p role="alert">
            {error}　
            <button onClick={() => refresh((n) => n + 1)}>重新加载</button>
          </p>
        )}
        {body()}
      </main>
      <footer className="wrap bottom">
        <a href="/rss.xml">订阅 RSS ↗</a>
        <span>© {new Date().getFullYear()} ClickBlog</span>
        <button onClick={() => window.scrollTo(0, 0)}>回到顶部 ↑</button>
      </footer>
      {login !== null && (
        <Login
          registrationOpen={registrationOpen}
          close={() => setLogin(null)}
          success={() => {
            if (login) go(login);
            setLogin(null);
          }}
        />
      )}
    </>
  );
}
createRoot(document.getElementById("root")!).render(<App />);
