import { expect, test } from "@playwright/test";

test("operator route alias serves the same operator surface", async ({ page }) => {
  const presetRequests = [];
  page.on("request", (request) => {
    if (new URL(request.url()).pathname === "/api/v1/preset-matches") {
      presetRequests.push(request);
    }
  });

  await page.goto("/operator");

  await expect(page.getByRole("heading", { name: "AI Arena Operator Console" })).toBeVisible();
  await expect(page.getByTestId("operator-nav-overview")).toBeVisible();
  await expect(page.getByTestId("operator-nav-invites")).toBeVisible();
  await expect(page.getByTestId("operator-nav-games")).toBeVisible();
  await expect(page.getByTestId("operator-nav-submissions")).toBeVisible();
  await expect(page.getByTestId("operator-nav-requests")).toBeVisible();
  await expect(page.getByTestId("operator-nav-rankings")).toBeVisible();
  await expect(page.getByTestId("operator-panel-active-matches")).toBeVisible();
  await expect(page.getByTestId("operator-panel-completed-matches")).toBeVisible();
  await expect(page.getByTestId("operator-panel-completed-detail")).toBeVisible();
  await expect(page.getByRole("heading", { name: "Preset Queue", exact: true })).toHaveCount(0);
  await expect(page.getByText("Echo Reference", { exact: true })).toHaveCount(0);
  expect(presetRequests).toHaveLength(0);

  await page.getByTestId("operator-nav-invites").click();
  await expect(page.getByTestId("operator-form-invites")).toBeVisible();
  await expect(page.getByRole("heading", { name: "Issue Signup Invite" })).toBeVisible();

  await page.getByTestId("operator-nav-submissions").click();
  await expect(page.getByTestId("operator-form-submissions")).toBeVisible();
  await expect(page.getByLabel("AI bundle ZIP")).toBeVisible();
  await expect(page.getByLabel("Uploaded AI artifact ID")).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Create AI submission" })).toHaveCount(0);
});

test("local operator UI browser lane covers active, completed detail, artifact access, and no preset request", async ({ page, request }) => {
  const health = await request.get("http://127.0.0.1:10000/healthz");
  expect(health.status()).toBe(200);
  expect(await health.json()).toEqual({ api: "OK", worker: "OK" });

  const presetRequests = [];
  page.on("request", (request) => {
    if (new URL(request.url()).pathname === "/api/v1/preset-matches") {
      presetRequests.push(request);
    }
  });

  await page.goto("/");

  await expect(page.getByRole("heading", { name: "AI Arena Operator Console" })).toBeVisible();
  await expect(page.getByTestId("operator-panel-active-matches")).toBeVisible();
  await expect(page.getByTestId("operator-panel-completed-matches")).toBeVisible();
  await expect(page.getByTestId("operator-panel-completed-detail")).toBeVisible();

  const activePanel = page.getByTestId("operator-panel-active-matches");
  const completedPanel = page.getByTestId("operator-panel-completed-matches");
  const completedRow = completedPanel.getByTestId("match-row-run-completed-local");
  expect(presetRequests).toHaveLength(0);

  await expect(activePanel.getByTestId("match-row-run-active-queued")).toBeVisible();
  await expect(completedRow).toBeVisible();
  await completedRow.click();

  const detail = page.getByTestId("match-detail-run-completed-local");
  await expect(detail).toBeVisible();
  await expect(detail.getByRole("heading", { name: "match-completed-local", exact: true })).toBeVisible();
  await expect(detail.getByText("run-completed-local", { exact: true })).toBeVisible();
  await expect(detail.getByText("Status", { exact: true })).toBeVisible();
  await expect(detail.getByText("completed", { exact: true })).toBeVisible();
  const resultSummaryArtifact = detail.getByTestId("artifact-entry-result-summary");
  await expect(resultSummaryArtifact).toBeVisible();
  await expect(resultSummaryArtifact.getByRole("link", { name: "open delegated download" })).toHaveAttribute(
    "href",
    "http://127.0.0.1:10000/fixture-artifacts/result-summary.json",
  );

  await page.goto("/operator/runs/run-completed-local");
  const runDetail = page.getByTestId("match-detail-run-completed-local");
  await expect(runDetail).toBeVisible();
  const compactSummary = runDetail.locator(".bg-ink");
  for (const label of ["Attempt", "Game", "Ruleset", "Output Dir", "Result Summary"]) {
    const metadata = compactSummary.getByText(label, { exact: true }).locator("..");
    await expect(metadata.locator("dt")).toHaveClass(/text-paper\/70/);
    await expect(metadata.locator("dd")).toHaveClass(/(?:^|\s)text-paper(?:\s|$)/);
  }
});

test("Requests keeps matches that still need follow-up", async ({ page }) => {
  const request = {
    game_registration_id: "echo-count-v2",
    game: { game_id: "echo-count", game_version: "2.0.0", ruleset_version: "regular" },
    participants: [],
    output_dir: "matches",
    source: "manual",
  };
  await page.route("**/api/v1/match-requests", (route) =>
    route.fulfill({
      json: {
        items: [
          { ...request, request_id: "official", match_id: "match-1", latest_run_id: "run-1", official_run_id: "run-1", lifecycle_state: "completed" },
          { ...request, request_id: "pending", match_id: "match-2", latest_run_id: "run-2", lifecycle_state: "completed" },
          { ...request, request_id: "rerun", match_id: "match-3", latest_run_id: "run-4", official_run_id: "run-3", lifecycle_state: "queued" },
        ],
      },
    }),
  );

  await page.goto("/operator/requests");
  const requests = page.getByTestId("operator-panel-accepted-requests");
  await expect(requests).toContainText("ready");
  await expect(requests.getByTestId("request-row-pending")).toBeVisible();
  await expect(requests.getByTestId("request-row-rerun")).toBeVisible();
  await expect(requests.getByTestId("request-row-official")).toHaveCount(0);
});

test("Rankings stays on the selected Reversi ruleset when a previous response arrives late", async ({ page }) => {
  const scope = { game_id: "reversi", game_version: "1.2.0" };
  const completed = (ruleset) => ({
    ...scope, ruleset_version: ruleset, lifecycle_state: "completed", official: true,
    match_id: `match-${ruleset}`, run_id: `run-${ruleset}`, attempt_count: 1,
  });
  await page.route("**/api/v1/matches/completed", (route) => route.fulfill({
    json: { items: [completed("standard"), completed("standard-xot-large")] },
  }));

  let releaseStandard;
  const standardGate = new Promise((resolve) => { releaseStandard = resolve; });
  await page.route("**/api/v1/rankings?**", async (route) => {
    const ruleset = new URL(route.request().url()).searchParams.get("ruleset_version");
    if (ruleset === "standard") await standardGate;
    if (ruleset === "unplayed") {
      await route.fulfill({ status: 404, json: { error: "snapshot not found" } });
      return;
    }
    await route.fulfill({
      json: { locator: `snapshot-${ruleset}`, snapshot: {
        scope: { ...scope, ruleset_version: ruleset },
        completed_matches: 2, last_applied_run_id: `run-${ruleset}`, entries: [],
      } },
    });
  });

  await page.goto("/operator/rankings");
  const standard = page.getByRole("button", { name: "reversi@1.2.0 / standard", exact: true });
  const xot = page.getByRole("button", { name: "reversi@1.2.0 / standard-xot-large", exact: true });
  const standardRequest = page.waitForRequest((request) => new URL(request.url()).searchParams.get("ruleset_version") === "standard");
  await standard.click();
  await standardRequest;
  await xot.click();
  const snapshot = page.getByTestId("operator-panel-rankings");
  const history = page.getByTestId("ranking-completed-match-history");
  await expect(snapshot.getByText("1.2.0 / standard-xot-large", { exact: true })).toBeVisible();
  const late = page.waitForResponse((response) => new URL(response.url()).searchParams.get("ruleset_version") === "standard");
  releaseStandard();
  await (await late).finished();
  await page.evaluate(() => new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve))));
  await expect(snapshot.getByText("1.2.0 / standard-xot-large", { exact: true })).toBeVisible();
  await expect(history.getByTestId("ranking-completed-match-match-standard-xot-large")).toBeVisible();
  await expect(history.getByTestId("ranking-completed-match-match-standard")).toHaveCount(0);

  await page.getByLabel("Ruleset Version").fill("unplayed");
  await page.getByRole("button", { name: "Load ranking snapshot" }).click();
  await expect(history.getByText("No completed official matches for this scope yet.")).toBeVisible();
  await expect(snapshot.getByText("1.2.0 / standard-xot-large", { exact: true })).toHaveCount(0);
});
