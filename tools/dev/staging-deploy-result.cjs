const { readFileSync, readdirSync } = require("node:fs");
const { join } = require("node:path");

const resultFile = "staging-deploy-result.json";
const isFullSha = (sha) => typeof sha === "string" && /^[0-9a-f]{40}$/.test(sha);

function createDeployResult(shouldDeploy, deployResult, targetSha) {
  if (!isFullSha(targetSha)) {
    throw new Error("Expected a full lowercase target commit SHA.");
  }
  if (shouldDeploy === "true" && deployResult === "success") {
    return { status: "deployed", target_sha: targetSha };
  }
  if (shouldDeploy === "false" && deployResult === "skipped") {
    return { status: "skipped", target_sha: targetSha };
  }
  throw new Error(`Inconsistent staging deploy result: should_deploy=${shouldDeploy}, deploy job=${deployResult}.`);
}

function evaluateUpstreamRun(run, repositoryId) {
  if (!Number.isSafeInteger(repositoryId) || run?.repository?.id !== repositoryId ||
      run?.head_repository?.id !== repositoryId) {
    throw new Error("Expected a staging release from this repository.");
  }
  for (const value of [run.id, run.run_attempt]) {
    if (!Number.isSafeInteger(value) || value < 1) {
      throw new Error("Expected a valid staging release run ID and attempt.");
    }
  }
  return {
    runId: run.id,
    attempt: run.run_attempt,
    artifactName: run.conclusion === "success" ? `staging-deploy-result-${run.run_attempt}` : null,
  };
}

function readDeployResult(directory) {
  const entries = readdirSync(directory, { withFileTypes: true });
  if (entries.length !== 1 || entries[0].name !== resultFile || !entries[0].isFile()) {
    throw new Error(`Expected exactly one ${resultFile} in the staging deploy artifact.`);
  }
  const result = JSON.parse(readFileSync(join(directory, resultFile), "utf8"));
  if (!isFullSha(result?.target_sha) || !["deployed", "skipped"].includes(result.status)) {
    throw new Error("Expected a deployed or skipped staging result with a full lowercase target commit SHA.");
  }
  return { shouldVerify: result.status === "deployed", targetSha: result.target_sha };
}

async function resolveDispatchedSha(rawRef, getCommitSha) {
  const candidate = rawRef.trim().toLowerCase();
  if (!/^[0-9a-f]{7,40}$/.test(candidate)) {
    throw new Error("commit_sha must be a full SHA or a unique short SHA using 7-40 hexadecimal characters.");
  }
  const sha = await getCommitSha(candidate).catch(() => null);
  if (!isFullSha(sha) || !sha.startsWith(candidate)) {
    throw new Error(`commit_sha '${candidate}' could not be resolved. Use a full SHA or a unique short SHA on this repository.`);
  }
  return sha;
}

module.exports = { createDeployResult, evaluateUpstreamRun, readDeployResult, resolveDispatchedSha, resultFile };
