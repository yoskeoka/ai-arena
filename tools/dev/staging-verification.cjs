const http = require("node:http");
const net = require("node:net");

const staging = {
  frontend: "https://staging.ai-arena.pages.dev",
  backend: "https://ai-arena-staging-p4ml.onrender.com",
};

function stagingVerificationOrigins(frontend, backend) {
  function validate(raw, expected) {
    if (!raw) return expected;
    const url = new URL(raw);
    if (url.href !== expected + "/") {
      throw new Error(`Expected the staging origin ${expected}.`);
    }
    return expected;
  }
  return { frontend: validate(frontend, staging.frontend), backend: validate(backend, staging.backend) };
}

async function readStagingJSON(origin, pathname, fetchResponse = fetch) {
  const target = new URL(pathname, origin);
  if (origin !== staging.backend || target.origin !== origin) {
    throw new Error("Expected a staging backend endpoint.");
  }
  const response = await fetchResponse(target, { redirect: "error", signal: AbortSignal.timeout(30_000) });
  if (response.status !== 200) {
    throw new Error(`${target.pathname} returned HTTP ${response.status}.`);
  }
  return response.json();
}

async function verifyStagingBackend(origin, expectedSHA, fetchResponse = fetch) {
  if (!/^[0-9a-f]{40}$/.test(expectedSHA ?? "")) {
    throw new Error("Expected a full deployed commit SHA.");
  }
  const version = await readStagingJSON(origin, "/version", fetchResponse);
  if (version?.version_sha !== expectedSHA || Object.keys(version).length !== 1) {
    throw new Error(`Deployed version mismatch. Expected ${expectedSHA}, received ${JSON.stringify(version)}.`);
  }
  const health = await readStagingJSON(origin, "/healthz", fetchResponse);
  const session = await readStagingJSON(origin, "/auth/session", fetchResponse);
  return { health, session };
}

async function startStagingBrowserProxy(origins = staging) {
  const allowed = new Map(Object.values(origins).map((origin) => {
    const url = new URL(origin);
    return [`${url.hostname}:${url.port || "443"}`, url];
  }));
  const sockets = new Set();
  const proxy = http.createServer((_request, response) => response.writeHead(403).end());
  proxy.on("connection", (socket) => {
    sockets.add(socket);
    socket.on("close", () => sockets.delete(socket));
  });
  proxy.on("connect", (request, client, head) => {
    const target = allowed.get(request.url);
    if (!target) {
      client.end("HTTP/1.1 403 Forbidden\r\n\r\n");
      return;
    }
    const upstream = net.connect(Number(target.port || "443"), target.hostname);
    upstream.on("connect", () => {
      client.write("HTTP/1.1 200 Connection Established\r\n\r\n");
      if (head.length) upstream.write(head);
      client.pipe(upstream).pipe(client);
    });
    upstream.on("error", () => client.destroy());
    upstream.on("close", () => client.destroy());
    client.on("error", () => upstream.destroy());
    client.on("close", () => upstream.destroy());
  });
  await new Promise((resolve, reject) => {
    proxy.once("error", reject);
    proxy.listen(0, "127.0.0.1", resolve);
  });
  return {
    server: `http://127.0.0.1:${proxy.address().port}`,
    close() {
      for (const socket of sockets) socket.destroy();
      return new Promise((resolve) => proxy.close(resolve));
    },
  };
}

module.exports = { stagingVerificationOrigins, verifyStagingBackend, startStagingBrowserProxy };
