extends RefCounted
## Trace two meridians of each Blender lock, following the authored groom.
## Copy their UVs to tapered ribbons so loose fibers follow the same wind.
var _tips := SurfaceTool.new()
var _pts: PackedVector3Array
var _normals: PackedVector3Array
var _tangents: PackedFloat32Array
var _uv: PackedVector2Array
var _color: PackedColorArray


func fit(head: MeshInstance3D, surface: int, hair: ShaderMaterial) -> void:
	var arrays := head.mesh.surface_get_arrays(surface)
	_pts = arrays[Mesh.ARRAY_VERTEX]
	_normals = arrays[Mesh.ARRAY_NORMAL]
	_uv = arrays[Mesh.ARRAY_TEX_UV]
	_tangents = arrays[Mesh.ARRAY_TANGENT]
	_color = arrays[Mesh.ARRAY_COLOR]
	var index: PackedInt32Array = arrays[Mesh.ARRAY_INDEX]
	var next := {}
	# Indexed triangles on the lock body share edges parallel to the growth UV.
	for i in range(0, index.size(), 3):
		for j in 3:
			var a := index[i + j]
			var b := index[i + (j + 1) % 3]
			var line := _uv[a].x
			# Opposite meridians on odd-sided locks sit at 2/5 or 3/7.
			if (
				absf(line) > .002 and absf(line - .5) > .002
				and absf(line - .4) > .002 and absf(line - 3. / 7.) > .002
			):
				continue
			if absf(line - _uv[b].x) > .002 or absf(_uv[a].y - _uv[b].y) < .002:
				continue
			if _uv[b].y < _uv[a].y:
				next[a] = b
			else:
				next[b] = a
	_tips.begin(Mesh.PRIMITIVE_TRIANGLES)
	var count := 0
	for root: int in next:
		if _uv[root].y < .998:
			continue
		var chain := PackedInt32Array([root])
		var j := root
		while next.has(j):
			j = next[j]
			chain.append(j)
		if chain.size() >= 4 and _uv[j].y < .50:
			_lock(chain)
			count += 1
	if not count:
		return
	# Reuse each pair of edge vertices along the ribbon.
	_tips.index()
	var tuft := MeshInstance3D.new()
	tuft.name = "Wisps"
	tuft.mesh = _tips.commit()
	tuft.material_override = hair
	tuft.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	head.add_child(tuft)


func _lock(chain: PackedInt32Array) -> void:
	var phase := float(chain[0] % 17)
	var previous := Vector3.ZERO
	var rim := Vector3.ZERO
	for j in chain.size():
		var i := chain[j]
		var t := float(j) / (chain.size() - 1)
		var along := _pts[chain[mini(j + 1, chain.size() - 1)]] - _pts[chain[maxi(j - 1, 0)]]
		var normal := _normals[i]
		var crosswise := normal.cross(along).normalized()
		var bow := sin(PI * t)
		# Keep flyaways close to the clump. Long free arcs stand out as
		# angular wires along the light edge of a backlit crown.
		var lift := .0035 + .003 * sin(phase + t * 3.)
		var p := _pts[i] + normal * (bow * lift - .002 + .005 * t)
		p += crosswise * sin(phase + t * 5.) * (.0045 * bow + .004 * t)
		p += along.normalized() * .008 * t * t
		var edge := crosswise * (.00013 + .00115 * (1. - t))
		if j:
			var last := chain[j - 1]
			_point(previous - rim, last)
			_point(previous + rim, last)
			_point(p + edge, i)
			_point(previous - rim, last)
			_point(p + edge, i)
			_point(p - edge, i)
		previous = p
		rim = edge


func _point(p: Vector3, i: int) -> void:
	_tips.set_normal(_normals[i])
	# Opposite edges share a UV. Carry the parent frame across both
	# instead of deriving an arbitrary tangent from a zero-width UV.
	var t := 4 * i
	_tips.set_tangent(Plane(_tangents[t], _tangents[t + 1], _tangents[t + 2], _tangents[t + 3]))
	_tips.set_uv(_uv[i])
	_tips.set_color(_color[i])
	_tips.add_vertex(p)
