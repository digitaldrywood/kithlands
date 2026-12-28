extends "res://job_props.gd"

const OAK := "773d2e"
const GILT := "f6c763"
const BRONZE := "c27e45"
const RUBY := "a5372f"
const BASALT := "453343"
const COPPER := "a45738"
const TEAL := "3c8182"
const RIBBONS := ["599ea0","b83a2c","8a84a0","518ac4","e3b344"]
var rack: MeshInstance3D
var tagged: Array[MeshInstance3D] = []
var tray: MeshInstance3D
var cup: MeshInstance3D
var stamp: MeshInstance3D
var bell: MeshInstance3D
var stash: MeshInstance3D
var lid: MeshInstance3D
var gift: MeshInstance3D


static func cue(v: Dictionary) -> String:
	if v.get("returned", false):
		return "The novices’ gold"
	if v.get("recovered", false):
		return "Return to Vos"
	if v.get("defeated", false):
		return "Search the sweepings box"
	if v.get("warm", false):
		return "Warm wax · %d s" % ceili(v.get("warm_left",0.))
	return ""


func place(site: Dictionary, mat: Material) -> void:
	var id: String = site.id
	var prop := _site(site)
	var c := Carving.new(id)
	match id:
		"assay_basin":
			_basin(c,prop,mat)
		"assay_gong":
			_bell(c,prop,mat)
		"assay_rack", "assay_tray":
			_rail(c,prop,mat,id == "assay_tray")
		"assay_board", "assay_seal":
			c.slab(Vector3.UP*.45,Vector3(1.3,.9,.72),BASALT)
			c.slab(Vector3.UP*.91,Vector3(1.52,.09,.86),BRONZE)
			c.slab(Vector3.UP*.97,Vector3(1.29,.06,.76),RUBY)
			if id == "assay_board":
				gift = _gold(prop,mat,1.)
				for x in [-.52,.52]:
					c.beam(Vector3(x,1,0),Vector3(x,1.32,0),.072,"fadcae")
					c.beam(Vector3(x,1.32,0),Vector3(x,1.47,0),.047,GILT,.005)
			else:
				for x in [-.53,.53]:
					c.beam(Vector3(x,.92,0),Vector3(x,1.91,0),.085,BASALT)
				c.slab(Vector3.UP*1.91, Vector3(1.3,.14,.32),OAK)
				var die := Carving.new("die")
				die.beam(Vector3.ZERO,Vector3.UP*.21,.26,BRONZE,.19,10)
				die.beam(Vector3.UP*.21,Vector3.UP*1.14,.099,BASALT)
				die.beam(Vector3(-.43,1.1,0),Vector3(.43,1.1,0),.055,GILT)
				stamp = _part(prop,die,mat)
				stamp.position.y = 1.38
		"assay_stove":
			c.beam(Vector3.ZERO,Vector3.UP*.74,.63,COPPER,.5,10)
			c.beam(Vector3.UP*.74,Vector3.UP*.84,.57,"ef7f32",.57,10)
			c.beam(Vector3.UP*.84,Vector3.UP*.95,.59,BASALT,.59,10)
			c.arch(Vector3(0,.11,.55),.22,.089,.16,[OAK,BRONZE],9)
			c.slab(Vector3(0,.15,.598),Vector3(.39,.26,.07),"301c23")
			for i in 5:
				var ember := Vector3((i-2)*.067,.04,.65)
				c.beam(ember,ember+Vector3.UP*(.14+.06*(i%2)),.041,"ff8c27",.006)
			var vessel := Carving.new("assay_cup")
			vessel.beam(Vector3.UP*.95,Vector3.UP*1.24,.14,BRONZE,.24,14)
			vessel.beam(Vector3.UP*1.24,Vector3.UP*1.25,.205,GILT,.205,14)
			vessel.beam(Vector3(.2,1.15,0),Vector3(.56,1.24,0),.041,OAK)
			cup = _part(prop,vessel,mat)
		"assay_cache":
			for side in [-1.,1.]:
				c.slab(Vector3(0,.29,side*.38),Vector3(1.1,.57,.056),OAK)
				c.slab(Vector3(side*.55,.29,0),Vector3(.064,.57,.8),OAK)
				c.slab(Vector3(side*.37,.29,0),Vector3(.07,.58,.84),BRONZE)
			stash = _gold(prop,mat,.5)
			var cover := Carving.new("cover")
			cover.slab(Vector3(0,0,.39),Vector3(1.18,.11,.86),OAK)
			cover.slab(Vector3(0,-.09,.84),Vector3(.13,.18,.046),GILT)
			lid = _part(prop,cover,mat)
			lid.position = Vector3(0,.65,-.39)
		_:
			prop.queue_free()
			return
	_commit(prop,c,mat)


func _gold(prop: Node3D, mat: Material, y: float) -> MeshInstance3D:
	var gold := Carving.new("donation")
	gold.slab(Vector3(0,y,0),Vector3(.82,.04,.55),RUBY)
	for i in 5:
		var foot := Vector3(.23*cos(i*2.4),y,.15*sin(i*2.4))
		gold.beam(foot,foot+Vector3.UP*(.11+i*.047),.117,GILT,.117,12)
	gold.slab(Vector3(0,y+.17,0),Vector3(.08,.36,.5),RUBY)
	return _part(prop,gold,mat)


func _rail(c: Carving, prop: Node3D, mat: Material, for_tray: bool) -> void:
	for x in [-.81,.81]:
		c.slab(Vector3(x,.84,0),Vector3(.144,1.68,.19),OAK)
		c.beam(Vector3(x,1.68,0),Vector3(x,1.98,0),.123,GILT,.01)
	c.beam(Vector3(-.95,1.54,0),Vector3(.95,1.54,0),.079,BRONZE)
	var hanging := Carving.new("hanging")
	if for_tray:
		hanging.rope(Vector3(-.51,1.21,0),Vector3(0,1.54,0),.02,.016,GILT)
		hanging.rope(Vector3(.51,1.21,0),Vector3(0,1.54,0),.02,.016,GILT)
		hanging.slab(Vector3.UP*.89,Vector3(1.16,.71,.13),TEAL)
		hanging.slab(Vector3(0,.89,.08),Vector3(1.04,.59,.036),"d3a667")
		hanging.beam(Vector3(0,.89,.096),Vector3(0,.89,.101),.187,BASALT,.187,14)
		tray = _part(prop,hanging,mat)
	else:
		for i in 5:
			var x := (i-2)*.31
			hanging.slab(Vector3(x,1.28,.06),Vector3(.076,.64,.05),RIBBONS[i])
			hanging.slab(Vector3(x,1.36,.12),Vector3(.134,.21,.028),"e6bb7f")
			hanging.beam(Vector3(x,.97,0),Vector3(x,.97,.103),.119,GILT,.119,12)
		rack = _part(prop,hanging,mat)


func _basin(c: Carving, prop: Node3D, mat: Material) -> void:
	c.beam(Vector3.ZERO,Vector3.UP*.58,.51,BASALT,.33,12)
	c.beam(Vector3.UP*.58,Vector3.UP*.96,.61,BRONZE,1.03,20)
	c.beam(Vector3.UP*.96,Vector3.UP*.971,.97,TEAL,.97,20)
	c.slab(Vector3(0,.97,.94),Vector3(1.61,.08,.34),OAK)
	for i in 5:
		var coin := Carving.new("coin")
		coin.beam(Vector3.ZERO,Vector3.UP*.059,.129,GILT,.129,12)
		coin.slab(Vector3(0,.068,.102),Vector3(.062,.019,.21),RIBBONS[i])
		var offering := _part(prop,coin,mat)
		offering.position = Vector3((i-2)*.31,1.014,.94)
		tagged.append(offering)


func _bell(c: Carving, prop: Node3D, mat: Material) -> void:
	for x in [-.94,.94]:
		c.beam(Vector3(x,0,0),Vector3(x,2.63,0),.164,OAK,.124)
		c.beam(Vector3(x,0,0),Vector3(x,.38,0),.26,BASALT,.23)
	c.slab(Vector3.UP*2.49,Vector3(2.42,.21,.32),OAK)
	var gong := Carving.new("sounding_bell")
	gong.beam(Vector3.ZERO,Vector3.DOWN*.35,.082,GILT)
	gong.beam(Vector3.DOWN*.31,Vector3.DOWN*.55,.22,GILT,.42,16)
	gong.beam(Vector3.DOWN*.55,Vector3.DOWN*1.19,.42,BRONZE,.54,16)
	gong.beam(Vector3.DOWN*1.19,Vector3.DOWN*1.34,.54,GILT,.68,16)
	gong.beam(Vector3.DOWN*1.34,Vector3.DOWN*1.39,.68,BRONZE,.68,16)
	gong.beam(Vector3.DOWN*1.39,Vector3.DOWN*1.64,.098,BASALT)
	gong.rope(Vector3.DOWN*1.64,Vector3(.16,-2.13,.17),.013,.02,"eee2bf")
	bell = _part(prop,gong,mat)
	bell.position.y = 2.47


func refresh(v: Dictionary, still: bool) -> void:
	var tested := int(v.get("tested",0))
	if rack:
		rack.visible = not v.get("collected",false) and tested==0
	for i in tagged.size():
		var bit := 1<<i
		var coin := tagged[i]
		var aside := bool(int(v.get("set_aside",0)) & bit)
		var afloat := bool(int(v.get("floating",0)) & bit)
		coin.visible = aside or bool(tested & bit) and afloat
		coin.position.z = .94 if aside else -.04
		coin.position.y = 1.014 if aside else .978 if still else .99+.014*sin(i+Time.get_ticks_msec()*.004)
	if tray:
		tray.visible = not v.get("tray",false)
	if cup:
		cup.visible = not v.get("warm",false) and not v.get("exposed",false)
	if stamp:
		stamp.position.y = 1.015 if v.get("exposed",false) else 1.38
	if bell:
		bell.rotation.z = .0 if still or not v.get("rung",false) or v.get("defeated",false) else .21*sin(Time.get_ticks_msec()*.005)
	if lid:
		lid.rotation.x = -1.42 if v.get("defeated",false) or v.get("recovered",false) else 0.
		stash.visible = not v.get("recovered",false)
	if gift:
		gift.visible = v.get("returned",false)
