extends "res://job_props.gd"

const GOLD := "edb856"
const WOOD := "864929"
const INK := "44343a"
const PAPER := "efd6a5"
const JADE := "52daca"
const CHUTES := ["side_treasurer_north","side_treasurer_south"]
const PANS := ["side_treasurer_west","side_treasurer_east"]
var props := {}
var weights := {}
var pans := {}
var lights := {}
var stock := {}
var receipts := {}
var place_name: MeshInstance3D
var prize: MeshInstance3D
var sprays := {}
var signals := {}
var hoist: MeshInstance3D


func _lifeline(id: String, p: Node3D, c: Carving, mat: Material) -> void:
	if id.ends_with("refuge"):
		for x in [-1.31,1.31]:
			c.slab(Vector3(x,1,0),Vector3(.28,2,.38),WOOD)
			c.beam(Vector3(x,1.95,0),Vector3(0,2.69,0),.18,WOOD)
			c.beam(Vector3(x,1.22,0),Vector3(x,1.56,0),.23,JADE)
		c.slab(Vector3.UP*2.1,Vector3(2.83,.15,.35),GOLD)
	elif id.ends_with("anchor"):
		c.beam(Vector3.ZERO,Vector3.UP*.91,.21,WOOD)
		for i in 5:
			c.beam(Vector3.UP*(.29+.08*i),Vector3.UP*(.36+.08*i),.28,PAPER,-1.,12)
		c.beam(Vector3.UP*.85,Vector3.UP*.98,.33,GOLD)
	elif id.ends_with("loft"):
		for x in [-.71,.71]:
			c.beam(Vector3.RIGHT*x,Vector3(x,2.33,0),.11,WOOD)
		c.slab(Vector3.UP*2.3,Vector3(1.82,.22,.38),WOOD)
		c.beam(Vector3.UP*1.2,Vector3.UP*2.2,.04,PAPER)
		hoist = _part(p,_basket(),mat)
	else:
		var i := 0 if id.ends_with("west") else 1
		for x in [-.58,.58]:
			c.slab(Vector3(x,.57,0),Vector3(.15,1.14,.33),WOOD)
		c.beam(Vector3(-.85,.91,0),Vector3(.85,.91,0),.23,INK)
		for j in 7:
			var x := (j-3)*.12
			c.beam(Vector3(x-.05,.91,0),Vector3(x+.05,.91,0),.31,PAPER,-1.,12)
		c.beam(Vector3(.8,.91,0),Vector3(.8,1.42,0),.07,GOLD)
		c.beam(Vector3(.8,1.42,0),Vector3(1.11,1.42,0),.06,WOOD)
		var latch := Carving.new("Latched")
		latch.beam(Vector3(-.91,.91,0),Vector3(.91,.91,0),.24,JADE)
		signals[i] = _part(p,latch,mat)
		var jet := Carving.new("Spillway")
		for j in 13:
			var base := Vector3((j-6)*.073,0,.24 if j%2 else -.24)
			jet.beam(base,base+Vector3(.018,.73+.25*sin(j*2.),.08),.036,JADE,.006)
			jet.beam(base,base+Vector3(-.018,.4,.06),.022,PAPER,.009)
		sprays[i] = _part(self,jet,mat)


func _basket() -> Carving:
	var c := Carving.new("Watch basket")
	c.slab(Vector3.UP*.14,Vector3(1.08,.18,.86),WOOD)
	for x in [-.48,.48]:
		for z in [-.38,.38]:
			c.beam(Vector3(x,.22,z),Vector3.UP*1.2,.03,PAPER)
	for j in 3:
		c.slab(Vector3.UP*(.26+j*.12),Vector3(1.04,.095,.82),GOLD if j==2 else WOOD)
	return c


func place(site: Dictionary, mat: Material) -> void:
	var id: String = site.id
	var p := _site(site)
	props[id] = p
	var c := Carving.new(id)
	if id.begins_with("side_lifeline_"):
		_lifeline(id,p,c,mat)
	elif id in CHUTES:
		c.beam(Vector3.ZERO,Vector3.UP*.078,.681,INK,.663,12)
		for x in [-.413,.413]:
			c.beam(Vector3.RIGHT*x,Vector3(x,1.629,0),.071,WOOD)
		c.slab(Vector3.UP*1.671,Vector3(1.023,.117,.64),GOLD)
		c.beam(Vector3.UP*1.55,Vector3.UP*1.663,.338,INK)
		var slug := Carving.new("Dropped weight")
		slug.beam(Vector3.ZERO,Vector3.UP*.261,.293,GOLD,.258,9)
		slug.beam(Vector3.UP*.259,Vector3.UP*.363,.131,INK)
		slug.beam(Vector3.UP*.352,Vector3.UP*.436,.192,JADE)
		weights[CHUTES.find(id)] = _part(p,slug,mat)
	elif id in PANS:
		var i := PANS.find(id)
		c.beam(Vector3.ZERO,Vector3.UP*.119,.567,INK,.523,12)
		c.beam(Vector3.UP*.118,Vector3.UP*1.213,.106,WOOD)
		var pan := Carving.new("Recount pan")
		pan.beam(Vector3.ZERO,Vector3.UP*.251,.377,GOLD,.622,12)
		pan.beam(Vector3.UP*.253,Vector3.UP*.278,.586,INK,-1.,12)
		for j in 3:
			var n := Vector3.RIGHT.rotated(Vector3.UP,TAU*j/3.)
			pan.beam(n*.601+Vector3.UP*.254,Vector3.UP*.923,.018,GOLD)
		pans[i] = _part(p,pan,mat)
		var ring := Carving.new("Raised pan")
		ring.beam(Vector3.UP*.241,Vector3.UP*.304,.653,JADE,-1.,12)
		lights[i] = _part(pans[i],ring,mat)
	elif id.ends_with("plinth"):
		c.beam(Vector3.ZERO,Vector3.UP*.082,.902,INK,.934,12)
		c.beam(Vector3.UP*.08,Vector3.UP*.102,.788,GOLD,-1.,12)
	elif id.ends_with("heart"):
		preload("res://hollow_treasurer.gd").bell(c,Vector3.UP*.151)
	elif id.ends_with("arch") or id.ends_with("door"):
		for x in [-.721,.721]:
			c.beam(Vector3.RIGHT*x,Vector3(x,1.852,0),.127,WOOD)
			c.beam(Vector3(x,1.69,0),Vector3(x,1.847,0),.157,GOLD)
		c.slab(Vector3.UP*1.918,Vector3(1.838,.159,.273),WOOD)
		if id.ends_with("arch"):
			var bell := Carving.new("First wage")
			preload("res://hollow_treasurer.gd").bell(bell,Vector3.UP*1.099)
			prize = _part(p,bell,mat)
	elif id.ends_with("board"):
		for x in [-.631,.631]:
			c.beam(Vector3.RIGHT*x,Vector3(x,1.52,0),.071,WOOD)
		c.slab(Vector3.UP*1.026,Vector3(1.312,.895,.09),INK)
		for j in 3:
			var x := .416*(j-1)
			c.slab(Vector3(x,1.061,.062),Vector3(.374,.656,.045),PAPER)
			for k in 5:
				c.slab(Vector3(x,1.317-.071*k,.096),Vector3(.268,.021,.019),INK)
			var wax := Carving.new("Stamped")
			wax.beam(Vector3(x,.859,.092),Vector3(x,.859,.139),.093,"b63124")
			receipts[j+1] = _part(p,wax,mat)
	else:
		for x in [-.432,.432]:
			c.beam(Vector3.RIGHT*x,Vector3(x,.631,0),.091,WOOD)
		c.slab(Vector3.UP*.651,Vector3(1.171,.129,.627),WOOD)
		if id.ends_with("seat"):
			var plate := Carving.new("Tav")
			plate.beam(Vector3.UP*.716,Vector3.UP*.876,.111,GOLD,.221,12)
			plate.slab(Vector3(0,.637,.333),Vector3(.596,.231,.042),PAPER)
			plate.slab(Vector3(-.169,.697,.36),Vector3(.131,.026,.017),INK)
			plate.slab(Vector3(-.169,.636,.36),Vector3(.026,.123,.017),INK)
			plate.slab(Vector3(.006,.631,.36),Vector3(.081,.021,.017),INK)
			for s in [-1.,1.]:
				plate.beam(Vector3(.004,.701,.36),Vector3(.004+s*.057,.581,.36),.013,INK)
				plate.beam(Vector3(.174,.581,.36),Vector3(.174+s*.059,.701,.36),.013,INK)
			place_name = _part(p,plate,mat)
		elif id.ends_with("table") or id.ends_with("shop"):
			var lot := Carving.new("Delivery")
			for i in 3:
				var x := (i-1)*.327
				if id.ends_with("table"):
					lot.beam(Vector3(x,.713,0),Vector3(x,1.04,0),.144,INK,.114)
					lot.beam(Vector3(x,1.039,0),Vector3(x,1.072,0),.113,GOLD)
				else:
					lot.beam(Vector3(x,.717,-.172),Vector3(x,.757,.218),.049,INK)
					lot.beam(Vector3(x-.098,.754,.173),Vector3(x+.098,.754,.173),.072,GOLD)
			stock[1 if id.ends_with("table") else 2] = _part(p,lot,mat)
		elif id.ends_with("store") or id.ends_with("barge"):
			c.slab(Vector3.UP*.914,Vector3(.916,.413,.519),PAPER)
			for x in [-.263,.263]:
				c.slab(Vector3(x,.919,0),Vector3(.051,.441,.537),INK)
		else:
			c.slab(Vector3.UP*.735,Vector3(.691,.029,.427),PAPER)
			c.beam(Vector3.UP*.748,Vector3.UP*.816,.149,GOLD)
	_commit(p,c,mat)


func refresh(v: Dictionary,still: bool) -> void:
	for id: String in props:
		props[id].visible = v.has(id.rsplit("_",true,1)[0])
	var a: Dictionary = v.get("side_payday",{})
	var h: Dictionary = v.get("side_treasurer",{})
	var sway := 0. if still else sin(.003*Time.get_ticks_msec())
	var watch: Dictionary = v.get("side_lifeline",{})
	if hoist:
		hoist.position.y = .94 if watch.get("rescued",false) else 0.
	var vents: Array = watch.get("vents",[])
	for i in sprays:
		var cleared: bool = (int(watch.get("cleared",0)) & (1<<i)) != 0
		signals[i].visible = cleared
		var spray: MeshInstance3D = sprays[i]
		spray.visible = i < vents.size() and not cleared
		if spray.visible:
			var vent: Dictionary = vents[i]
			if spray.position.x != vent.x or spray.position.z != vent.z:
				spray.position = Vector3(vent.x,0,vent.z)
				if ground:
					spray.position.y = ground.height(spray.position)
			spray.scale = Vector3(vent.w,1.+.23*sway,vent.d)
	for k in stock:
		stock[k].visible = a.get("step",0)>=6 and a.get("project",0)==k
	for k in receipts:
		receipts[k].visible = a.get("posted",false) and a.get("premium",0)==k
	if place_name:
		place_name.visible = a.get("seated",false)
	var hits := int(h.get("hits",0))
	var active: bool = h.get("active",false) and h.get("open",0.)<=0.
	var step := int(h.get("last",0))
	for k in weights:
		weights[k].visible = active and k==hits%2 and step==1
		weights[k].position.y = .103+.022*sway
	for k in pans:
		var high: bool = k==((hits^(hits>>1))&1)
		pans[k].position.y = (1.04 if high else .2) if active else .62
		lights[k].visible = active and high and step==2
	if props.has("side_treasurer_heart"):
		props.side_treasurer_heart.visible = h.get("defeated",false) and not h.get("trophy",false)
	if prize:
		prize.visible = h.get("trophy",false)
