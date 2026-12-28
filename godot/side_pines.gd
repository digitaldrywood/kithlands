extends "res://job_props.gd"

const STOPS := ["side_pins_top","side_pins_mid","side_pins_low"]
const COPPER := "c3854b"
const WOOD := "8e5735"
const IRON := "464c51"
var pins := {}
var scraps := {}
var thread: MeshInstance3D
var bolt: MeshInstance3D
var jaw: MeshInstance3D
var fixed: MeshInstance3D


func place(site: Dictionary, mat: Material) -> void:
	var p := _site(site)
	var c := Carving.new(site.id)
	if site.id == "side_spool_box":
		c.slab(Vector3.UP*.48,Vector3(.93,.96,.65),WOOD)
		for x in [-.36,.36]:
			c.slab(Vector3(x,.49,0),Vector3(.071,.99,.69),COPPER)
		var spool := Carving.new("dyed blue")
		spool.beam(Vector3.UP,Vector3.UP*1.32,.141,"2088c5")
		for y in [.99,1.33]:
			spool.beam(Vector3.UP*y,Vector3.UP*(y+.042),.195,"edc282")
		thread = _part(p,spool,mat)
		_commit(p,c,mat)
		return
	pins[site.id] = p
	if site.id in STOPS:
		var i := STOPS.find(site.id)
		c.crag(Vector3.DOWN*.041,Vector3(.56,.204,.45),["805932","bc9058"])
		var pin := Carving.new("gnawed pin")
		pin.beam(Vector3(-.31,.21,0),Vector3(.25,.21,0),.053+i*.016,"8d9598")
		pin.beam(Vector3(-.34,.21,0),Vector3(-.27,.21,0),.134,COPPER)
		scraps[i] = _part(p,pin,mat)
	elif site.id == "side_pins_jaw":
		for x in [-.49,.49]:
			c.slab(Vector3(x,.43,0),Vector3(.136,.86,.53),WOOD)
		c.slab(Vector3.UP*.88,Vector3(1.24,.16,.64),IRON)
		c.slab(Vector3(0,1.16,-.19),Vector3(.82,.52,.16),IRON)
		var cover := Carving.new("spring")
		cover.slab(Vector3.ZERO,Vector3(.78,.117,.55),COPPER)
		for j in 5:
			cover.beam(Vector3((j-2)*.14,0,.19),Vector3((j-2)*.14,-.124,.19),.058,IRON,.008)
		jaw = _part(p,cover,mat)
		jaw.position.y = 1.43
		var rod := Carving.new("test pin")
		rod.beam(Vector3(-.54,1.041,.115),Vector3(.54,1.041,.115),.074,"b0c1c9")
		bolt = _part(p,rod,mat)
	else:
		for x in [-.35,.35]:
			c.slab(Vector3(x,.63,0),Vector3(.25,1.26,.24),WOOD)
			c.beam(Vector3(x,.97,.11),Vector3(x,.97,.24),.12,IRON)
		var lock := Carving.new("retaining pin")
		lock.beam(Vector3(-.55,.97,.25),Vector3(.55,.97,.25),.069,"cfdbed")
		lock.beam(Vector3(-.55,.83,.25),Vector3(-.55,1.11,.25),.042,COPPER)
		fixed = _part(p,lock,mat)
	_commit(p,c,mat)


func refresh(v: Dictionary) -> void:
	if thread:
		thread.get_parent().visible = v.has("side_spool")
		thread.visible = v.get("side_spool",0)==5
	var lock: Dictionary = v.get("side_pins",{})
	for p in pins.values():
		p.visible = not lock.is_empty()
	for i in scraps:
		scraps[i].visible = (int(lock.get("collected",0)) & (1<<i)) == 0
	if bolt:
		bolt.visible = int(lock.get("shape",0))>0 and not lock.get("fixed",false)
		jaw.position.y = 1.235 if lock.get("tested",false) else 1.43
	if fixed:
		fixed.visible = lock.get("fixed",false)
