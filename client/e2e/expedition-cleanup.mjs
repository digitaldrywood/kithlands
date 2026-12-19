import { lstat, readdir, rm, writeFile } from "node:fs/promises";
import { join } from "node:path";

export async function closeProofBrowser(context, dir) {
  await context?.close();
  await rm(join(dir, "profile"), {
    recursive: true,
    force: true,
    maxRetries: 3,
  });
  await markProofCaptures(dir);
}

export async function markProofCaptures(dir) {
  const captures = {};
  for (const name of await readdir(dir)) {
    if (!/^[\w.-]+\.(png|jpe?g|webp)$/i.test(name)) continue;
    const file = await lstat(join(dir, name), { bigint: true });
    if (file.isFile() && file.nlink === 1n)
      captures[name] = [Number(file.size), file.mtimeNs.toString()];
  }
  if (Object.keys(captures).length)
    await writeFile(
      join(dir, ".expedition-captures"),
      JSON.stringify(captures),
      {
        flag: "wx",
      },
    );
}
