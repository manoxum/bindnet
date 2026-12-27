package boxes

import (
	"html/template"
	"net/http"

	"bindnet/backend/internal/files/pages"
)

var boxPage = template.Must(template.New("box").Parse(pages.Head + `
{{if .Gone}}<div class="gone"><div class="icon">⏳</div><h1>Caixa indisponível</h1><p class="sub">Esta caixa de receção não existe ou já expirou.</p></div>
{{else}}<div class="icon">📥</div><h1>{{.Name}}</h1><p class="sub">Envie ficheiros para este servidor. Até 128 MB cada.{{if .Expires}}<br>Aberta até {{.Expires}}.{{end}}</p>
<label class="drop" id="drop"><span class="big">☁️</span><strong>Largue os ficheiros aqui</strong><small>ou toque para escolher</small>
<input type="file" id="pick" multiple></label><ul id="list"></ul>{{end}}` + pages.Tail))

// boxScript envia cada ficheiro como corpo cru para o proprio URL da pagina
// (POST ?name=), com barra de progresso. Funciona pela rede local e pelo gateway.
const boxScript = template.JS(`
(function(){var d=document.getElementById('drop');if(!d)return;var p=document.getElementById('pick'),l=document.getElementById('list');
function fmt(n){return n>1048576?(n/1048576).toFixed(1)+' MB':Math.max(1,Math.round(n/1024))+' KB'}
function send(f){var li=document.createElement('li'),r=document.createElement('div'),n=document.createElement('span'),s=document.createElement('span'),b=document.createElement('div'),i=document.createElement('i');
r.className='row';n.textContent=f.name;s.textContent=fmt(f.size);r.append(n,s);b.className='bar';b.appendChild(i);li.append(r,b);l.prepend(li);
if(f.size>134217728){li.className='err';s.textContent='maior que 128 MB';return}
var x=new XMLHttpRequest();x.open('POST',location.pathname+'?name='+encodeURIComponent(f.name));
x.upload.onprogress=function(e){if(e.lengthComputable){i.style.width=(e.loaded/e.total*100)+'%';s.textContent=Math.round(e.loaded/e.total*100)+'%'}};
x.onload=function(){if(x.status<300){li.className='ok';i.style.width='100%';s.textContent='✓ enviado'}else{li.className='err';s.textContent=x.status==403?'caixa cheia':'falhou'}};
x.onerror=function(){li.className='err';s.textContent='sem ligação'};x.send(f)}
function go(fs){Array.prototype.forEach.call(fs,send)}
p.onchange=function(){go(p.files);p.value=''};
['dragenter','dragover'].forEach(function(e){d.addEventListener(e,function(ev){ev.preventDefault();d.classList.add('over')})});
['dragleave','drop'].forEach(function(e){d.addEventListener(e,function(ev){ev.preventDefault();d.classList.remove('over')})});
d.addEventListener('drop',function(ev){go(ev.dataTransfer.files)})})();`)

// serveBoxPage mostra a pagina de envio de uma caixa de rececao.
func serveBoxPage(w http.ResponseWriter, box *DropBox) {
	if box == nil {
		pages.Render(w, boxPage, http.StatusNotFound, pages.Data{Title: "Caixa indisponível", Gone: true})
		return
	}
	pages.Render(w, boxPage, http.StatusOK, pages.Data{Title: box.Name, Name: box.Name, Expires: box.ExpiresAt.Local().Format("02/01/2006 15:04"), Script: boxScript})
}
