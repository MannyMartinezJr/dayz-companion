'use strict';
const TOKEN=location.hash.slice(1), SIZE=15360, $=id=>document.getElementById(id);
const KINDS={stash:['Stash','#b7791f','S'],car:['Car','#2b7a4b','C'],base:['Base','#5a55c9','B'],looted:['Looted','#666f75','L'],danger:['Danger','#c43d33','!'],other:['Other','#28788c','•']};
const CARS={'Ada 4x4':'#ffd34d','Olga 24':'#ff9d5c','Gunter 2':'#ff7fb0','Sarka 120':'#d59bff','M3S truck':'#8be36b','M1025 Humvee':'#ff5b4d','Motorbike':'#ffffff','Boat':'#5cc8ff'};
const el=(t,p={},...c)=>{const e=Object.assign(document.createElement(t),p);e.append(...c);return e};
let state,detected=null,markLayer,meMarker,saving=Promise.resolve(),lastSeenKey;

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
  state.servers??={};state.layers??={};if(state.follow===undefined)state.follow=true;
  if(!state.servers[state.current])state.current=Object.keys(state.servers)[0];
}
const cur=()=>state.servers[state.current];

const map=L.map('map',{crs:L.CRS.Simple,minZoom:-5,maxZoom:1,zoomSnap:.5,zoomDelta:.5,wheelPxPerZoomLevel:120,preferCanvas:true,attributionControl:false,maxBounds:[[-3000,-3000],[SIZE+3000,SIZE+3000]]});
const bounds=[[0,0],[SIZE,SIZE]],ll=(x,z)=>L.latLng(z,x);
const bases={satellite:L.imageOverlay('data/map.jpg',bounds),plain:L.imageOverlay('data/simple.jpg',bounds)};map.fitBounds(bounds);
function setBase(){const b=state.base==='plain'?'plain':'satellite';for(const k in bases)k===b?bases[k].addTo(map).bringToBack():bases[k].remove();document.body.classList.toggle('plain',b==='plain');dots.forEach(d=>d.setStyle({fillColor:b==='plain'?'#6d5a48':'#f3e6c8'}))}
let dots=[];
const grid=(x,z)=>[x,SIZE-z].map(v=>String(Math.floor(v/100)).padStart(3,'0')).join(' ');
const inside=p=>p.lat>=0&&p.lng>=0&&p.lat<SIZE&&p.lng<SIZE;
map.on('mousemove',e=>$('coords').textContent=inside(e.latlng)?'Grid '+grid(e.latlng.lng,e.latlng.lat):'');
map.on('mouseout',()=>$('coords').textContent='');

/* layers */
const defs=[];
function addLayer(id,name,layer,on,{color,num,minZoom=-9,line}={}){defs.push({id,name,layer,on,color,num,minZoom,line})}
const isOn=d=>state.layers[d.id]??d.on;
function syncLayers(){
  for(const d of defs){const show=isOn(d)&&map.getZoom()>=d.minZoom;
    if(show&&!map.hasLayer(d.layer))d.layer.addTo(map);if(!show&&map.hasLayer(d.layer))d.layer.remove()}
}
function drawLayerList(){
  const box=$('layers');box.replaceChildren();
  for(const[k,n]of[['satellite','Satellite background'],['plain','Plain background']]){
    const r=el('input',{type:'radio',name:'base',checked:(state.base||'satellite')===k});r.onchange=()=>{state.base=k;setBase();save()};box.append(el('label',{className:'row'},r,n))}
  for(const d of defs){
    if(d.id==='roads')box.append(el('p',{className:'note',textContent:'Roads and trails'}));
    if(d.id==='cities')box.append(el('p',{className:'note',textContent:'Places and loot'}));
    if(d.id==='car:Ada 4x4')box.append(el('p',{className:'note',textContent:'Possible vehicle spawns'}));
    const c=el('input',{type:'checkbox',checked:isOn(d)});c.onchange=()=>{state.layers[d.id]=c.checked;syncLayers();save()};
    const r=el('label',{className:'row'},c);
    if(d.line)r.append(el('span',{className:'line '+d.line}));
    if(d.color)r.append(Object.assign(el('span',{className:'dot'}),{style:'background:'+d.color}));
    r.append(d.name);if(d.num)r.append(el('span',{className:'num',textContent:d.num}));box.append(r);
    if(d.id==='tiers')for(const[n,k]of[['Tier 1, coast','#50aaff'],['Tier 2','#5ad26e'],['Tier 3','#ffbe3c'],['Tier 4, best military','#ff5046']])
      box.append(el('div',{className:'row sub'},Object.assign(el('span',{className:'dot'}),{style:'background:'+k}),n));
  }
}

/* servers and markers */
function render(){
  const s=$('server');s.replaceChildren(...Object.entries(state.servers).map(([k,v])=>el('option',{value:k,textContent:v.name})));
  s.value=state.current;$('follow').checked=state.follow;
  markLayer?.remove();meMarker?.remove();markLayer=L.layerGroup().addTo(map);
  const c=cur();$('marks').replaceChildren();
  for(const m of c.markers){
    const[label,color,ch]=KINDS[m.kind]||KINDS.other,name=m.name||label;
    const i=el('i');i.style.background=color;
    const pin=L.marker(ll(m.x,m.z),{icon:L.divIcon({className:'pin',html:el('div',{},i,Object.assign(el('b',{textContent:ch}),{style:'left:0;top:0;width:24px;text-align:center'})),iconSize:[24,24],iconAnchor:[12,29]}),draggable:true,title:name}).addTo(markLayer);
    pin.on('dragend',()=>{const p=pin.getLatLng();if(inside(p)){m.x=Math.round(p.lng);m.z=Math.round(p.lat);save()}render()});
    pin.on('click',()=>edit(m));
    const b=el('button',{},Object.assign(el('span',{className:'dot'}),{style:'background:'+color}),name);
    b.onclick=()=>{map.setView(ll(m.x,m.z),Math.max(map.getZoom(),-1),{animate:false});edit(m)};$('marks').append(el('li',{},b));
  }
  $('count').textContent=c.markers.length||'';$('empty').hidden=!!c.markers.length;
  if(c.me){meMarker=L.marker(ll(c.me.x,c.me.z),{icon:L.divIcon({className:'me',html:'<i></i>',iconSize:[18,18]}),zIndexOffset:1000,title:'You'}).addTo(map)}
  note();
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
  h.onclick=()=>{cur().me={x,z};map.closePopup();render();save()};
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

async function checkUpdate(){
  let u;try{u=await api('update')}catch{return}
  if(u.state==='checking')return setTimeout(checkUpdate,2000);
  if(u.state==='ready')toast('Update ready. '+(u.notes||''),async()=>{await saving;try{await api('restart',{method:'POST'})}catch(e){if(e.status)toast(e.message)}},'Restart now',60000);
  if(u.state==='failed')console.warn('Update check failed: '+u.error);
}

/* start */
(async()=>{
  const get=f=>fetch('data/'+f).then(r=>r.json());
  const[places,cars,blds,lines]=await Promise.all(['places','vehicles','buildings','lines'].map(f=>get(f+'.json')));
  try{state=await api('state')}catch(e){document.querySelector('aside').inert=true;toast('Your saved markers could not be read, so nothing will be changed. '+e.message);clearTimeout(toastTimer);return}
  normalise();
  if(!Object.keys(state.servers).length){
    detected=await api('server').catch(()=>null);
    const k=detected?.key||'manual-1';state.servers[k]={name:detected?.name||'My server',markers:[]};state.current=k;
  }
  const group=ks=>L.layerGroup(places.filter(p=>ks.includes(p[1])).map(([n,k,x,z])=>L.marker(ll(x,z),{interactive:false,keyboard:false,icon:L.divIcon({className:'place '+k,iconSize:[0,0],html:el('span',{textContent:n})})})));
  // one multi-line per layer keeps panning quick; the dark line underneath is the road's outline
  const under=L.canvas({padding:.3,pane:'overlayPane'}),strokes=[];
  const line=(key,...styles)=>L.layerGroup(styles.map(([color,w,dash])=>{
    const p=L.polyline(lines[key].map(l=>l.map(q=>ll(...q))),{color,weight:w,opacity:1,dashArray:dash,lineCap:dash?'butt':'round',interactive:false,renderer:under,smoothFactor:1});strokes.push([p,w]);return p}));
  const widen=()=>{const k=Math.min(1.6,Math.max(.42,1+(map.getZoom()+2.5)*.2));for(const[p,w]of strokes)p.setStyle({weight:w*k})};
  addLayer('roads','Roads',line('roads',['#33261a',5.5],['#ffe9a8',3]),true,{line:'road'});
  addLayer('faint','Possible roads and tracks',line('faint',['#33261a',4],['#ffe9a8',2,'7 6']),true,{line:'faint'});
  addLayer('paths','Footpaths',line('paths',['#4a1d0c',3.5],['#ff9a5a',2,'3 4']),true,{line:'path'});
  addLayer('rail','Railway',line('rail',['#17191b',4.5],['#f2f2f2',2.2,'8 8']),true,{line:'rail'});
  map.on('zoomend',widen);widen();
  addLayer('cities','Cities',group(['city']),true);
  addLayer('villages','Villages and bases',group(['village','military']),true,{minZoom:-3.5});
  addLayer('local','Hills, water, landmarks',group(['local','hill','water']),true,{minZoom:-2.5});
  const canvas=L.canvas({padding:.3});
  addLayer('blds','Buildings',L.layerGroup(dots=blds.map(([x,z])=>L.circle(ll(x,z),{radius:6,stroke:false,fillColor:'#f3e6c8',fillOpacity:.75,interactive:false,renderer:canvas}))),true,{minZoom:-2});
  addLayer('tiers','Loot tiers',L.imageOverlay('data/tiers.png',bounds,{opacity:.28}),false);
  const top=L.canvas({padding:.3});
  for(const[n,pts]of Object.entries(cars).sort((a,b)=>Object.keys(CARS).indexOf(a[0])-Object.keys(CARS).indexOf(b[0])))
    addLayer('car:'+n,n,L.layerGroup(pts.map(([x,z])=>L.circleMarker(ll(x,z),{radius:5,color:'#000',weight:1.5,fillColor:CARS[n],fillOpacity:1,renderer:top}).bindTooltip(n+', grid '+grid(x,z)))),n!=='Boat',{color:CARS[n],num:pts.length});
  setBase();drawLayerList();syncLayers();map.on('zoomend',syncLayers);
  $('placeList').append(...places.map(p=>el('option',{value:p[0]})));
  $('find').oninput=e=>{const q=e.target.value.toLowerCase(),p=places.find(p=>p[0].toLowerCase()===q);if(p)map.setView(ll(p[2],p[3]),-1,{animate:false})};
  $('find').onkeydown=e=>{if(e.key==='Enter'){const q=e.target.value.trim().toLowerCase(),p=q&&places.find(p=>p[0].toLowerCase().includes(q));p?map.setView(ll(p[2],p[3]),-1,{animate:false}):q&&toast('No place matches "'+e.target.value+'".')}};
  render();await checkServer();setInterval(checkServer,5000);checkUpdate();document.body.dataset.ready=1;
})();
