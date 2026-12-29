extends "res://job_props.gd"

const BARK := "6d442e"
const RUSH := "e0b95b"
const LEAF := "64834a"
const MUD := "4e3327"
const BONE := "eedbb3"
const BLUE := "63e2fc"
const POTS := ["side_grazer_mud","side_grazer_willow","side_grazer_ash"]
const BEDS := ["side_winter_nest","side_winter_willow","side_winter_shingle"]
var props := {}
var school: Node3D
var shallows: MeshInstance3D
var surface: ShaderMaterial
var pools := {}
var boom_mesh: ArrayMesh
var boom_material: Material
var logs: Array[MeshInstance3D] = []
var nursery: MeshInstance3D
var spring: MeshInstance3D
var elders := {}
var flags := {}
var maps := {}
var shell: MeshInstance3D


func _walker() -> Carving:
	var c := Carving.new("Moss")
	c.beam(Vector3.UP*.165,Vector3.UP*1.239,.327,BARK,.211,10)
	c.crag(Vector3.UP*.998,Vector3(.345,.522,.321),[BARK,"8e6246"],9,.793)
	for i in 3:
		var x := (i-1)*.283
		c.beam(Vector3(x*.472,.404,.086),Vector3(x,.079,.357 if i!=1 else .198),.126,BARK,.042)
	for s in [-1.,1.]:
		c.beam(Vector3(.058*s,1.296,.314),Vector3(.204*s,1.312,.265),.026,"181413")
		c.beam(Vector3(.183*s,.966,0),Vector3(.456*s,.574,.244),.113,BARK,.063)
		c.beam(Vector3(.456*s,.574,.244),Vector3(.219*s,.437,.329),.062,BARK,.024)
		c.beam(Vector3(.12*s,1.377,0),Vector3(.413*s,1.959,-.063),.142,BARK,.036)
		c.crag(Vector3(.42*s,1.699,-.065),Vector3(.341,.417,.327),[LEAF,"8f9848",RUSH])
	for i in 5:
		c.beam(Vector3(0,1.487+i*.045,.079),Vector3(0,1.538+i*.045,.079),.167+i*.028,BONE,.194+i*.028,9)
	for i in 2:
		c.beam(Vector3(.163*i-.082,1.703,.087),Vector3(.163*i-.082,1.831,.137),.079,BLUE,.062)
		c.beam(Vector3(.163*i-.082,1.796,.171),Vector3(.163*i-.082,1.788,.303),.047,RUSH,.004)
	return c


func _shoal(id: String,p: Node3D,c: Carving,mat: Material) -> void:
	if id.ends_with("sluice"):
		for x in [-.79,.79]:
			c.beam(Vector3.RIGHT*x,Vector3(x,1.57,0),.097,BARK)
		for j in 5:
			c.slab(Vector3.UP*(.23+.213*j),Vector3(1.52,.196,.123),BARK if j%2 else MUD)
		c.beam(Vector3(-1,1.36,0),Vector3(1,1.36,0),.105,RUSH)
		var fry := Carving.new("Mudfish")
		fry.beam(Vector3(0,0,.43),Vector3(0,0,.11),.047,"489799",.153,9)
		fry.beam(Vector3(0,0,.11),Vector3(0,0,-.36),.153,"315563",.048,9)
		for sign_x in [-1.,1.]:
			fry.beam(Vector3(0,0,-.34),Vector3(.146*sign_x,0,-.56),.044,RUSH,.021)
			fry.beam(Vector3(.08*sign_x,0,.143),Vector3(.24*sign_x,0,-.096),.048,RUSH,.016)
			fry.beam(Vector3(.088*sign_x,.08,.2),Vector3(.102*sign_x,.11,.2),.024,BONE)
		fry.beam(Vector3(0,.125,.105),Vector3(0,.116,-.204),.045,BLUE,.017)
		school = Node3D.new()
		var mesh := fry.finish()
		for i in 7:
			var member := MeshInstance3D.new()
			member.mesh = mesh
			member.material_override = mat
			member.visibility_range_end = 36.
			school.add_child(member)
		add_child(school)
		school.visible = false
		var log_shape := Carving.new("Floating timber")
		log_shape.slab(Vector3.UP*.086,Vector3(1,.18,1),BARK)
		for x in [-.414,.414]:
			log_shape.slab(Vector3(x,.182,0),Vector3(.047,.041,1),RUSH)
		boom_mesh = log_shape.finish()
		boom_material = mat
		return
	if id.ends_with("weir"):
		var rushes := Carving.new("Reed nursery")
		var stream := Carving.new("Spring channel")
		for j in 22:
			var root := Vector3.RIGHT.rotated(Vector3.UP,.2856*j)*(.72+.27*(j%3))
			var stalk := root+Vector3(.126,.54+.171*(j%4),0)
			rushes.beam(root,stalk,.036,LEAF,.019)
			rushes.beam(stalk,stalk+Vector3(.036,.192,0),.063,RUSH,.035)
			var start := Vector3(-.69+.166*(j%9),.111,-1.18+.111*j)
			stream.beam(start,start+Vector3(0,0,-.41),.05,BLUE,.019)
		nursery = _part(p,rushes,mat)
		spring = _part(p,stream,mat)
	var bank := LEAF if id.ends_with("willow") else "808681"
	for j in 15:
		var pos := Vector3.RIGHT.rotated(Vector3.UP,.416*j)
		var edge := pos*1.73
		c.crag(edge,Vector3(.342,.253,.363),[bank,MUD,BARK])
		if j%3==0:
			for k in [-1.,0.,1.]:
				c.beam(edge,edge+Vector3(k*.219,.55+j*.026,.137),.061,LEAF,.01)
	var marker := Carving.new("Spawning bed")
	for i in 28:
		var pos := Vector3.RIGHT.rotated(Vector3.UP,TAU*i/28.)
		marker.beam(pos*1.32+Vector3.UP*.157,pos.rotated(Vector3.UP,.187)*1.32+Vector3.UP*.157,.039,BLUE)
	pools[id] = _part(p,marker,mat)


func _flood() -> void:
	var north: Vector3 = props.side_shoal_mouth.position
	var west: Vector3 = props.side_shoal_willow.position
	var east: Vector3 = props.side_shoal_shingle.position
	var plane := PlaneMesh.new()
	plane.size = Vector2(east.x-west.x+10.,west.z-north.z+7.)
	shallows = MeshInstance3D.new()
	shallows.mesh = plane
	shallows.position = (north+(west+east)*.5)*.5+Vector3.UP*.081
	shallows.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	shallows.visibility_range_end = 51.
	surface = ShaderMaterial.new()
	surface.shader = Shader.new()
	surface.shader.code = """
shader_type spatial;
render_mode blend_mix, depth_draw_never;
uniform bool calm;
void fragment() {
	vec2 p = UV*2.0-1.0;
	float t = calm ? 0.0 : TIME;
	float bank = max(abs(p.x), abs(p.y)) + .016*sin(p.x*24.0+p.y*22.0) + .009*sin(p.y*57.0-p.x*27.0);
	float ripple = sin(p.y*86.0+t*1.6+sin(p.x*18.0+t*.8))*.5+.5;
	float lace = smoothstep(.92,1.0,ripple)*smoothstep(.27,.97,sin(p.x*39.0+p.y*34.0+t));
	float lip = smoothstep(.87,.99,bank);
	ALBEDO = mix(vec3(.046,.27,.32),vec3(.29,.64,.61),lip)+lace*.22;
	ROUGHNESS = .28;
	NORMAL = normalize(NORMAL + vec3(.017*sin(18.0*p.x+t),0.0,ripple*.052));
	ALPHA = (1.0-smoothstep(.84,1.0,bank))*(.68+lace*.17);
}
"""
	shallows.material_override = surface
	add_child(shallows)


func _wade(s: Dictionary,still: bool) -> void:
	if not school:
		return
	if not shallows and props.has("side_shoal_mouth") and props.has("side_shoal_willow") and props.has("side_shoal_shingle"):
		_flood()
	if shallows:
		shallows.visible = not s.is_empty()
		if surface.get_shader_parameter("calm") != still:
			surface.set_shader_parameter("calm",still)
	var active: bool = s.get("active",false)
	var habitat := int(s.get("habitat",0))
	if nursery:
		nursery.visible = habitat==2
		spring.visible = habitat==1
		spring.position.z = .0 if still else .14*sin(Time.get_ticks_msec()*.003)
	school.visible = active or habitat!=0
	for id in pools:
		pools[id].visible = active and id==s.get("target","")
	var barriers: Array = s.get("booms",[]) if active else []
	while logs.size()<barriers.size():
		var log_prop := MeshInstance3D.new()
		log_prop.mesh = boom_mesh
		log_prop.material_override = boom_material
		add_child(log_prop)
		logs.append(log_prop)
	for i in logs.size():
		var node := logs[i]
		node.visible = i<barriers.size()
		if node.visible:
			var r: Dictionary = barriers[i]
			node.position = Vector3(r.x,0,r.z)
			if ground:
				node.position.y = ground.height(node.position)
			node.scale = Vector3(r.w,1,r.d)
	if not school.visible:
		return
	var center: Vector3 = Vector3(s.x,0,s.z) if active else props.side_shoal_weir.position
	center.y = 0.
	var change := center-school.position
	if change.length_squared()>.0001 and change.length_squared()<16.:
		school.rotation.y = atan2(change.x,change.z)
	school.position = center
	var height: float = ground.height(center) if ground else 0.
	var adult: bool = s.get("school",0)==3 or habitat==1
	var time := 0. if still else Time.get_ticks_msec()*.005
	for i in 7:
		var fish := school.get_child(i) as MeshInstance3D
		fish.visible = not adult or i==0
		var angle := i*2.4
		var radius := .29*sqrt(float(i))
		fish.position = Vector3(cos(angle)*radius,height+.21+.04*sin(time+angle),sin(angle)*radius)
		fish.scale = Vector3.ONE*(1.55 if adult else .62)
		fish.rotation.y = .19*sin(time*1.44+angle)


func place(site: Dictionary,mat: Material) -> void:
	var id: String = site.id
	var p := _site(site)
	props[id] = p
	var c := Carving.new(id)
	if id.begins_with("side_shoal_"):
		_shoal(id,p,c,mat)
	elif id in BEDS:
		var i := BEDS.find(id)
		c.beam(Vector3.UP*.043,Vector3.UP*.132,.678,LEAF,.589,12)
		elders[i] = _part(p,_walker(),mat)
		if i:
			c.beam(Vector3.RIGHT*.773,Vector3(.773,.993,0),.065,BARK)
			c.slab(Vector3(.773,.867,0),Vector3(.661,.459,.076),BARK)
			var chart := Carving.new("Wintering map")
			chart.slab(Vector3(.773,.867,.053),Vector3(.582,.371,.03),BONE)
			for j in 6:
				chart.slab(Vector3(.548+j*.091,.867+sin(j*1.25)*.091,.07),Vector3(.041,.059,.014),MUD)
			maps[i] = _part(p,chart,mat)
	elif id in POTS:
		var i := POTS.find(id)
		if not i:
			c.beam(Vector3.UP*.012,Vector3.UP*.058,1.427,MUD,1.46,16)
			for j in 8:
				var n := Vector3.RIGHT.rotated(Vector3.UP,.745*j)*1.237
				c.beam(n,n+Vector3.UP*.102,.116,BARK,.138)
		else:
			for j in 14:
				var n := Vector3.RIGHT.rotated(Vector3.UP,TAU*j/14.)
				var b := Vector3.RIGHT.rotated(Vector3.UP,TAU*(j+1)/14.)
				c.beam(n*.679,n*.819+Vector3.UP*.516,.052,BARK)
				for k in 3:
					var r := .687+k*.046
					var y := Vector3.UP*(.081+k*.139)
					c.beam(n*r+y,b*r+y,.033,RUSH)
		c.beam(Vector3.FORWARD*.91,Vector3(0,1.544,-.91),.043,BARK)
		var flag := Carving.new("Bait")
		flag.quad(Vector3.ZERO,Vector3(.658,-.08,.08),Vector3(.59,-.407,.041),Vector3.DOWN*.332,BLUE)
		flags[i] = _part(p,flag,mat)
		flags[i].position = Vector3(0,1.541,-.91)
	elif id.ends_with("hull") or id.ends_with("prow"):
		c.beam(Vector3.UP*.181,Vector3.UP*.409,.441,BARK,.603)
		var hull := Carving.new("Hull")
		preload("res://iron_grazer.gd").carapace(hull)
		var cover := _part(p,hull,mat)
		cover.position.y = .688
		if id.ends_with("prow"):
			shell = cover
	elif id.ends_with("cord"):
		for x in [-.497,.497]:
			c.beam(Vector3.RIGHT*x,Vector3(x,.897,0),.079,BARK)
			c.beam(Vector3(x,.897,0),Vector3.UP*.599,.041,RUSH)
	else:
		c.slab(Vector3.UP*.082,Vector3(1.216,.168,.949),BARK)
		for j in 3:
			var h := .192 if j==1 and id.ends_with("scar") else .349
			var x := .228*(j-1)
			c.beam(Vector3(x,.167,-.24),Vector3(x,.167,h),.098,MUD,.061)
			for s in [-1.,1.]:
				c.beam(Vector3(x,.167,h-.082),Vector3(x+s*.086,.186,h+.061),.039,LEAF if h<.3 else RUSH,.011)
		if id.ends_with("stump"):
			c.beam(Vector3(.462,.152,.141),Vector3(.462,.189,.141),.081,MUD)
	_commit(p,c,mat)


func refresh(v: Dictionary,still: bool) -> void:
	for id: String in props:
		props[id].visible = v.has(id.rsplit("_",true,1)[0])
	_wade(v.get("side_shoal",{}),still)
	var a: Dictionary = v.get("side_winter",{})
	var h: Dictionary = v.get("side_grazer",{})
	var wave := 0. if still else sin(Time.get_ticks_msec()*.0034)
	for k in elders:
		elders[k].visible = k==0 if not a.get("returned",false) else k==a.get("nest",0)
		elders[k].rotation.z = .026*wave
		if k:
			maps[k].visible = a.get("returned",false) and k==a.get("nest",0)
	for k in flags:
		flags[k].visible = h.get("active",false) and h.get("open",0.)<=0. and k==h.get("last",0)
		flags[k].rotation.y = .3*wave
	if shell:
		shell.visible = h.get("trophy",false)
	if props.has("side_grazer_hull"):
		props.side_grazer_hull.visible = h.get("defeated",false) and not h.get("trophy",false)
