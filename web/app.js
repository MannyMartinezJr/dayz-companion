'use strict';
const TOKEN=location.hash.slice(1), SIZE=15360, $=id=>document.getElementById(id);
const KINDS={stash:['Stash','#b7791f','S'],car:['Car','#2b7a4b','C'],base:['Base','#5a55c9','B'],looted:['Looted','#666f75','L'],danger:['Danger','#c43d33','!'],other:['Other','#28788c','•']};
const CARS={'Ada 4x4':'#ffd34d','Olga 24':'#ff9d5c','Gunter 2':'#ff7fb0','Sarka 120':'#d59bff','M3S truck':'#8be36b','M1025 Humvee':'#ff5b4d','Motorbike':'#ffffff','Boat':'#5cc8ff'};
const el=(t,p={},...c)=>{const e=Object.assign(document.createElement(t),p);e.append(...c);return e};
const TRAILS={red:'#e8291c',green:'#17963a',blue:'#2456e6',yellow:'#f0c000'};
let state,detected=null,markLayer,meMarker,saving=Promise.resolve(),lastSeenKey,watch={on:false,state:'off'};

async function api(path,opt={}){
  const r=await fetch('/api/'+path,{...opt,headers:{'X-Token':TOKEN}});
  if(!r.ok){const e=new Error((await r.text()).trim());e.status=r.status;throw e}
  return r.status===200&&!['PUT','POST'].includes(opt.method)?r.json():null;
}
let toastTimer;
function toast(msg,undo,label='Undo',ms=8000){
  const t=$('toast'),b=t.querySelector('button');t.firstElementChild.textContent=msg;b.hidden=!undo;b.textContent=label;t.hidden=false;
  b.onclick=()=>{t.hidden=true;undo&&undo()};clearTimeout(toastTimer);toastTimer=setTimeout(()=>t.hidden=true,ms);
}
function save(){
  saving=saving.then(async()=>{
    state.rev=(state.rev||0)+1;
    try{await api('state',{method:'PUT',body:JSON.stringify(state)})}
    catch(e){
      state.rev--;
      if(e.status===409){state=await api('state');normalise();render();toast('Your markers changed in another window, so I reloaded them. Please redo your last change.')}
      else toast('That change was not saved. '+e.message);
    }
  }).catch(e=>toast('That change was not saved. '+e.message));
  return saving;
}
function normalise(){
  state.servers??={};state.signs??=[];state.zoomMe??=true;state.layers??={};if(state.follow===undefined)state.follow=true;
  if(!state.servers[state.current])state.current=Object.keys(state.servers)[0];
}
const cur=()=>state.servers[state.current];

const map=L.map('map',{crs:L.CRS.Simple,minZoom:-5,maxZoom:1,zoomSnap:.5,zoomDelta:.5,wheelPxPerZoomLevel:120,preferCanvas:true,attributionControl:false,maxBounds:[[-3000,-3000],[SIZE+3000,SIZE+3000]]});
const bounds=[[0,0],[SIZE,SIZE]],ll=(x,z)=>L.latLng(z,x);
const bases={satellite:L.imageOverlay('data/map.jpg',bounds),plain:L.imageOverlay('data/simple.jpg',bounds)};map.fitBounds(bounds);
function setBase(){const b=state.base==='plain'?'plain':'satellite';for(const k in bases)k===b?bases[k].addTo(map).bringToBack():bases[k].remove();document.body.classList.toggle('plain',b==='plain');for(const g in SPOTS)for(const d of SPOTS[g].dots)d.setStyle?.({fillColor:SPOTS[g][b]})}
const SPOTS={water:{name:'Drinking water',satellite:'#0891b2',plain:'#0891b2',dots:[],zoom:-4,icon:'<path d="M8 1.200c2.600 3.500 4.600 6 4.600 8.600a4.600 4.600 0 0 1-9.200 0C3.400 7.200 5.400 4.700 8 1.200z" fill="#fff" stroke="none"/>'},blds:{name:'Buildings',satellite:'#f3e6c8',plain:'#6d5a48',dots:[]},med:{name:'Medical',satellite:'#d400c8',plain:'#d400c8',dots:[],zoom:-4,icon:'<path d="M8 3v10M3 8h10" stroke-width="3"/>'},police:{name:'Police stations',satellite:'#1e2f8f',plain:'#1e2f8f',dots:[],zoom:-4,icon:'<path d="M8 .8 14 3v4.500c0 3.700-2.500 6.300-6 7.700-3.500-1.400-6-4-6-7.700V3z" fill="#fff" stroke="none"/><path d="M8.0 4.2L8.9 6.6L11.4 6.7L9.4 8.3L10.1 10.7L8.0 9.3L5.9 10.7L6.6 8.3L4.6 6.7L7.1 6.6z" fill="#1e2f8f" stroke="none"/>'},store:{name:'Stores',satellite:'#0a6cc4',plain:'#0a6cc4',dots:[],zoom:-3.5,icon:'<path d="M1.5 2.5h2l2 7.5h6.5l2-5.5H4.2" stroke-width="1.8"/><g fill="#fff" stroke="none"><circle cx="6.3" cy="13" r="1.5"/><circle cx="11.3" cy="13" r="1.5"/></g>'},food:{name:'Food stands',satellite:'#c2410c',plain:'#c2410c',dots:[],zoom:-2.5,icon:'<path d="M4 1.500v4a1.800 1.800 0 0 0 3.600 0v-4M5.800 1.500V14.500M11.800 14.500v-13c-2 1-2.600 4-2.300 7h2.300" stroke-width="1.500"/>'},news:{name:'News stands',satellite:'#4b5563',plain:'#4b5563',dots:[],zoom:-2.5,icon:'<path d="M2 2.500h12v11H2z" stroke-width="1.400"/><path d="M4.200 5.300h7.600M9 8.300h2.800M9 10.800h2.800" stroke-width="1.300"/><path d="M4.200 7.600h3v3.600h-3z" fill="#fff" stroke="none"/>'},stand:{name:'Hunting stands',satellite:'#8a4b12',plain:'#8a4b12',dots:[],zoom:-3,icon:'<path d="M2 4.6 8 1l6 3.6z" fill="#fff" stroke="none"/><path d="M4 4.5V8h8V4.5M4 8 2.5 15M12 8l1.500 7M6.500 8v7M9.500 8v7M6.500 10.300h3M6.500 12.700h3" stroke-width="1.300"/>'},mil:{name:'Military',satellite:'#ff7a6b',plain:'#b3261a',dots:[],zoom:-3,r:8},wreck:{name:'Wrecks',satellite:'#a9c3d6',plain:'#3f6480',dots:[]}};
// where herds live, in the game's own circles; drawn as a ring with the animal in the middle
const ANIMALS={bear:['Bears','🐻','#ff4d3d'],wolf:['Wolves','🐺','#c9a7ff'],boar:['Wild boar','🐗','#ff9f43'],deer:['Red deer','🦌','#ffe14d'],roe:['Roe deer','🦌','#b6f04a'],cow:['Cows','🐄','#ffffff'],pig:['Pigs','🐖','#ff9ecb'],sheep:['Sheep and goats','🐑','#9be7ff'],hen:['Chickens','🐔','#ffc9a3'],hare:['Hares','🐇','#5ff0c0'],fox:['Foxes','🦊','#ff7a2f']};
const USES={Graze:'grazing',Rest:'resting',Water:'drinking',HuntingGround:'hunting'};
const AnimalArea=L.Circle.extend({_updatePath(){
  L.Circle.prototype._updatePath.call(this);
  const r=this._radius,c=this._renderer._ctx;if(!this._renderer._drawing||this._empty()||r<7)return;
  c.save();c.globalAlpha=1;c.font=Math.round(Math.min(22,r*1.3))+'px "Segoe UI Emoji","Noto Color Emoji",sans-serif';c.textAlign='center';c.textBaseline='middle';c.fillStyle='#000';
  c.fillText(this.options.face,this._point.x,this._point.y);c.restore();
}});
const badge=g=>Object.assign(el('span',{className:'badge',innerHTML:'<svg viewBox="0 0 16 16" fill="none" stroke="#fff" stroke-linejoin="round" aria-hidden="true">'+g.icon+'</svg>'}),{style:'background:'+g.satellite});
const grid=(x,z)=>[x,SIZE-z].map(v=>String(Math.floor(v/100)).padStart(3,'0')).join(' ');
const inside=p=>p.lat>=0&&p.lng>=0&&p.lat<SIZE&&p.lng<SIZE;
map.on('mousemove',e=>$('coords').textContent=inside(e.latlng)?'Grid '+grid(e.latlng.lng,e.latlng.lat):'');
map.on('mouseout',()=>$('coords').textContent='');

/* layers */
const defs=[];
function addLayer(id,name,layer,on,{color,num,minZoom=-9,line,animal}={}){defs.push({id,name,layer,on,color,num,minZoom,line,animal})}
const isOn=d=>state.layers[d.id]??d.on;
function syncLayers(){
  for(const d of defs){const show=isOn(d)&&map.getZoom()>=d.minZoom;
    if(show&&!map.hasLayer(d.layer))d.layer.addTo(map);if(!show&&map.hasLayer(d.layer))d.layer.remove()}
}
function drawLayerList(){
  const box=$('layers'),herds=defs.filter(d=>d.animal);let tally;box.replaceChildren();
  for(const[k,n]of[['satellite','Satellite background'],['plain','Plain background']]){
    const r=el('input',{type:'radio',name:'base',checked:(state.base||'satellite')===k});r.onchange=()=>{state.base=k;setBase();save()};box.append(el('label',{className:'row'},r,n))}
  for(const d of defs){
    if(d.id==='roads')box.append(el('p',{className:'note',textContent:'Roads and trails'}));
    if(d.id==='streams')box.append(el('p',{className:'note',textContent:'Rivers and ponds'}));
    if(d.id==='cities')box.append(el('p',{className:'note',textContent:'Places'}));
    if(d.id==='water')box.append(el('p',{className:'note',textContent:'Loot and water'}));
    if(d.id==='car:Ada 4x4')box.append(el('p',{className:'note',textContent:'Possible vehicle spawns'}));
    if(d===herds[0]){
      box.append(el('p',{className:'note',textContent:'Animals: circles show where each can spawn or roam. Only some are in use at a time. Zoom in for the smaller animals.'}));
      const all=el('input',{type:'checkbox'});
      tally=()=>{const n=herds.filter(isOn).length;all.checked=n===herds.length;all.indeterminate=n>0&&n<herds.length};tally();
      all.onchange=()=>{for(const h of herds)state.layers[h.id]=all.checked;drawLayerList();syncLayers();save()};
      box.append(el('label',{className:'row'},all,'All animals'));
    }
    const c=el('input',{type:'checkbox',checked:isOn(d)});c.onchange=()=>{state.layers[d.id]=c.checked;if(d.animal)tally();syncLayers();save()};
    const r=el('label',{className:'row'},c);
    if(d.line)r.append(el('span',{className:'line '+d.line}));
    if(d.animal)r.append(Object.assign(el('span',{className:'face',textContent:ANIMALS[d.animal][1]}),{style:'border-color:'+d.color}));
    else if(SPOTS[d.id]?.icon)r.append(badge(SPOTS[d.id]));else if(d.color)r.append(Object.assign(el('span',{className:'dot'}),{style:'background:'+d.color}));
    r.append(d.name);if(d.num)r.append(el('span',{className:'num',textContent:d.num}));box.append(r);
    if(d.id==='tiers')for(const[n,k]of[['Tier 1, coast','#50aaff'],['Tier 2','#5ad26e'],['Tier 3','#ffbe3c'],['Tier 4, best military','#ff5046']])
      box.append(el('div',{className:'row sub'},Object.assign(el('span',{className:'dot'}),{style:'background:'+k}),n));
  }
}

/* names on hover: finds the nearest shown dot, since 11,679 separate hover targets would be slow */
function hoverSpots({types,spots},animals){
  const cell=100,grid_=new Map(),key=(x,z)=>x*1000+z,tip=L.tooltip({direction:'top',offset:[0,-6]});
  for(const s of spots){const k=key(Math.floor(s[0]/cell),Math.floor(s[1]/cell));grid_.has(k)?grid_.get(k).push(s):grid_.set(k,[s])}
  let shown=null;const hide=()=>{if(shown){tip.remove();shown=null}};
  map.on('mousemove',e=>{
    const on=defs.filter(d=>SPOTS[d.id]&&map.hasLayer(d.layer)).map(d=>d.id),x=e.latlng.lng,z=e.latlng.lat;
    let best=null,far=Math.max(9,8/map.getZoomScale(map.getZoom(),0))**2;
    if(on.length&&!overCar){const cx=Math.floor(x/cell),cz=Math.floor(z/cell);
      for(let i=-1;i<2;i++)for(let j=-1;j<2;j++)for(const s of grid_.get(key(cx+i,cz+j))||[]){
        const g=types[s[2]][2],d=((s[0]-x)**2+(s[1]-z)**2)*(g==='water'?.2:1);if(d<far&&on.includes(g)){far=d;best=s}}}
    if(!best){
      if(overCar)return hide();
      const here=[];for(const d of defs)if(d.animal&&map.hasLayer(d.layer)){
        const uses=new Set(animals[d.animal].filter(a=>(a[0]-x)**2+(a[1]-z)**2<=a[2]**2).map(a=>USES[animals.uses[a[3]]]||''));
        if(uses.size){const u=[...uses].filter(Boolean).join(', ');here.push(d.name+(u?' ('+u+')':''))}}
      if(!here.length)return hide();
      const text=here.join(' · ');if(shown!==text){tip.setContent(el('span',{textContent:text}));shown=text}
      tip.setLatLng(e.latlng).addTo(map);return;
    }
    if(best===shown)return;
    const[n,loot]=types[best[2]];shown=best;tip.setLatLng(ll(best[0],best[1])).setContent(el('span',{textContent:n+(loot?', '+loot+' loot':'')+', grid '+grid(best[0],best[1])})).addTo(map);
  });
  map.on('mouseout zoomstart',hide);hideSpot=hide;
}
let overCar=false,hideSpot=()=>{};

/* servers and markers */
function render(){
  const s=$('server');s.replaceChildren(...Object.entries(state.servers).map(([k,v])=>el('option',{value:k,textContent:v.name})));
  s.value=state.current;$('follow').checked=state.follow;
  markLayer?.remove();meMarker?.remove();markLayer=L.layerGroup().addTo(map);
  const c=cur();$('marks').replaceChildren();
  for(const m of c.markers){
    const[label,color,ch]=KINDS[m.kind]||KINDS.other,name=m.name||label;
    const i=el('i');i.style.background=color;
    const pin=L.marker(ll(m.x,m.z),{icon:L.divIcon({className:'pin',html:el('div',{},i,Object.assign(el('b',{textContent:ch}),{style:'left:0;top:0;width:24px;text-align:center'})),iconSize:[24,24],iconAnchor:[12,29]}),zIndexOffset:5000,draggable:true,title:name}).addTo(markLayer);
    pin.on('dragend',()=>{const p=pin.getLatLng();if(inside(p)){m.x=Math.round(p.lng);m.z=Math.round(p.lat);save()}render()});
    pin.on('click',()=>edit(m));
    const b=el('button',{},Object.assign(el('span',{className:'dot'}),{style:'background:'+color}),name);
    b.onclick=()=>{map.setView(ll(m.x,m.z),Math.max(map.getZoom(),-1),{animate:false});edit(m)};$('marks').append(el('li',{},b));
  }
  $('count').textContent=c.markers.length||'';$('empty').hidden=!!c.markers.length;
  if(c.me){
    const me=c.me,pin=L.marker(ll(me.x,me.z),{icon:L.divIcon({className:'me',html:'<i></i>',iconSize:[18,18]}),zIndexOffset:8000,draggable:true,title:me.name?'You, near '+me.name+' at '+clock(me.at)+'. Drag to correct.':'You. Drag to correct.'});
    meMarker=L.layerGroup([pin]).addTo(map);
    if(me.acc)meMarker.addLayer(L.circle(ll(me.cx??me.x,me.cz??me.z),{radius:me.acc,color:'#2f8cff',weight:1.5,fillOpacity:.12,interactive:false}));
    pin.on('dragend',()=>{const p=pin.getLatLng();if(inside(p))placeMe(Math.round(p.lng),Math.round(p.lat));else render()});
  }
  note();watchNote();
}
function note(){
  let t='';
  if(!detected)t="I couldn't find a last server in your DayZ settings. Pick or add one here.";
  else if(detected.mission&&!/^chernarusplus/i.test(detected.mission))t='DayZ last joined a different map ('+detected.mission+'). Only Chernarus is in the app so far.';
  else if(detected.key===state.current)t='Matches the last server DayZ saved.';
  else t='DayZ last saved: '+detected.name;
  $('serverNote').textContent=t;
}
function popup(p,node){return L.popup({minWidth:230,offset:[0,-4]}).setLatLng(p).setContent(node).openOn(map)}
function edit(m){
  const srv=cur(),isNew=!srv.markers.includes(m);
  const name=el('input',{value:m.name||'',maxLength:60,placeholder:'Name'}),kind=el('select',{},...Object.entries(KINDS).map(([k,v])=>el('option',{value:k,textContent:v[0]}))),notes=el('textarea',{value:m.note||'',rows:2,maxLength:500,placeholder:'Notes'});
  name.ariaLabel='Name';kind.ariaLabel='Type';notes.ariaLabel='Notes';kind.value=m.kind;
  const done=el('button',{textContent:isNew?'Add marker':'Save'}),f=el('form',{className:'pop'},kind,name,notes,el('div',{},done));
  if(!isNew){const del=el('button',{type:'button',textContent:'Delete'});del.onclick=()=>{
    const at=srv.markers.indexOf(m);if(at<0)return;srv.markers.splice(at,1);map.closePopup();render();save();
    toast('Deleted '+(m.name||KINDS[m.kind][0])+'.',()=>{srv.markers.splice(at,0,m);render();save()})};f.lastChild.append(del)}
  f.onsubmit=e=>{e.preventDefault();Object.assign(m,{name:name.value.trim(),kind:kind.value,note:notes.value.trim()});if(isNew)srv.markers.push(m);map.closePopup();render();save()};
  popup(ll(m.x,m.z),f);name.focus();
}
map.on('contextmenu',e=>{
  if(!inside(e.latlng))return;const x=Math.round(e.latlng.lng),z=Math.round(e.latlng.lat);
  const a=el('button',{textContent:'Add a marker'}),h=el('button',{textContent:"I'm here"});
  a.onclick=()=>edit({kind:'stash',name:'',note:'',x,z});
  h.onclick=()=>{map.closePopup();placeMe(x,z)};
  popup(e.latlng,el('div',{className:'pop'},el('b',{textContent:'Grid '+grid(x,z)}),el('div',{},a,h)));
});
function use(key){if(key===state.current)return;map.closePopup();state.current=key;render();save()}
$('server').onchange=e=>{state.follow=false;use(e.target.value);$('follow').checked=false};
$('follow').onchange=e=>{state.follow=e.target.checked;save();if(state.follow){lastSeenKey=null;checkServer()}};
$('addServer').onclick=()=>{$('addForm').hidden=!$('addForm').hidden;$('addName').focus()};
$('addForm').onsubmit=e=>{e.preventDefault();const n=$('addName').value.trim();if(!n)return;
  const k='manual-'+Date.now();state.servers[k]={name:n,markers:[]};state.follow=false;$('addName').value='';$('addForm').hidden=true;use(k)};
async function checkServer(){
  try{detected=await api('server')}catch{return}
  if(detected&&detected.key!==lastSeenKey){
    lastSeenKey=detected.key;let changed=false;
    if(!state.servers[detected.key]){state.servers[detected.key]={name:detected.name,markers:[]};changed=true}
    if(state.follow&&state.current!==detected.key){use(detected.key);toast('Switched to '+detected.name)}
    else if(changed){render();save()}
  }
  note();
}

/* position from signs */
const clock=t=>new Date(t).toLocaleTimeString([],{hour:'numeric',minute:'2-digit'});
function watchNote(){
  const me=cur().me,says={starting:'Starting...',watching:'Watching DayZ for signs.',closed:'Waiting for DayZ to open.',background:'DayZ is behind another window. Reading starts again when you go back to it.',
    black:"Windows gives me an empty picture of DayZ. In DayZ's video settings, try a borderless or windowed display mode.",off:'Off. When on, this looks at your DayZ window every few seconds. Pictures are not saved or sent.'};
  $('watch').checked=watch.on;$('zoomMe').checked=state.zoomMe;
  $('watchNote').textContent=(says[watch.state]??watch.state)+(me?.name?' Last sign: '+me.name+(me.saved?' (your saved spot)':'')+', '+clock(me.at)+', grid '+grid(me.x,me.z)+'.'+(me.saved||!me.sign?'':' Drag the dot to where the sign stands to make it exact.'):'');
  $('goMe').hidden=!me;
}
// Saved sign spots are shared by all servers, since the map is the same.
function placeMe(x,z){
  const old=cur().me,fresh=old?.sign&&Date.now()-old.at<15*60e3;
  cur().me={x,z,at:Date.now()};render();save();
  if(fresh)toast('Is this where the '+old.name+' sign stands?',()=>{const before=state.signs;learn(old,x,z);toast('Saved. Next time that sign puts you here.',()=>{state.signs=before;save()})},'Yes, remember it',30000);
}
function learn({sign,name,post},x,z){
  // a spot close to a saved one corrects it; a trail post only ever has one
  state.signs=state.signs.filter(s=>s.sign!==sign||!post&&Math.hypot(s.x-x,s.z-z)>150);
  state.signs.push({sign,name,x,z});cur().me={x,z,acc:post?0:50,name,sign,post,at:Date.now()};render();save();
}
function takeFix(f){
  if(!f||f.at<=(state.lastFix||0))return;
  const me=cur().me;state.lastFix=f.at;
  // a spot you set by hand is more exact than the sign it lies near, for as long as it is fresh
  const byHand=me&&!me.sign&&!me.acc&&f.at-(me.at||0)<10*60e3&&Math.hypot(me.x-f.x,me.z-f.z)<=f.acc;
  if(!byHand){
    const next={x:f.x,z:f.z,acc:f.acc,name:f.name,sign:f.sign,post:f.post,at:f.at},known=f.sign?state.signs.filter(s=>s.sign===f.sign):[];
    if(known.length){
      // several signs carry a town's name: take the saved one nearest to where you just were
      const from=me&&f.at-(me.at||0)<30*60e3?me:null,far=s=>from?Math.hypot(s.x-from.x,s.z-from.z):0;
      const s=known.reduceRight((a,b)=>far(b)<far(a)?b:a);
      Object.assign(next,{x:s.x,z:s.z,saved:true});
      // it may still be another sign of that town, so keep showing the whole area
      if(f.post)next.acc=20;else Object.assign(next,{cx:f.x,cz:f.z});
    }
    const moved=!me||me.x!==next.x||me.z!==next.z,p=ll(next.x,next.z);cur().me=next;render();
    // leave the map alone while a marker is being added or edited
    if(moved&&!document.querySelector('.leaflet-popup .pop')){
      if(state.zoomMe)map.setView(p,Math.max(map.getZoom(),next.acc>100?-1:-.5),{animate:false});
      else if(!map.getBounds().pad(-.1).contains(p))map.panTo(p,{animate:false});
    }
  }
  save();
}
async function checkWatch(){try{watch=await api('watch')}catch{return}takeFix(watch.fix);watchNote()}
$('watch').onchange=async e=>{state.watch=e.target.checked;save();
  try{await api('watch',{method:'PUT',body:JSON.stringify(state.watch)})}catch(x){toast('Could not switch that. '+x.message)}checkWatch()};
$('zoomMe').onchange=e=>{state.zoomMe=e.target.checked;save()};
$('goMe').onclick=()=>{const m=cur().me;if(m)map.setView(ll(m.x,m.z),Math.max(map.getZoom(),-2),{animate:false})};

$('extraFile').onchange=async e=>{const f=e.target.files[0];e.target.value='';if(!f)return;
  try{await saving;await api('extra',{method:'PUT',body:await f.text()});location.reload()}catch(x){toast('Could not load that file: '+x.message+'.')}};

async function checkUpdate(){
  let u;try{u=await api('update')}catch{return}
  if(u.state==='checking')return setTimeout(checkUpdate,2000);
  if(u.state==='ready')toast('Update ready. '+(u.notes||''),async()=>{await saving;try{await api('restart',{method:'POST'})}catch(e){if(e.status)toast(e.message)}},'Restart now',60000);
  if(u.state==='failed')console.warn('Update check failed: '+u.error);
}

/* start */
(async()=>{
  const get=f=>fetch('data/'+f).then(r=>r.json());
  const[places,cars,spots,lines,animals,water]=await Promise.all(['places','vehicles','spots','lines','animals','water'].map(f=>get(f+'.json')));
  try{state=await api('state')}catch(e){document.querySelector('aside').inert=true;toast('Your saved markers could not be read, so nothing will be changed. '+e.message);clearTimeout(toastTimer);return}
  normalise();
  // lines the user loaded from their own file; trail pieces join the matching trail
  Object.assign(lines,water);
  const extra=await api('extra').catch(()=>null);
  if(extra){for(const k of Object.keys(TRAILS))lines['trail_'+k].push(...(extra['trail_'+k]||[]));lines.hidden=[...(extra.roads||[]),...(extra.tracks||[])];lines.power=extra.power||[];
    lines.streams.push(...(extra.streams||[]));if(extra.ponds?.length)lines.ponds=extra.ponds} // the file's pond outlines are closer, so they replace ours
  if(!Object.keys(state.servers).length){
    detected=await api('server').catch(()=>null);
    const k=detected?.key||'manual-1';state.servers[k]={name:detected?.name||'My server',markers:[]};state.current=k;
  }
  const group=ks=>L.layerGroup(places.filter(p=>ks.includes(p[1])).map(([n,k,x,z])=>L.marker(ll(x,z),{interactive:false,keyboard:false,icon:L.divIcon({className:'place '+k,iconSize:[0,0],html:el('span',{textContent:n})})})));
  // one multi-line per layer keeps panning quick; the dark line underneath is the road's outline
  for(const[n,z]of[['animals',405],['rivers',407],['lines',410],['spots',420],['cars',430]]){const p=map.createPane(n);p.style.zIndex=z;if(n!=='cars')p.style.pointerEvents='none'}
  const under=L.canvas({padding:.3,pane:'lines'}),strokes=[];
  const line=(key,...styles)=>drawn(under,key,styles),drawn=(renderer,key,styles)=>L.layerGroup(styles.map(([color,w,dash])=>{
    const p=L.polyline(lines[key].map(l=>l.map(q=>ll(...q))),{color,weight:w,opacity:1,dashArray:dash,lineCap:dash?'butt':'round',interactive:false,renderer,smoothFactor:1});strokes.push([p,w]);return p}));
  const widen=()=>{const k=Math.min(1.6,Math.max(.42,1+(map.getZoom()+2.5)*.2));for(const[p,w]of strokes)p.setStyle({weight:w*k})};
  addLayer('roads','Roads',line('roads',['#33261a',5.5],['#ffe9a8',3]),true,{line:'road'});
  addLayer('tracks','Dirt roads and tracks',line('tracks',['#33261a',4],['#d9b27c',2.2]),true,{line:'track'});
  if(extra)addLayer('hidden','Roads hidden from above',line('hidden',['#33261a',4],['#ffe9a8',2,'7 6']),true,{line:'faint'});
  addLayer('paths','Footpaths',line('paths',['#4a1d0c',3.5],['#ff9a5a',2,'3 4']),true,{line:'path'});
  addLayer('rail','Railway',line('rail',['#17191b',4.5],['#f2f2f2',2.2,'8 8']),true,{line:'rail'});
  for(const[k,c]of Object.entries(TRAILS))addLayer('trail_'+k,k[0].toUpperCase()+k.slice(1)+' trail',line('trail_'+k,['#ffffff',5.5],[c,3.2]),true,{line:k});
  if(extra)addLayer('power','Power lines',line('power',['#10181c',3.6],['#6fe3ff',1.8,'12 5']),true,{line:'power'});
  const river=L.canvas({padding:.3,pane:'rivers'});
  addLayer('streams','Rivers and streams',drawn(river,'streams',[['#0c3a5c',5.5],['#4fc3f7',3.2]]),true,{line:'stream'});
  addLayer('ponds','Ponds and lakes',L.layerGroup(lines.ponds.map(l=>L.polygon(l.map(q=>ll(...q)),{color:'#0c3a5c',weight:1.5,fillColor:'#4fc3f7',fillOpacity:.8,interactive:false,renderer:river}))),true,{line:'pond'});
  $('extra').firstChild.data=extra?'Replace the extra lines file':'Load extra lines file';
  map.on('zoomend',widen);widen();
  addLayer('cities','Cities',group(['city']),true);
  addLayer('villages','Villages and bases',group(['village','military']),true,{minZoom:-3.5});
  const tower='<svg viewBox="0 0 16 18" width="16" height="18" aria-hidden="true"><path d="M2 1h3v2h2V1h2v2h2V1h3v6l-1.5 1.5V17h-3.5v-4a1 1 0 0 0-2 0v4H3.5V8.5L2 7z"/></svg>';
  addLayer('castles','Castles',L.layerGroup(places.filter(p=>p[1]==='castle').map(([n,,x,z])=>L.marker(ll(x,z),{interactive:false,keyboard:false,icon:L.divIcon({className:'place castle',iconSize:[0,0],html:el('div',{innerHTML:tower},el('span',{textContent:n}))})}))),true);
  addLayer('local','Hills, water, landmarks',group(['local','hill','water']),true,{minZoom:-2.5});
  const canvas=L.canvas({padding:.3,pane:'spots'});
  for(const[x,z,t]of spots.spots){const g=SPOTS[spots.types[t][2]];g.dots.push(g.icon?L.marker(ll(x,z),{interactive:false,keyboard:false,zIndexOffset:g===SPOTS.water?2000:0,icon:L.divIcon({className:'',iconSize:[18,18],html:badge(g)})}):L.circle(ll(x,z),{radius:g.r??6,stroke:false,fillOpacity:.85,interactive:false,renderer:canvas}))}
  for(const[id,g]of Object.entries(SPOTS))addLayer(id,g.name,L.layerGroup(g.dots),true,{minZoom:g.zoom??-2,color:g.satellite,num:g.dots.length});
  hoverSpots(spots,animals);
  addLayer('tiers','Loot tiers',L.imageOverlay('data/tiers.png',bounds,{opacity:.28}),false);
  const herd=L.canvas({padding:.3,pane:'animals'});
  for(const[k,[n,face,color]]of Object.entries(ANIMALS))
    addLayer('animal:'+k,n,L.layerGroup(animals[k].map(([x,z,r])=>new AnimalArea(ll(x,z),{radius:r,color,weight:1.5,opacity:.9,fillOpacity:.13,face,interactive:false,renderer:herd}))),true,{color,num:animals[k].length,animal:k,minZoom:{bear:-9,wolf:-9,hen:-3,hare:-3,fox:-3}[k]??-3.5});
  const top=L.canvas({padding:.3,pane:'cars'});
  for(const[n,pts]of Object.entries(cars).sort((a,b)=>Object.keys(CARS).indexOf(a[0])-Object.keys(CARS).indexOf(b[0])))
    addLayer('car:'+n,n,L.layerGroup(pts.map(([x,z])=>L.circleMarker(ll(x,z),{radius:5,color:'#000',weight:1.5,fillColor:CARS[n],fillOpacity:1,renderer:top}).bindTooltip(n+' spawn, grid '+grid(x,z)).on('mouseover',()=>{overCar=true;hideSpot()}).on('mouseout',()=>overCar=false))),n!=='Boat',{color:CARS[n],num:pts.length});
  setBase();drawLayerList();syncLayers();map.on('zoomend',syncLayers);
  $('placeList').append(...places.map(p=>el('option',{value:p[0]})));
  $('find').oninput=e=>{const q=e.target.value.toLowerCase(),p=places.find(p=>p[0].toLowerCase()===q);if(p)map.setView(ll(p[2],p[3]),-1,{animate:false})};
  $('find').onkeydown=e=>{if(e.key==='Enter'){const q=e.target.value.trim().toLowerCase(),p=q&&places.find(p=>p[0].toLowerCase().includes(q));p?map.setView(ll(p[2],p[3]),-1,{animate:false}):q&&toast('No place matches "'+e.target.value+'".')}};
  render();await checkServer();setInterval(checkServer,5000);if(state.watch)await api('watch',{method:'PUT',body:'true'}).catch(()=>{});await checkWatch();setInterval(checkWatch,2000);checkUpdate();document.body.dataset.ready=1;
})();
