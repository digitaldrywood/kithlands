"""Bound handle tables in the staged Godot 4.7.2 single-threaded web export.

The stock Emscripten allocator fills every intervening slot with null.
Cycling regions therefore grows several arrays even after GPU cleanup.
Only reuse explicit deletions within the same table. Never infer that a
null gap is free, or recycle programs, shaders or contexts.
"""
from pathlib import Path
import sys


def recycle(source: str) -> str:
    def replace(old: str, new: str) -> None:
        nonlocal source
        if source.count(old) != 1:
            raise ValueError("unrecognized WebGL export near " + old[:45])
        source = source.replace(old, new)

    allocate = "getNewId:table=>{"
    fresh = "var ret=GL.counter++;for(var i=table.length;i<ret;i++){table[i]=null}return ret}"
    reuse = "if(table.free?.length)return table.free.pop();"
    replace(allocate + fresh, allocate + reuse + fresh)
    for name, obj in (
        ("buffers", "buffer"),
        ("textures", "texture"),
        ("framebuffers", "framebuffer"),
        ("renderbuffers", "renderbuffer"),
        ("syncs", "sync"),
        ("vaos", "vertexArray"),
    ):
        table = "GL." + name
        slot = f"{table}[id]"
        # The stock VAO deletion doesn't skip missing IDs. Check all six
        # tables after the native call, before the original slot is cleared.
        arg = slot if name == "vaos" else obj
        reset = "" if name == "vaos" else obj + ".name=0;"
        method = obj[0].upper() + obj[1:]
        delete = f"GLctx.delete{method}({arg});"
        clear = slot + "=null"
        old = delete + reset + clear
        release = f"if({slot}){{({table}.free??=[]).push(id);{clear}}}"
        replace(old, delete + reset + release)
    return source


def batch_programs(source: str) -> str:
    init = ("program.name=id;program.maxUniformLength=program.maxAttributeLength="
            "program.maxUniformBlockNameLength=0;program.uniformIdCounter=1;")
    replacements = (
        ("var program=GLctx.createProgram();" + init,
         "var program=fieldShaders.program(GLctx);" + init),
        ("GLctx.attachShader(GL.programs[program],GL.shaders[shader])",
         "fieldShaders.attach(GLctx,GL.programs[program],GL.shaders[shader])"),
        ("GLctx.transformFeedbackVaryings(program,",
         "fieldShaders.invalidate(program);GLctx.transformFeedbackVaryings(program,"),
        ("program=GL.programs[program];GLctx.linkProgram(program);",
         "var id=program,original=GL.programs[id];program=fieldShaders.link(GLctx,original);"
         "if(original!==program){" + init + "GL.programs[id]=program;}"),
    )
    if any(x in source for x in (".bindAttribLocation(", ".detachShader(")):
        raise ValueError("unrecognized program state")
    if any(source.count(old) != 1 for old, _ in replacements):
        raise ValueError("unrecognized program bindings")
    for old, new in replacements:
        source = source.replace(old, new)
    return source


def batch_shaders(source: str) -> str:
    schedule = Path(__file__).with_name("expedition_shaders.js").read_text()
    create = "GL.shaders[id]=GLctx.createShader(shaderType);"
    replacements = (
        ("var _emscripten_glCreateShader=", schedule + "var _emscripten_glCreateShader="),
        (create, "GL.shaders[id]=fieldShaders.create(GLctx,shaderType);"),
        ("GLctx.shaderSource(GL.shaders[shader],source)",
         "GL.shaders[shader]=fieldShaders.source(GLctx,GL.shaders[shader],source)"),
        ("GLctx.compileShader(GL.shaders[shader])",
         "fieldShaders.compile(GLctx,GL.shaders[shader])"),
    )
    if "fieldShaders" in source or any(source.count(old) != 1 for old, _ in replacements):
        raise ValueError("unrecognized shader bindings")
    for old, new in replacements:
        source = source.replace(old, new)
    return source + "\n" + Path(__file__).with_name("expedition_shader_cache.js").read_text()


if __name__ == "__main__":
    dest = Path(sys.argv[1])
    try:
        result = recycle(dest.read_text())
    except ValueError as error:
        print(f"Using stock Godot allocator ({error})", file=sys.stderr)
    else:
        try:
            result = batch_programs(batch_shaders(result))
        except ValueError as error:
            print(f"Using stock shader compilation ({error})", file=sys.stderr)
        else:
            print("Enabled WebGL shader batches")
        dest.write_text(result)
        print("Enabled per-table WebGL handle reuse")
