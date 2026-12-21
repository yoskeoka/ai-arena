import { readFileSync } from "node:fs";
import { expect, it } from "vitest";
import { loadReplay } from "./api/public-api";

const read = (name: string) => readFileSync(`${process.env.FIXTURE_DIR}/${name}.json`, "utf8");
const base = "https://viewer.example";
const id = "reversi-standard";
const path = `${base}/api/v1-alpha/public/matches/${id}`;

function load(state = read("state"), replay = read("replay")) {
  const responses = new Map([
    [path, read("detail")],
    [path + "/state", state],
    [path + "/replay", replay],
  ]);
  return loadReplay(base, id, "standard", async (url, options) => {
    const body = responses.get(String(url));
    if (!body || options?.credentials !== "omit") throw new Error("unexpected request");
    return new Response(body);
  });
}

it("reconstructs the completed match", async () => {
  const { match, model } = await load();
  expect(match.match_id).toBe(id);
  expect(model.final).toBe(model.frames.at(-1));
  expect(model.final.turn).toBe(JSON.parse(read("state")).turn);
});

it("rejects unsupported versions", async () => {
  const replay = JSON.parse(read("replay"));
  replay.version = "unsupported";
  await expect(load(undefined, JSON.stringify(replay))).rejects.toThrow("unavailable");
});

it("rejects conflicting final scores", async () => {
  const state = JSON.parse(read("state"));
  state.public_state.scores.black++;
  await expect(load(JSON.stringify(state))).rejects.toThrow("conflicts with final exported state");
});
