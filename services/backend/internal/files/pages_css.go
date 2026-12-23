package files

import "html/template"

// Estilo das paginas publicas de partilha (ficheiro e caixa de rececao):
// autocontido (sem ficheiros externos), para funcionar igual pela rede local
// e pelo link do gateway. Claro/escuro pelo sistema, animacoes suaves e
// respeito por prefers-reduced-motion.
const pageCSS = template.CSS(`
:root{--bg1:#04120f;--bg2:#0b2a22;--card:rgba(255,255,255,.06);--line:rgba(255,255,255,.12);--text:#e6fbf2;--mute:rgba(230,251,242,.66);--acc:#34d399;--acc2:#a8ee63;--err:#fb7185}
@media(prefers-color-scheme:light){:root{--bg1:#ecfdf5;--bg2:#d1fae5;--card:rgba(255,255,255,.72);--line:rgba(6,78,59,.14);--text:#052e22;--mute:rgba(5,46,34,.65);--acc:#059669;--acc2:#65a30d;--err:#e11d48}}
*{box-sizing:border-box}html,body{height:100%;margin:0}
body{font:16px/1.5 system-ui,-apple-system,"Segoe UI",Roboto,sans-serif;color:var(--text);background:radial-gradient(1200px 700px at 10% -10%,var(--bg2),transparent),var(--bg1);display:grid;place-items:center;padding:24px;overflow-x:hidden}
.blob{position:fixed;border-radius:50%;filter:blur(70px);opacity:.35;z-index:0;animation:drift 18s ease-in-out infinite alternate}
.b1{width:420px;height:420px;background:var(--acc);top:-120px;right:-80px}.b2{width:360px;height:360px;background:var(--acc2);bottom:-140px;left:-100px;animation-duration:24s}
@keyframes drift{to{transform:translate3d(-60px,50px,0) scale(1.12)}}
main{position:relative;z-index:1;width:100%;max-width:460px;padding:36px 30px;border-radius:28px;background:var(--card);border:1px solid var(--line);backdrop-filter:blur(22px);-webkit-backdrop-filter:blur(22px);box-shadow:0 30px 80px -20px rgba(0,0,0,.45);text-align:center;animation:rise .7s cubic-bezier(.2,.8,.2,1) both}
@keyframes rise{from{opacity:0;transform:translateY(18px) scale(.97)}}
.icon{width:92px;height:92px;margin:0 auto 18px;border-radius:26px;display:grid;place-items:center;font-size:44px;background:linear-gradient(135deg,color-mix(in srgb,var(--acc) 28%,transparent),color-mix(in srgb,var(--acc2) 22%,transparent));border:1px solid var(--line);animation:float 4s ease-in-out infinite}
@keyframes float{50%{transform:translateY(-7px) rotate(-2deg)}}
h1{font-size:1.35rem;margin:0 0 6px;letter-spacing:-.01em;overflow-wrap:anywhere}
.sub{margin:0 0 20px;color:var(--mute);font-size:.92rem}
.chips{display:flex;flex-wrap:wrap;gap:8px;justify-content:center;margin:0 0 26px}
.chip{padding:5px 12px;border-radius:999px;background:var(--card);border:1px solid var(--line);font-size:.8rem;color:var(--mute)}
.btn{position:relative;overflow:hidden;display:inline-flex;align-items:center;justify-content:center;gap:10px;width:100%;padding:15px 22px;border:0;border-radius:16px;font:600 1rem system-ui;color:#04251b;text-decoration:none;cursor:pointer;background:linear-gradient(135deg,var(--acc),var(--acc2));box-shadow:0 12px 30px -10px var(--acc);transition:transform .2s,box-shadow .2s,filter .2s}
.btn:hover{transform:translateY(-2px);box-shadow:0 18px 34px -10px var(--acc);filter:saturate(1.1)}.btn:active{transform:scale(.98)}
.btn::after{content:"";position:absolute;inset:0;background:linear-gradient(110deg,transparent 30%,rgba(255,255,255,.55) 50%,transparent 70%);transform:translateX(-120%);transition:transform .7s}.btn:hover::after{transform:translateX(120%)}
.foot{margin-top:22px;font-size:.75rem;color:var(--mute);opacity:.8}
.drop{position:relative;display:block;padding:34px 18px;border-radius:20px;border:2px dashed var(--line);cursor:pointer;transition:.25s;background:color-mix(in srgb,var(--acc) 5%,transparent)}
.drop:hover,.drop.over{border-color:var(--acc);background:color-mix(in srgb,var(--acc) 14%,transparent);transform:scale(1.015)}
.drop .big{font-size:42px;display:block;transition:transform .3s}.drop.over .big{transform:translateY(-6px) scale(1.15)}
.drop strong{display:block;margin-top:6px}.drop small{color:var(--mute)}
input[type=file]{display:none}
ul{list-style:none;margin:20px 0 0;padding:0;display:grid;gap:10px;text-align:left}
li{padding:12px 14px;border-radius:14px;background:var(--card);border:1px solid var(--line);animation:rise .4s both}
li .row{display:flex;justify-content:space-between;gap:10px;font-size:.88rem}li .row span:first-child{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.bar{height:6px;margin-top:8px;border-radius:99px;background:var(--line);overflow:hidden}.bar i{display:block;height:100%;width:0;background:linear-gradient(90deg,var(--acc),var(--acc2));border-radius:99px;transition:width .2s}
li.ok .row span:last-child{color:var(--acc);animation:pop .4s}li.err .row span:last-child{color:var(--err)}
@keyframes pop{from{transform:scale(.4);opacity:0}}
.gone{padding:20px 0}.gone .icon{animation:none;filter:grayscale(.6)}
@media(prefers-reduced-motion:reduce){*{animation:none!important;transition:none!important}}
`)
