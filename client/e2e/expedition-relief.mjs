import assert from "node:assert/strict";
import { mkdtemp, readFile } from "node:fs/promises";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { chromium } from "@playwright/test";
import { closeProofBrowser } from "./expedition-cleanup.mjs";

const shader = await readFile(
  new URL("../../godot/field_hide.gdshader", import.meta.url),
  "utf8",
);
const fn = shader.match(/vec3 relief_normal\([^}]+\}/)?.[0];
assert(fn);
const root = fileURLToPath(new URL("../tmp/", import.meta.url));
const dir = await mkdtemp(join(root, "relief-"));
const context = await chromium.launchPersistentContext(join(dir, "profile"), {
  headless: true,
  ...(process.platform === "darwin"
    ? { channel: "chrome", args: ["--use-angle=metal"] }
    : {}),
});
try {
  const page = await context.newPage();
  const pixels = await page.evaluate((fn) => {
    const gl = document.createElement("canvas").getContext("webgl2");
    const program = gl.createProgram();
    function attach(type, source) {
      const part = gl.createShader(type);
      gl.shaderSource(
        part,
        "#version 300 es\nprecision highp float;\n" + source,
      );
      gl.compileShader(part);
      if (!gl.getShaderParameter(part, gl.COMPILE_STATUS))
        throw Error(gl.getShaderInfoLog(part));
      gl.attachShader(program, part);
    }
    attach(
      gl.VERTEX_SHADER,
      `void main(){
    gl_Position=vec4(gl_VertexID==1?3.:-1.,gl_VertexID==2?3.:-1.,0.,1.);
  }`,
    );
    attach(
      gl.FRAGMENT_SHADER,
      fn +
        `
   out vec4 color;
   void main(){
    int i=int(gl_FragCoord.x);
    vec3 x=vec3(1.,0.,0.), y=x.zxy, z=x.yzx;
    vec3 w=i==0?x:i==1?y:i==2?z:(x+y)*.5;
    mat3 axes=i==4?mat3(.2):i==5?mat3(3.*y,-2.*x,z):mat3(1.);
    vec3 n=i==5?normalize(y-x):normalize(w);
    vec2 a=vec2(1.,.5), b=vec2(0.,.5);
    vec3 result=relief_normal(n,axes,w,a,i==6?a:b,a,1.);
    color=vec4(.5+.5*result,1.);
   }`,
    );
    gl.linkProgram(program);
    if (!gl.getProgramParameter(program, gl.LINK_STATUS))
      throw Error(gl.getProgramInfoLog(program));
    gl.useProgram(program);
    gl.disable(gl.DITHER);
    gl.drawArrays(gl.TRIANGLES, 0, 3);
    const data = new Uint8Array(7 * 4);
    gl.readPixels(0, 0, 7, 1, gl.RGBA, gl.UNSIGNED_BYTE, data);
    if (gl.getError()) throw Error("WebGL readback failed");
    return Array.from(data);
  }, fn);
  const d = Math.SQRT1_2;
  const diagonal = [d - 0.25, d + 0.25, 0];
  const expected = [
    [1, 0.5, 0],
    [-0.5, 1, 0],
    [0.5, 0, 1],
    diagonal,
    diagonal,
    [-d - 0.25, d - 0.25, 0],
    [d, d, 0],
  ];
  expected.forEach((v, i) =>
    v.forEach((value, k) => {
      const encoded = 127.5 * (1 + value / Math.hypot(...v));
      assert(
        Math.abs(pixels[i * 4 + k] - encoded) < 1.5,
        `Normal ${i}, channel ${k} expected ${encoded} got ${pixels[i * 4 + k]}`,
      );
    }),
  );
} finally {
  await closeProofBrowser(context, dir);
}
