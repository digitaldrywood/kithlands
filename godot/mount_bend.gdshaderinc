instance uniform vec3 leg_bend = vec3(0.);

void bend_leg(inout vec3 point, inout vec3 normal, float weight) {
	if (leg_bend.z != 0.) {
		float angle = leg_bend.z * weight;
		float c = cos(angle);
		float s = sin(angle);
		mat2 turn = mat2(vec2(c, s), vec2(-s, c));
		point.yz = leg_bend.xy + turn * (point.yz - leg_bend.xy);
		normal.yz = turn * normal.yz;
	}
}
