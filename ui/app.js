'use strict';
const T=new URLSearchParams(location.search).get('t');
const $=s=>document.querySelector(s);
const el=(t,a={},...c)=>{const e=document.createElement(t);for(const k in a){const v=a[k];if(v==null||v===false)continue;if(k.startsWith('on'))e.addEventListener(k.slice(2),v);else if(k==='class')e.className=v;else e.setAttribute(k,v===true?'':v)}for(const x of c.flat())if(x!=null&&x!==false)e.append(x);return e};
let S=null,cur=null,view='mod',running=false,adv=false,q='';
const edits=new Map(),opened=new Map();

async function api(n,b={}){
  let r,j;
  try{r=await fetch('/api/'+n,{method:'POST',headers:{'X-Token':T},body:JSON.stringify(b)});j=await r.json()}
  catch{toast("L'outil ne répond plus. Ferme cette fenêtre et relance-le.",{err:true});return null}
  if(j&&j.state)setState(j.state);
  if(!r.ok){render();toast(j.error,{err:true});return null}
  return j;
}
function setState(s){
  S=s;running=s.running;
  const m=new Map(s.mods.flatMap(x=>x.params).map(p=>[p.id,p]));
  for(const[k,v]of edits)if(!m.has(k)||m.get(k).value===v)edits.delete(k);
}
const param=id=>{for(const m of S.mods)for(const p of m.params)if(p.id===id)return p};
const val=p=>edits.has(p.id)?edits.get(p.id):p.value;
const num=v=>/^-?\d+\.\d+$/.test(v)?v.replace(/0+$/,'').replace(/\.$/,''):v;
const fr=v=>{const l=String(v).toLowerCase();return l==='true'?'activé':l==='false'?'désactivé':v===''?'vide':num(v).replace('.',',')};
const plural=(n,a,b)=>n+' '+(n>1?b:a);
const norm=s=>s.toLowerCase().normalize('NFD').replace(/[\u0300-\u036f]/g,'');
const flip=v=>/^-/.test(v)?v.slice(1):/^0(\.0+)?$/.test(v)?v:'-'+v;
const out=(p,v)=>p.neg?flip(v):v;
const same=(p,a,b)=>p.kind==='text'?a===b:p.kind==='bool'?a.toLowerCase()===b.toLowerCase():parseFloat(a)===parseFloat(b);

function toast(t,o={}){
  const d=el('div',{class:o.err?'err':null},el('span',{},t),o.act&&el('button',{onclick:()=>{d.remove();o.act[1]()}},o.act[0]));
  $('#toast').replaceChildren(d);clearTimeout(toast.t);toast.t=setTimeout(()=>d.remove(),o.act||o.err?12000:4500);
}

function sidebar(){
  const cat=[['Avec réglages',m=>!m.tool&&m.params.some(p=>!p.advanced)],['Sans réglage',m=>!m.tool&&!m.params.some(p=>!p.advanced)],["Dossiers d'outils",m=>m.tool]];
  const top=$('#list').scrollTop;
  $('#list').replaceChildren(...cat.flatMap(([t,f])=>{const l=S.mods.filter(f);return l.length?[el('h2',{},t),...l.map(m=>{
    const n=m.params.filter(p=>edits.has(p.id)).length;
    return el('button',{class:'mod '+(m.enabled&&!m.empty&&!S.allOff?'on':'off'),'aria-current':view==='mod'&&!q&&cur===m.id?'true':null,onclick:()=>{q='';$('#q').value='';go(m.id)}},
      el('i',{'aria-hidden':'true'}),el('span',{},m.name,el('span',{class:'sr'},m.enabled?' (actif)':' (désactivé)')),n?el('small',{},plural(n,'modif','modifs')):null)})]:[]}));
  $('#list').scrollTop=top;
  document.querySelectorAll('.foot button').forEach(b=>b.toggleAttribute('aria-current',false)||(view===b.dataset.view&&!q&&b.setAttribute('aria-current','true')));
}
function go(id){view='mod';cur=id;render();$('#main').scrollTop=0}

function control(p){
  const lab={'aria-label':p.group+', '+p.label,'aria-describedby':'lens'};
  if(p.kind==='bool'){
    const i=el('input',{type:'checkbox',role:'switch',...lab,onchange:()=>set(p,i.checked?'true':'false')});
    i.checked=val(p).toLowerCase()==='true';return el('span',{class:'sw'},i,el('s'));
  }
  if(p.kind==='text')return el('input',{class:'txt',value:val(p),...lab,oninput:e=>set(p,e.target.value)});
  const step=p.step||(p.kind==='int'?1:.1),box=el('span',{class:'num'});
  const i=el('input',{inputmode:'decimal',value:out(p,num(val(p))).replace('.',','),...lab,oninput:()=>put(i.value,true),onkeydown:e=>{if(e.key==='ArrowUp'||e.key==='ArrowDown'){e.preventDefault();bump(e.key==='ArrowUp'?1:-1)}}});
  const lo=p.neg?0:p.min,hi=p.neg?-p.min:p.max;
  const put=(t,typing)=>{const v=t.trim().replace(',','.');
    const ok=(p.kind==='int'?/^-?\d+$/:/^-?\d+(\.\d+)?$/).test(v)&&(lo==null||+v>=lo)&&(hi==null||+v<=hi);
    box.classList.toggle('bad',!ok);i.setAttribute('aria-invalid',String(!ok));if(!typing)i.value=v.replace('.',',');set(p,ok?out(p,v):v,!ok)};
  const bump=d=>{let v=(parseFloat(i.value.replace(',','.'))||0)+d*step;if(lo!=null)v=Math.max(lo,v);if(hi!=null)v=Math.min(hi,v);put(String(+v.toFixed(6)))};
  box.append(el('button',{tabindex:-1,'aria-label':'Diminuer',onclick:()=>bump(-1)},'−'),i,el('button',{tabindex:-1,'aria-label':'Augmenter',onclick:()=>bump(1)},'+'));
  return box;
}
const bad=new Set();
function set(p,v,isBad){
  isBad?bad.add(p.id):bad.delete(p.id);
  if(!isBad&&same(p,v,p.value))edits.delete(p.id);else edits.set(p.id,v);
  document.querySelector(`[data-p="${p.id}"]`)?.classList.toggle('mod-ed',edits.has(p.id));
  bar();sidebar();lens(p);
}
function bar(){
  for(const b of bad)if(!edits.has(b))bad.delete(b);
  const n=edits.size,b=bad.size;$('#bar').hidden=!n;
  $('#count').textContent=b?plural(b,'valeur à corriger','valeurs à corriger'):running?'Ferme No Man\u2019s Sky pour enregistrer':plural(n,'réglage modifié','réglages modifiés');
  $('#save').disabled=!!b||running;$('#save').style.opacity=b||running?.5:1;
}

function row(p,showMod){
  const r=el('div',{class:'row'+(edits.has(p.id)?' mod-ed':''),'data-p':p.id,onmouseenter:()=>lens(p),onfocusin:()=>lens(p)},
    el('div',{},el('b',{},showMod?p.group+' : '+p.label.toLowerCase():p.label),el('span',{class:'k'},[showMod,p.detail].filter(Boolean).join(', ')||p.name)),
    el('div',{class:'ctl'},control(p),el('span',{class:'u'},p.unit||'')));
  return r;
}
let lensP=null;
function lens(p){
  const sh=document.querySelector('.sheet'),L=$('#lens');if(!sh||!L)return;
  const r=sh.querySelector(`[data-p="${p.id}"]`);if(!r)return;
  document.querySelectorAll('.row.cur').forEach(x=>x!==r&&x.classList.remove('cur'));r.classList.add('cur');lensP=p;
  const lim=!p.neg&&p.min!=null&&p.max!=null&&p.max<100000?[el('dt',{},'Plage'),el('dd',{},`de ${fr(String(p.min))} à ${fr(String(p.max))}`)]:[];
  L.replaceChildren(...[el('h4',{},p.label),el('p',{},p.help),(p.auto||p.guess)&&el('p',{class:'auto'},p.auto?"Explication automatique, faite à partir du nom.":"Explication déduite : ce réglage n'est pas documenté."),
    el('dl',{},el('dt',{},'Au départ'),el('dd',{},fr(out(p,p.orig))),p.game&&[el('dt',{},'Sans mod'),el('dd',{},fr(p.game))],lim,el('dt',{},'Nom technique'),el('dd',{},p.name),p.comment&&[el('dt',{},"Note de l'auteur"),el('dd',{lang:'en'},p.comment)]),
    !same(p,val(p),p.orig)&&el('button',{class:'link',onclick:()=>{edits.set(p.id,p.orig);if(same(p,p.orig,p.value))edits.delete(p.id);bad.delete(p.id);r.replaceWith(row(p,r.dataset.m));render(true);lens(p)}},'Remettre la valeur de départ')].filter(Boolean));
  L.hidden=false;
  if(matchMedia('(max-width:1080px)').matches){if(r.nextSibling!==L)r.after(L);return}
  if(L.parentNode!==sh)sh.append(L);
  const a=sh.getBoundingClientRect(),b=r.getBoundingClientRect(),m=$('#main').getBoundingClientRect();
  const y=b.top-a.top+b.height/2,h=L.offsetHeight,floor=m.bottom-a.top-h-($('#bar').hidden?16:86);
  let top=Math.max(0,y-26);if(top>floor)top=Math.max(0,floor);L.style.top=top+'px';
  const x0=b.right-a.left,x1=a.width-300,ty=top+20;
  $('#wire').replaceChildren(svg('path',{d:`M${x0+6} ${y}H${x0+20}L${x0+36} ${ty}H${x1}`}),svg('rect',{x:-5,y:-5,width:10,height:10,transform:`translate(${x0} ${y}) rotate(45)`}));
}
const svg=(t,a)=>{const e=document.createElementNS('http://www.w3.org/2000/svg',t);for(const k in a)e.setAttribute(k,a[k]);return e};

function sheet(ps,modId){
  const groups=new Map();for(const p of ps){if(!groups.has(p.group))groups.set(p.group,[]);groups.get(p.group).push(p)}
  // Beaucoup de groupes d'un seul réglage : une liste simple se lit mieux.
  const flat=groups.size>4&&ps.length<=groups.size*1.5;
  const body=el('div',{class:'body'});
  if(flat){const g=el('div',{class:'rows grp'});for(const p of ps){const r=row(p);r.querySelector('b').textContent=p.group;r.querySelector('.k').textContent=p.label+(p.detail?', '+p.detail:'');g.append(r)}body.append(g)}
  else for(const[g,l]of groups){
    const rows=el('div',{class:'rows'},l.map(p=>row(p)));
    if(groups.size<=3)body.append(el('section',{class:'grp'},el('h3',{},g),rows));
    else{const k=modId+g,d=el('details',{class:'grp',ontoggle:()=>opened.set(k,d.open)},el('summary',{},g,el('em',{},plural(l.length,'réglage','réglages'))),rows);d.open=opened.has(k)?opened.get(k):l.some(p=>edits.has(p.id));body.append(d)}
  }
  return el('div',{class:'sheet'},body,wire(),el('aside',{id:'lens',hidden:true}));
}
const wire=()=>{const s=svg('svg',{id:'wire','aria-hidden':'true'});return s};

function modPage(m){
  const can=m.listed&&!m.empty,sw=el('input',{type:'checkbox',role:'switch','aria-label':'Activer '+m.name,disabled:!can||running,onchange:async()=>{const r=await api('toggle',{id:m.id,enabled:sw.checked});if(r){render();toast(`${m.name} est ${sw.checked?'activé':'désactivé'}. Ce sera pris en compte au prochain lancement du jeu.`)}}});
  sw.checked=m.enabled&&!m.empty;
  const P=m.params.filter(p=>adv||!p.advanced||edits.has(p.id)),ex=P.filter(p=>p.source==='exml'),lu=P.filter(p=>p.source==='lua'),hid=m.params.filter(p=>p.advanced).length;
  const out=[el('div',{class:'head'},el('div',{},el('h1',{},m.name),el('p',{class:'lead'},m.desc||'Pas de description pour ce mod. Sa page Nexus Mods en dit plus.')),
      el('div',{class:'state'},el('span',{},m.empty?'Vide':m.enabled?'Activé':'Désactivé'),el('span',{class:'sw'},sw,el('s')))),
    el('div',{class:'links'},el('button',{class:'link',onclick:()=>api('open',{id:m.id})},'Ouvrir son dossier'))];
  if(m.empty)out.push(note(m.vortex?"Ce dossier ne contient aucun fichier de mod. Il est sans doute désactivé dans Vortex.":"Ce dossier ne contient aucun fichier de mod. Il est vide, ou désactivé dans Vortex."));
  else if(!m.listed)out.push(note("Le jeu n'a pas encore vu ce mod. Lance-le une fois pour pouvoir l'activer ou le désactiver ici."));
  if(m.conflicts)out.push(note('Conflit possible, ces mods remplacent le même fichier. '+m.conflicts.join(' ; ')));
  if(ex.length&&lu.length||lu.length){
    if(ex.length)out.push(el('h2',{class:'src'},'Pris en compte au prochain lancement'),sheet(ex,m.id));
    out.push(el('h2',{class:'src'},'À reconstruire avec AMUMSS',el('button',{class:'link',onclick:build,style:'font:400 15px Text'},'Lancer AMUMSS')),el('p',{},'Ces réglages sont dans le script du mod. Après les avoir enregistrés, lance AMUMSS pour recréer le mod.'));
    if(ex.length){out.push(...stack(lu,m.id))}else out.push(sheet(lu,m.id));
  }else if(ex.length)out.push(sheet(ex,m.id));
  if(!P.length&&!m.empty)out.push(el('div',{class:'empty'},el('h2',{},m.tool?'Rien à régler ici':'Ce mod n\u2019a pas de réglage'),el('p',{},m.tool?'Ce dossier sert aux outils de création de mods.':m.content?`Il contient surtout des listes d'objets (environ ${m.content.toLocaleString('fr')} valeurs), que l'outil n'affiche pas. Tu peux l'activer ou le désactiver.`:'Il ajoute ou remplace des fichiers du jeu. Tu peux seulement l\u2019activer ou le désactiver.')));
  if(P.length&&m.content)out.push(el('p',{class:'lead',style:'margin-top:24px;font-size:14.5px'},`Ce mod contient aussi environ ${m.content.toLocaleString('fr')} valeurs de contenu : objets, articles de boutique, dialogues, personnages. Ce ne sont pas des réglages, l'outil ne les affiche pas.`));
  if(hid){const c=el('input',{type:'checkbox',role:'switch','aria-label':'Afficher les réglages techniques',onchange:()=>{adv=c.checked;render(true)}});c.checked=adv;out.push(el('div',{class:'adv'},el('span',{class:'sw'},c,el('s')),el('span',{},`Afficher les réglages techniques (${hid})`)))}
  return out;
}
// Une seule zone de lecture par page : la seconde liste la partage.
function stack(ps,id){const s=sheet(ps,id+'l');s.querySelector('#lens').remove();s.querySelector('#wire').remove();return[s]}
const note=(t,b)=>el('div',{class:'note'},el('span',{},t),b);
async function build(){if(edits.size)return toast('Enregistre ou annule tes modifications avant de lancer AMUMSS.',{err:true});if(await api('build'))toast('AMUMSS est ouvert dans une autre fenêtre. Suis ses questions, puis reviens ici.')}

function searchPage(){
  const w=norm(q).split(/\s+/).filter(Boolean),res=[],mods=[];
  for(const m of S.mods){if(w.every(x=>norm(m.name+' '+m.folder).includes(x)))mods.push(m);for(const p of m.params)if(w.every(x=>norm([p.label,p.name,p.group,p.help,m.name].join(' ')).includes(x)))res.push([m,p])}
  const body=el('div',{class:'body'},el('div',{class:'rows grp'},res.slice(0,80).map(([m,p])=>row(p,m.name))));
  return[el('h1',{},'Recherche'),el('p',{class:'lead'},res.length?plural(res.length,'réglage trouvé','réglages trouvés')+(res.length>80?', les 80 premiers sont affichés.':'.'):'Aucun réglage ne correspond. Essaie un autre mot, comme « lumière » ou « électricité ».'),
    mods.length?el('div',{class:'links'},mods.map(m=>el('button',{class:'link',onclick:()=>{q='';$('#q').value='';go(m.id)}},m.name))):null,
    res.length?el('div',{class:'sheet'},body,wire(),el('aside',{id:'lens',hidden:true})):null];
}
async function historyPage(){
  const l=await api('backups');if(!l||view!=='history'||q)return;
  page(el('h1',{},'Copies de sécurité'),el('p',{class:'lead'},"L'outil copie les fichiers avant chaque changement. Reviens à une copie pour annuler ce changement et ceux qui l'ont suivi dans les mêmes fichiers."),
    el('div',{class:'links'},el('button',{class:'link',onclick:()=>api('open',{id:'copies'})},'Ouvrir le dossier des copies')),
    el('div',{style:'margin-top:26px'},l.length?l.map(b=>el('div',{class:'bk'},el('time',{},new Date(b.when).toLocaleString('fr',{day:'numeric',month:'short',hour:'2-digit',minute:'2-digit'})),el('div',{},el('b',{},b.title),el('ul',{},(b.lines||[]).slice(0,8).map(x=>el('li',{},x)),b.lines&&b.lines.length>8?el('li',{},`et ${b.lines.length-8} autres`):null)),
      el('button',{class:'plain',onclick:async()=>{if(await api('restore',{id:b.id})){toast('Fichiers remis comme avant ce changement.');render()}}},'Revenir avant'))):el('div',{class:'empty'},el('h2',{},'Aucune copie pour le moment'),el('p',{},'La première sera créée quand tu enregistreras un réglage.'))));
}
let ver=null;
async function checkUpdate(loud){
  let r;
  if(loud)r=await api('version');
  else try{const f=await fetch('/api/version',{method:'POST',headers:{'X-Token':T},body:'{}'});r=f.ok?await f.json():null}catch{r=null}
  if(!r)return;
  ver=r;const b=$('#upd');b.hidden=!r.latest.newer;b.textContent='Installer la version '+r.latest.version;
  if(loud){if(r.latest.newer){view='update';render()}else toast("Tu as déjà la dernière version.")}
}
function updatePage(){
  const l=ver.latest,b=el('button',{class:'primary',onclick:async()=>{
    if(edits.size)return toast('Enregistre ou annule tes modifications avant la mise à jour.',{err:true});
    b.disabled=true;b.textContent='Installation en cours…';
    if(!await api('update')){b.disabled=false;b.textContent='Installer et redémarrer l\u2019outil';return}
    page(el('h1',{},"L'outil redémarre"),el('p',{class:'lead'},'Cette fenêtre se recharge toute seule dans quelques secondes.'));$('#side').inert=true;
    for(let i=0;i<60;i++){await new Promise(r=>setTimeout(r,700));try{const f=await fetch('/api/state',{method:'POST',headers:{'X-Token':T},body:'{}'});if(f.ok&&i>1)return location.reload()}catch{}}
    page(el('h1',{},'Mise à jour installée'),el('p',{class:'lead'},"Ferme cette fenêtre, puis relance l'outil."));
  }},'Installer et redémarrer l\u2019outil');
  return[el('h1',{},'Version '+l.version),el('p',{class:'lead'},`Tu utilises la version ${ver.current}. Tes réglages et tes copies de sécurité sont conservés.`),l.notes&&el('p',{class:'notes'},l.notes),b];
}
function pathsPage(){
  const g=el('input',{value:S.game,spellcheck:'false'}),a=el('input',{value:S.amumss,spellcheck:'false'});
  return[el('h1',{},'Outil'),el('p',{class:'lead'},S.found?"L'outil les a trouvés tout seul. Change-les si tu déplaces le jeu ou AMUMSS.":"Le jeu n'a pas été trouvé. Colle ici l'adresse de son dossier."),
    el('label',{class:'field'},el('b',{},'No Man\u2019s Sky'),el('span',{},'Le dossier qui contient GAMEDATA et Binaries.'),g),
    el('label',{class:'field'},el('b',{},'AMUMSS'),el('span',{},'Le dossier qui contient BUILDMOD.bat. Laisse vide si tu ne l\u2019utilises pas.'),a),
    el('div',{style:'margin-top:22px'},el('button',{class:'primary',onclick:async()=>{if(await api('paths',{game:g.value,amumss:a.value})){toast('Dossiers enregistrés.');first();render()}}},'Enregistrer les dossiers')),
    el('h2',{class:'t'},'Mises à jour'),el('p',{class:'lead'},(ver?`Tu utilises la version ${ver.current}. `:'')+"L'outil interroge GitHub à chaque ouverture. Il n'installe rien sans ton accord."),el('div',{class:'links'},el('button',{class:'link',onclick:()=>checkUpdate(true)},'Chercher une mise à jour'))];
}
const page=(...c)=>$('#main').replaceChildren(...[running&&el('div',{class:'strip'},'No Man\u2019s Sky est ouvert. Tu peux préparer tes réglages, mais ferme-le pour les enregistrer.')].filter(Boolean),el('div',{class:'page'},c.flat().filter(Boolean)));
function render(keep){
  if(!S)return;const top=$('#main').scrollTop;sidebar();bar();
  if(!S.found&&view==='mod')view='paths';
  const all=S.allOff&&view==='mod'?note('Le jeu a désactivé tous les mods, souvent après un plantage.',el('button',{class:'plain',onclick:async()=>{if(await api('allon')){render();toast('Mods réactivés.')}}},'Tout réactiver')):null;
  if(q)page(searchPage());else if(view==='history')historyPage();else if(view==='paths')page(pathsPage());else if(view==='update'&&ver)page(updatePage());
  else{const m=S.mods.find(m=>m.id===cur);m?page(all,modPage(m)):page(el('h1',{},'Aucun mod installé'),el('p',{class:'lead'},'Place tes mods dans GAMEDATA\\MODS, puis rouvre l\u2019outil.'),el('div',{class:'links'},el('button',{class:'link',onclick:()=>api('open',{id:'mods'})},'Ouvrir le dossier des mods')))}
  if(keep)$('#main').scrollTop=top;
  const f=lensP&&document.querySelector(`[data-p="${lensP.id}"]`)||document.querySelector('.sheet .row');
  if(f&&f.offsetParent){const p=param(f.dataset.p);if(p)lens(p)}
}
function first(){view='mod';const m=S.mods.find(m=>!m.tool&&m.params.some(p=>p.name==='DisableBasePowerRequirements'))||S.mods.find(m=>!m.tool&&m.params.length)||S.mods[0];cur=m?m.id:null}

$('#q').addEventListener('input',e=>{q=e.target.value.trim();render()});
document.querySelectorAll('.foot button').forEach(b=>b.addEventListener('click',()=>{q='';$('#q').value='';view=b.dataset.view;render();$('#main').scrollTop=0}));
$('#undo').addEventListener('click',()=>{edits.clear();bad.clear();render(true)});
$('#save').addEventListener('click',async()=>{
  const n=edits.size,r=await api('save',{changes:[...edits].map(([id,value])=>({id,value}))});if(!r)return;
  edits.clear();render(true);
  const t=plural(n,'réglage enregistré','réglages enregistrés');
  r.build?toast(t+'. Lance AMUMSS pour appliquer ceux du script.',{act:['Lancer AMUMSS',build]}):toast(t+'. Pris en compte au prochain lancement du jeu.',{act:['Lancer le jeu',()=>api('play')]});
});
addEventListener('keydown',e=>{if(e.ctrlKey&&e.key==='s'){e.preventDefault();if(!$('#bar').hidden&&!$('#save').disabled)$('#save').click()}if(e.ctrlKey&&e.key==='f'){e.preventDefault();$('#q').focus()}});
addEventListener('resize',()=>lensP&&lens(lensP));
new EventSource('/live?t='+T).onmessage=e=>{const r=e.data==='true';if(S&&r!==running){running=S.running=r;if(!r&&!edits.size)api('state').then(()=>render(true));else render(true)}};
// Après un build AMUMSS, les fichiers ont changé : relire au retour dans la fenêtre.
addEventListener('focus',()=>{if(S&&!edits.size&&view==='mod'&&!q)api('state').then(()=>{if(!edits.size&&!document.activeElement?.closest?.('.row'))render(true)})});
api('state').then(r=>{if(r){first();render();checkUpdate()}});
