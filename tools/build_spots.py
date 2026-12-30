"""Loot spots with readable names. Usage: build_spots.py REPO OUT"""
import sys,re,json,collections,xml.etree.ElementTree as ET
M=sys.argv[1]+'/dayzOffline.chernarusplus/'
use={g.get('name'):{x.get('name') for x in g.findall('usage')} for g in ET.parse(M+'mapgroupproto.xml').getroot().iter('group')}
NAMES=[l.split('|') for l in '''Airfield_Radar|Airfield radar
Airfield_ServiceHangar|Service hangar
Airfield_Small_Control|Small control tower
Airfield_Small_Hangar|Small hangar
Barn_|Barn
Boat_Small|Small boat
Boathouse|Boathouse
BusStation|Bus station
BusStop|Bus stop
Camp_House|Camp cabin
Castle_|Castle ruins
CementWorks|Cement works
Chapel|Chapel
Church|Church
City_FireStation|Fire station
City_Hospital|Hospital
PoliceStation|Police station
City_School|School
City_Stand_FastFood|Fast food stand
City_Stand_Grocery|Grocery stand
City_Stand_News|News stand
City_Store|Store
CoalPlant|Coal plant
Construction_Crane|Construction crane
Construction_|Construction site
Container_1M|Military container
Container_|Shipping container
Factory_|Factory
Farm_Cowshed|Cowshed
FuelStation|Gas station
Garage_|Garage
Guardhouse$|Guardhouse
Hotel|Hotel
HouseBlock|Town house
House_1B01_Pub|Pub
House_|House
Lighthouse|Lighthouse
Lunapark|Fairground
Medical_Tent_Shower|Medical shower tent
Medical_Tent|Medical tent
Mil_ATC_Big|Air traffic control tower
Mil_AircraftShelter|Aircraft shelter
Mil_Airfield_HQ|Airfield headquarters
Mil_Barracks5_Basement|Barracks basement
Mil_Barracks|Barracks
Mil_FireStation|Military fire station
Mil_Fortified_Nest_Watchtower|Watchtower
Mil_Fortified_Nest|Guard post
Mil_GuardShed|Guard shed
Mil_GuardTower|Guard tower
Mil_Guardhouse1|Guardhouse
Mil_Guardhouse|Military guardhouse
Mil_Tent|Military tent
Mine_|Mine building
Misc_DeerStand|Deer stand
Misc_FeedShack|Animal feeder
Misc_Greenhouse|Greenhouse
Misc_Polytunnel|Polytunnel
Misc_Scaffolding|Scaffolding
Misc_Toilet|Outhouse
Misc_TrailRoof|Trail shelter
Misc_Well_Pump|Water pump
Office|Office building
Pier_Crane|Harbor crane
Power_|Power station
Prison|Prison
Quarry|Quarry
Radio_building|Radio building
Rail_Station|Train station
Rail_Warehouse|Rail warehouse
Repair_Center|Repair shop
Sawmill|Sawmill
Shed_|Shed
Ship_Big|Shipwreck
Smokestack|Smokestack
Tenement|Apartment block
Tisy_Barracks|Barracks
Tisy_Base_cooler|Cooling unit
Tisy_Garages|Military garage
Tisy_HQ|Base headquarters
Tisy_Kitchen|Mess hall
Tisy_Radar|Radar
Tower_TC|Transmitter tower
Train_742|Locomotive
Train_Wagon|Train car
Village_HealthCare|Village clinic
Village_Pub|Pub
Village_store|Village store
Water_Station|Water station
Workshop|Workshop
Wreck_C130J|Crashed cargo plane
Wreck_Caravan|Wrecked camper
Wreck_Ikarus|Wrecked bus
Wreck_offroad02|Wrecked Humvee
wreck_truck01.*firetruck|Wrecked fire truck
wreck_truck01|Wrecked truck
Wreck_hb|Wrecked car
Wreck_sed|Wrecked car'''.splitlines()]
LOOT=dict(Medic='medical',Police='police',Firefighter='firefighter',Hunting='hunting',Prison='prison',Military='military')
types=[];ix={};pts=[]
for n,x,z in re.findall(r'<group name="([^"]+)" pos="(\S+) \S+ (\S+)"',open(M+'mapgrouppos.xml').read()):
    if n not in ix:
        name=next((v for k,v in NAMES if re.match('Land_'+k,n) or re.match(r'Land_(City|Village)_'+k,n)),None)
        if not name:sys.exit('no name for '+n)
        u=use.get(n,set());wreck=bool(re.match('Land_[Ww]reck',n)) and 'C130J' not in n
        g='wreck' if wreck else 'mil' if u&{'Military','Prison'} and 'Ship' not in n else 'med' if 'Medic' in u else 'blds'
        if g=='blds':g={'Deer stand':'stand','Store':'store','Village store':'store','Police station':'police','Water pump':'water','Grocery stand':'food','Fast food stand':'food','News stand':'news'}.get(name,g)
        t=[name,', '.join(LOOT[k] for k in sorted(u) if k in LOOT),g]
        if t not in types:types.append(t)
        ix[n]=types.index(t)
    pts.append([round(float(x)),round(float(z)),ix[n]])
json.dump(dict(types=types,spots=pts),open(sys.argv[2]+'/spots.json','w'),separators=(',',':'))
print(collections.Counter(types[p[2]][2] for p in pts))
for t in types:print(*t,sep=' | ')
