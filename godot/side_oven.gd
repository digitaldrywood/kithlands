extends "res://job_props.gd"

const IRON := "393438"
const TIMBER := "8e562c"
const BRICK := ["a24d34","c67142","8b432e"]
const ROUTES := {"cart":1,"stump":1,"steam":1,"jig":1,"hearth":2,"stack":2,"lintel":2,"draft":2}
var sites := {}
var shells := {}
var trays := {}
var counters := {}


func _oven(p: Node3D, mat: Material, cart: bool, base: Carving, kind: String) -> void:
	var oven := Carving.new("bakehouse")
	var food := Carving.new("hot tray")
	var rack: Array[MeshInstance3D] = []
	if cart:
		for x in [-.76,.76]:
			for z in [-.46,.46]:
				var hub := Vector3(x,.37,z)
				oven.beam(hub-Vector3.RIGHT*.076,hub+Vector3.RIGHT*.076,.37,IRON,.37,14)
				oven.beam(hub-Vector3.RIGHT*.081,hub+Vector3.RIGHT*.081,.29,TIMBER,.29,14)
				oven.beam(hub-Vector3.RIGHT*.1,hub+Vector3.RIGHT*.1,.09,"ecb34e")
	else:
		for j in 3:
			oven.slab(Vector3.UP*(.12+j*.24),Vector3(1.92,.23,1.39),BRICK[j])
		oven.beam(Vector3(0,1.4,-.31),Vector3(0,2.64,-.31),.27,BRICK[2],.21,8)
		oven.beam(Vector3(0,2.56,-.31),Vector3(0,2.69,-.31),.31,IRON)
	base.slab(Vector3.UP*.055,Vector3(2.35,.11,1.94),"786959")
	oven.slab(Vector3.UP*.776,Vector3(2.,.165,1.63),IRON)
	oven.arch(Vector3.UP*.86,.56,.271,1.37,BRICK,11)
	oven.slab(Vector3(0,1.08,-.4),Vector3(1.16,.55,.25),IRON)
	for i in 5:
		var ember := Vector3((i-2)*.18,.862,.1)
		oven.beam(ember,ember+Vector3.UP*(.28-.045*abs(i-2)),.129,"db4323",.025)
		food.crag(Vector3((i-2)*.24,.88,.66),Vector3(.158,.141,.166),["f7be61","d57b32"])
	for i in 6:
		var slot := Carving.new("pan")
		slot.slab(Vector3((i-2.5)*.288,.77,.83),Vector3(.211,.125,.05),"ffcc53")
		rack.append(_part(p,slot,mat))
	shells[kind] = _part(p,oven,mat)
	trays[kind] = _part(p,food,mat)
	counters[kind] = rack


func place(site: Dictionary, mat: Material) -> void:
	var kind: String = site.id.get_slice("_",2)
	var anchor := site.duplicate()
	anchor.z -= 1.15
	var p := _site(anchor)
	sites[kind] = p
	var c := Carving.new(kind)
	match kind:
		"cart","hearth":
			_oven(p,mat,kind=="cart",c,kind)
		"tally":
			c.beam(Vector3.ZERO,Vector3.UP*1.57,.109,TIMBER)
			c.slab(Vector3.UP*1.36,Vector3(1.6,1.1,.168),TIMBER)
			for i in 6:
				c.slab(Vector3((i-2.5)*.214,1.36,.102),Vector3(.135,.77,.065),"f1cf93")
		"stump":
			c.beam(Vector3(-1,.29,0),Vector3(1,.33,0),.381,TIMBER,.341,10)
			c.beam(Vector3(1,.33,0),Vector3(1.04,.33,0),.32,"dbaf72",.32,10)
			c.beam(Vector3(-.33,.41,0),Vector3(-.12,.99,.06),.16,TIMBER,.115)
		"steam","jig":
			c.beam(Vector3.ZERO,Vector3.UP*.91,.67,TIMBER,.74,14)
			for y in [.17,.75]:
				c.beam(Vector3.UP*y,Vector3.UP*(y+.087),.748,IRON,.748,14)
			if kind=="steam":
				c.beam(Vector3.UP*.91,Vector3.UP*.922,.69,"7eb5ba",.69,14)
			else:
				c.arch(Vector3.UP*.91,.51,.093,.19,["ddb266"])
		"stack":
			for j in 4:
				for i in 3:
					c.slab(Vector3((i-1)*.58,.14+j*.281,0),Vector3(.556,.265,.78),BRICK[(i+j)%3])
		"lintel":
			for x in [-.92,.92]:
				c.slab(Vector3(x,.49,0),Vector3(.36,.98,.77),BRICK[2])
			c.arch(Vector3.UP*.98,.74,.36,.77,BRICK,9)
		"draft":
			for i in 3:
				var a := Vector3((i-1)*.51,0,0)
				c.beam(a,a+Vector3.UP*1.63,.211,IRON)
				c.beam(a+Vector3.UP*1.61,a+Vector3.UP*1.74,.25,BRICK[1])
				c.slab(a+Vector3(.07,1.89,.08),Vector3(.07,.64,.056),"fff2cc",0,i*.68)
	_commit(p,c,mat)


func refresh(v: Dictionary) -> void:
	var state: Dictionary = v.get("side_oven",{})
	visible = not state.is_empty()
	if not visible:
		return
	for kind in sites:
		sites[kind].visible = kind=="tally" or ROUTES.get(kind)==state.plan
	for kind in shells:
		shells[kind].visible = state.built
		trays[kind].visible = state.ready
		for i in counters[kind].size():
			counters[kind][i].visible = i<state.load
