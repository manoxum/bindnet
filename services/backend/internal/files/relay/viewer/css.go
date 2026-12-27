package viewer

import (
	"html/template"

	"bindnet/backend/internal/files/pages"
)

// viewerCSS: pagina de descarga/exploracao. Acrescenta-se ao estilo base das
// paginas publicas, mas com uma paleta mais calma (o verde vivo da base cansa
// numa pagina que se usa durante muito tempo) e a usar a janela toda.
var viewerCSS = pages.CSS + template.CSS(`
:root{--bg1:#0c1211;--bg2:#131c1b;--card:rgba(255,255,255,.035);--line:rgba(255,255,255,.09);--text:#e7edeb;--mute:rgba(231,237,235,.58);--acc:#6bb8a0;--acc2:#8cc9b5}
@media(prefers-color-scheme:light){:root{--bg1:#f5f8f7;--bg2:#e9f0ee;--card:rgba(255,255,255,.8);--line:rgba(15,40,35,.12);--text:#14211e;--mute:rgba(20,33,30,.6);--acc:#2f8a70;--acc2:#4aa389}}
[hidden]{display:none!important}
body.vw{display:block;height:100vh;padding:12px;overflow:hidden}
.vw .blob{opacity:.1}
.vw *{scrollbar-width:thin;scrollbar-color:color-mix(in srgb,var(--text) 26%,transparent) transparent}
.vw ::-webkit-scrollbar{width:8px;height:8px}.vw ::-webkit-scrollbar-thumb{background:color-mix(in srgb,var(--text) 26%,transparent);border-radius:8px}.vw ::-webkit-scrollbar-track{background:transparent}
main.wide{max-width:none;width:100%;height:100%;margin:0;padding:16px 18px 10px;text-align:left;border-radius:20px;display:flex;flex-direction:column;gap:12px;animation:none;box-shadow:0 20px 60px -30px rgba(0,0,0,.6)}
.vh{display:flex;align-items:center;gap:14px;flex-wrap:wrap}
.vicon{width:46px;height:46px;border-radius:13px;display:grid;place-items:center;font-size:23px;flex:none;background:var(--card);border:1px solid var(--line);animation:none}
.vt{flex:1;min-width:180px}.vt h1{margin:0 0 5px;font-size:1.1rem}.vt .chips{margin:0;justify-content:flex-start;gap:6px}.vt .chip{padding:3px 10px;font-size:.74rem}
.vw .btn{background:var(--acc);color:#06201a;box-shadow:none;filter:none;font-weight:600}.vw .btn::after{display:none}.vw .btn:hover{transform:none;box-shadow:none;filter:brightness(1.08)}
.btn.sm{width:auto;padding:9px 18px;font-size:.88rem;border-radius:11px}
.banner{padding:9px 14px;border-radius:12px;font-size:.84rem;background:color-mix(in srgb,var(--err) 12%,transparent);border:1px solid color-mix(in srgb,var(--err) 35%,transparent);color:var(--text)}
.tb{display:flex;gap:10px;align-items:center;flex-wrap:wrap}
.tb input{flex:1;min-width:180px;padding:9px 13px;border-radius:11px;border:1px solid var(--line);background:var(--card);color:var(--text);font:inherit;font-size:.86rem;outline:none}.tb input:focus{border-color:var(--acc)}
.seg{display:inline-flex;border:1px solid var(--line);border-radius:11px;overflow:hidden;background:var(--card)}
.seg button{padding:8px 12px;border:0;background:none;color:var(--mute);font:inherit;font-size:.8rem;cursor:pointer;transition:.15s}.seg button:hover{color:var(--text)}.seg button.on{background:color-mix(in srgb,var(--acc) 18%,transparent);color:var(--text)}
.tb select{padding:8px 10px;border-radius:11px;border:1px solid var(--line);background:var(--card);color:var(--text);font:inherit;font-size:.8rem;outline:none}
.view{flex:1;min-height:0;display:flex}
.split{flex:1;min-height:0;display:grid;grid-template-columns:minmax(260px,360px) 1fr;gap:12px;width:100%}
.tree,.xp{overflow:auto;min-height:0}
.tree{display:flex;flex-direction:column;gap:1px;padding-right:4px}
.tree details{margin:0}.tree summary{cursor:pointer;list-style:none;padding:6px 9px;border-radius:9px;font-size:.84rem;font-weight:600;display:flex;gap:7px;align-items:center}
.tree summary::-webkit-details-marker{display:none}.tree summary::before{content:"▸";color:var(--mute);transition:transform .2s;font-size:.7rem}
.tree details[open]>summary::before{transform:rotate(90deg)}.tree summary:hover{background:var(--card)}
.tree .kids{margin-left:11px;padding-left:7px;border-left:1px solid var(--line)}
.frow{display:flex;align-items:center;border-radius:9px}.frow:hover,.frow.on{background:color-mix(in srgb,var(--acc) 11%,transparent)}.frow.on{box-shadow:inset 2px 0 var(--acc)}
.frow button{flex:1;min-width:0;display:flex;align-items:center;gap:8px;padding:6px 9px;background:none;border:0;color:inherit;font:inherit;font-size:.84rem;text-align:left;cursor:pointer}
.frow .nm{overflow:hidden;text-overflow:ellipsis;white-space:nowrap;flex:1}.frow .sz{color:var(--mute);font-size:.72rem;flex:none}
.dl{flex:none;padding:5px 8px;border-radius:8px;color:var(--mute);text-decoration:none;font-size:.85rem}.dl:hover{color:var(--acc)}
.none{padding:22px 8px;color:var(--mute);font-size:.86rem;text-align:center}
.pane{display:flex;flex-direction:column;min-width:0;min-height:0;border-radius:15px;border:1px solid var(--line);background:color-mix(in srgb,var(--bg1) 45%,transparent);overflow:hidden}
.pbar{display:flex;align-items:center;gap:7px;padding:8px 12px;border-bottom:1px solid var(--line);flex-wrap:wrap}
.pbar .pn{flex:1;min-width:120px;font-weight:600;font-size:.88rem;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.pbar .ps{color:var(--mute);font-size:.76rem}
.ib{display:inline-flex;align-items:center;justify-content:center;min-width:32px;height:32px;padding:0 10px;border-radius:9px;border:1px solid var(--line);background:var(--card);color:var(--text);font:inherit;font-size:.8rem;text-decoration:none;cursor:pointer;transition:.15s}
.ib:hover{border-color:var(--acc);color:var(--acc)}.ib[disabled]{opacity:.35;pointer-events:none}
.pbody{flex:1;min-height:0;display:grid;place-items:center;padding:12px;overflow:auto}
.pbody img{max-width:100%;max-height:100%;border-radius:8px;object-fit:contain}
.pbody video{width:100%;max-height:100%;border-radius:8px;background:#000}
.pbody audio{width:100%;max-width:520px}
.pbody iframe{width:100%;height:100%;border:0;border-radius:8px;background:#fff}
.pbody pre{align-self:stretch;justify-self:stretch;margin:0;font:12.5px/1.55 ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;white-space:pre-wrap;overflow-wrap:anywhere;overflow:auto;text-align:left}
.empty{text-align:center;color:var(--mute);display:grid;gap:10px;justify-items:center;font-size:.9rem}.empty .big{font-size:40px;opacity:.85}
.empty .btn{width:auto}
.note{font-size:.74rem;color:var(--mute);margin-top:8px}.err{color:var(--err)}
.spin{width:26px;height:26px;border-radius:50%;border:3px solid var(--line);border-top-color:var(--acc);animation:rot .8s linear infinite}@keyframes rot{to{transform:rotate(360deg)}}
.crumbs{display:flex;flex-wrap:wrap;gap:4px;align-items:center;font-size:.84rem;margin-bottom:10px}
.crumbs button{background:none;border:0;color:var(--mute);font:inherit;cursor:pointer;padding:3px 6px;border-radius:7px}.crumbs button:hover{color:var(--text);background:var(--card)}.crumbs .cur{color:var(--text);font-weight:600}.crumbs i{color:var(--mute);font-style:normal}
.xp{flex:1;padding:2px 4px 8px 0}
.lst{width:100%;border-collapse:collapse;font-size:.86rem}
.lst th{position:sticky;top:0;background:color-mix(in srgb,var(--bg1) 88%,transparent);backdrop-filter:blur(6px);text-align:left;font-weight:500;color:var(--mute);font-size:.74rem;padding:7px 10px;border-bottom:1px solid var(--line)}
.lst td{padding:8px 10px;border-bottom:1px solid var(--line)}.lst tr.r{cursor:pointer}.lst tr.r:hover td{background:color-mix(in srgb,var(--acc) 8%,transparent)}
.lst .n{display:flex;align-items:center;gap:9px;min-width:0}.lst .n span:last-child{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.lst .m{color:var(--mute);white-space:nowrap}
.grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(150px,1fr));gap:12px}
.card{border:1px solid var(--line);background:var(--card);border-radius:13px;overflow:hidden;cursor:pointer;transition:.15s;display:flex;flex-direction:column;text-align:left;color:inherit;font:inherit;padding:0}
.card:hover{border-color:var(--acc);transform:translateY(-1px)}
.th{aspect-ratio:4/3;display:grid;place-items:center;font-size:38px;background:color-mix(in srgb,var(--text) 5%,transparent);position:relative;overflow:hidden}
.th img{position:absolute;inset:0;width:100%;height:100%;object-fit:cover;opacity:0;transition:opacity .25s}.th img.ok{opacity:1}
.th .ext{position:absolute;right:6px;bottom:6px;font-size:.62rem;letter-spacing:.04em;padding:2px 6px;border-radius:6px;background:rgba(0,0,0,.45);color:#fff;text-transform:uppercase}
.card .cn{padding:8px 10px 2px;font-size:.8rem;font-weight:500;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.card .cs{padding:0 10px 9px;font-size:.72rem;color:var(--mute)}
.lb{position:fixed;inset:0;z-index:20;background:rgba(5,9,8,.86);backdrop-filter:blur(8px);display:flex;padding:14px}
.lb .pane{flex:1;background:var(--bg2)}
@media(max-width:820px){body.vw{height:auto;overflow:auto;min-height:100vh}main.wide{height:auto;min-height:calc(100vh - 24px)}.split{grid-template-columns:1fr;grid-template-rows:minmax(200px,40vh) minmax(320px,60vh)}.view{min-height:300px}}
`)
