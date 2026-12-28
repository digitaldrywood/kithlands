extends "res://job_props.gd"

const OAK := "70432e"
const GREEN := "489448"
const GOLD := "f4ba5b"
const VELVET := "9d395f"
const IRON := "403442"
const SILK := "ffefc3"
var props := {}
var fruit := {}
var sprouts := {}
var plates := {}
var anchors := {}
var school: MeshInstance3D


func _pear(p: Node3D, c: Carving, mat: Material, route: int) -> void:
	c.beam(Vector3.ZERO,Vector3.UP*.916,.115,OAK,.074)
	var shoot := Carving.new("Red pear graft")
	var crop := Carving.new("Morning fruit")
	for i in 6:
		var tip := Vector3(.51,1.18+i*.112,0).rotated(Vector3.UP,i*2.4)
		shoot.beam(Vector3.UP*.834,tip,.053,OAK,.022)
		shoot.crag(tip,Vector3(.39,.375,.353),[GREEN,"84ae54","566d36"])
		crop.crag(tip-Vector3.UP*.148,Vector3(.101,.201,.098),["df4226","b12c2b"],8,.39)
	shoot.beam(Vector3.UP*.804,Vector3.UP*.934,.108,SILK)
	sprouts[route] = _part(p,shoot,mat)
	fruit[route] = _part(p,crop,mat)


func place(site: Dictionary, mat: Material) -> void:
	var id: String = site.id
	var p := _site(site)
	props[id] = p
	var c := Carving.new(id)
	match id:
		"side_pear_book","side_pear_kit":
			c.slab(Vector3.UP*.752,Vector3(1.16,.1,.71),OAK)
			for x in [-.44,.44]:
				c.slab(Vector3(x,.368,0),Vector3(.09,.736,.58),OAK)
			if id == "side_pear_book":
				c.slab(Vector3.UP*.849,Vector3(.71,.097,.44),SILK)
				c.slab(Vector3.UP*.905,Vector3(.018,.01,.44),VELVET)
			else:
				for i in 4:
					c.beam(Vector3(i*.172-.233,.9,-.251),Vector3(i*.172-.233,.9,.234),.074,SILK if i%2 else GOLD)
		"side_pear_moss":
			for i in 5:
				c.crag(Vector3(.29,0,0).rotated(Vector3.UP,i*1.256),Vector3(.31,.346,.31),["6d9443","b6b457"])
		"side_pear_sap","side_pear_bud","side_pear_arch","side_pear_roof":
			var route := ["side_pear_bud","side_pear_arch","side_pear_roof"].find(id)
			_pear(p,c,mat,route)
			if route == -1:
				p.scale *= .69
			elif route == 0:
				p.scale *= 1.53
			elif route == 1 or route == 2:
				c.beam(Vector3.ZERO,Vector3.UP*.333,.266,"b35a39",.322)
		"side_queen_gate":
			for x in [-1.,1.]:
				var a := Vector3(x*1.32,0,0)
				c.beam(a,a+Vector3.UP*2.63,.11,IRON)
				c.beam(a+Vector3.UP*2.63,Vector3.UP*3.37,.091,GOLD)
			c.slab(Vector3(1.32,1.14,0),Vector3(.4,.29,.31),GOLD)
			p.rotation.y = PI*.5
		"side_queen_west","side_queen_east":
			var bit := 1 if id.ends_with("west") else 2
			c.beam(Vector3.ZERO,Vector3.UP*.115,1.22,GOLD,1.16,16)
			c.beam(Vector3.UP*.115,Vector3.UP*.134,1.031,IRON,1.01,16)
			var slats := Carving.new("Roof vent plate")
			for i in range(-3,4):
				slats.slab(Vector3(0,.173,i*.235),Vector3(1.91-.072*i*i,.074,.162),GOLD)
			plates[bit] = _part(p,slats,mat)
		"side_queen_north","side_queen_south":
			var bit := 4 if id.ends_with("north") else 8
			var silk := Carving.new("Tensioned silk")
			for i in [-1.,1.]:
				c.beam(Vector3.RIGHT*i*.831,Vector3(i*.831,1.1,0),.096,IRON)
				c.beam(Vector3(i*.831,1.1,0),Vector3(i*.831,1.24,0),.116,GOLD)
				for j in 4:
					silk.beam(Vector3(i*.84,.31+.21*j,0),Vector3.UP*.63,.052,SILK)
			silk.crag(Vector3.UP*.426,Vector3(.211,.419,.19),[VELVET])
			anchors[bit] = _part(p,silk,mat)
		"side_queen_silk":
			for i in 3:
				c.beam(Vector3(-.536,.147+.21*i,0),Vector3(.528,.147+.21*i,0),.148,VELVET if i!=1 else GOLD)
	_commit(p,c,mat)
	if id=="side_pear_kit":
		var extra := Carving.new("School pear")
		extra.beam(Vector3.ZERO,Vector3.UP*.37,.183,"b35a39",.24)
		extra.beam(Vector3.UP*.37,Vector3.UP*.882,.043,OAK)
		extra.crag(Vector3.UP*.75,Vector3(.265,.409,.25),[GREEN])
		school = _part(p,extra,mat)
		school.position.x = .845


func refresh(v: Dictionary) -> void:
	for id: String in props:
		props[id].visible = v.has(id.rsplit("_",true,1)[0])
	var a: Dictionary = v.get("side_pear",{})
	if school:
		school.visible = a.get("spare",false) and a.get("step",0)>=6
	for route in fruit:
		if route>0:
			sprouts[route].get_parent().visible = a.get("route",0)==route
		sprouts[route].visible = route<=0 or a.get("step",0)>=6
		fruit[route].visible = route==0 or (route>0 and a.get("ripe",false))
	var q: Dictionary = v.get("side_queen",{})
	var touched := int(q.get("last",0))
	var intact: bool = q.get("open",0.)<=0. and not q.get("defeated",false)
	for bit in plates:
		plates[bit].visible = intact and not (touched & bit)
	for bit in anchors:
		anchors[bit].visible = intact and not (touched & bit)
	if props.has("side_queen_silk"):
		props.side_queen_silk.visible = q.get("defeated",false) and not q.get("trophy",false)
