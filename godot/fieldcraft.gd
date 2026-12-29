extends "res://job_props.gd"

const FRAME := "utility_seam_frame"
const LAMP := "utility_print_lamp"
const FORK := "utility_print_heath"
const GRATE := "utility_print_grate"
const STONE := ["5d6273","494f5c","737e83","8b8c92"]
const BRASS := "dfad57"
const CHALK := "ece5ce"
const OAK := "865732"
const STEEL := "414554"
const BLUE := "75ccdb"
const GLASS := "3597bb"
const STRAP := "713820"

var sites := {}
var rings := {}
var trails := {}
var lamp_glass: MeshInstance3D


func place(site: Dictionary, mat: Material) -> void:
	var id: String = site.id
	if not (id.begins_with("utility_print_") or id.begins_with("utility_seam_")):
		return
	var prop := _site(site)
	sites[id] = prop
	var c := Carving.new(id)
	if id == FRAME:
		_frame(c)
	elif id.begins_with("utility_seam_"):
		_outcrop(c,prop,mat,id)
	else:
		_watch(c,prop,mat,id)
	_commit(prop,c,mat)
	prop.visible = false


func _frame(c: Carving) -> void:
	for i in 5:
		c.slab(Vector3(0,.049,i*.35-.58),Vector3(1.84,.09,.19),OAK)
	for side in [-1.,1.]:
		var post := Vector3(side*.8,0,-.43)
		c.beam(post,post+Vector3.UP*1.87,.126,OAK,.122,8)
		c.beam(post+Vector3.UP*1.2,Vector3(.38*side,1.81,-.43),.09,OAK)
		c.beam(Vector3(.59*side,.11,-.8),Vector3(.59*side,.11,.96),.057,STEEL)
	c.slab(Vector3(0,1.89,-.43),Vector3(2.27,.2,.28),OAK,0.,.035)
	for i in 7:
		c.crag(Vector3(i*.296-.89,0,-.68),Vector3(.45,1.25-i*.08,.51),STONE)
	c.slab(Vector3(-.28,.18,.32),Vector3(.95,.11,.28),BRASS,.42)
	c.beam(Vector3(.18,.16,.65),Vector3(.18,.71,.65),.12,STEEL)
	c.beam(Vector3(-.14,.62,.65),Vector3(.47,.62,.65),.036,BRASS)


func _outcrop(c: Carving, prop: MeshInstance3D, mat: Material, id: String) -> void:
	c.crag(Vector3.ZERO,Vector3(.71,1.13,.44),STONE,9)
	c.crag(Vector3(.51,0,.06),Vector3(.39,.57,.39),STONE)
	c.crag(Vector3(-.37,0,.32),Vector3(.32,.32,.28),STONE)
	c.slab(Vector3(.07,.64,.43),Vector3(.72,.74,.12),"606574")
	var cut := Vector3(-.07,.99,.501)
	for i in 6:
		var lower := cut+Vector3(.108 if i%2 else -.065,-.117,.001)
		c.beam(cut,lower,.027,"332539",.021,5)
		cut = lower
	if id.ends_with("orchard") or id.ends_with("watch") or id.ends_with("vault"):
		c.slab(Vector3(.19,.67,.52),Vector3(.052,.24,.022),BRASS)
		c.slab(Vector3(.29,.55,.52),Vector3(.24,.052,.022),BRASS)
	else:
		c.beam(Vector3(.09,.65,.46),Vector3(.09,.65,.61),.078,BRASS,.061)
		var chalk := Carving.new("test cup")
		chalk.arch(Vector3(.09,.65,.52),.257,.037,.022,[CHALK],18,TAU)
		rings[id] = _part(prop,chalk,mat)


func _watch(c: Carving, prop: MeshInstance3D, mat: Material, id: String) -> void:
	match id:
		"utility_print_stairs":
			for side in [-1.,1.]:
				c.slab(Vector3(.65*side,.55,0),Vector3(.09,1.1,.48),OAK)
				c.slab(Vector3(.65*side,1.09,0),Vector3(.12,.06,.5),BRASS)
			for height in [.18,.71]:
				c.slab(Vector3(0,height,0),Vector3(1.32,.07,.54),OAK)
				for x in [-.42,-.15,.15,.42]:
					var sole := Vector3(x,height+.065,.032)
					c.slab(sole,Vector3(.183,.061,.36),STEEL)
					c.slab(sole+Vector3.UP*.076,Vector3(.18,.11,.35),STRAP)
					c.beam(sole+Vector3(0,.1,-.05),sole+Vector3(0,.34,-.05),.107,STRAP,.123)
					c.beam(sole+Vector3(0,.31,-.05),sole+Vector3(0,.34,-.05),.125,BRASS)
		"utility_print_brush":
			c.slab(Vector3(0,.1,0),Vector3(1.12,.2,.62),STONE[1])
			c.slab(Vector3(0,.23,0),Vector3(1.03,.08,.55),OAK)
			for i in 12:
				c.slab(Vector3(-.44+.08*i,.33,0),Vector3(.058,.14,.44),"bd8c54")
			for x in [-.49,.49]:
				c.beam(Vector3(x,.2,-.23),Vector3(x,1.09,-.23),.042,STEEL)
			c.beam(Vector3(-.49,1.09,-.23),Vector3(.49,1.09,-.23),.055,BRASS)
			c.crag(Vector3(.19,.41,.14),Vector3(.085,.06,.075),[CHALK,BLUE])
		"utility_print_fork":
			c.crag(Vector3.ZERO,Vector3(.32,.44,.33),STONE)
			c.beam(Vector3.ZERO,Vector3.UP*1.92,.115,OAK,.088)
			c.beam(Vector3.UP*1.84,Vector3.UP*1.99,.128,BRASS,.01)
			c.slab(Vector3(0,1.49,0),Vector3(1.78,.16,.14),OAK)
			for side in [-1.,1.]:
				var hook := Vector3(.66*side,1.47,0)
				c.rope(hook,hook+Vector3(0,-.54,.1),.03,.023,STRAP)
				c.arch(hook+Vector3(0,-.66,.1),.122,.046,.045,[BRASS],14,TAU)
			c.slab(Vector3(0,1.48,.11),Vector3(.29,.29,.06),GLASS)
		LAMP:
			c.beam(Vector3.ZERO,Vector3.UP*1.91,.095,OAK,.078)
			c.beam(Vector3(-.16,1.76,0),Vector3(.62,1.76,0),.068,OAK)
			c.arch(Vector3(.41,1.66,0),.086,.022,.037,[BRASS],10,TAU)
			var glass := Carving.new("watch glass")
			glass.beam(Vector3(.41,1.08,0),Vector3(.41,1.47,0),.148,GLASS,.148,6)
			lamp_glass = _part(prop,glass,mat)
			for y in [1.04,1.47]:
				c.beam(Vector3(.41,y,0),Vector3(.41,y+.08,0),.187,BRASS,.147,6)
			c.slab(Vector3(.16,.64,0),Vector3(.59,.065,.46),OAK)
			c.beam(Vector3(.23,.67,.07),Vector3(.23,.79,.07),.11,STRAP,.16)
		FORK:
			c.crag(Vector3.ZERO,Vector3(.36,1.17,.34),STONE)
			c.slab(Vector3(0,1.17,0),Vector3(1.19,.18,.12),STRAP)
			c.rope(Vector3(-.57,1.18,0),Vector3(-.68,.62,.27),.11,.058,STRAP)
		GRATE:
			for i in 9:
				c.beam(Vector3(.152*i-.61,.14,-.53),Vector3(.152*i-.61,.14,.53),.045,STEEL)
			for side in [-1.,1.]:
				c.slab(Vector3(0,.117,.57*side),Vector3(1.48,.183,.19),STONE[1])
			c.arch(Vector3(.28,.21,.03),.114,.039,.051,[BRASS],12)
		_:
			c.crag(Vector3(-.46,0,-.2),Vector3(.28,.39,.25),STONE)
			c.beam(Vector3(-.46,.32,-.2),Vector3(-.46,.82,-.2),.041,OAK)
			c.slab(Vector3(-.37,.72,-.2),Vector3(.24,.15,.042),GLASS)
			var path := Carving.new(id)
			for i in 4:
				var foot := Vector3(-.133 if i%2 else .133,.07,.61-i*.41)
				path.slab(foot,Vector3(.154,.034,.193),BLUE)
				path.slab(foot+Vector3.BACK*.167,Vector3(.136,.034,.084),CHALK)
			trails[id] = _part(prop,path,mat)


func sync(values: Dictionary) -> void:
	for id in sites:
		sites[id].visible = id in values
		var state := int(values.get(id,0))
		if id in rings:
			rings[id].visible = state > 0
		if id in trails:
			trails[id].rotation.y = -(state-10)*PI/4. if state >= 10 else PI
	if lamp_glass:
		lamp_glass.visible = int(values.get(LAMP,0)) > 0
