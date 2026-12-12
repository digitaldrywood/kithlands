shader_type sky;

// A tall window, a cooler high strip and a warm floor bounce. Only the
// reflection cubemap uses this room, the visible backdrop stays transparent.
void sky() {
	vec3 d = EYEDIR;
	vec3 room = mix(vec3(.095, .062, .041), vec3(.12, .18, .26), smoothstep(-.32, .65, d.y));
	float pane = dot(d,normalize(vec3(-.75,.55,1.)));
	float strip = dot(d,normalize(vec3(.95,.34,-.62)));
	float silk = dot(d,normalize(vec3(.38,.9,.55)));
	room += vec3(2.0,1.84,1.63) * smoothstep(.91,.98,pane) * (1. - smoothstep(.38,.48,abs(d.x+.55)));
	room += vec3(1.1,1.48,1.95) * smoothstep(.95,.989,strip);
	room += vec3(.48,.52,.61) * smoothstep(.76,.99,silk);
	COLOR = room;
}
