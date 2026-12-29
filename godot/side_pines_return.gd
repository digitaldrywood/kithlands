extends "res://job_props.gd"

const RED := "b6403c"
const BLUE := "275e76"
const SKY := "80ddd6"
const GOLD := "ffc85c"
const CREAM := "fff3ca"
const PINE := "855137"
const CLEATS := ["side_ray_west","side_ray_north","side_ray_east","side_ray_south"]
var props := {}
var eggs: Array[MeshInstance3D] = []
var daily := {}
var stock := {}
var hooks := {}
var beacon := {}
var bundle: MeshInstance3D
var decoy: MeshInstance3D
var trophy: MeshInstance3D


func _kite(p: Node3D,mat: Material) -> MeshInstance3D:
	var c := Carving.new("Vie’s first kite")
	var top := Vector3.UP*.94
	var tail := Vector3.DOWN*.92
	var nose := Vector3(0,.125,.18)
	for s in [-1.,1.]:
		var tip := Vector3(s*.74,.087,0.)
		c.quad(top,tip,tail,nose,RED if s<0 else BLUE)
		c.beam(top,tip,.021,CREAM)
		c.beam(tip,tail,.021,CREAM)
		c.beam(tip,nose,.019,GOLD)
		var end := Vector3(s*.542,-1.581,0.)
		c.beam(tail,end,.029,GOLD)
		c.beam(end,end+Vector3(s*.277,-.256,.138),.071,BLUE if s<0 else RED,.019)
	c.beam(top,nose,.023,PINE)
	c.beam(nose,tail,.023,PINE)
	c.beam(nose,Vector3(0,.274,.071),.055,CREAM)
	return _part(p,c,mat)


func _wares(c: Carving,i: int) -> void:
	for j in 3:
		var p := Vector3((j-1)*.372,0,0)
		if i==1:
			c.beam(p,p+Vector3.UP*.295,.16,GOLD,.064,10)
			c.beam(p+Vector3.UP*.286,p+Vector3.UP*.372,.04,PINE)
		else:
			c.beam(p,p+Vector3.UP*.37,.053,PINE)
			c.beam(p+Vector3(0,.23,-.138),p+Vector3(0,.23,.156),.127,BLUE,.171,10)
			c.beam(p+Vector3(0,.23,.154),p+Vector3(0,.23,.178),.132,SKY,.104,10)


func _exchange(p: Node3D, c: Carving, mat: Material, booth: bool) -> void:
	for x in [-1.13,1.13]:
		for z in [-.43,.43]:
			c.beam(Vector3(x,0,z),Vector3(x,2.32 if booth else .87,z),.082,PINE)
	c.slab(Vector3.UP*.88,Vector3(2.57,.149,1.24),PINE)
	if booth:
		for i in 9:
			var x := (i-4)*.32
			var shade := CREAM if i%2 else BLUE
			c.slab(Vector3(x,2.39,0),Vector3(.323,.116,1.65),shade)
			c.slab(Vector3(x,2.24,.81),Vector3(.323,.25,.062),shade)
		for i in [1,2]:
			var wares := Carving.new("Siv’s wares")
			for j in 5:
				var foot := Vector3((j-2)*.414,.958,0)
				wares.beam(foot,foot+Vector3.UP*.32,.137,CREAM if i==2 else GOLD,.156)
				wares.beam(foot+Vector3.UP*.32,foot+Vector3.UP*.438,.19,RED if i==2 else BLUE,.083 if i==2 else .179)
			daily[i] = _part(p,wares,mat)
	else:
		for i in 6:
			var crate := Carving.new("eggs")
			crate.slab(Vector3.ZERO,Vector3(.69,.184,.481),"c69158")
			for j in 6:
				var base := Vector3((j%3-1)*.193,.09,-.1 if j<3 else .1)
				crate.beam(base,base+Vector3.UP*.087,.078,CREAM,.096)
				crate.beam(base+Vector3.UP*.087,base+Vector3.UP*.219,.096,CREAM,.046)
			var tray := _part(p,crate,mat)
			tray.position = Vector3((i%3-1)*.785,1.051,-.29 if i<3 else .29)
			eggs.append(tray)


func place(site: Dictionary,mat: Material) -> void:
	var id: String = site.id
	var target := site.duplicate()
	if id.begins_with("side_exchange_"):
		target.z -= 1.32
	var p := _site(target)
	var c := Carving.new(id)
	props[id] = p
	if id.begins_with("side_exchange_"):
		_exchange(p,c,mat,id=="side_exchange_stall")
	elif id in CLEATS:
		var i := CLEATS.find(id)
		c.beam(Vector3.ZERO,Vector3.UP*.09,1.111,PINE,1.086,14)
		c.beam(Vector3.UP*.091,Vector3.UP*.117,.954,BLUE,.942,14)
		c.beam(Vector3.UP*.116,Vector3.UP*.369,.224,PINE)
		c.beam(Vector3(-.466,.359,0),Vector3(.466,.359,0),.091,CREAM)
		var light := Carving.new("Line guide")
		light.beam(Vector3.UP*.123,Vector3.UP*.172,.946,GOLD,.95,14)
		for j in 8:
			var edge := Vector3.BACK.rotated(Vector3.UP,j*PI/4.)*.846
			light.beam(edge+Vector3.UP*.165,edge+Vector3.UP*.516,.091,CREAM,.009)
		beacon[i] = _part(p,light,mat)
	elif id in ["side_ray_start","side_ray_banner"]:
		c.beam(Vector3.ZERO,Vector3.UP*2.51,.106,PINE,.068)
		c.beam(Vector3.UP*2.484,Vector3.UP*2.661,.12,GOLD,.043)
		if id=="side_ray_start":
			decoy = _kite(p,mat)
		else:
			trophy = _kite(p,mat)
			trophy.position = Vector3(0,2.243,.142)
	elif id=="side_ray_spar":
		for j in 6:
			var a := Vector3(j*.046-.143,.074,0)
			c.beam(a-Vector3.BACK*.635,a+Vector3.BACK*.685,.052,GOLD)
		c.slab(Vector3.UP*.12,Vector3(.819,.136,.474),RED)
	elif id=="side_parcel_load":
		for side in [-1,1]:
			var x: float = side*.526
			c.beam(Vector3(x,0,-.21),Vector3(x,2.,-.21),.086,PINE)
			c.beam(Vector3(x,.64,0),Vector3(x,2.,0),.038,CREAM)
			var basket := Carving.new("Sealed basket")
			basket.beam(Vector3.ZERO,Vector3.UP*.511,.271,PINE,.384,11)
			basket.beam(Vector3.UP*.49,Vector3.UP*.553,.397,GOLD,.397,11)
			basket.beam(Vector3.UP*.552,Vector3.UP*.584,.097,RED)
			hooks[side] = _part(p,basket,mat)
			hooks[side].position.x = x
		c.slab(Vector3.UP*1.962,Vector3(1.604,.138,.478),PINE)
	else:
		c.slab(Vector3.UP*.81,Vector3(1.591,.131,.859),PINE)
		for side in [-1.,1.]:
			c.slab(Vector3(side*.628,.37,0),Vector3(.101,.74,.613),PINE)
		if id=="side_parcel_stall":
			for side in [-1.,1.]:
				c.beam(Vector3(side*.687,0,-.281),Vector3(side*.687,2.,-.281),.072,PINE)
			for i in 7:
				c.slab(Vector3((i-3)*.272,1.942,0),Vector3(.272,.075,1.317),RED if i%2 else CREAM,0,.187)
			for i in [1,2]:
				var wares := Carving.new("Dispatch order")
				_wares(wares,i)
				stock[i] = _part(p,wares,mat)
				stock[i].position.y = .879
			var chips := Carving.new("Morning offcut")
			chips.crag(Vector3(.593,.88,.262),Vector3(.128,.226,.123),[SKY,CREAM])
			bundle = _part(p,chips,mat)
		elif id in ["side_parcel_glass","side_parcel_bell"]:
			var wares := Carving.new("Supplier tools")
			_wares(wares,2 if id.ends_with("glass") else 1)
			_part(p,wares,mat).position.y = .879
		else:
			c.slab(Vector3.UP*.891,Vector3(.73,.036,.41),CREAM)
			c.beam(Vector3(.144,.91,.034),Vector3(.144,1.061,.034),.126,BLUE)
	_commit(p,c,mat)


func refresh(v: Dictionary,still: bool) -> void:
	var trade: Dictionary = v.get("side_exchange",{})
	for i in daily:
		daily[i].visible = trade.get("ready",false) and trade.get("plan",0)==i
	for i in eggs.size():
		eggs[i].visible = not trade.get("done",false) and i<trade.get("crates",0)
	for id: String in props:
		props[id].visible = v.has(id.rsplit("_",true,1)[0])
	var a: Dictionary = v.get("side_parcel",{})
	for i in stock:
		stock[i].visible = a.get("open",false) and a.get("order",0)==i
	if bundle:
		bundle.visible = a.get("stock",false)
	for side in hooks:
		var weight := float(a.get("left" if side<0 else "right",0))
		hooks[side].position.y = 1.104-weight*.12
		hooks[side].visible = a.get("step",0)==4
	var r: Dictionary = v.get("side_ray",{})
	var last := int(r.get("last",0))
	var high: bool = r.get("active",false) and r.get("open",0.)<=0. and last<4
	var goal := (4-last)%4 if int(r.get("hits",0))%2 else last
	for i in beacon:
		beacon[i].visible = high and goal==i
	var wind := 0. if still else sin(Time.get_ticks_msec()*.003)
	if decoy:
		decoy.visible = not r.get("defeated",false)
		decoy.rotation.z = .24*wind
		decoy.position = Vector3(.131*wind,2.16+(.45*(4-last) if high else 0.),.18)
	if trophy:
		trophy.visible = r.get("trophy",false)
		trophy.rotation.z = wind*.117
	if props.has("side_ray_spar"):
		props.side_ray_spar.visible = r.get("active",false) or (r.get("defeated",false) and not r.get("trophy",false))
