extends "res://job_props.gd"

const BEDS := ["side_snails_wet","side_snails_shade","side_snails_sun"]
const CHAIRS := ["side_chair_living","side_chair_west","side_chair_east"]
const WOOD := "8b5632"
const WICKER := "e3b665"
const SAGE := "92b487"
var props := {}
var shells := {}
var visitors := {}
var herbs := {}
var trails := {}
var seats := {}


func _snail(i: int) -> Carving:
	var c := Carving.new("snail")
	c.crag(Vector3.ZERO,Vector3(.19,.13,.095),["b28d60"],7,.62)
	c.crag(Vector3(.045,.063,0),Vector3(.13,.245,.11),[["c87749","fab35a","fff2c5"][i]],10,.8)
	for z in [-.058,.058]:
		c.beam(Vector3(-.103,.086,0),Vector3(-.185,.225,z),.014,"835240")
		c.beam(Vector3(-.185,.225,z),Vector3(-.188,.249,z),.022,"403220")
	if i==0:
		for x in [-.023,.075]:
			c.beam(Vector3(x,.209,0),Vector3(x,.209,.106),.034,"673428")
	elif i==1:
		for x in [.009,.086]:
			c.slab(Vector3(x,.206,0),Vector3(.029,.211,.218),"734630",0,.28)
	return c


func _chair() -> Carving:
	var c := Carving.new("willow chair")
	for x in [-.36,.36]:
		for z in [-.36,.36]:
			var a := Vector3(x,0,z)
			c.beam(a,Vector3(x,1.48 if z<0 else .69,z),.062,WOOD)
			c.beam(a,a*1.46+Vector3.UP*.059,.07,WOOD,.022)
		var tip := Vector3(x,1.48,-.36)
		c.beam(tip,tip+Vector3(.36*x,.34,.14),.039,WOOD,.018)
		for i in 3:
			var bud := tip+Vector3(.18*(i-1),.095*i,.04*i)
			c.beam(tip,bud+Vector3.UP*.1,.024,SAGE)
			c.crag(bud,Vector3(.087,.189,.086),["fecca6","fff5c6"],6,.58)
	for i in 5:
		c.slab(Vector3(0,.61,(i-2)*.162),Vector3(.829,.072,.147),WICKER)
		c.beam(Vector3(-.36,.72+i*.151,-.36),Vector3(.36,.72+i*.151,-.36),.032,WOOD)
	return c


func place(site: Dictionary, mat: Material) -> void:
	var id: String = site.id
	var p := _site(site)
	var c := Carving.new(id)
	props[id] = p
	if id in BEDS:
		var i := BEDS.find(id)
		c.slab(Vector3.UP*.137,Vector3(1.69,.275,.99),WOOD)
		c.slab(Vector3.UP*.285,Vector3(1.54,.065,.86),"738553")
		shells[i] = _part(p,_snail(i),mat)
		visitors[i] = _part(p,_snail((i+1)%3),mat)
		visitors[i].position = Vector3(.43,.325,-.15)
		var trail := Carving.new("grazed strip")
		var leaves := Carving.new("sage")
		for j in 7:
			var a := Vector3(.49-.153*j,.326,.106+.052*sin(j))
			trail.slab(a,Vector3(.17,.019,.109),"c2b887")
			leaves.beam(a+Vector3.FORWARD*.31,a+Vector3.FORWARD*.39+Vector3.UP*(.27+.086*sin(j)),.015,SAGE,.083)
		trails[i] = _part(p,trail,mat)
		herbs[i] = _part(p,leaves,mat)
	elif id in CHAIRS:
		c.crag(Vector3.ZERO,Vector3(.71,.151,.63),["694736","755039"],11,.8)
		seats[CHAIRS.find(id)] = _part(p,_chair(),mat)
	elif id == "side_chair_sling":
		for x in [-.65,.65]:
			c.beam(Vector3(x,0,0),Vector3(x,1.29,0),.056,WOOD)
		for i in 12:
			c.rope(Vector3(-.65,1.21-i*.058,0),Vector3(.65,1.21-i*.058,0),.32,.029,WICKER)
	else:
		c.beam(Vector3.ZERO,Vector3.UP*.61,.409,WOOD,.518,12)
		c.beam(Vector3.UP*.61,Vector3.UP*.63,.466,"695241",.466,12)
		for i in 5:
			c.beam(Vector3.UP*(.117*i+.09),Vector3.UP*(.117*i+.124),.441+i*.022,WICKER,.441+i*.022,12)
		if id=="side_snails_basket":
			for j in 3:
				_part(p,_snail(j),mat).position = Vector3((j-1)*.21,.63,(j%2)*.23-.095)
	_commit(p,c,mat)


func refresh(v: Dictionary) -> void:
	for id: String in props:
		props[id].visible = v.has(id.rsplit("_",true,1)[0])
	var s: Dictionary = v.get("side_snails",{})
	for i in shells:
		var started: bool = (int(s.get("started",0)) & (1<<i))!=0
		var left: float = s.left[i] if s.has("left") else 0.
		shells[i].visible = started
		shells[i].position = Vector3(-.54+minf(.079*left,1.1),.323,.11)
		trails[i].visible = started and left<=0
		visitors[i].visible = s.get("rights",0)==1
		herbs[i].visible = s.get("rights",0)==2
	var chair: Dictionary = v.get("side_chair",{})
	for i in seats:
		seats[i].visible = not chair.get("lifted",false) if i==0 else chair.get("planted",false) and chair.get("route",0)==i
