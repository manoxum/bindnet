package viewer

import "html/template"

// viewerScript monta a pagina: tres modos de exploracao (arvore, lista, grelha
// com miniaturas), pre-visualizacao ao lado ou em ecra cheio, e estado do
// dispositivo. Tudo o que vem do servidor entra por textContent/atributos
// (nunca innerHTML). Miniaturas: so imagens pequenas, carregadas quando ficam
// visiveis e no maximo 3 de cada vez, para nao encher o dispositivo de pedidos.
const viewerScript = template.JS(`
(function(){
var D=window.__D,F=D.files,view=document.getElementById('view'),q=document.getElementById('q'),lb=document.getElementById('lb'),banner=document.getElementById('banner');
var ICON={image:'🖼️',video:'🎞️',audio:'🎵',pdf:'📕',text:'📝','':'📄'};
var THUMB_MAX=6*1048576,online=D.online,cur=-1,mode=D.folder?(localStorage.getItem('bn-mode')||'tree'):'tree',sort=localStorage.getItem('bn-sort')||'name',cwd=[];
function el(t,c,x){var e=document.createElement(t);if(c)e.className=c;if(x!=null)e.textContent=x;return e}
// O nome do ficheiro vai no fim do caminho (.../r/<token>/<nome>): mesmo que um
// intermediario perca o Content-Disposition, o browser guarda com o nome e o tipo originais.
var BASE=location.pathname.replace(/(\/r\/[A-Za-z0-9_-]+).*$/,'$1');
function leaf(f){var r=f.p;return r.slice(r.lastIndexOf('/')+1)}
function url(f,m){return BASE+'/'+encodeURIComponent(D.folder?leaf(f):D.name)+(D.folder?'?f='+f.i+'&'+m+'=1':'?'+m+'=1')}
var pre=D.folder?D.name+'/':'';
function rel(f){return pre&&f.p.indexOf(pre)===0?f.p.slice(pre.length):f.p}
function base(f){var r=rel(f);return r.slice(r.lastIndexOf('/')+1)}
function ext(f){var b=base(f),i=b.lastIndexOf('.');return i>0?b.slice(i+1).toLowerCase():''}
function cmp(a,b){if(sort==='size')return b.n-a.n;if(sort==='type')return ext(a)<ext(b)?-1:ext(a)>ext(b)?1:cmp0(a,b);return cmp0(a,b)}
function cmp0(a,b){return base(a).localeCompare(base(b),undefined,{numeric:true})}
// arvore de pastas
var root={d:{},f:[]};
F.forEach(function(f){var parts=rel(f).split('/'),n=root;for(var i=0;i<parts.length-1;i++){n=n.d[parts[i]]||(n.d[parts[i]]={d:{},f:[]})}n.f.push(f)});
function node(path){var n=root;for(var i=0;i<path.length;i++){n=n.d[path[i]];if(!n)return root}return n}
function count(n){var c=n.f.length;Object.keys(n.d).forEach(function(k){c+=count(n.d[k])});return c}
// ---- pre-visualizacao
function offlineBox(){var d=el('div','empty');d.appendChild(el('div','big','📡'));d.appendChild(el('div','err','O dispositivo que partilha está offline. Volta sozinho quando ele voltar.'));return d}
function loadingBox(msg){var d=el('div','empty');d.appendChild(el('div','spin'));d.appendChild(el('div',null,msg||'A pedir ao dispositivo…'));return d}
function fill(body,f){
 body.textContent='';
 if(!online){body.appendChild(offlineBox());return}
 var src=url(f,'view');
 function fail(){body.textContent='';body.appendChild(offlineBox())}
 if(f.t==='image'){body.appendChild(loadingBox());var im=document.createElement('img');im.alt=f.p;im.style.display='none';im.onload=function(){body.textContent='';im.style.display='';body.appendChild(im)};im.onerror=fail;im.src=src}
 else if(f.t==='video'||f.t==='audio'){var m=document.createElement(f.t);m.controls=true;m.preload='metadata';m.onerror=fail;m.src=src;body.appendChild(m)}
 else if(f.t==='pdf'){var fr=document.createElement('iframe');fr.title=f.p;fr.src=src;body.appendChild(fr)}
 else if(f.t==='text'){body.appendChild(loadingBox());
  var ctl=new AbortController(),to=setTimeout(function(){ctl.abort()},20000);
  fetch(src,{headers:{Range:'bytes=0-262143'},signal:ctl.signal}).then(function(r){clearTimeout(to);if(!r.ok)throw 0;return r.text()}).then(function(t){
   body.textContent='';body.appendChild(el('pre',null,t));if(f.n>262144){body.appendChild(el('div','note','Mostrado o início do ficheiro (256 KB).'))}
  }).catch(fail)}
 else{var e=el('div','empty');e.appendChild(el('div','big',ICON['']));e.appendChild(el('div',null,'Sem pré-visualização para este tipo de ficheiro.'));
  var b=el('a','btn sm','⬇ Descarregar');b.href=url(f,'download');b.setAttribute('download','');e.appendChild(b);body.appendChild(e)}
}
function pane(f,onNav,onClose){
 var p=el('section','pane'),bar=el('div','pbar'),prev=el('button','ib','‹'),next=el('button','ib','›'),i=F.indexOf(f);
 prev.title='Anterior (←)';next.title='Seguinte (→)';prev.disabled=!neighbor(f,-1);next.disabled=!neighbor(f,1);
 prev.onclick=function(){onNav(neighbor(f,-1))};next.onclick=function(){onNav(neighbor(f,1))};
 bar.appendChild(prev);bar.appendChild(next);bar.appendChild(el('span','pn',rel(f)));bar.appendChild(el('span','ps',f.s));
 if(f.t){var o=el('a','ib','↗ Abrir');o.href=url(f,'view');o.target='_blank';o.rel='noopener';bar.appendChild(o)}
 var dl=el('a','ib','⬇ Descarregar');dl.href=url(f,'download');dl.setAttribute('download','');bar.appendChild(dl);
 if(onClose){var x=el('button','ib','✕');x.title='Fechar (Esc)';x.onclick=onClose;bar.appendChild(x)}
 var body=el('div','pbody');p.appendChild(bar);p.appendChild(body);fill(body,f);return p}
var order=F.slice();
function neighbor(f,d){var i=order.indexOf(f)+d;return i>=0&&i<order.length?order[i]:null}
// ---- ecra cheio (lista/grelha)
function openLb(f){cur=f.i;lb.hidden=false;lb.textContent='';lb.appendChild(pane(f,openLb,closeLb))}
function closeLb(){lb.hidden=true;lb.textContent=''}
lb.addEventListener('click',function(e){if(e.target===lb)closeLb()});
// ---- modo arvore
var rows={};
function fileRow(f,label,onPick){var r=el('div','frow'),b=el('button',null),a=el('a','dl','⬇');
 b.appendChild(el('span',null,ICON[f.t]));b.appendChild(el('span','nm',label));b.appendChild(el('span','sz',f.s));b.onclick=function(){onPick(f)};
 a.href=url(f,'download');a.title='Descarregar';a.setAttribute('download','');r.appendChild(b);r.appendChild(a);rows[f.i]=r;return r}
function renderTree(filter){
 var split=el('div','split'),side=el('div','tree'),holder=el('div');holder.style.minHeight='0';holder.style.display='flex';holder.style.flexDirection='column';
 function pick(f){cur=f.i;Object.keys(rows).forEach(function(k){rows[k].classList.toggle('on',+k===f.i)});holder.textContent='';var p=pane(f,pick);p.style.flex='1';holder.appendChild(p)}
 rows={};
 var items=F.filter(function(f){return !filter||rel(f).toLowerCase().indexOf(filter)>=0});
 if(!items.length)side.appendChild(el('div','none','Nenhum ficheiro encontrado.'));
 else if(filter){items.slice().sort(cmp).forEach(function(f){side.appendChild(fileRow(f,rel(f),pick))})}
 else (function draw(n,into,depth){
  Object.keys(n.d).sort().forEach(function(k){var d=document.createElement('details'),s=document.createElement('summary'),kids=el('div','kids');
   s.textContent='📁 '+k+'  ('+count(n.d[k])+')';if(depth<1)d.open=true;d.appendChild(s);d.appendChild(kids);into.appendChild(d);draw(n.d[k],kids,depth+1)});
  n.f.slice().sort(cmp).forEach(function(f){into.appendChild(fileRow(f,base(f),pick))});
 })(root,side,0);
 var hint=el('div','pane');hint.style.flex='1';var hb=el('div','pbody');var e=el('div','empty');e.appendChild(el('div','big','👈'));e.appendChild(el('div',null,'Escolha um ficheiro para o ver aqui.'));hb.appendChild(e);hint.appendChild(hb);holder.appendChild(hint);
 split.appendChild(side);split.appendChild(holder);view.appendChild(split);
 if(cur>=0&&rows[cur])pick(F[cur]);
}
// ---- modo lista / grelha (explorador com navegacao por pastas)
var thumbQueue=[],thumbBusy=0,io=null;
function pumpThumbs(){while(thumbBusy<3&&thumbQueue.length){var job=thumbQueue.shift();thumbBusy++;job(function(){thumbBusy--;pumpThumbs()})}}
function lazyThumb(box,f){
 if(f.t!=='image'||f.n>THUMB_MAX)return;
 if(!io)io=new IntersectionObserver(function(es){es.forEach(function(en){if(!en.isIntersecting)return;io.unobserve(en.target);en.target.__load&&en.target.__load()})},{rootMargin:'200px'});
 box.__load=function(){thumbQueue.push(function(done){if(!online){done();return}var im=document.createElement('img');im.alt='';im.decoding='async';im.onload=function(){im.className='ok';done()};im.onerror=function(){im.remove();done()};im.src=url(f,'view');box.appendChild(im)});pumpThumbs()};
 io.observe(box)}
function entries(filter){
 if(filter){return{dirs:[],files:F.filter(function(f){return rel(f).toLowerCase().indexOf(filter)>=0}).sort(cmp)}}
 var n=node(cwd);return{dirs:Object.keys(n.d).sort(),files:n.f.slice().sort(cmp)}}
function crumbs(filter){
 var c=el('div','crumbs');
 function add(label,depth,last){var b=el('button',last?'cur':null,label);b.onclick=function(){cwd=cwd.slice(0,depth);render()};c.appendChild(b);if(!last)c.appendChild(el('i',null,'›'))}
 if(filter){c.appendChild(el('span','cur','Resultados da pesquisa'));return c}
 add('📁 '+D.name,0,cwd.length===0);cwd.forEach(function(s,i){add(s,i+1,i===cwd.length-1)});return c}
function renderExplorer(filter){
 var wrap=el('div','xp'),e=entries(filter);order=e.files.slice();
 wrap.appendChild(crumbs(filter));
 if(!e.dirs.length&&!e.files.length){wrap.appendChild(el('div','none','Nenhum ficheiro encontrado.'));view.appendChild(wrap);return}
 function open(f){openLb(f)}
 if(mode==='list'){
  var t=el('table','lst'),h=document.createElement('thead'),hr=document.createElement('tr');
  ['Nome','Tipo','Tamanho',''].forEach(function(x){hr.appendChild(el('th',null,x))});h.appendChild(hr);t.appendChild(h);
  var tb=document.createElement('tbody');
  e.dirs.forEach(function(d){var tr=el('tr','r'),td=el('td'),n=el('div','n');n.appendChild(el('span',null,'📁'));n.appendChild(el('span',null,d));td.appendChild(n);tr.appendChild(td);tr.appendChild(el('td','m','Pasta'));tr.appendChild(el('td','m',count(node(cwd.concat(d)))+' ficheiro(s)'));tr.appendChild(el('td'));tr.onclick=function(){cwd=cwd.concat(d);render()};tb.appendChild(tr)});
  e.files.forEach(function(f){var tr=el('tr','r'),td=el('td'),n=el('div','n');n.appendChild(el('span',null,ICON[f.t]));n.appendChild(el('span',null,filter?rel(f):base(f)));td.appendChild(n);tr.appendChild(td);
   tr.appendChild(el('td','m',ext(f)?ext(f).toUpperCase():'—'));tr.appendChild(el('td','m',f.s));
   var a=el('a','dl','⬇');a.href=url(f,'download');a.setAttribute('download','');a.title='Descarregar';a.onclick=function(ev){ev.stopPropagation()};var td4=el('td');td4.appendChild(a);tr.appendChild(td4);tr.onclick=function(){open(f)};tb.appendChild(tr)});
  t.appendChild(tb);wrap.appendChild(t)
 }else{
  var g=el('div','grid');
  e.dirs.forEach(function(d){var c=el('button','card'),th=el('div','th','📁');c.appendChild(th);c.appendChild(el('div','cn',d));c.appendChild(el('div','cs',count(node(cwd.concat(d)))+' ficheiro(s)'));c.onclick=function(){cwd=cwd.concat(d);render()};g.appendChild(c)});
  e.files.forEach(function(f){var c=el('button','card'),th=el('div','th',ICON[f.t]);if(ext(f))th.appendChild(el('span','ext',ext(f)));c.appendChild(th);c.appendChild(el('div','cn',filter?rel(f):base(f)));c.appendChild(el('div','cs',f.s));c.onclick=function(){open(f)};g.appendChild(c);lazyThumb(th,f)});
  wrap.appendChild(g)}
 view.appendChild(wrap)}
function render(){
 view.textContent='';var filter=q.value.trim().toLowerCase();
 Array.prototype.forEach.call(document.querySelectorAll('#modes button'),function(b){b.classList.toggle('on',b.getAttribute('data-m')===mode)});
 if(!D.folder){order=F.slice();var s=el('div','split');s.style.gridTemplateColumns='1fr';var p=pane(F[0],function(){});s.appendChild(p);view.appendChild(s);return}
 if(mode==='tree'){order=F.slice().sort(cmp);renderTree(filter)}else renderExplorer(filter)}
// ---- ligacoes
document.getElementById('modes').onclick=function(e){var b=e.target.closest('button');if(!b)return;mode=b.getAttribute('data-m');localStorage.setItem('bn-mode',mode);render()};
var sel=document.getElementById('sort');sel.value=sort;sel.onchange=function(){sort=sel.value;localStorage.setItem('bn-sort',sort);render()};
q.oninput=function(){render()};
document.addEventListener('keydown',function(e){if(e.target===q||e.altKey||e.ctrlKey||e.metaKey)return;
 if(e.key==='Escape'&&!lb.hidden){closeLb();return}
 var f=cur>=0?F[cur]:null;if(!f)return;
 if(e.key==='ArrowLeft'){var n=neighbor(f,-1);if(n){e.preventDefault();lb.hidden?pickTree(n):openLb(n)}}
 else if(e.key==='ArrowRight'){var m=neighbor(f,1);if(m){e.preventDefault();lb.hidden?pickTree(m):openLb(m)}}});
function pickTree(f){if(mode==='tree'&&rows[f.i])rows[f.i].querySelector('button').click()}
if(!D.folder){document.getElementById('tb').hidden=true}
// estado do dispositivo: mostra o aviso e recarrega a vista quando volta
function setOnline(v){var was=online;online=v;banner.hidden=v;if(was!==v)render()}
function poll(){fetch('?status=1',{cache:'no-store'}).then(function(r){return r.json()}).then(function(s){setOnline(!!s.online)}).catch(function(){})}
banner.hidden=online;setInterval(poll,5000);document.addEventListener('visibilitychange',function(){if(!document.hidden)poll()});
var zip=document.querySelector('.vh a.btn');if(zip)zip.href=BASE+'/'+encodeURIComponent(D.folder?D.name+'.zip':D.name)+'?download=1';
render();
})();`)
