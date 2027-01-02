"""Turns Bohemia's animal territory files into web/data/animals.json. Usage: build_animals.py REPO OUT

Output: {animal: [[x, z, radius, use], ...]}, use being an index into "uses".
Goats and sheep share one file, so they share one entry here too.
"""
import sys,json
import xml.etree.ElementTree as ET
repo,out=sys.argv[1:3]; M=repo+'/dayzOffline.chernarusplus/'
NAMES={'Bear':'bear','Wolf':'wolf','Deer':'deer','RoeDeer':'roe','WildBoar':'boar','Cow':'cow','Pig':'pig','Goat':'sheep','Sheep':'sheep','AmbientHen':'hen','AmbientHare':'hare','AmbientFox':'fox'}
USES=['','Graze','Rest','Water','HuntingGround']
env=ET.parse(M+'cfgenvironment.xml').getroot()
on={e.get('name') for e in ET.parse(M+'db/events.xml').getroot() if e.findtext('active')=='1'}
res={'uses':USES}; seen=set()
for t in env.iter('territory'):
    n=t.get('name')
    if n=='ZombieTest': continue
    assert n in NAMES,'new animal '+n                      # stop rather than leave one out
    assert (n if n.startswith('Ambient') else 'Animal'+n) in on,n+' is switched off'
    zones=[z for f in t.findall('file') for z in ET.parse(M+'env/'+f.get('usable')+'.xml').iter('zone')]
    pts=[]
    for z in zones:
        k=z.get('name'); u=0 if k.startswith('Zone_') else USES.index(k)
        p=[round(float(z.get('x'))),round(float(z.get('z'))),round(float(z.get('r'))),u]
        if p not in pts: pts.append(p)                     # some wolf areas are listed twice
    k=NAMES[n]
    assert res.get(k,pts)==pts
    res[k]=pts; seen.add(n)
assert seen==set(NAMES),set(NAMES)-seen
json.dump(res,open(out+'/animals.json','w'),separators=(',',':'))
print({k:len(v) for k,v in res.items()})
