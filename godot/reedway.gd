extends "res://job_props.gd"

const PORCHES := {"reedway_alder": 1, "reedway_willow": 2}
const ROOTS := {"reedway_bank": 1, "reedway_bend": 2, "reedway_stone": 4}
const BARK := "613826"
const WICKER := "cb9152"
const CORD := "efc991"
const WAX := "f0c254"
const MOSS := "659245"
const TIP := "b2da68"
const BLUE := "4cadc5"
const STONE := "536356"
var sights := {}
var rings := {}
var shoots := {}
var steps := {}
var spines := {}
var hoop: MeshInstance3D
var wicker: MeshInstance3D
var shoot: MeshInstance3D
var signs: MeshInstance3D
var _can_free := false
var _release: Tween
var ripples: Array[MeshInstance3D] = []


static func cue(v: Dictionary) -> String:
	if v.get("lifted", false):
		return "Follow the saplings back"
	var cleared := int(v.get("cleared", 0))
	if cleared == 2:
		return "Free the willow shoot"
	if v.get("flushed", 0) > cleared:
		return "Clear the mudfish"
	if cleared == 1:
		return "Rattle the south rim"
	if int(v.get("tested", 0)) == 7:
		return "Follow the living tips"
	return ""


func place(site: Dictionary, mat: Material) -> void:
	var id: String = site.id
	var prop := _site(site)
	var c := Carving.new(id)
	if id in PORCHES:
		_porch(c,prop,mat,PORCHES[id])
	elif id in ROOTS:
		var bit: int = ROOTS[id]
		_root(c,prop,mat,bit)
		spines[bit] = prop.position
	elif id == "reedway_hoop":
		c.beam(Vector3.ZERO,Vector3.UP*1.93,.14,BARK,.09)
		c.beam(Vector3(-.23,1.76,0),Vector3(.88,1.76,0),.084,WICKER)
		var ring := Carving.new(id)
		ring.rope(Vector3(.51,1.75,0),Vector3(.56,1.43,0),.03,.016,CORD)
		ring.arch(Vector3(.56,1.04,0),.36,.061,.079,[WICKER,MOSS,MOSS],18,TAU)
		hoop = _part(prop,ring,mat)
	elif id == "reedway_trap":
		_trap(c,prop,mat)
		spines[8] = prop.position
	elif id == "reedway_board":
		c.beam(Vector3.ZERO,Vector3.UP*.77,.47,BARK,.31,10)
		c.beam(Vector3.UP*.77,Vector3.UP*.91,.86,WICKER,.86,14)
		c.slab(Vector3.UP*.93,Vector3(.83,.018,.76),CORD,-.3)
		for i in 4:
			c.slab(Vector3(.07,.953,(i-1.5)*.12),Vector3(.58-i*.06,.012,.029),STONE,-.3)
		c.beam(Vector3(-.48,.96,.13),Vector3(.6,.96,-.42),.036,MOSS)
		c.beam(Vector3(.5,.91,.27),Vector3(.5,1.15,.27),.094,CORD)
	else:
		prop.queue_free()
		return
	_commit(prop,c,mat)
	if spines.size() == 4 and not signs:
		_trail(mat)


func _porch(c: Carving, prop: Node3D, mat: Material, bit: int) -> void:
	var deck := Carving.new("deck")
	for i in 4:
		deck.slab(Vector3(0,.135,.16*i),Vector3(1.9,.2,.15),"996039" if i%2 else "805231")
	steps[bit] = _part(prop,deck,mat)
	for side in [-1.,1.]:
		c.beam(Vector3(side,0,0),Vector3(side,1.26,0),.124,BARK,.102,9)
		for h in [.81,.86,.91]:
			c.beam(Vector3(side,h,0),Vector3(side,h+.038,0),.127,CORD)
	c.beam(Vector3(-1.,1.,0),Vector3(1.,1.,0),.087,WICKER)
	for i in 7:
		c.slab(Vector3((i-3)*.29,1.06,0),Vector3(.023,.085,.165),BARK)
	c.beam(Vector3(0,0,-.34),Vector3(0,.52,-.34),.24,STONE,.17)
	c.beam(Vector3(0,.44,-.34),Vector3(0,.49,-.34),.19,BLUE)
	if bit == 2:
		c.slab(Vector3(.73,.73,.11),Vector3(.15,.55,.08),BLUE,0.,.1)
		c.slab(Vector3(.68,.47,.11),Vector3(.24,.115,.083),BLUE)
	var marker := Carving.new("sight")
	marker.arch(Vector3(0,1.26,0),.12,.047,.08,[WAX],12,TAU)
	marker.beam(Vector3(0,1.16,0),Vector3(0,.68,0),.061,WAX,.009)
	sights[bit] = _part(prop,marker,mat)


func _bud(c: Carving, tip: Vector3, size: float) -> void:
	for i in 5:
		var leaf := Vector3(.25,.26+i*.04,0).rotated(Vector3.UP,i*TAU/5.)
		c.beam(tip,tip+leaf*size,.082*size,TIP if i%2 else MOSS,.007,5)
	c.beam(tip,tip+Vector3.UP*.39*size,.063*size,WAX,.005)


func _root(c: Carving, prop: Node3D, mat: Material, bit: int) -> void:
	var axis := Vector3.BACK if bit == 1 else Vector3.FORWARD if bit == 2 else Vector3.RIGHT
	var end := axis*(.45 if bit==2 else .96)+Vector3.UP*.29
	var mid := Vector3.UP*.18
	c.beam(-axis*.66,mid,.24,BARK,.15)
	c.beam(mid,end,.15,BARK,.054)
	c.beam(mid,end*.69+axis.cross(Vector3.UP)*.31,.094,BARK,.019)
	if bit == 4:
		c.crag(-axis*.33,Vector3(.46,.29,.66),[STONE,"829170"],7,.89)
	var ring := Carving.new("gauge")
	ring.beam(axis*.69+Vector3.UP*.06,axis*.69+Vector3.UP*.51,.053,MOSS)
	ring.beam(axis*.69+Vector3.UP*.51,axis*.69+Vector3.UP*.69,.082,TIP,.01)
	rings[bit] = _part(prop,ring,mat)
	var bud := Carving.new("new_leaf")
	_bud(bud,end,1.)
	shoots[bit] = _part(prop,bud,mat)


func _trap(c: Carving, prop: Node3D, mat: Material) -> void:
	c.crag(Vector3.LEFT*.66,Vector3(.23,.16,.17),[STONE,"7f8665"])
	var basket := Carving.new("wicker")
	for i in 7:
		basket.arch(Vector3(0,.19,(i-3)*.315),.54,.05,.056,[WICKER,CORD],12)
	for i in 11:
		var a := PI*i/10.
		var p := Vector3(.56*cos(a),.19+.56*sin(a),0)
		basket.beam(p+Vector3.FORWARD,p+Vector3.BACK,.025,BARK if i%2 else WICKER)
	for x in [-.56,.56]:
		basket.beam(Vector3(x,0,-1.),Vector3(x,0,1.),.085,BARK)
	wicker = _part(prop,basket,mat)
	var sapling := Carving.new("willow")
	sapling.beam(Vector3.ZERO,Vector3.UP*.96,.093,BARK,.035)
	_bud(sapling,Vector3.UP*.96,1.38)
	shoot = _part(prop,sapling,mat)
	for z in [-1.22,1.22]:
		var fizz := Carving.new("bubbles")
		for i in 5:
			var base := Vector3((i-2)*.12,.09+.05*(i%2),z+sin(i)*.13)
			fizz.beam(base,base+Vector3.UP*.083,.065,BLUE,.026)
		ripples.append(_part(prop,fizz,mat))


func _trail(mat: Material) -> void:
	var path := Carving.new("sapling_passage")
	var origin: Vector3 = spines[1]
	for bit in [1,2,4]:
		var a: Vector3 = spines[bit]-origin
		var b: Vector3 = spines[bit*2]-origin
		var count := roundi(a.distance_to(b))
		for i in range(1,count):
			var at := a.lerp(b,float(i)/count)+a.direction_to(b).cross(Vector3.UP)*(.37 if i%2 else -.37)
			_bud(path,at,.61)
	signs = _part(self,path,mat)
	signs.position = origin


func _free_shoot(lifted: bool, cleared: int, still: bool, fighting: bool) -> void:
	var animate := lifted and _can_free and not still and is_instance_valid(signs)
	_can_free = not lifted and cleared == 2
	if _release and _release.is_running():
		if lifted and not still:
			return
		_release.kill()
	if animate:
		_release = create_tween().set_parallel().set_trans(Tween.TRANS_SINE)
		_release.tween_property(wicker, "position:x", 1.54, .86).set_ease(Tween.EASE_IN_OUT)
		_release.tween_property(wicker, "rotation:z", -.36, .38).set_ease(Tween.EASE_OUT)
		_release.tween_property(wicker, "rotation:z", 0., .48).set_delay(.38).set_ease(Tween.EASE_IN)
		_release.tween_property(wicker, "position:y", .39, .38).set_ease(Tween.EASE_OUT)
		_release.tween_property(wicker, "position:y", 0., .48).set_delay(.38).set_ease(Tween.EASE_IN)
		_release.tween_property(shoot, "scale:y", 1., .82).set_delay(.44).set_trans(Tween.TRANS_BACK).set_ease(Tween.EASE_OUT)
		_release.tween_property(signs, "scale:y", 1., 1.1).set_delay(.78).set_ease(Tween.EASE_IN_OUT)
		return
	wicker.position = Vector3(1.54 if lifted else 0., -.64 if fighting else 0., 0.)
	wicker.rotation.z = 0.
	shoot.scale.y = 1. if lifted else .49
	if signs:
		signs.scale.y = 1. if lifted else .01


func refresh(v: Dictionary, still: bool) -> void:
	var stable: bool = v.get("stable",false)
	for bit in sights:
		var aligned := stable or bool(int(v.get("porches",0)) & bit)
		sights[bit].position.x = 0. if aligned else .29 if bit == 1 else -.58
		steps[bit].rotation.z = 0. if stable else .035 if bit == 1 else -.086
	if hoop:
		hoop.visible = not v.get("hoop",false)
	for bit in rings:
		rings[bit].visible = bool(int(v.get("tested",0)) & bit)
		shoots[bit].visible = bool(int(v.get("growing",0)) & bit)
	var lifted: bool = v.get("lifted",false) or stable
	if signs:
		signs.visible = lifted
	if wicker:
		var fighting := int(v.get("flushed",0)) > int(v.get("cleared",0))
		_free_shoot(lifted, int(v.get("cleared", 0)), still, fighting)
		for i in ripples.size():
			ripples[i].visible = not lifted and int(v.get("flushed",0)) == i and int(v.get("cleared",0)) == i
			ripples[i].position.y = 0. if still else .05*sin(Time.get_ticks_msec()*.005)
