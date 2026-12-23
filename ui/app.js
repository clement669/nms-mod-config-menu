'use strict';
const T=new URLSearchParams(location.search).get('t');
const $=s=>document.querySelector(s);
const el=(t,a={},...c)=>{const e=document.createElement(t);for(const k in a){const v=a[k];if(v==null||v===false)continue;if(k.startsWith('on'))e.addEventListener(k.slice(2),v);else if(k==='class')e.className=v;else e.setAttribute(k,v===true?'':v)}for(const x of c.flat())if(x!=null&&x!==false)e.append(x);return e};
let U={},LANG='en',LANGS=[],VER='';
// Clair, sombre, ou comme Windows.
const night=matchMedia('(prefers-color-scheme:dark)');
let theme=document.documentElement.dataset.theme||'';
const paintTheme=()=>document.documentElement.toggleAttribute('data-dark',theme?theme==='dark':night.matches);
night.addEventListener('change',paintTheme);paintTheme();
const t=(k,v={})=>(U[k]||k).replace(/\{(\w+)\}/g,(m,x)=>x in v?v[x]:m);
const tn=(k,n,v={})=>t(k+(new Intl.PluralRules(LANG).select(n)==='one'?'_one':'_other'),{n:n.toLocaleString(LANG),...v});
const dec=()=>(1.5).toLocaleString(LANG)[1];
let folded=false;
let S=null,cur=null,view='mod',running=false,adv=false,q='';
const edits=new Map(),opened=new Map();

async function api(n,b={}){
  let r,j;
  try{r=await fetch('/api/'+n,{method:'POST',headers:{'X-Token':T},body:JSON.stringify(b)});j=await r.json()}
  catch{toast(t('noreply'),{err:true});return null}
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
const fr=v=>{const l=String(v).toLowerCase();return l==='true'?t('v_on'):l==='false'?t('v_off'):v===''?t('v_empty'):num(v).replace('.',dec())};
const norm=s=>s.toLowerCase().normalize('NFD').replace(/[\u0300-\u036f]/g,'');
const calm=matchMedia('(prefers-reduced-motion:reduce)').matches;
// Un nom technique se coupe entre ses mots, pas au milieu.
const tech=s=>s.split(/(?<=[a-z0-9])(?=[A-Z])|(?<=_)/).flatMap((x,i)=>i?[document.createElement('wbr'),x]:[x]);
const flip=v=>/^-/.test(v)?v.slice(1):/^0(\.0+)?$/.test(v)?v:'-'+v;
const out=(p,v)=>p.neg?flip(v):v;
const same=(p,a,b)=>p.kind==='text'?a===b:p.kind==='bool'?a.toLowerCase()===b.toLowerCase():parseFloat(a)===parseFloat(b);

// Défilement adouci (Lenis), sauf si Windows demande moins d'animations.
const glide={};
if(!calm)for(const id of['#main','#list'])
  glide[id]=new Lenis({wrapper:$(id),content:$(id).firstElementChild,autoRaf:true,lerp:.14});
function jump(id,y){const l=glide[id];if(!l){$(id).scrollTop=y;return}l.resize();l.scrollTo(y,{immediate:true,force:true})}

function toast(msg,o={}){
  const d=el('div',{class:o.err?'err':null},el('span',{},msg),o.act&&el('button',{onclick:()=>{d.remove();o.act[1]()}},o.act[0]));
  $('#toast').style.left=$('#prof').getBoundingClientRect().right+12+'px';$('#toast').replaceChildren(d);clearTimeout(toast.t);toast.t=setTimeout(()=>{d.classList.add('bye');setTimeout(()=>d.remove(),calm?0:180)},o.act||o.err?12000:4500);
}

function sidebar(){
  const has=m=>m.params.some(p=>!p.advanced);
  const cat=[[t('cat_set'),m=>!m.tool&&has(m)],[t('cat_none'),m=>!m.tool&&!has(m),true],[t('cat_tools'),m=>m.tool]];
  const top=$('#list').scrollTop,item=m=>{
    const n=m.params.filter(p=>edits.has(p.id)).length;
    return el('button',{class:'mod '+(m.enabled&&!m.empty&&!S.allOff?'on':'off'),'aria-current':view==='mod'&&!q&&cur===m.id?'true':null,onclick:()=>{q='';$('#q').value='';go(m.id)}},
      el('i',{'aria-hidden':'true'}),el('span',{},m.name,el('span',{class:'sr'},' ('+t(m.enabled?'v_on':'v_off')+')')),n?el('small',{},tn('edits',n)):null)};
  const home=el('button',{class:'mod home','aria-current':view==='home'&&!q?'true':null,onclick:()=>show('home')},svgIcon('M3 9.2 10 3l7 6.2M5 8v8.5h10V8'),el('span',{},t('hm_nav')));
  $('#mods').replaceChildren(home,...cat.flatMap(([h,f,folds])=>{
    const l=S.mods.filter(f);if(!l.length)return[];
    if(!folds)return[el('h2',{},h),...l.map(item)];
    const box=el('div',{class:'fold'+(folded?' shut':''),id:'nocfg'},el('div',{},l.map(item)));box.inert=folded;
    const b=el('button',{'aria-expanded':String(!folded),'aria-controls':'nocfg',onclick:()=>{
      folded=!folded;b.setAttribute('aria-expanded',String(!folded));box.classList.toggle('shut',folded);box.inert=folded;api('fold',{enabled:folded})}},h,el('small',{},l.length.toLocaleString(LANG)));
    return[el('h2',{class:'folds'},b),box]}),
    ...(S.found&&!S.gift.installed&&!S.gift.hidden?[el('h2',{},t('gift_h')),el('button',{class:'mod off gift','aria-current':view==='gift'&&!q?'true':null,onclick:()=>show('gift')},el('i',{'aria-hidden':'true'}),el('span',{},S.gift.name))]:[]));
  jump('#list',top);pill();{const n=clashes().length,b=$('#clash');b.hidden=!n;b.textContent=tn('cf_nav',n)}
  document.querySelectorAll('.foot button').forEach(b=>b.toggleAttribute('aria-current',false)||(view===b.dataset.view&&!q&&b.setAttribute('aria-current','true')));
}
const svgIcon=d=>{const s=svg('svg',{viewBox:'0 0 20 20','aria-hidden':'true',class:'ic'});s.append(svg('path',{d}));return s};
// Le repère du mod choisi glisse d'une ligne à l'autre.
let pillY=null;
function pill(){
  const b=$('.mod[aria-current=true]');if(!b){pillY=null;return}
  const y=b.offsetTop,p=el('span',{class:'pill','aria-hidden':'true'});
  p.style.top=y+'px';p.style.height=b.offsetHeight+'px';$('#mods').prepend(p);
  if(pillY!=null&&pillY!==y&&!calm)p.animate([{transform:`translateY(${pillY-y}px)`},{transform:'none'}],{duration:260,easing:'cubic-bezier(.2,.8,.2,1)'});
  pillY=y;
}
function go(id){if(cur!==id)lensP=null;view='mod';cur=id;render();jump('#main',0);turn()}

function control(p){
  const lab={'aria-label':p.group+', '+p.label,'aria-describedby':'lens'};
  if(p.kind==='bool'){
    const i=el('input',{type:'checkbox',role:'switch',...lab,onchange:()=>set(p,i.checked?'true':'false')});
    i.checked=val(p).toLowerCase()==='true';return el('span',{class:'sw'},i,el('s'));
  }
  if(p.kind==='text')return el('input',{class:'txt',value:val(p),...lab,oninput:e=>set(p,e.target.value)});
  const box=el('span',{class:'num'});let sl;
  const i=el('input',{inputmode:'decimal',value:out(p,num(val(p))).replace('.',dec()),...lab,oninput:()=>put(i.value,true),onkeydown:e=>{if(e.key==='ArrowUp'||e.key==='ArrowDown'){e.preventDefault();bump((e.key==='ArrowUp'?1:-1)*(e.shiftKey?10:1))}}});
  const[lo,hi]=ends(p,'min','max');
  const put=(t,typing)=>{const v=t.trim().replace(',','.');
    const ok=(p.kind==='int'?/^-?\d+$/:/^-?\d+(\.\d+)?$/).test(v)&&(lo==null||+v>=lo)&&(hi==null||+v<=hi);
    box.classList.toggle('bad',!ok);i.setAttribute('aria-invalid',String(!ok));if(!typing)i.value=v.replace('.',dec());set(p,ok?out(p,v):v,!ok);if(sl)sl.sync()};
  const bump=d=>{let v=(parseFloat(i.value.replace(',','.'))||0)+d*stepOf(p);if(lo!=null)v=Math.max(lo,v);if(hi!=null)v=Math.min(hi,v);put(String(+v.toFixed(6)))};
  box.append(hold(t('dec'),k=>bump(-k),'−'),i,hold(t('inc'),k=>bump(k),'+'));
  sl=slider(p,lab['aria-label'],v=>put(String(v)));return sl?el('span',{class:'dial'},sl,box):box;
}
// Les bornes d'un réglage, telles qu'affichées : une consommation est notée en négatif dans le jeu.
const ends=(p,a,b)=>{const x=p[a],y=p[b];return p.neg?[y==null?null:-y||0,x==null?null:-x]:[x,y]};
// Le pas vient de l'auteur du mod ; sans indication, il suit la taille de la valeur : 0,01 pour 0,25 et 10 pour 250.
function autoStep(p){
  if(p.step)return p.step;
  const v=Math.abs(parseFloat(p.orig))||0,s=v?10**(Math.floor(Math.log10(v))-1):.1;
  return p.kind==='int'?Math.max(1,s):+s.toPrecision(1);
}
const stepOf=p=>{const s=autoStep(p);return p.kind==='int'?Math.max(1,Math.round(s)):s};
// Un curseur n'a de sens qu'entre deux bornes connues : conseillées de préférence, sinon absolues.
function slider(p,label,put){
  let[a,b]=ends(p,'low','high');const[lo,hi]=ends(p,'min','max');
  if(a==null)a=lo;if(b==null)b=hi;if(a==null||b==null||b<=a)return null;
  const pos=v=>Math.min(1,Math.max(0,(v-a)/(b-a))),now=()=>parseFloat(out(p,val(p)).replace(',','.'));
  const r=el('input',{type:'range',min:a,max:b,step:'any',tabindex:-1,'aria-label':label,oninput:()=>{
    const s=stepOf(p);let v=+r.value;v=v-a<s/2?a:b-v<s/2?b:Math.round(v/s)*s;put(+Math.min(b,Math.max(a,v)).toFixed(6));paint()}});
  const at=v=>{r.value=v;box.style.setProperty('--v',pos(v))},paint=()=>{const v=now();if(!isNaN(v))at(v)};
  const mark=p.game?parseFloat(out(p,p.game)):NaN,box=el('span',{class:'range'},r,mark>=a&&mark<=b?el('i',{style:'--at:'+pos(mark),title:t('no_mod')+' : '+fr(String(mark)),'aria-hidden':'true'}):null);
  box.sync=paint;box.at=at;paint();return box;
}
// Quand beaucoup de valeurs changent d'un coup, elles glissent vers la nouvelle au lieu de sauter.
let slideId=0,slideEnd=null;
const shown=()=>new Map([...document.querySelectorAll('.row')].map(r=>[r.dataset.p,r.querySelector('.num input')?.value]));
function slide(from){
  slideEnd?.();if(calm)return;
  const f=x=>parseFloat((x||'').replace(',','.')),l=[];
  for(const r of document.querySelectorAll('.row')){
    const i=r.querySelector('.num input');if(!i)continue;const a=f(from.get(r.dataset.p)),b=f(i.value);
    if(isFinite(a)&&isFinite(b)&&a!==b)l.push({i,g:r.querySelector('.range'),a,b,end:i.value,d:Math.max(...[a,b].map(x=>(String(x).split('.')[1]||'').length))})}
  if(!l.length)return;
  const id=++slideId,t0=performance.now();
  slideEnd=()=>{slideId++;slideEnd=null;for(const x of l){x.i.value=x.end;x.g?.sync()}};
  const step=now=>{
    if(id!==slideId)return;const k=Math.min(1,Math.max(0,(now-t0)/420)),e=1-(1-k)**3;
    if(k===1)return slideEnd();
    for(const x of l){const v=x.a+(x.b-x.a)*e;x.i.value=v.toFixed(x.d).replace('.',dec());x.g?.at(v)}
    requestAnimationFrame(step)};
  step(t0);
}
for(const e of['pointerdown','keydown'])addEventListener(e,()=>slideEnd?.(),true);
// Garder le bouton enfoncé fait défiler la valeur, de plus en plus vite.
function hold(label,f,txt){
  let h=0,n=0,k=1;const stop=()=>{clearTimeout(h);h=0};
  const again=()=>{f(k);n++;h=setTimeout(again,n<8?90:35)};
  return el('button',{tabindex:-1,'aria-label':label,title:t('step_tip'),onpointerdown:e=>{if(e.button)return;e.target.setPointerCapture(e.pointerId);n=0;k=e.shiftKey?10:1;f(k);stop();h=setTimeout(again,380)},
    onpointerup:stop,onpointercancel:stop,onlostpointercapture:stop,onclick:e=>{if(!e.detail)f(1)}},txt);
}
const bad=new Set();
function set(p,v,isBad){
  isBad?bad.add(p.id):bad.delete(p.id);
  if(!isBad&&same(p,v,p.value))edits.delete(p.id);else edits.set(p.id,v);
  document.querySelector(`[data-p="${p.id}"]`)?.classList.toggle('mod-ed',edits.has(p.id));
  bar();sidebar();lens(p);paintPresets();
}
function bar(){
  for(const b of bad)if(!edits.has(b))bad.delete(b);
  const n=edits.size,b=bad.size;{const B=$('#bar');B.classList.toggle('up',!!n);B.inert=!n}
  if(!n)review(false);else if(!$('#review').hidden)fillReview();
  if(n)
  $('#count span').textContent=b?tn('fix',b):running?t('close_to_save'):tn('changed',n);
  $('#save').disabled=!!b||running;$('#save').style.opacity=b||running?.5:1;
}

// Relire ses changements avant de les enregistrer.
function review(open){
  const R=$('#review'),b=$('#count');if(open===undefined)open=R.hidden;
  if(open===!R.hidden)return;b.setAttribute('aria-expanded',String(open));R.hidden=!open;if(open)fillReview();
}
function fillReview(){
  const R=$('#review'),top=R.scrollTop;
  R.replaceChildren(...S.mods.map(m=>{
    const l=m.params.filter(p=>edits.has(p.id));if(!l.length)return null;
    return el('section',{},el('h3',{},m.name),el('ul',{},l.map(p=>{
      const v=edits.get(p.id),u=p.unit?' '+p.unit:'';
      return el('li',{class:bad.has(p.id)?'bad':null},el('button',{class:'link',onclick:()=>{review(false);reveal(m,p)}},p.group===p.label?p.label:p.group+', '+p.label.toLowerCase()),
        el('span',{class:'chg'},el('s',{},el('span',{class:'sr'},t('rv_from')+' '),fr(out(p,p.value))),svgIcon('M4 10h11M11 6l4 4-4 4'),el('b',{},el('span',{class:'sr'},t('rv_to')+' '),bad.has(p.id)?v:fr(out(p,v))+u)),
        el('button',{class:'plain',onclick:()=>{const from=shown();edits.delete(p.id);bad.delete(p.id);const o=!R.hidden;render(true);slide(from);if(o&&edits.size)R.querySelector('button')?.focus({preventScroll:true})}},t('undo')))})))}).filter(Boolean));
  R.scrollTop=top;
}
// Ouvre la page d'un mod sur un réglage précis.
function reveal(m,p){
  q='';$('#q').value='';view='mod';cur=m.id;if(p.advanced)adv=true;lensP=null;render();
  const r=document.querySelector(`[data-p="${p.id}"]`);if(!r)return jump('#main',0);
  const d=r.closest('details');if(d)d.open=true;
  requestAnimationFrame(()=>{const M=$('#main');jump('#main',Math.max(0,r.getBoundingClientRect().top-M.getBoundingClientRect().top+M.scrollTop-M.clientHeight/3));
    r.querySelector('.ctl input')?.focus({preventScroll:true});lens(p);r.classList.add('ok')});
}
function row(p,showMod){
  const r=el('div',{class:'row'+(edits.has(p.id)?' mod-ed':''),'data-p':p.id,onmouseenter:()=>lens(p),onfocusin:()=>lens(p)},
    el('div',{},el('b',{},showMod?p.group+' : '+p.label.toLowerCase():p.label),el('span',{class:'k'},[showMod,p.detail].filter(Boolean).join(', ')||tech(p.name))),
    el('div',{class:'ctl'},control(p),el('span',{class:'u'},p.unit||'')));
  return r;
}
const ICON={"info": "<svg viewBox=\"0 0 20 20\" aria-hidden=\"true\"><circle cx=\"10\" cy=\"10\" r=\"8\"/><path d=\"M10 9v5M10 6v.2\"/></svg>", "warn": "<svg viewBox=\"0 0 20 20\" aria-hidden=\"true\"><path d=\"M10 2.6 18.4 17H1.6ZM10 8v4M10 14.4v.2\"/></svg>"};
let lensP=null;
function lens(p){
  const sh=document.querySelector('.sheet'),L=$('#lens');if(!sh||!L)return;
  const r=sh.querySelector(`[data-p="${p.id}"]`);if(!r)return;
  document.querySelectorAll('.row.cur').forEach(x=>x!==r&&x.classList.remove('cur'));r.classList.add('cur');lensP=p;
  const lim=!p.neg&&p.min!=null&&p.max!=null&&p.max<100000?[el('dt',{},t('range')),el('dd',{},t('range_v',{a:fr(String(p.min)),b:fr(String(p.max))}))]:[];
  const block=(k,x,o)=>{const b=el('div',{class:'box '+k},el('span',{class:'ico'}),el('div',{},o&&el('b',{},o),el('p',{},x)));b.firstChild.innerHTML=ICON[k];return b};
  const note=p.comment&&p.comment.split(/\s+/).length>3?p.comment:'',v=parseFloat(out(p,val(p))),[lw,hg]=ends(p,'low','high'),far=(lw!=null&&v<lw)||(hg!=null&&v>hg);
  const said=note&&block('info',note,t('by_author'));if(said)said.querySelector('p').lang='en';
  L.replaceChildren(...[el('h4',{},p.label),p.auto&&said,block('info',p.help),(p.auto||p.guess)&&el('p',{class:'auto'},t(p.auto?'guess_auto':'guess_inf')),
    p.doc&&el('p',{class:'auto'},t('by_player')+' ',p.doc!==LANG&&el('button',{class:'link',onclick:()=>api('web',{id:p.id})},t('translate'))),
    p.warn&&block('warn',p.warn),far&&block('warn',t('out_adv',{a:lw==null?'−∞':fr(String(lw)),b:hg==null?'∞':fr(String(hg))})),!p.auto&&said,
    el('dl',{},el('dt',{},t('at_start')),el('dd',{},fr(out(p,p.orig))),p.game&&[el('dt',{},t(p.gameBy?'no_mod_by':'no_mod')),el('dd',{},fr(out(p,p.game)))],p.lost&&[el('dt',{},t('your_value')),el('dd',{},fr(out(p,p.lost)))],lim,el('dt',{},t('tech_name')),el('dd',{},tech(p.name)),p.comment&&!note&&!p.game&&[el('dt',{},t('author_note')),el('dd',{lang:'en'},p.comment)],lw!=null&&hg!=null&&[el('dt',{},t('advised')),el('dd',{},t('range_v',{a:fr(String(lw)),b:fr(String(hg))}))]),
    !same(p,val(p),p.orig)&&el('button',{class:'link',onclick:()=>{edits.set(p.id,p.orig);if(same(p,p.orig,p.value))edits.delete(p.id);bad.delete(p.id);r.replaceWith(row(p,r.dataset.m));render(true);lens(p)}},t('reset')),
    !edits.has(p.id)&&!p.lost&&el('div',{class:'keep'},p.kept&&el('span',{},t('keep_yes')),el('button',{class:'link',onclick:async()=>{if(await api('keep',{id:p.id,enabled:!p.kept}))render(true)}},t(p.kept?'keep_off':'keep_on')))].filter(Boolean));
  L.hidden=false;
  if(matchMedia('(max-width:1080px)').matches){L.style.transform='';delete L.dataset.on;if(r.nextSibling!==L)r.after(L);return}
  if(L.parentNode!==sh)sh.append(L);
  const a=sh.getBoundingClientRect(),b=r.getBoundingClientRect(),m=$('#main').getBoundingClientRect();
  const y=b.top-a.top+b.height/2,h=L.offsetHeight,floor=m.bottom-a.top-h-($('#bar').inert?16:86);
  let top=Math.max(0,y-26);if(top>floor)top=Math.max(0,floor);{const f=!L.dataset.on;if(f)L.style.transition='none';L.style.transform=`translateY(${top}px)`;if(f){L.offsetHeight;L.style.transition='';L.dataset.on=1}}
  const x0=b.right-a.left,x1=a.width-300,ty=top+20;
  const W=$('#wire');if(!W.firstChild)W.append(svg('path',{}),svg('rect',{x:-5,y:-5,width:10,height:10}));
  W.firstChild.style.d=`path("M${x0+6} ${y}L${x0+20} ${y}L${x0+36} ${ty}L${x1} ${ty}")`;W.lastChild.style.transform=`translate(${x0}px,${y}px) rotate(45deg)`;
}
const svg=(t,a)=>{const e=document.createElementNS('http://www.w3.org/2000/svg',t);for(const k in a)e.setAttribute(k,a[k]);return e};

function sheet(ps,modId){
  const groups=new Map();for(const p of ps){if(!groups.has(p.group))groups.set(p.group,[]);groups.get(p.group).push(p)}
  // Beaucoup de groupes d'un seul réglage : une liste simple se lit mieux.
  const flat=groups.size>4&&ps.length<=groups.size*1.5,sects=ps.some(p=>p.section);
  // Si tous portent le même nom, on l'écrit une fois au lieu de le répéter à chaque ligne.
  const one=(flat||sects)&&groups.size>1&&ps.every(p=>p.label===ps[0].label&&!p.detail);
  const line=(p,grouped)=>{const r=row(p);if(grouped){r.querySelector('b').textContent=p.group;const k=r.querySelector('.k');one?k.remove():k.textContent=p.label+(p.detail?', '+p.detail:'');r.classList.toggle('slim',one)}return r};
  const fold=(name,l,rows,open)=>{const k=modId+name,d=el('details',{class:'grp',ontoggle:()=>opened.set(k,d.open)},el('summary',{},name,el('em',{},tn('nset',l.length))),rows);d.open=opened.has(k)?opened.get(k):open||l.some(p=>edits.has(p.id));return d};
  const body=el('div',{class:'body'});
  if(one)body.append(el('p',{class:'common'},el('b',{},ps[0].label),ps[0].unit?' ('+ps[0].unit+')':''));
  if(sects){
    const by=new Map();for(const p of ps){const k=p.section||'';if(!by.has(k))by.set(k,[]);by.get(k).push(p)}
    if(by.has('')){const l=by.get('');by.delete('');by.set('',l)}
    for(const[g,l]of by)body.append(fold(g||t('sect_other'),l,el('div',{class:'rows'},l.map(p=>line(p,groups.size>1))),true));
  }else if(flat)body.append(el('div',{class:'rows grp'},ps.map(p=>line(p,true))));
  else for(const[g,l]of groups){
    const rows=el('div',{class:'rows'},l.map(p=>row(p)));
    body.append(groups.size<=3?el('section',{class:'grp'},el('h3',{},g),rows):fold(g,l,rows,false));
  }
  return el('div',{class:'sheet'},body,wire(),el('aside',{id:'lens',hidden:true}));
}
const wire=()=>{const s=svg('svg',{id:'wire','aria-hidden':'true'});return s};

function modPage(m){
  const can=m.listed&&!m.empty,sw=el('input',{type:'checkbox',role:'switch','aria-label':t('enable_x',{m:m.name}),disabled:!can||running,onchange:async()=>{const on=sw.checked,r=await api('toggle',{id:m.id,enabled:on});if(r){r.on=on;render();toast(t(r.on?'toggled_on':'toggled_off',{m:m.name}))}}});
  sw.checked=m.enabled&&!m.empty;
  const P=m.params.filter(p=>adv||!p.advanced||edits.has(p.id)),ex=P.filter(p=>p.source==='exml'),lu=P.filter(p=>p.source==='lua'),hid=m.params.filter(p=>p.advanced).length;
  const out=[el('div',{class:'head'},el('div',{},el('div',{class:'title'},el('h1',{},m.name),m.score&&bolt(m)),el('p',{class:'lead'},m.desc||t('no_desc')),m.author&&el('p',{class:'who'},t('by',{a:m.author}))),
      el('div',{class:'state'},!m.tool&&!(m.gift&&!m.nexus)&&el('button',{class:'plain nx',onclick:()=>api('web',{id:m.id})},t(m.nexus?'nexus':'nexus_find')),el('span',{},t(m.empty?'s_empty':m.enabled?'s_on':'s_off')),el('span',{class:'sw'},sw,el('s')))),
    el('div',{class:'links'},el('button',{class:'link',onclick:()=>api('open',{id:m.id})},t('open_folder')),m.params.length&&!m.rich?el('button',{class:'link',onclick:()=>api('web',{id:m.id,name:'document'})},t('suggest')):null,m.gift&&el('button',{class:'link',disabled:running,onclick:()=>gift('del')},t('gift_del')))];
  if(m.empty)out.push(note(t(m.vortex?'empty_vortex':'empty_dir')));
  else if(!m.listed)out.push(note(t('unseen')));
  const cl=clashes().filter(c=>c.mods.includes(m.id));
  if(cl.length)out.push(note(t('cf_note',{m:[...new Set(cl.flatMap(c=>c.mods).filter(x=>x!==m.id))].map(nameOf).join(', ')}),el('button',{class:'plain',onclick:()=>show('conflicts')},t('cf_see'))));
  if(m.gift&&S.gift.old)out.push(note(t('gift_upd'),el('button',{class:'plain',disabled:running,onclick:()=>gift('add',true)},t('gift_updb'))));
  if(m.bad)out.push(note(t('bad_file',{e:m.bad})));
  if(m.presets)out.push(presets(m));
  if(ex.length&&lu.length||lu.length){
    if(ex.length)out.push(el('h2',{class:'src'},t('next_launch')),sheet(ex,m.id));
    out.push(el('h2',{class:'src'},t('rebuild_h'),el('button',{class:'link',onclick:build,style:'font:400 15px Text'},t('run_amumss'))),el('p',{},t('rebuild_p')));
    if(ex.length){out.push(...stack(lu,m.id))}else out.push(sheet(lu,m.id));
  }else if(ex.length)out.push(sheet(ex,m.id));
  if(!P.length&&!m.empty)out.push(el('div',{class:'empty'},el('h2',{},t(m.tool?'tool_h':'none_h')),el('p',{},m.tool?t('tool_p'):m.content?t('content_p',{n:m.content.toLocaleString(LANG)}):t('files_p'))));
  if(P.length&&m.content)out.push(el('p',{class:'lead beside'},t('content_note',{n:m.content.toLocaleString(LANG)})));
  if(hid){const c=el('input',{type:'checkbox',role:'switch','aria-label':t('show_adv',{n:hid}),onchange:()=>{adv=c.checked;render(true)}});c.checked=adv;out.push(el('div',{class:'adv'},el('span',{class:'sw'},c,el('s')),el('span',{},t('show_adv',{n:hid}))))}
  return out;
}
// Les préréglages livrés par l'auteur : ils remplissent la page, rien n'est écrit avant « Enregistrer ».
const fits=(m,c)=>Object.entries(c.values).every(([id,v])=>{const p=m.params.find(x=>x.id===id);return p&&same(p,val(p),v)});
function presets(m){
  return el('section',{class:'presets','aria-labelledby':'psh'},el('h2',{id:'psh'},t('presets')),
    el('div',{class:'seg'},m.presets.map(c=>el('button',{'data-ps':c.id,onclick:()=>{const from=shown();
      for(const[id,v]of Object.entries(c.values)){const p=m.params.find(x=>x.id===id);bad.delete(id);if(same(p,v,p.value))edits.delete(id);else edits.set(id,v)}
      lensP=null;render(true);document.querySelector(`[data-ps="${c.id}"]`)?.focus({preventScroll:true});slide(from)}},c.name)),el('span',{class:'own'},t('ps_custom'))),
    el('p',{role:'status',id:'psi'}));
}
function paintPresets(){
  const m=S.mods.find(m=>m.id===cur),b=document.querySelectorAll('[data-ps]');if(!m||!b.length)return;
  const on=m.presets.find(c=>fits(m,c));
  b.forEach(x=>x.setAttribute('aria-pressed',String(!!on&&x.dataset.ps===on.id)));
  $('.own').classList.toggle('on',!on);const i=$('#psi'),x=on?on.info:t('ps_own');if(i.textContent!==x)i.textContent=x;
}
// L'éclair : une jauge de ce que le mod raconte à l'outil.
const BOLT='M13.6 1.5 4.2 14.2h6.1L8.4 24.5 19.8 10.6h-6.6z';
function boltIcon(n,big){
  const y=24.5-23*n/100,id='b'+(big?'g':'p'),s=svg('svg',{viewBox:'-6 -4 36 34','aria-hidden':'true',class:'bolt'+(n===100?' full':'')});
  const clip=svg('clipPath',{id});clip.append(svg('rect',{x:-6,y,width:36,height:40}));
  s.append(clip,svg('path',{d:BOLT,class:'rim'}),svg('path',{d:BOLT,class:'juice','clip-path':`url(#${id})`}));
  if(n===100)for(const d of['M-1.5 5.5l2.6 1.6-1.4 1.5 2.7 1.7','M24.5 18.5l-2.6-1.6 1.4-1.5-2.7-1.7','M20.5 1.5l-1.2 2.4 1.9.3-1 2.3','M1.2 24l1.6-2.2-1.9-.5 1.5-2.1'])s.append(svg('path',{d,class:'spark'}));
  return s;
}
const pct=n=>(n/100).toLocaleString(LANG,{style:'percent'});
function bolt(m){
  const n=m.score.total;let h=0;
  const tip=el('div',{class:'tip',id:'tip',hidden:true},el('b',{},t('cp_name')+(LANG==='fr'?' : ':': ')+pct(n)),el('p',{},t(n===100?'cp_full':'cp_tip')),el('button',{class:'link',onclick:guide},t(n===100?'cp_doc':'cp_how')));
  const b=el('button',{class:'boltb','aria-label':t('cp_name')+', '+pct(n),'aria-haspopup':'dialog','aria-describedby':'tip',onclick:()=>{show(false);scoreBox(m)}},boltIcon(n));
  const show=on=>{clearTimeout(h);h=setTimeout(()=>{tip.hidden=!on;tip.style.translate='';const x=on?tip.getBoundingClientRect().right-innerWidth+20:0;if(x>0)tip.style.translate=-x+'px'},on?120:220)};
  const w=el('span',{class:'boltw',onmouseenter:()=>show(true),onmouseleave:()=>show(false),onfocusin:()=>show(true),onfocusout:e=>w.contains(e.relatedTarget)||show(false),onkeydown:e=>{if(e.key==='Escape')tip.hidden=true}},b,tip);
  return w;
}
const guide=()=>api('web',{name:'guide'});
async function infos(m,name,d){
  if(edits.size)return toast(t('upd_pending'),{err:true});
  if(await api('infos',{id:m.id,name})){d.close();render(true);toast(t('as_done'))}
}
function scoreBox(m){
  const make=(k,n)=>k||n?el('button',{class:'primary',onclick:()=>infos(m,'new',d)},k?t(k):tn('as_add',n)):null;
  const n=m.score.total,d=el('dialog',{class:'scoreb','aria-labelledby':'sbh',onclick:e=>{if(e.target===d)d.close()},onclose:()=>{d.remove();$('.boltb')?.focus({preventScroll:true});$('#tip')&&($('#tip').hidden=true)}},
    el('div',{class:'in'},el('div',{class:'sbt'},boltIcon(n,true),el('div',{},el('h2',{id:'sbh'},t('cp_name')),el('strong',{},pct(n)))),
      el('p',{},n===100?t('cp_full')+' ':'',t('cp_lead')),
      el('ul',{class:'parts'},m.score.parts.map(x=>el('li',{class:x.got>=x.max?'ok':x.got?'some':null},el('div',{},el('b',{},t('cp_'+x.key)),el('span',{},t('cp_'+x.key+'_h'))),el('em',{},x.got.toLocaleString(LANG)+' / '+x.max),el('i',{style:'--v:'+x.got/x.max,'aria-hidden':'true'})))),
      m.score.problems&&el('div',{class:'fixes'},el('b',{},t('cp_fix')),el('ul',{},m.score.problems.map(x=>el('li',{},x)))),
      (m.todo||m.infos)&&el('div',{class:'author'},el('b',{},t('as_h')),el('p',{},t('as_p')),m.infos?el('p',{},el('b',{},t('as_ship'))):null,el('div',{class:'acts'},
        !m.infos?make(m.todo?'as_new':null):m.todo?make(null,m.todo):null,m.infos?el('button',{class:'link',onclick:()=>infos(m,'open',d)},t('as_open')):null)),
      el('div',{class:'acts'},el('button',{class:'plain',onclick:guide},t(n<100?'cp_how':'cp_doc')),el('button',{class:'plain',onclick:()=>d.close()},t('close')))));
  document.body.append(d);d.showModal();
}
// Le mod offert avec l'outil.
async function gift(what,again){
  if(edits.size)return toast(t('upd_pending'),{err:true});
  const g=S.gift;if(!await api('gift',{name:what}))return;
  if(what==='add'){view='mod';const m=S.mods.find(m=>m.gift);if(m)cur=m.id;toast(t(again?'gift_updd':'gift_done',{m:g.name}))}else{first();if(what==='del')toast(t('gift_gone',{m:g.name}))}
  lensP=null;render();jump('#main',0);turn();
}
function giftPage(){
  const g=S.gift;
  return[el('h1',{},g.name),el('p',{class:'lead'},g.desc),el('p',{class:'say'},t('gift_p')),
    el('h2',{class:'t'},t('presets')),el('dl',{class:'offer'},g.presets.flatMap(x=>{const[a,b]=x.split('|');return[el('dt',{},a),el('dd',{},b)]})),
    el('div',{class:'acts'},el('button',{class:'primary',disabled:running,onclick:()=>gift('add')},t('gift_add')),!g.hidden&&el('button',{class:'plain',onclick:()=>gift('hide')},t('gift_no')))];
}
// Une seule zone de lecture par page : la seconde liste la partage.
function stack(ps,id){const s=sheet(ps,id+'l');s.querySelector('#lens').remove();s.querySelector('#wire').remove();return[s]}
const note=(x,b)=>el('div',{class:'note'},el('span',{},x),b);
async function build(){
  if(edits.size)return toast(t('build_pending'),{err:true});
  if(!await api('make'))return;
  q='';$('#q').value='';view='build';render();jump('#main',0);
}
// Suit AMUMSS : en cours, prêt à installer, ou arrêté sur un problème.
let job=null,watching=false;
async function watch(){
  if(watching)return;watching=true;
  while(view==='build'&&!q){
    const j=await api('makestatus');if(!j)break;
    if(view!=='build'||q)break;
    const same=job&&job.phase===j.phase&&$('#job');job=j;
    if(j.phase==='run'&&same)tickJob();else page(buildPage());
    if(j.phase!=='run')break;
    await new Promise(r=>setTimeout(r,1000));
  }
  watching=false;
}
const leaveBuild=async()=>{await api('makestop');job=null;view='mod';render();jump('#main',0)};
function tickJob(){
  const f=job.total?Math.max(0,job.script-1)/job.total:0,m=Math.floor(job.seconds/60),s=job.seconds%60;
  $('#job').value=f;$('#step').textContent=job.total?t('rb_step',{n:job.script,t:job.total,m:job.name.replace(/^[+!~_ ]+/,'')}):t('rb_prep');
  $('#time').textContent=m+':'+String(s).padStart(2,'0');$('#say').textContent=job.line;
}
function buildPage(){
  const j=job;
  if(j.phase==='run'){
    queueMicrotask(()=>$('#job')&&tickJob());
    return[el('h1',{},t('rb_run_h')),el('p',{class:'lead'},t('rb_run_p')),
      el('div',{class:'job'},el('div',{class:'jobtop'},el('b',{id:'step',role:'status'}),el('span',{id:'time'})),el('progress',{id:'job',max:1,'aria-labelledby':'step'}),el('p',{id:'say',lang:'en'})),
      el('button',{class:'plain',onclick:async()=>{await leaveBuild();toast(t('rb_stopped'))}},t('rb_stop'))];
  }
  const say=l=>l&&l.length?[el('h2',{class:'t'},t('rb_last')),el('pre',{class:'log',lang:'en'},l.join('\n'))]:null;
  const links=el('div',{class:'links'},el('button',{class:'link',onclick:()=>api('build').then(r=>r&&toast(t('build_open')))},t('rb_open')),el('button',{class:'link',onclick:()=>api('open',{id:'amumss'})},t('rb_folder')));
  if(j.phase==='error')return[el('h1',{},t('rb_err_h')),el('p',{class:'lead'},j.error+' '+t('rb_err_p')),links,say(j.details),
    el('div',{class:'acts'},el('button',{class:'primary',onclick:build},t('rb_retry')))];
  if(j.phase!=='ready'){view='mod';queueMicrotask(()=>render());return[]}
  const pick=new Set(j.mods.filter(m=>m.known&&m.changed).map(m=>m.folder)),any=j.mods.some(m=>m.changed);
  const go=el('button',{class:'primary',onclick:async()=>{
    go.disabled=true;const r=await api('makeinstall',{folders:[...pick]});if(!r){go.disabled=false;return}
    job=null;view='mod';render();jump('#main',0);toast(t('rb_done'),S.steam?{act:[t('play'),()=>api('play')]}:{});
  }},t('rb_install'));
  const upd=()=>{go.disabled=!pick.size||running};upd();
  return[el('h1',{},t('rb_ready_h')),el('p',{class:'lead'},t(any?'rb_ready_p':'rb_none')),
    j.errors?note(t('rb_errs')):null,j.errors?links:null,
    el('div',{class:'rows built'},j.mods.map(m=>{const name=m.folder.replace(/^[!~_ ]+/,'');const c=el('input',{type:'checkbox','aria-label':name,disabled:!m.changed,onchange:()=>{c.checked?pick.add(m.folder):pick.delete(m.folder);upd()}});c.checked=pick.has(m.folder);
      return el('label',{class:'pick'},c,el('b',{},name),el('span',{},!m.changed?t('rb_same'):m.known?tn('rb_files',m.changed):t('rb_new')))})),
    j.errors?say(j.details):null,
    el('div',{class:'acts'},any?go:null,el('button',{class:'plain',onclick:leaveBuild},t(any?'rb_leave':'go_mods')))];
}

// Après la mise à jour d'un mod : remettre les choix du joueur, ou accepter les nouveaux.
function lostNote(){
  const l=S.mods.filter(m=>m.lost),g=S.mods.filter(m=>m.gone),sum=(x,k)=>x.reduce((n,m)=>n+m[k],0),names=x=>x.map(m=>m.name).join(', ');
  if(!l.length&&!g.length)return null;
  const go=on=>async()=>{
    if(edits.size)return toast(t('lost_first'),{err:true});
    const r=await api('reapply',{enabled:on});if(!r)return;render(true);
    if(on&&l.length)toast(t('lost_done')+(r.skipped?' '+tn('lost_skip',r.skipped):'')+(r.build?' '+t('saved_build'):''),r.build?{act:[t('run_amumss'),build]}:{})};
  const say=[l.length&&tn('lost',sum(l,'lost'),{m:names(l)}),g.length&&tn('gone',sum(g,'gone'),{m:names(g)})].filter(Boolean).join(' ');
  return note(say,el('div',{class:'two'},l.length?[el('button',{class:'plain',onclick:go(true)},t('lost_apply')),el('button',{class:'link',onclick:go(false)},t('lost_forget'))]:el('button',{class:'plain',onclick:go(false)},t('gone_ok'))));
}
// --- Conflits entre mods ---
const clashes=()=>S.clashes||[];
const nameOf=id=>(S.mods.find(m=>m.id===id)||{}).name||'';
const show=v=>{q='';$('#q').value='';view=v;lensP=null;render();jump('#main',0);turn()};
function conflictsPage(){
  const l=clashes();
  if(S.allOff||!l.length)return[el('h1',{},t('cf_h')),el('p',{class:'lead'},t(S.allOff?'cf_off':'cf_none'))];
  return[el('h1',{},t('cf_h')),el('p',{class:'lead'},t('cf_p')),l.map(c=>{
    const names=c.mods.map(nameOf),game=c.items&&c.items.some(x=>x.game!=null),n=names.length,v=(x,s)=>s===''?'':fr(x.neg?flip(s):s);
    const prefer=c.mods.slice(1).map((id,i)=>el('button',{class:'plain',disabled:running,onclick:async()=>{
      if(edits.size)return toast(t('upd_pending'),{err:true});
      if(await api('prefer',{id,folders:c.mods.filter(x=>x!==id)})){render(true);toast(t('cf_done',{m:nameOf(id)}))}}},t('cf_prefer',{m:names[i+1]})));
    return el('section',{class:'cf'},el('h2',{},c.mods.map((id,i)=>[i?el('span',{},' / '):null,el('button',{class:'link',onclick:()=>go(id)},names[i])]).flat()),
      el('p',{},c.kind==='values'?tn('cf_values',c.count):t('cf_'+c.kind),' ',!c.sure?t('cf_unsure'):c.kind==='mixed'?null:el('b',{},t('cf_wins',{m:names[0]})+'.')),
      el('p',{class:'path'},c.file),
      c.items&&el('div',{class:'tbl',role:'table',style:`--n:${n+(game?1:0)}`},el('div',{role:'row',class:'th'},el('span',{role:'columnheader'},t('cf_setting')),names.map((x,i)=>el('span',{role:'columnheader',class:!i&&c.sure?'win':null},x)),game?el('span',{role:'columnheader'},t('cf_game')):null),
        c.items.map(x=>el('div',{role:'row'},el('span',{role:'cell',title:x.where},el('b',{},x.group),el('small',{},x.label)),x.vals.map((s,i)=>el('span',{role:'cell',class:!i&&c.sure?'win':null},v(x,s))),game?el('span',{role:'cell'},x.game==null?'?':v(x,x.game)):null))),
      c.items&&c.count>c.items.length?el('p',{},t('cf_more',{n:(c.count-c.items.length).toLocaleString(LANG)})):null,
      c.sure?el('div',{class:'acts'},prefer):null)})];
}
// --- Accueil ---
function homePage(all){
  const mods=S.mods.filter(m=>!m.tool),on=S.allOff?0:mods.filter(m=>m.enabled&&!m.empty).length,n=clashes().length,p=active();
  const notes=[all,gameNote(),lostNote()].filter(Boolean),warn=notes.length||n;
  const line=(k,v,b)=>el('div',{},el('dt',{},t(k)),el('dd',{},v),b||el('span'));
  const link=(k,f,v)=>el('button',{class:'link',onclick:f},t(k,v));
  const recent=el('div',{class:'recent'});
  if(mods.length)fetch('/api/backups',{method:'POST',headers:{'X-Token':T},body:'{}'}).then(f=>f.ok?f.json():[]).then(l=>{
    if(!l.length)return;
    recent.append(el('h2',{class:'t'},t('hm_recent')),el('ul',{},l.slice(0,3).map(b=>el('li',{},el('div',{},el('b',{},b.title),(b.lines||[]).length?el('span',{},b.lines[0]+(b.lines.length>1?` (+${(b.lines.length-1).toLocaleString(LANG)})`:'')):null),el('time',{},new Date(b.when).toLocaleString(LANG,{day:'numeric',month:'short',hour:'2-digit',minute:'2-digit'}))))),link('hm_all',()=>show('history')))}).catch(()=>{});
  return[notes,el('div',{class:'hero'},el('div',{},el('h1',{},t(running?'hm_run':warn?'hm_warn':'hm_ok')),el('p',{class:'lead'},t(running?'hm_run_p':mods.length?'hm_ok_p':'nomods_p'))),
      S.steam&&!running?el('button',{class:'primary big',onclick:()=>edits.size?toast(t('hm_unsaved'),{err:true}):api('play').then(r=>r&&toast(t('hm_start')))},t('play')):null),
    el('dl',{class:'status'},
      line('hm_prof',[el('i',{'data-color':p.color}),p.name],link('hm_change',()=>menu(true))),
      line('hm_mods',t('hm_mods_v',{a:on.toLocaleString(LANG),b:mods.length.toLocaleString(LANG)}),link('mods_folder',()=>api('open',{id:'mods'}))),
      line('hm_clash',n?tn('cf_nav',n):t('hm_none'),n?link(n>1?'cf_check':'cf_see',()=>show('conflicts')):null),
      line('tool',ver?ver.latest.newer?t('upd_version',{v:ver.latest.version}):t('hm_ver',{v:ver.current}):t('upd_version',{v:VER}),ver&&ver.latest.newer?link('hm_upd',()=>show('update')):null)),
    recent];
}
function gameNote(){
  return S.gameNew?note(t('gm_new'),el('div',{class:'two'},el('button',{class:'plain',onclick:async()=>{if(await api('gameseen'))render(true)}},t('gone_ok')),el('button',{class:'link',onclick:()=>{view='help';render();turn()}},t('dg_title')))):null;
}
let hits=[],hit=-1,hitMods=[];
function searchPage(){
  const w=norm(q).split(/\s+/).filter(Boolean),res=[],mods=[];
  for(const m of S.mods){if(w.every(x=>norm(m.name+' '+m.folder).includes(x)))mods.push(m);for(const p of m.params)if(w.every(x=>norm([p.label,p.name,p.group,p.help,m.name].join(' ')).includes(x)))res.push([m,p])}
  const body=el('div',{class:'body'},el('div',{class:'rows grp'},res.slice(0,80).map(([m,p])=>row(p,m.name))));
  res.sort((a,b)=>a[1].advanced-b[1].advanced);hits=res.slice(0,80);hit=-1;hitMods=mods;
  return[el('h1',{},t('search_h')),el('p',{class:'lead'},res.length?tn('found',res.length)+(res.length>80?' '+t('found_more'):''):t('found_none')),
    res.length||mods.length?el('p',{class:'keys'},el('kbd',{},'↑'),el('kbd',{},'↓'),' ',t('sr_move'),' ',el('kbd',{},t('sr_enter')),' ',t('sr_open')):null,
    mods.length?el('div',{class:'links'},mods.map(m=>el('button',{class:'link',onclick:()=>{q='';$('#q').value='';go(m.id)}},m.name))):null,
    res.length?el('div',{class:'sheet'},body,wire(),el('aside',{id:'lens',hidden:true})):null];
}
async function historyPage(){
  const l=await api('backups');if(!l||view!=='history'||q)return;
  page(el('h1',{},t('history')),el('p',{class:'lead'},t('hist_p')),
    el('div',{class:'links'},el('button',{class:'link',onclick:()=>api('open',{id:'copies'})},t('hist_open'))),
    el('div',{style:'margin-top:26px'},l.length?l.map(b=>el('div',{class:'bk'},el('time',{},new Date(b.when).toLocaleString(LANG,{day:'numeric',month:'short',hour:'2-digit',minute:'2-digit'})),el('div',{},el('b',{},b.title),el('ul',{},(b.lines||[]).slice(0,8).map(x=>el('li',{},x)),b.lines&&b.lines.length>8?el('li',{},t('more_n',{n:b.lines.length-8})):null)),
      el('button',{class:'plain',onclick:async()=>{if(await api('restore',{id:b.id})){toast(t('restored'));render()}}},t('go_back')))):el('div',{class:'empty'},el('h2',{},t('nobk_h')),el('p',{},t('nobk_p')))));
}
var ver=null;
async function checkUpdate(loud){
  let r;
  if(loud)r=await api('version');
  else try{const f=await fetch('/api/version',{method:'POST',headers:{'X-Token':T},body:'{}'});r=f.ok?await f.json():null}catch{r=null}
  if(!r)return;
  ver=r;if(view==='home'&&!q)render(true);const b=$('#upd');b.hidden=!r.latest.newer;b.textContent=t('upd_install',{v:r.latest.version});
  if(loud){if(r.latest.newer){view='update';render()}else toast(t('upd_latest'))}
}
// Les notes d'une version ont une section par langue, sous un titre « ### Français ».
function notes(x){
  const p=x.replace(/\r/g,'').split(/^### +/m),by={};
  for(const s of p.slice(1)){const i=s.indexOf('\n');by[s.slice(0,i).trim()]=s.slice(i+1).trim()}
  const n=id=>(LANGS.find(l=>l.id===id)||{}).name;
  return by[n(LANG)]||by[n('en')]||x.trim();
}
// --- Profils ---
const COLORS=['c1','c2','c3','c4','c5','c6'];
const active=()=>S.profiles.find(p=>p.id===S.profile)||S.profiles[0];
function paintProfile(){
  const p=active(),D=document.documentElement;
  if(D.dataset.color!==p.color){const f=()=>{D.dataset.color=p.color};D.dataset.color&&!calm&&document.startViewTransition?document.startViewTransition(f):f()}
  $('#prof span').textContent=p.name;$('#prof').setAttribute('aria-label',t('pf_menu',{n:p.name}));
}
function menu(open){
  const M=$('#menu'),b=$('#prof');if(open===undefined)open=M.hidden;
  b.setAttribute('aria-expanded',String(open));M.hidden=!open;if(!open)return;
  const it=(txt,f,o={})=>el('button',{role:o.on==null?'menuitem':'menuitemradio','aria-checked':o.on==null?null:String(o.on),class:o.cls,onclick:()=>{menu(false);f()}},o.color?el('i',{'data-color':o.color}):null,el('span',{},txt),o.key?el('kbd',{},o.key):null);
  M.replaceChildren(...S.profiles.map((p,i)=>it(p.name,()=>useProfile(p.id),{color:p.color,on:p.id===S.profile,key:i<9?'Ctrl '+(i+1):''})),
    el('div',{class:'sep'}),el('p',{},t('pf_new')),it(t('pf_from_cur'),()=>addProfile(false),{cls:'in'}),it(t('pf_from_def'),()=>addProfile(true),{cls:'in'}),
    el('div',{class:'sep'}),it(t('pf_manage'),()=>{view='profiles';lensP=null;render();jump('#main',0);turn()}));
  const r=b.getBoundingClientRect();M.style.left=r.left+'px';M.style.top=r.bottom+4+'px';
  (M.querySelector('[aria-checked=true]')||M.firstChild).focus();
}
async function useProfile(id){
  const p=S.profiles.find(x=>x.id===id);if(!p||id===S.profile)return;
  if(edits.size)return toast(t('pf_pending'),{err:true});
  const r=await api('profile',{id});if(!r)return;
  render(true);toast(t('pf_on',{n:p.name})+(r.build?' '+t('saved_build'):''),r.build?{act:[t('run_amumss'),build]}:{});
}
async function addProfile(fresh){
  if(edits.size)return toast(t('pf_pending'),{err:true});
  const r=await api('profilenew',{name:t('pf_new')+' '+(S.profiles.length+1),enabled:fresh});if(!r)return;
  view='profiles';lensP=null;render();turn();jump('#main',0);
  const i=document.querySelector(`[data-pf="${S.profile}"] input`);if(i){i.focus();i.select()}
  toast(t('pf_created',{n:active().name})+(r.build?' '+t('saved_build'):''),r.build?{act:[t('run_amumss'),build]}:{});
}
function profilesPage(){
  const file=el('input',{type:'file',accept:'.json',hidden:true,onchange:async()=>{const f=file.files[0];if(!f)return;const r=await api('profileimport',{name:f.size>9e5?'':await f.text()});if(r){render(true);toast(t('pf_imported',{n:r.name}))}}});
  return[el('h1',{},t('pf_h')),el('p',{class:'lead'},t('pf_p')),el('div',{class:'pfs'},S.profiles.map((p,i)=>{
    const on=p.id===S.profile,save=o=>api('profileedit',{id:p.id,...o}).then(r=>r&&paintProfile());
    const del=el('button',{class:'link',onclick:async()=>{if(!del.dataset.sure){del.dataset.sure=1;del.className='danger';del.textContent=t('pf_del_sure');return}if(await api('profiledel',{id:p.id}))render(true)}},t('pf_del'));
    return el('section',{class:'pf'+(on?' on':''),'data-pf':p.id},
      el('input',{value:p.name,maxlength:40,'aria-label':t('pf_name'),spellcheck:'false',onchange:e=>save({name:e.target.value})}),
      el('div',{class:'dots',role:'radiogroup','aria-label':t('pf_color')},COLORS.map(c=>{const x=el('input',{type:'radio',name:'c'+p.id,'aria-label':t('pf_'+c),title:t('pf_'+c),'data-color':c,onchange:()=>save({color:c})});x.checked=c===p.color;return x})),
      el('div',{class:'pfa'},on?el('span',{class:'badge'},t('pf_active')):el('button',{class:'plain',onclick:()=>useProfile(p.id)},t('pf_use')),
        el('button',{class:'link',onclick:()=>exportProfile(p)},t('pf_export')),on?null:del,i<9?el('kbd',{},'Ctrl '+(i+1)):null))})),
    el('h2',{class:'t'},t('pf_new')),el('div',{class:'acts'},el('button',{class:'plain',onclick:()=>addProfile(false)},t('pf_from_cur')),el('button',{class:'plain',onclick:()=>addProfile(true)},t('pf_from_def')),el('button',{class:'plain',onclick:()=>file.click()},t('pf_import')),file)];
}
async function exportProfile(p){
  const r=await api('profileexport',{id:p.id});if(!r)return;
  const u=URL.createObjectURL(new Blob([JSON.stringify(r,null,1)],{type:'application/json'}));
  el('a',{href:u,download:(p.name.replace(/[^\p{L}\p{N} _-]/gu,'')||'profil')+'.json'}).click();setTimeout(()=>URL.revokeObjectURL(u),5000);
}
// --- Aide : recherche du mod en cause et rapport ---
function helpPage(){
  const d=S.diag,nm=f=>{const m=S.mods.find(m=>m.folder===f);return m?m.name:f},say=async(b)=>{if(await api('diag',b)){render();turn()}};
  const act=(k,b,c='plain')=>el('button',{class:c,disabled:running,onclick:()=>say(b)},t(k)),stop=act('dg_stop',{name:'end'});stop.className='link';
  if(d.phase==='first'||d.phase==='half')return[el('h1',{},t('dg_title')),el('p',{class:'lead'},t('dg_step',{n:d.step,l:d.left})),el('p',{class:'say'},t(d.phase==='first'?'dg_first':'dg_some')),
    d.phase==='half'?el('ul',{class:'names'},[...(d.testing||[]),...(d.good||[])].map(f=>el('li',{},nm(f)))):null,
    el('div',{class:'acts'},act('dg_yes',{name:'answer',enabled:true}),act('dg_no',{name:'answer',enabled:false}),S.steam?el('button',{class:'link',onclick:()=>api('play')},t('play')):null,stop)];
  if(d.phase==='found'){const m=S.mods.find(m=>m.folder===d.suspects[0]);return[el('h1',{},t('dg_found',{m:nm(d.suspects[0])})),el('p',{class:'lead'},t('dg_found_p')),
    el('div',{class:'acts'},act('dg_keep_off',{name:'end',enabled:true},'primary'),act('dg_keep_on',{name:'end'}),m?el('button',{class:'link',onclick:()=>api('web',{id:m.id})},t(m.nexus?'nexus':'nexus_find')):null)]}
  if(d.phase==='clean')return[el('h1',{},t('dg_clean')),el('p',{class:'lead'},t('dg_clean_p')),el('div',{class:'acts'},act('gone_ok',{name:'end'}))];
  return[el('h1',{},t('help_nav')),el('h2',{class:'t'},t('dg_h')),el('p',{class:'lead'},t('dg_p')),el('div',{class:'acts'},act('dg_start',{name:'start'})),
    el('h2',{class:'t'},t('cf_h')),el('p',{class:'lead'},t('cf_help')),el('div',{class:'acts'},el('button',{class:'plain',onclick:()=>show('conflicts')},t('cf_check'))),
    el('h2',{class:'t'},t('rp_h')),el('p',{class:'lead'},t('rp_p')),el('div',{class:'acts'},el('button',{class:'plain',onclick:()=>api('web',{name:'report'})},t('rp_btn')))];
}
function updatePage(){
  const l=ver.latest,b=el('button',{class:'primary',onclick:async()=>{
    if(edits.size)return toast(t('upd_pending'),{err:true});
    b.disabled=true;b.textContent=t('upd_busy');
    if(!await api('update')){b.disabled=false;b.textContent=t('upd_btn');return}
    page(el('h1',{},t('upd_restart_h')),el('p',{class:'lead'},t('upd_restart_p')));$('#side').inert=true;
    for(let i=0;i<60;i++){await new Promise(r=>setTimeout(r,700));try{const f=await fetch('/api/state',{method:'POST',headers:{'X-Token':T},body:'{}'});if(f.ok&&i>1)return location.reload()}catch{}}
    page(el('h1',{},t('upd_done_h')),el('p',{class:'lead'},t('upd_done_p')));
  }},t('upd_btn'));
  return[el('h1',{},t('upd_version',{v:l.version})),el('p',{class:'lead'},t('upd_p',{v:ver.current})),l.notes&&el('p',{class:'notes'},notes(l.notes)),b];
}
function pathsPage(){
  const g=el('input',{value:S.game,spellcheck:'false'}),a=el('input',{value:S.amumss,spellcheck:'false'});
  return[el('h1',{},t('tool')),langRow(),themeRow(),cursorRow(),el('h2',{class:'t'},t('paths_h')),el('p',{class:'lead'},t(S.found?'paths_ok':'paths_missing')),
    el('label',{class:'field'},el('b',{},'No Man\u2019s Sky'),el('span',{},t('game_hint')),g),
    el('label',{class:'field'},el('b',{},'AMUMSS'),el('span',{},t('amumss_hint')),a),
    el('div',{style:'margin-top:22px'},el('button',{class:'primary',onclick:async()=>{if(await api('paths',{game:g.value,amumss:a.value})){toast(t('paths_saved'));first();render()}}},t('paths_save'))),
    !S.gift.installed&&S.found&&[el('h2',{class:'t'},t('gift_h')),el('div',{class:'links'},el('button',{class:'link',onclick:()=>{view='gift';render();turn()}},S.gift.name))],el('h2',{class:'t'},t('updates_h')),el('p',{class:'lead'},(ver?t('upd_using',{v:ver.current})+' ':'')+t('upd_info')),el('div',{class:'links'},el('button',{class:'link',onclick:()=>checkUpdate(true)},t('upd_check')))];
}
const turn=()=>{if(!calm)$('#view').animate([{opacity:.35},{opacity:1}],{duration:160,easing:'ease-out'})};
const page=(...c)=>$('#view').replaceChildren(...[running&&el('div',{class:'strip'},t('running'))].filter(Boolean),el('div',{class:'page'},c.flat(9).filter(Boolean)));
function render(keep){
  if(!S)return;const top=$('#main').scrollTop;paintProfile();sidebar();bar();
  if(!S.found&&(view==='mod'||view==='home'))view='paths';else if(S.diag.phase&&(view==='mod'||view==='home')&&!render.d){render.d=1;view='help'}
  const all=S.allOff&&(view==='mod'||view==='home')?note(t('all_off'),el('button',{class:'plain',onclick:async()=>{if(await api('allon')){render();toast(t('all_done'))}}},t('all_on'))):null;
  if(q)page(searchPage());else if(view==='home')page(homePage(all));else if(view==='history')historyPage();else if(view==='paths')page(pathsPage());else if(view==='update'&&ver)page(updatePage());else if(view==='profiles')page(profilesPage());else if(view==='gift')page(giftPage());else if(view==='conflicts')page(conflictsPage());else if(view==='help')page(helpPage());else if(view==='build'){if(job)page(buildPage());watch()}
  else{const m=S.mods.find(m=>m.id===cur);m?page(all,gameNote(),lostNote(),modPage(m)):page(el('h1',{},t('nomods_h')),el('p',{class:'lead'},t('nomods_p')),el('div',{class:'links'},el('button',{class:'link',onclick:()=>api('open',{id:'mods'})},t('mods_folder'))))}
  paintPresets();if(keep)jump('#main',top);
  const f=lensP&&document.querySelector(`[data-p="${lensP.id}"]`);
  if(f&&f.offsetParent){const p=param(f.dataset.p);if(p)lens(p)}
}
function first(){view='home';const m=S.mods.find(m=>!m.tool&&m.params.some(p=>p.name==='DisableBasePowerRequirements'))||S.mods.find(m=>!m.tool&&m.params.length)||S.mods[0];cur=m?m.id:null}

$('#q').addEventListener('input',e=>{q=e.target.value.trim();render()});
$('#q').addEventListener('keydown',e=>{
  if(e.key==='Escape'&&e.target.value){e.preventDefault();e.target.value='';q='';render();return}
  if(!q||!['ArrowDown','ArrowUp','Enter'].includes(e.key))return;e.preventDefault();
  if(e.key==='Enter'){const h=hits[Math.max(0,hit)];if(hit<0&&hitMods.length)return go(hitMods[0].id,q='',e.target.value='');if(h)reveal(...h);return}
  if(!hits.length)return;hit=Math.min(hits.length-1,Math.max(0,hit+(e.key==='ArrowDown'?1:-1)));
  const r=document.querySelector(`[data-p="${hits[hit][1].id}"]`);if(!r)return;
  const M=$('#main'),a=r.getBoundingClientRect(),b=M.getBoundingClientRect();
  if(a.top<b.top+20||a.bottom>b.bottom-100)jump('#main',M.scrollTop+a.top-b.top-M.clientHeight/3);
  lens(hits[hit][1]);$('#say2').textContent=r.querySelector('b').textContent;
});
document.querySelectorAll('.foot button').forEach(b=>b.addEventListener('click',()=>{q='';$('#q').value='';view=b.dataset.view;lensP=null;render();jump('#main',0);turn()}));
$('#undo').addEventListener('click',()=>{const from=shown();edits.clear();bad.clear();review(false);render(true);slide(from)});
$('#count').addEventListener('click',()=>review());
$('#save').addEventListener('click',async()=>{
  const ids=[...edits.keys()],n=edits.size,r=await api('save',{changes:[...edits].map(([id,value])=>({id,value}))});if(!r)return;
  edits.clear();render(true);
  for(const i of ids)document.querySelector(`[data-p="${i}"]`)?.classList.add('ok');
  const m=tn('saved',n)+' ';
  r.build?toast(m+t('saved_build'),{act:[t('run_amumss'),build]}):toast(m+t('saved_next'),S.steam?{act:[t('play'),()=>api('play')]}:{});
});
$('#prof').addEventListener('click',()=>menu());
document.addEventListener('mousedown',e=>{if(!e.target.closest('#menu,#prof'))menu(false)},true);
$('#menu').addEventListener('keydown',e=>{
  const l=[...$('#menu').querySelectorAll('button')],i=l.indexOf(document.activeElement);
  const to={ArrowDown:i+1,ArrowUp:i-1+l.length,Home:0,End:l.length-1}[e.key];
  if(to!=null){e.preventDefault();l[to%l.length].focus()}
  if(e.key==='Escape'||e.key==='Tab'){menu(false);$('#prof').focus()}
});
addEventListener('keydown',e=>{
  if(e.ctrlKey&&!e.altKey&&!e.shiftKey&&S){
    const n=/^(?:Digit|Numpad)([1-9])$/.exec(e.code);
    if(n){e.preventDefault();menu(false);const p=S.profiles[n[1]-1];if(p)useProfile(p.id)}
    if(e.key.toLowerCase()==='p'){e.preventDefault();menu()}
  }
if(e.ctrlKey&&e.key==='s'){e.preventDefault();if(!$('#bar').inert&&!$('#save').disabled)$('#save').click()}if(e.ctrlKey&&e.key==='f'){e.preventDefault();$('#q').focus()}});
addEventListener('resize',()=>lensP&&lens(lensP));
new EventSource('/live?t='+T).onmessage=e=>{const r=e.data==='true';if(S&&r!==running){running=S.running=r;if(!r&&!edits.size)api('state').then(()=>render(true));else render(true)}};
// Après un build AMUMSS, les fichiers ont changé : relire au retour dans la fenêtre.
addEventListener('focus',()=>{if(S&&!edits.size&&(view==='mod'||view==='home')&&!q)api('state').then(()=>{if(!edits.size&&!document.activeElement?.closest?.('.row'))render(true)})});
// Dans sa propre fenêtre, l'outil remplace le bandeau de Windows par le sien.
const host=window.chrome?.webview;
const name=(id,k)=>{const b=$('#'+id);b.setAttribute('aria-label',t(k));b.title=t(k)};
if(host){
  const say=m=>host.postMessage(m),bar=$('#top');document.querySelectorAll('.win').forEach(b=>b.hidden=false);
  $('#wmin').onclick=()=>say('min');$('#wmax').onclick=()=>say('max');$('#wclose').onclick=()=>say('close');
  bar.addEventListener('mousedown',e=>{
    if(e.button||e.target.closest('button'))return;e.preventDefault();
    say(e.clientY<5&&!bar.classList.contains('max')?'top':e.detail===2?'max':'drag')});
  bar.addEventListener('mousemove',e=>{bar.style.cursor=e.clientY<5&&!e.target.closest('button')&&!bar.classList.contains('max')?'ns-resize':''});
  window.onMax=on=>{bar.classList.toggle('max',on);$('#wmax path').setAttribute('d',on?'M4 4V1.5h6.5V8H8M1.5 4H8v6.5H1.5z':'M2 2h8v8H2z');name('wmax',on?'win_restore':'win_max')};
}
// Une langue par fichier dans lang/ ; sans choix, l'outil suit celle de Windows.
async function setLang(id){
  const r=await api('lang',id?{id}:{});if(!r)return false;
  U=r.ui;LANG=r.lang;VER=r.version;folded=r.folded;document.documentElement.classList.toggle('ptr',!r.plain);if(!render.p){render.p=1;document.documentElement.dataset.color=active().color}LANGS=r.langs;document.documentElement.lang=LANG;
  $('#q').placeholder=t('search_ph');$('#q').setAttribute('aria-label',t('search_label'));
  $('[data-view=history]').textContent=t('history');$('[data-view=paths]').textContent=t('tool');$('[data-view=help]').textContent=t('help_nav');
  for(const[i,k]of[['wmin','win_min'],['wmax','win_max'],['wclose','win_close']])name(i,k);
  $('#undo').textContent=t('undo');$('#count').title=t('rv_h');$('#review').setAttribute('aria-label',t('rv_h'));$('#save').textContent=t('save');
  if(ver)$('#upd').textContent=t('upd_install',{v:ver.latest.version});
  return true;
}
function cursorRow(){
  const c=el('input',{type:'checkbox',role:'switch','aria-labelledby':'cl','aria-describedby':'cp',onchange:()=>{document.documentElement.classList.toggle('ptr',c.checked);api('cursor',{enabled:c.checked})}});
  c.checked=document.documentElement.classList.contains('ptr');
  return el('div',{class:'opt'},el('div',{},el('b',{id:'cl'},t('cursor_l')),el('span',{id:'cp'},t('cursor_p'))),el('span',{class:'sw'},c,el('s')));
}
function themeRow(){
  const l=[['','th_auto'],['light','th_light'],['dark','th_dark']],b=l.map(([v,k])=>el('button',{'aria-pressed':String(theme===v),onclick:()=>{
    const f=()=>{theme=v;paintTheme();b.forEach((x,i)=>x.setAttribute('aria-pressed',String(l[i][0]===v)))};
    !calm&&document.startViewTransition?document.startViewTransition(f):f();api('theme',{name:v})}},t(k)));
  return el('div',{class:'field'},el('b',{id:'thl'},t('th_h')),el('div',{class:'seg',role:'group','aria-labelledby':'thl'},b));
}
function langRow(){
  const s=el('select',{class:'sel',onchange:async()=>{if(await setLang(s.value)){opened.clear();render(true)}}},LANGS.map(l=>el('option',{value:l.id,selected:l.id===LANG},l.name)));
  return el('label',{class:'field'},el('b',{},t('lang_h')),s);
}
setLang().then(r=>{if(r){
  first();render();checkUpdate();
  // Explications complétées depuis la dernière version de l'outil.
  fetch('/api/texts',{method:'POST',headers:{'X-Token':T},body:JSON.stringify({name:LANG})}).then(f=>f.ok?f.json():{}).then(r=>{if(r.changed)api('state').then(()=>render(true))}).catch(()=>{});
}});
