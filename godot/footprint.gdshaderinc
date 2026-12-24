uniform vec4 footprint_grade = vec4(0.0);

float bend_footprint(mat4 model, vec3 vertex) {
	if (footprint_grade.w <= 0.0) {
		return 0.0;
	}
	vec3 offset = mat3(model) * vertex;
	float center = dot(model[3].xz, footprint_grade.xy) + footprint_grade.z;
	float edge = center + dot(offset.xz, footprint_grade.xy);
	return clamp(edge, 0.0, footprint_grade.w) - clamp(center, 0.0, footprint_grade.w) - offset.y;
}
