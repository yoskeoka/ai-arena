const assert = require("node:assert/strict");
const { execFileSync } = require("node:child_process");
const { mkdtempSync, mkdirSync, readFileSync, rmSync, writeFileSync } = require("node:fs");
const { createServer, request } = require("node:http");
const { createServer: createTLSServer } = require("node:https");
const { createRequire } = require("node:module");
const { once } = require("node:events");
const { tmpdir } = require("node:os");
const { join } = require("node:path");
const { test } = require("node:test");
const { createDeployResult, evaluateUpstreamRun, readDeployResult, resolveDispatchedSha, resultFile } =
  require("./staging-deploy-result.cjs");

const { stagingVerificationOrigins, verifyStagingBackend, startStagingBrowserProxy } = require("./staging-verification.cjs");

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

test("manual staging URLs are limited to the inventory origins", () => {
  const { frontend, backend } = stagingVerificationOrigins();
  assert.deepEqual(stagingVerificationOrigins(frontend + "/", backend), { frontend, backend });
  assert.deepEqual(stagingVerificationOrigins("", ""), { frontend, backend });
  assert.throws(() => stagingVerificationOrigins(backend, frontend), /Expected the staging origin/);
  for (const invalid of ["http://staging.ai-arena.pages.dev", frontend + ":8443", frontend + "/login", frontend + "?query=1", "https://external.invalid"]) {
    assert.throws(() => stagingVerificationOrigins(invalid, backend), /Expected the staging origin/);
  }
});

test("staging verification uses the default-branch workflow revision and the deployed SHA separately", () => {
  const workflow = readFileSync(join(__dirname, "../../.github/workflows/online-release-staging-verify.yml"), "utf8");
  const [prepare, verify] = workflow.split(/^  verify-staging:/m);
  assert.match(prepare, /  prepare:\n    if: github.event_name != 'workflow_dispatch' \|\| github.ref == format\('refs\/heads\/\{0\}', github.event.repository.default_branch\)/);
  for (const job of [prepare, verify]) {
    assert.match(job, /ref: \$\{\{ github.workflow_sha \}\}\n\s+persist-credentials: false/);
  }
  assert.match(verify, /OPERATOR_UI_EXPECT_VERSION_SHA: \$\{\{ needs.prepare.outputs.target_sha \}\}/);
  assert.match(verify, /package-manager-cache: false/);
  assert.doesNotMatch(verify, /ref:.*target_sha|^\s+cache:\s+/m);
});

test("the backend must return the deployment SHA before other endpoints are checked", async () => {
  const { backend } = stagingVerificationOrigins();
  const responses = {
    "/version": { version_sha: targetSha },
    "/healthz": { api: "OK", worker: "OK" },
    "/auth/session": { auth_mode: "enabled", authenticated: false },
  };
  const seen = [];
  const fetchFixture = async (url, options) => {
    assert.equal(url.origin, backend);
    assert.equal(options.redirect, "error");
    seen.push(url.pathname);
    return Response.json(responses[url.pathname]);
  };
  assert.deepEqual(await verifyStagingBackend(backend, targetSha, fetchFixture), {
    health: responses["/healthz"], session: responses["/auth/session"],
  });
  assert.deepEqual(seen, ["/version", "/healthz", "/auth/session"]);
  seen.length = 0;
  await assert.rejects(verifyStagingBackend(backend, upstream.head_sha, fetchFixture), /Deployed version mismatch/);
  assert.deepEqual(seen, ["/version"]);
});

test("verification HTTP checks do not follow a redirect", async (t) => {
  const { backend } = stagingVerificationOrigins();
  let destinationHits = 0;
  const outside = await listen(t, (_req, res) => {
    destinationHits++;
    res.end();
  });
  const allowed = await listen(t, (_req, res) => {
    res.writeHead(302, { Location: outside }).end();
  });
  await assert.rejects(verifyStagingBackend(backend, targetSha, (_target, options) => fetch(allowed, options)), /fetch failed/);
  assert.equal(destinationHits, 0);
});

test("the browser proxy only opens TLS tunnels to approved hosts and ports", async (t) => {
  const outside = await listen(t, (_req, res) => res.end());
  const inside = await listen(t, (_req, res) => res.end());
  const proxy = await startStagingBrowserProxy({ frontend: inside.replace("http:", "https:") });
  t.after(() => proxy.close());
  for (const [target, expected] of [[inside, 200], [outside, 403]]) {
    const req = request(proxy.server, { method: "CONNECT", path: new URL(target).host });
    req.end();
    const [response, socket] = await once(req, "connect");
    socket.destroy();
    assert.equal(response.statusCode, expected);
  }
  const direct = await fetch(proxy.server);
  assert.equal(direct.status, 403);
});

async function listen(t, handler, tls) {
  const server = tls ? createTLSServer(tls, handler) : createServer(handler);
  server.listen(0, "127.0.0.1");
  await once(server, "listening");
  t.after(() => new Promise((resolve) => server.close(resolve)));
  return `${tls ? "https" : "http"}://127.0.0.1:${server.address().port}`;
}

test("Chromium blocks off-origin redirects before connecting", {
  skip: process.env.OPERATOR_UI_TEST_STAGING_BROWSER !== "1",
}, async (t) => {
  const requireFromUI = createRequire(join(__dirname, "../../operator-ui/package.json"));
  const { chromium } = requireFromUI("@playwright/test");
  const dir = artifactDirectory(t);
  const key = join(dir, "key.pem");
  const cert = join(dir, "cert.pem");
  execFileSync("openssl", ["req", "-x509", "-newkey", "rsa:2048", "-nodes", "-days", "1",
    "-subj", "/CN=localhost", "-keyout", key, "-out", cert], { stdio: "ignore" });
  const tls = { key: readFileSync(key), cert: readFileSync(cert) };
  let outsideHits = 0;
  const outside = await listen(t, (_req, res) => {
    outsideHits++;
    res.end("outside");
  }, tls);
  const inside = await listen(t, (req, res) => {
    if (req.url === "/allowed") {
      res.writeHead(302, { Location: "/landing" }).end();
    } else if (req.url === "/blocked") {
      res.writeHead(302, { Location: outside }).end();
    } else {
      res.end("inside");
    }
  }, tls);
  const proxy = await startStagingBrowserProxy({ frontend: inside });
  try {
    const browser = await chromium.launch();
    try {
      const page = await browser.newPage({
        proxy: { server: proxy.server, bypass: "<-loopback>" },
        ignoreHTTPSErrors: true,
      });
      const response = await page.goto(inside + "/allowed");
      assert.equal(await response.text(), "inside");
      await assert.rejects(page.goto(inside + "/blocked"), /ERR_TUNNEL_CONNECTION_FAILED/);
      assert.equal(outsideHits, 0);
    } finally {
      await browser.close();
    }
  } finally {
    await proxy.close();
  }
});
