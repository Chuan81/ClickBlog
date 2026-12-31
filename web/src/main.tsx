import { useEffect, useState, useRef, lazy, Suspense } from 'react'
import { createRoot } from 'react-dom/client'
import { ArrowLeft, ArrowUpRight, Heart, PenLine, X, LogOut } from 'lucide-react'
import Markdown from 'react-markdown'
import { api, getUser, saveUser, type Article, type User } from './api'
import './style.css'
import Reader from './Reader'
const Studio=lazy(()=>import('./Studio'))

function Login({close,success}:{close:()=>void,success:()=>void}){
 const dialog=useRef<HTMLDialogElement>(null)
 const [register,setRegister]=useState(false)
 const [error,setError]=useState('')
 const [busy,setBusy]=useState(false)
 useEffect(()=>{dialog.current?.showModal()},[])
 return <dialog ref={dialog} onCancel={close}>
 <button className="close" aria-label="关闭" onClick={close}><X/></button>
 <h2>{register?'创建账号':'登录 ClickBlog'}</h2>
 <form onSubmit={async e=>{
 e.preventDefault()
 const fields=Object.fromEntries(new FormData(e.currentTarget))
 setBusy(true)
 try{
 const u=await api<User>(register?'/auth/register':'/auth/login',{method:'POST',body:JSON.stringify(fields)})
 saveUser(u)
 success()
 }catch(e){setError((e as Error).message)}finally{setBusy(false)}
 }}>
 <label>用户名<input required name="username" autoComplete="username"/></label>
 <label>密码<input required type="password" name="password" autoComplete={register?'new-password':'current-password'} placeholder={register?'至少 8 位':undefined}/></label>
 {error&&<p role="alert">{error}</p>}
 <button className="primary" disabled={busy}>{register?'注册并登录':'登录'}</button>
 <button type="button" onClick={()=>{setRegister(!register);setError('')}}>{register?'已有账号？登录':'没有账号？注册'}</button>
 </form></dialog>
}
const go=(path:string)=>{location.hash='/'+path}
const date=(a:Article)=>a.createdAt.slice(0,10).replaceAll('-','.')
function App(){
 const [route,setRoute]=useState(location.hash.slice(2))
 const [user,setUser]=useState(getUser)
 const [login,setLogin]=useState<string|null>(null)
 const [articles,setArticles]=useState<Article[]>([])
 const [error,setError]=useState('')
 const [loading,setLoading]=useState(true)
 const [revision,refresh]=useState(0)
 const [busy,setBusy]=useState(false)
 useEffect(()=>{
 function navigate(){setRoute(location.hash.slice(2));window.scrollTo(0,0);setError('')}
 function session(){setUser(getUser())}
 window.addEventListener('hashchange',navigate)
 window.addEventListener('sessionchange',session)
 return ()=>{window.removeEventListener('hashchange',navigate);window.removeEventListener('sessionchange',session)}
 },[])
 useEffect(()=>{
 let active=true
 setError('')
 api<Article[]>('/articles').then(a=>{if(active)setArticles(a)})
 .catch(e=>{if(active)setError(e.message)})
 .finally(()=>{if(active)setLoading(false)})
 return ()=>{active=false}
 },[revision,user])
 const [page,id]=route.split('/')
 const article=articles.find(a=>String(a.id)===id)
 const open=(id:number)=>go('post/'+id)
 const write=()=>user?go('write'):setLogin('write')
 const owner=article&&user&&article.author===user.username
 useEffect(()=>{document.title=(article?.title||({archive:'归档',about:'关于',write:'写文章',edit:'编辑文章'} as Record<string,string>)[page]||'首页')+' · ClickBlog'},[page,article])
 async function interact(action:'like'|'delete'){
 if(!article||busy)return
 if(!user){setLogin('');return}
 if(action==='delete'&&!confirm('确定删除这篇文章？此操作无法撤销。'))return
 setBusy(true)
 setError('')
 try{
 const path='/articles/'+article.id
 if(action==='like'){
 const {liked,likes}=await api<Pick<Article,'liked'|'likes'>>(path+'/like',{method:'POST'})
 setArticles(list=>list.map(a=>a.id===article.id?{...a,liked,likes}:a))
 }else{
 await api(path,{method:'DELETE'})
 setArticles(list=>list.filter(a=>a.id!==article.id))
 go('')
 }
 }catch(e){setError((e as Error).message)}finally{setBusy(false)}
 }
 function body(){
 if(loading)return <p role="status">正在加载文章…</p>
 if(!page)return <Reader articles={articles} onOpen={open} onWrite={write}/>
 if(page==='archive')return <section className="narrow"><h1>文章归档</h1>
 {!articles.length&&<p>还没有文章。</p>}
 {articles.map(a=><a className="entry" key={a.id} href={'#/post/'+a.id}><time>{date(a)}</time><strong>{a.title}</strong><ArrowUpRight size={18}/></a>)}</section>
 if(page==='about')return <article className="narrow prose"><h1>关于 ClickBlog</h1><p>这个博客从我的第一个 Go 练习项目 FirstGinProj 演变而来。当时我跟着教程敲下了注册、登录、文章和点赞接口。现在，这些接口有了自己的阅读和写作页面。</p><p>这里记录编程、设计和日常随想。你可以从<a href="#/archive">文章归档</a>开始读，也可以登录后写下自己的第一篇文章。</p></article>
 if(page==='write'||page==='edit'&&owner){
 if(!user)return <button className="primary" onClick={()=>setLogin('')}>登录后开始写作</button>
 return <Suspense fallback="加载编辑器…"><Studio key={route+user.username} article={page==='edit'?article:undefined} onCancel={()=>go(article?'post/'+article.id:'')} onSaved={a=>{
 setArticles(list=>[a,...list.filter(x=>x.id!==a.id)])
 refresh(n=>n+1);open(a.id)
 }}/></Suspense>
 }
 if(page==='post'&&article)return <article className="narrow">
 <a className="back" href="#/"><ArrowLeft size={17}/> 全部文章</a>
 <h1>{article.title}</h1><div className="meta">{article.category||'随笔'}　/　{article.author||'佚名'}　/　{date(article)}</div>
 <div className="prose"><Markdown>{article.content}</Markdown></div>
 <div className="actions"><button disabled={busy} aria-pressed={article.liked} onClick={()=>interact('like')}><Heart size={19} fill={article.liked?'currentColor':'none'}/> {article.liked?'已赞':'点赞'} {article.likes}</button>
 {owner&&<><a href={'#/edit/'+id}>编辑</a><button disabled={busy} onClick={()=>interact('delete')}>删除</button></>}</div></article>
 return <section><h1>找不到这个页面</h1><a href="#/">回到首页</a></section>
 }
 return <><header className="top"><div className="wrap bar">
 <a className="brand" href="#/"><img src="/mark.svg" width="33" alt=""/>ClickBlog</a>
 <nav>{[['','首页'],['archive','归档'],['about','关于']].map(([k,v])=><a key={k} href={'#/'+k} aria-current={page===k?'page':undefined}>{v}</a>)}</nav>
 <div className="account">{user?<button title="退出登录" onClick={()=>saveUser(null)}><span>{user.username}</span><LogOut size={16}/></button>:<button onClick={()=>setLogin('')}>登录</button>}
 <button className="primary" onClick={write}><PenLine size={16}/>写文章</button></div>
 </div></header>
 <main className="wrap">{error&&<p role="alert">{error}　<button onClick={()=>refresh(n=>n+1)}>重新加载</button></p>}{body()}</main>
 <footer className="wrap bottom"><span>© {new Date().getFullYear()} ClickBlog</span><button onClick={()=>window.scrollTo(0,0)}>回到顶部 ↑</button></footer>
 {login!==null&&<Login close={()=>setLogin(null)} success={()=>{if(login)go(login);setLogin(null)}}/>}</>
}
createRoot(document.getElementById('root')!).render(<App/>)
