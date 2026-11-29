const assert = require("node:assert/strict");
const { mkdtempSync, mkdirSync, rmSync, writeFileSync } = require("node:fs");
const { tmpdir } = require("node:os");
const { join } = require("node:path");
const { test } = require("node:test");
const { createDeployResult, evaluateUpstreamRun, readDeployResult, resolveDispatchedSha, resultFile } =
  require("./staging-deploy-result.cjs");

const targetSha = "0123456789abcdef".repeat(2) + "01234567";
const repository = { id: 123 };
const upstream = {
  id: 456,
  run_attempt: 2,
  conclusion: "success",
  head_sha: "f".repeat(40),
  repository,
  head_repository: repository,
};

function artifactDirectory(t) {
  const directory = mkdtempSync(join(tmpdir(), "staging-deploy-result-"));
  t.after(() => rmSync(directory, { recursive: true, force: true }));
  return directory;
}

for (const [shouldDeploy, deployJob, status, shouldVerify] of [
  ["false", "skipped", "skipped", false],
  ["true", "success", "deployed", true],
]) {
  test(`a successful release with a ${status} result gates smoke on the deployment target`, (t) => {
    const { runId, attempt, artifactName } = evaluateUpstreamRun(upstream, repository.id);
    assert.deepEqual({ runId, attempt, artifactName }, { runId: 456, attempt: 2, artifactName: "staging-deploy-result-2" });
    assert.notEqual(targetSha, upstream.head_sha);
    const result = createDeployResult(shouldDeploy, deployJob, targetSha);
    assert.deepEqual(result, { status, target_sha: targetSha });
    const directory = artifactDirectory(t);
    writeFileSync(join(directory, resultFile), JSON.stringify(result));
    assert.deepEqual(readDeployResult(directory), { shouldVerify, targetSha });
  });
}

for (const conclusion of ["failure", "cancelled", "timed_out"]) {
  test(`a ${conclusion} release does not request an artifact`, () => {
    assert.equal(evaluateUpstreamRun({ ...upstream, conclusion }, repository.id).artifactName, null);
  });
}

test("only the artifact from the same run and attempt can be selected", (t) => {
  const directory = artifactDirectory(t);
  const previous = join(directory, "456", "staging-deploy-result-1");
  mkdirSync(previous, { recursive: true });
  writeFileSync(join(previous, resultFile), JSON.stringify(createDeployResult("true", "success", targetSha)));
  const { runId, artifactName } = evaluateUpstreamRun(upstream, repository.id);
  assert.throws(() => readDeployResult(join(directory, String(runId), artifactName)), { code: "ENOENT" });
});

test("invalid upstream identity is rejected", () => {
  assert.throws(() => evaluateUpstreamRun({ ...upstream, repository: { id: 234 } }, repository.id), /this repository/);
  assert.throws(() => evaluateUpstreamRun({ ...upstream, head_repository: { id: 234 } }, repository.id), /this repository/);
  assert.throws(() => evaluateUpstreamRun({ ...upstream, id: 0 }, repository.id), /run ID and attempt/);
  assert.throws(() => evaluateUpstreamRun({ ...upstream, run_attempt: undefined }, repository.id), /run ID and attempt/);
});

test("the publisher rejects contradictory and incomplete deployment states", () => {
  for (const [shouldDeploy, deployJob] of [
    ["true", "skipped"], ["false", "success"], ["true", "failure"], ["true", "cancelled"], ["", "skipped"],
  ]) {
    assert.throws(() => createDeployResult(shouldDeploy, deployJob, targetSha), /Inconsistent staging deploy result/);
  }
  assert.throws(() => createDeployResult("true", "success", targetSha.slice(0, 7)), /full lowercase target commit SHA/);
});

test("missing, malformed, or ambiguous artifact contents fail closed", (t) => {
  const directory = artifactDirectory(t);
  assert.throws(() => readDeployResult(directory), /Expected exactly one/);
  const path = join(directory, resultFile);
  writeFileSync(path, "{");
  assert.throws(() => readDeployResult(directory), SyntaxError);
  for (const result of [
    null,
    { status: "unknown", target_sha: targetSha },
    { status: "deployed" },
    { status: "deployed", target_sha: targetSha.toUpperCase() },
    { status: "deployed", target_sha: targetSha.slice(0, 7) },
    { status: "deployed", target_sha: targetSha + "\n" },
  ]) {
    writeFileSync(path, JSON.stringify(result));
    assert.throws(() => readDeployResult(directory), /Expected a deployed or skipped staging result/);
  }
  writeFileSync(path, JSON.stringify(createDeployResult("true", "success", targetSha)));
  writeFileSync(join(directory, "extra.json"), "{}");
  assert.throws(() => readDeployResult(directory), /Expected exactly one/);
});

test("manual verification resolves full and short commit SHAs to the same full SHA", async () => {
  for (const ref of [targetSha, targetSha.slice(0, 7), ` ${targetSha.slice(0, 9).toUpperCase()} `]) {
    assert.equal(await resolveDispatchedSha(ref, async (candidate) => {
      assert.equal(candidate, ref.trim().toLowerCase());
      return targetSha;
    }), targetSha);
  }
});

test("manual verification rejects invalid or unresolved input", async () => {
  const noLookup = async () => assert.fail("invalid input should be rejected before lookup");
  await assert.rejects(resolveDispatchedSha("main", noLookup), /must be a full SHA or a unique short SHA/);
  await assert.rejects(resolveDispatchedSha(targetSha.slice(0, 6), noLookup), /must be a full SHA or a unique short SHA/);
  await assert.rejects(resolveDispatchedSha(targetSha.slice(0, 7), async () => {
    throw new Error("ambiguous or missing commit");
  }), /could not be resolved/);
  await assert.rejects(resolveDispatchedSha(targetSha.slice(0, 7), async () => upstream.head_sha), /could not be resolved/);
});
