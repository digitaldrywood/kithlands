extends "res://job_props.gd"

const TREES := ["side_glass_red","side_glass_gold","side_glass_russet"]
const TRAILS := ["side_newts_dust","side_newts_gully","side_newts_bark"]
const BARK := "7d4627"
const COPPER := "df8047"
var fruits := {}
var prints := {}
var glass := {}
var newts := {}
var rock: MeshInstance3D
var den: MeshInstance3D


func place(site: Dictionary, mat: Material) -> void:
	var prop := _site(site)
	var c := Carving.new(site.id)
	if site.id in TREES:
		glass[site.id] = prop
		var n := TREES.find(site.id)
		for i in 5:
			c.slab(Vector3(0,.08,.118*(i-2)),Vector3(1.14,.12,.105),BARK)
		for x in [-.52,.52]:
			c.slab(Vector3(x,.21,0),Vector3(.08,.26,.66),"ad7040")
		for i in 2:
			var a := Carving.new("fruit")
			var skin: String = ["d84331","efbc3c","c47434"][n]
			a.crag(Vector3(0,-.18,0),Vector3(.176,.32,.174),[skin],10,.77)
			a.beam(Vector3.UP*.14,Vector3(.045,.242,0),.017,BARK)
			a.slab(Vector3(.098,.21,0),Vector3(.153,.026,.077),"839746",0,.29)
			var fruit := _part(prop,a,mat)
			fruit.position = Vector3(-.214+i*.428,.32,.031)
			fruits[2*n+i] = fruit
	else:
		newts[site.id] = prop
		if site.id in TRAILS:
			var index := TRAILS.find(site.id)
			var warm := Carving.new("ember")
			c.crag(Vector3.DOWN*.051,Vector3(.86,.128,.59),["624e45","4c4140"],11,.86)
			for i in index+1:
				for j in 4:
					var at := Vector3((j-1.5)*.235,.091,(i-index*.5)*.29+.063*(1 if j%2 else -1))
					warm.beam(at,at+Vector3.UP*.017,.053,COPPER)
					for k in 3:
						warm.beam(at,at+Vector3(-.094,.018,(k-1)*.054),.017,"fecd7d",.009)
			prints[index] = _part(prop,warm,mat)
		elif site.id == "side_newts_kiln":
			for i in 4:
				c.slab(Vector3(0,.093+i*.18,0),Vector3(1.24,.172,.89),"813f30")
			c.slab(Vector3.UP*.736,Vector3(1.31,.062,.91),"472b2b")
			var brick := Carving.new("warm brick")
			brick.slab(Vector3.UP*.866,Vector3(.53,.18,.31),COPPER)
			rock = _part(prop,brick,mat)
		else:
			for i in 9:
				var p := Vector3.RIGHT.rotated(Vector3.BACK,PI*i/8)*.64
				c.crag(p-Vector3.UP*.09,Vector3(.264,.405,.41),["554543","79615c"],7,.82)
			c.slab(Vector3(0,.28,-.13),Vector3(1.2,.59,.1),"291e29")
			var bed := Carving.new("huddle")
			bed.slab(Vector3(0,.124,.16),Vector3(.66,.2,.34),"d55830")
			for i in 3:
				var snout := Vector3((i-1)*.219,.294,.23)
				bed.beam(snout,snout+Vector3.BACK*.14,.097,"f09643",.063)
				for x in [-.052,.052]:
					var eye := snout+Vector3(x,.074,.064)
					bed.beam(eye,eye+Vector3.BACK*.03,.026,"21131e")
			den = _part(prop,bed,mat)
	_commit(prop,c,mat)


func refresh(v: Dictionary) -> void:
	if glass.is_empty() and newts.is_empty():
		return
	var fruit: Dictionary = v.get("side_glass",{})
	var tracks: Dictionary = v.get("side_newts",{})
	for tree in glass.values():
		tree.visible = not fruit.is_empty()
	for site in newts.values():
		site.visible = not tracks.is_empty()
	for i in fruits:
		fruits[i].visible = not (int(fruit.get("sorted",0)) & (1<<i))
		fruits[i].position.y = .81 if fruit.get("lens",0)==i+1 else .32
	for i in prints:
		prints[i].visible = i <= int(tracks.get("tracks",0))
	if den:
		den.visible = tracks.get("warm",false)
	if rock:
		rock.visible = not (tracks.get("carrying",false) or tracks.get("warm",false))
