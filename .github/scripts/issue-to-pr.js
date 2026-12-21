#!/usr/bin/env node
"use strict";

const { spawnSync } = require("child_process");
const fs = require("fs");
const path = require("path");

const LABEL_NAME = "tool-submission";
const OUT_OF_SCOPE_LABEL = "out-of-scope";
const NEEDS_FORMAT_LABEL = "needs-format";
const REQUIRED_FORM_HEADINGS = [
  "Tool Name",
  "Slug",
  "Website URL",
  "Tagline",
  "Description",
  "Category",
  "Pricing",
  "Tags",
];
const SLUG_RE = /^[a-z0-9]+(?:-[a-z0-9]+)*$/;
const POLICY_RULES = [
  {
    name: "Consumer crypto wallet, exchange, token, or staking/energy app",
    re: /\b(crypto\s*wallet|bitcoin\s*wallet|tron\s*wallet|solana\s*wallet|eth(?:ereum)?\s*wallet|web3\s*wallet|self[- ]custody\s+(?:wallet|tron|crypto)|trc-?20|erc-?20\s+wallet|usdt|trx\s+burn|crypto\s*exchange|token\s*swap|defi\s+yield|staking\s+pool|energy\s+rental|nft\s+marketplace|memecoin|airdrop\s+farm)\b/i,
  },
  {
    name: "Gambling, casino, or sports betting service",
    re: /\b(online\s*casino|sports\s*betting|gambling|slot\s*machine|poker\s*site|lottery\s*picks)\b/i,
  },
  {
    name: "YMYL loan, bridging finance, mortgage, or forex trading signal service",
    re: /\b(bridging\s+finance|payday\s+loan|mortgage\s+broker|property\s+finance|forex\s+signals?|binary\s+options?|credit\s+repair|debt\s+consolidation)\b/i,
  },
  {
    name: "NSFW/adult, software piracy/crack, or engagement/sponsored-post marketplace",
    re: /\b(nsfw|porn(?:ography)?|adult\s+content|cracked\s+software|software\s+crack|keygen|pirated\s+software|buy\s+(?:followers|likes|views|sponsored\s+posts)|buying\s+sponsored\s+posts)\b/i,
  },
];

function checkPolicyCompliance(parsed) {
  const sections = (parsed && parsed.sections) || {};
  const policySection = sections["Submission Policy Confirmation"];
  if (typeof policySection === "string" && !/\[x\]/i.test(policySection)) {
    return {
      allowed: false,
      reason: "The Submission Policy Confirmation checkbox must be checked.",
    };
  }

  const url = String((parsed && parsed.url) || "").trim();
  if (/\/blog\/.*#/i.test(url)) {
    return {
      allowed: false,
      reason: "Website URL points to a blog-post anchor rather than a standalone tool product page.",
    };
  }

  const haystack = [
    parsed && parsed.name,
    parsed && parsed.payload && parsed.payload.tagline,
    parsed && parsed.payload && parsed.payload.description,
    parsed && parsed.payload && Array.isArray(parsed.payload.tags) ? parsed.payload.tags.join(" ") : "",
  ]
    .filter(Boolean)
    .join(" ");

  for (const rule of POLICY_RULES) {
    const match = haystack.match(rule.re);
    if (match) {
      return {
        allowed: false,
        reason: `Out of editorial scope (${rule.name}; matched "${match[0]}").`,
      };
    }
  }

  return { allowed: true, reason: "" };
}

function run(cmd, args, opts = {}) {
  const res = spawnSync(cmd, args, {
    encoding: "utf8",
    input: opts.input,
    stdio: ["pipe", "pipe", "pipe"],
    env: opts.env || process.env,
  });
  return {
    status: res.status === null ? 1 : res.status,
    stdout: res.stdout || "",
    stderr: res.stderr || "",
    error: res.error,
  };
}

function mustRun(cmd, args, opts = {}) {
  const res = run(cmd, args, opts);
  if (res.status !== 0) {
    const detail = (res.stderr || res.stdout || (res.error && res.error.message) || "").trim();
    throw new Error(`${cmd} ${args.join(" ")} failed (exit ${res.status}): ${detail}`);
  }
  return res;
}

function parseIssueBody(body) {
  const sections = {};
  const text = String(body || "");
  const parts = text.split(/^###\s+/m).slice(1);
  for (const part of parts) {
    const newlineIdx = part.search(/\r?\n/);
    if (newlineIdx === -1) continue;
    const heading = part.slice(0, newlineIdx).trim();
    let value = part.slice(newlineIdx).trim();
    if (value === "_No response_") value = "";
    sections[heading] = value;
  }

  const name = (sections["Tool Name"] || "").trim();
  const slug = (sections["Slug"] || "").trim().toLowerCase();
  const url = (sections["Website URL"] || "").trim();
  const tagline = (sections["Tagline"] || "").trim();
  const description = (sections["Description"] || "").trim();
  const category = (sections["Category"] || "").trim();
  const pricing = (sections["Pricing"] || "").trim();
  const openSourceRaw = (sections["Open Source"] || "false").trim().toLowerCase();
  const repoUrl = (sections["Repository URL"] || "").trim();
  const tagsRaw = (sections["Tags"] || "").trim();
  const altsRaw = (sections["Alternatives To"] || "").trim();
  const verifyRaw = (sections["Instant Badge Verification"] || "").trim().toLowerCase();
  const verifyRequested = verifyRaw.startsWith("yes");

  const tags = tagsRaw
    .split(",")
    .map((t) => t.trim())
    .filter(Boolean);

  const alternativesTo = altsRaw
    .split(",")
    .map((a) => a.trim())
    .filter(Boolean)
    .slice(0, 6);

  const payload = {
    name,
    slug,
    url,
    tagline,
    description,
    category,
    pricing,
    open_source: openSourceRaw === "true",
    repo_url: repoUrl,
    tags,
  };
  if (alternativesTo.length > 0) {
    payload.alternatives_to = alternativesTo;
  }
  payload.featured = false;
  payload.submitted_at = new Date().toISOString().slice(0, 10);

  return {
    sections,
    name,
    slug,
    url,
    repoUrl,
    verifyRequested,
    payload,
  };
}

function containsToolVaneBacklink(text, slug) {
  if (!text) return false;
  const lower = text.toLowerCase();
  return (
    lower.includes(`vane.toolsaid.com/tool/${slug.toLowerCase()}`) ||
    lower.includes("vane.toolsaid.com/static/badge")
  );
}

async function checkWebsite(url, slug) {
  if (!url) return false;
  try {
    const res = await fetch(url, {
      redirect: "follow",
      signal: AbortSignal.timeout(10000),
      headers: {
        "User-Agent": "ToolVane-BadgeVerifier/1.0 (+https://vane.toolsaid.com)",
        Accept: "text/html,application/xhtml+xml,*/*",
      },
    });
    if (!res.ok) return false;
    const html = await res.text();
    return containsToolVaneBacklink(html, slug);
  } catch (err) {
    console.warn(`Website backlink check skipped/failed for ${slug}: ${err.message}`);
    return false;
  }
}

async function checkGitHubReadme(repoUrl, slug) {
  const match = (repoUrl || "")
    .trim()
    .match(/^https:\/\/github\.com\/([^/]+)\/([^/]+?)(?:\.git|\/)?$/i);
  if (!match) return false;
  const [, owner, repo] = match;
  try {
    const headers = {
      Accept: "application/vnd.github+json",
      "User-Agent": "ToolVane-BadgeVerifier/1.0",
    };
    if (process.env.GH_TOKEN) {
      headers.Authorization = `Bearer ${process.env.GH_TOKEN}`;
    }
    const res = await fetch(`https://api.github.com/repos/${owner}/${repo}/readme`, {
      signal: AbortSignal.timeout(10000),
      headers,
    });
    if (!res.ok) return false;
    const data = await res.json();
    if (!data.content) return false;
    const decoded = Buffer.from(data.content, "base64").toString("utf8");
    return containsToolVaneBacklink(decoded, slug);
  } catch (err) {
    console.warn(`README backlink check skipped/failed for ${slug}: ${err.message}`);
    return false;
  }
}

async function verifyBadge(slug, url, repoUrl) {
  let source = "";
  if (await checkWebsite(url, slug)) {
    source = "website";
  } else if (repoUrl && (await checkGitHubReadme(repoUrl, slug))) {
    source = "github-readme";
  }
  if (!source) {
    return { verified: false, source: "" };
  }

  const badgesPath = path.join("data", "verified-badges.json");
  let badges = {};
  if (fs.existsSync(badgesPath)) {
    badges = JSON.parse(fs.readFileSync(badgesPath, "utf8"));
  }
  badges[slug] = {
    verified: true,
    source,
    checked_at: new Date().toISOString().slice(0, 10),
  };
  const sorted = {};
  for (const k of Object.keys(badges).sort()) {
    sorted[k] = badges[k];
  }
  fs.writeFileSync(badgesPath, JSON.stringify(sorted, null, 2) + "\n", "utf8");
  return { verified: true, source };
}

function getLatestCommentBody(issueNumber) {
  const res = run("gh", [
    "issue",
    "view",
    String(issueNumber),
    "--json",
    "comments",
    "--jq",
    ".comments[-1].body // \"\"",
  ]);
  if (res.status !== 0) return "";
  return res.stdout.trim();
}

function postComment(issueNumber, bodyText, dedupeMarker) {
  if (dedupeMarker) {
    const last = getLatestCommentBody(issueNumber);
    if (last && last.includes(dedupeMarker)) {
      console.log(`Skipping duplicate comment on #${issueNumber}.`);
      return;
    }
  }
  const res = run("gh", ["issue", "comment", String(issueNumber), "--body-file", "-"], {
    input: bodyText,
  });
  if (res.status !== 0) {
    console.warn(`Failed to comment on #${issueNumber}: ${res.stderr.trim()}`);
  }
}

function getMissingFormHeadings(sections) {
  const safeSections = sections || {};
  return REQUIRED_FORM_HEADINGS.filter((heading) => {
    const val = safeSections[heading];
    return typeof val !== "string" || val.trim() === "";
  });
}

function postFormatGuide(issueNumber, missingHeadings) {
  const labelRes = run("gh", [
    "label",
    "create",
    NEEDS_FORMAT_LABEL,
    "--color",
    "FBCA04",
    "--description",
    "Submission missing required issue form fields",
    "--force",
  ]);
  if (labelRes.status !== 0) {
    console.warn(`Could not ensure label ${NEEDS_FORMAT_LABEL}: ${labelRes.stderr.trim()}`);
  }
  const editRes = run("gh", ["issue", "edit", String(issueNumber), "--add-label", NEEDS_FORMAT_LABEL]);
  if (editRes.status !== 0) {
    console.warn(`Could not add label ${NEEDS_FORMAT_LABEL} to #${issueNumber}: ${editRes.stderr.trim()}`);
  }

  const lines = [
    "Thanks for reaching out! 👋",
    "",
    "If you are submitting a new tool, our automated workflow requires the structured **Submit a Tool** form (including the submission policy confirmation).",
  ];
  if (Array.isArray(missingHeadings) && missingHeadings.length > 0) {
    lines.push("", `Missing or empty required form fields: ${missingHeadings.map((h) => `\`${h}\``).join(", ")}.`);
  }
  lines.push(
    "",
    "Please resubmit using one of these links:",
    "- **GitHub Issue Form:** https://github.com/raihaninfo/toolvane/issues/new?template=submit-tool.yml",
    "- **Interactive Web Builder:** https://vane.toolsaid.com/submit/",
    "- **Editorial Guidelines:** https://vane.toolsaid.com/terms/",
    "",
    "If this issue is a bug report or listing update rather than a new tool submission, a maintainer will follow up shortly."
  );

  postComment(issueNumber, lines.join("\n"), "template=submit-tool.yml");
}

function runFormatGuard() {
  const issueNum = Number(process.env.EVENT_ISSUE_NUMBER);
  if (!Number.isInteger(issueNum) || issueNum <= 0) {
    console.log("No valid issue number provided for format-guard.");
    return;
  }
  const parsed = parseIssueBody(process.env.EVENT_ISSUE_BODY || "");
  const missingHeadings = getMissingFormHeadings(parsed.sections);
  if (missingHeadings.length === 0) {
    console.log(`Issue #${issueNum} already includes all required form headings.`);
    return;
  }
  console.log(`Issue #${issueNum} is missing required form headings (${missingHeadings.join(", ")}). Posting format guide.`);
  postFormatGuide(issueNum, []);
}

function ensureLabelExists() {
  const res = run("gh", [
    "label",
    "create",
    LABEL_NAME,
    "--color",
    "4F46E5",
    "--description",
    "Automated tool directory submission",
    "--force",
  ]);
  if (res.status !== 0) {
    console.warn(`Could not ensure label ${LABEL_NAME}: ${res.stderr.trim()}`);
  }
}

function resolveTargetIssues() {
  const eventName = process.env.EVENT_NAME || "";
  const inputIssue = (process.env.INPUT_ISSUE || "").trim();

  if (eventName === "workflow_dispatch") {
    if (!inputIssue || inputIssue.toLowerCase() === "all") {
      const res = mustRun("gh", [
        "issue",
        "list",
        "--state",
        "open",
        "--limit",
        "100",
        "--json",
        "number,title,body,author,labels",
      ]);
      const all = JSON.parse(res.stdout || "[]");
      return all.filter((iss) => {
        const title = iss.title || "";
        const hasLabel = Array.isArray(iss.labels) && iss.labels.some((l) => l.name === LABEL_NAME);
        return title.startsWith("[Tool]:") || hasLabel;
      });
    }
    if (!/^\d+$/.test(inputIssue)) {
      throw new Error(`Invalid issue_number input: ${inputIssue}`);
    }
    const res = mustRun("gh", [
      "issue",
      "view",
      inputIssue,
      "--json",
      "number,title,body,author,labels",
    ]);
    return [JSON.parse(res.stdout)];
  }

  return [
    {
      number: Number(process.env.EVENT_ISSUE_NUMBER),
      title: process.env.EVENT_ISSUE_TITLE || "",
      body: process.env.EVENT_ISSUE_BODY || "",
      author: { login: process.env.EVENT_ISSUE_AUTHOR || "" },
    },
  ];
}

function restoreCleanMain(createdPath) {
  if (createdPath && fs.existsSync(createdPath)) {
    // Only delete if it is untracked on current checkout, or reset below handles it.
    run("git", ["checkout", "main"]);
    const tracked = run("git", ["ls-files", "--error-unmatch", createdPath]);
    if (tracked.status !== 0 && fs.existsSync(createdPath)) {
      fs.rmSync(createdPath, { force: true });
    }
  } else {
    run("git", ["checkout", "main"]);
  }
  run("git", ["checkout", "--", path.join("data", "verified-badges.json")]);
  run("git", ["reset", "--hard", "HEAD"]);
}

async function processIssue(issue) {
  const issueNum = issue.number;
  const author = (issue.author && issue.author.login) || "unknown";
  console.log(`\n=== Processing issue #${issueNum}: ${issue.title || ""} ===`);

  run("gh", ["issue", "edit", String(issueNum), "--add-label", LABEL_NAME]);

  const parsed = parseIssueBody(issue.body);
  const missingHeadings = getMissingFormHeadings(parsed.sections);
  if (missingHeadings.length > 0) {
    const errMsg = `Missing required form fields: ${missingHeadings.join(", ")}.`;
    console.warn(`Issue #${issueNum} needs format: ${errMsg}`);
    postFormatGuide(issueNum, missingHeadings);
    return { status: "needs-format", issueNum, error: errMsg };
  }
  const { name, slug, url, repoUrl, verifyRequested, payload } = parsed;

  const policyCheck = checkPolicyCompliance(parsed);
  if (!policyCheck.allowed) {
    console.warn(`Policy rejected issue #${issueNum}: ${policyCheck.reason}`);
    run("gh", [
      "label",
      "create",
      OUT_OF_SCOPE_LABEL,
      "--color",
      "B60205",
      "--description",
      "Outside ToolVane editorial policy scope",
      "--force",
    ]);
    run("gh", ["issue", "edit", String(issueNum), "--add-label", OUT_OF_SCOPE_LABEL]);
    postComment(
      issueNum,
      `Thanks for your submission! However, we could not accept this listing under ToolVane's editorial guidelines (https://vane.toolsaid.com/terms/):\n\n> ${policyCheck.reason}\n\nToolVane focuses on developer tools, AI, DevOps, design, productivity, analytics/SEO, education, and local privacy utilities.`,
      policyCheck.reason
    );
    return { status: "failed", issueNum, error: policyCheck.reason };
  }

  if (!SLUG_RE.test(slug)) {
    const errMsg = `Invalid slug "${slug}". Slug must match ^[a-z0-9]+(?:-[a-z0-9]+)*$ (lowercase letters, numbers, and hyphens only).`;
    postComment(
      issueNum,
      `Submission could not be processed:\n\n\`\`\`\n${errMsg}\n\`\`\`\n\nPlease update or reopen using the Tool Submission form.`,
      errMsg
    );
    return { status: "failed", issueNum, error: errMsg };
  }

  const branch = `tool/${slug}-issue-${issueNum}`;
  const existingRes = run("gh", [
    "pr",
    "list",
    "--head",
    branch,
    "--state",
    "all",
    "--json",
    "url",
    "--jq",
    ".[0].url",
  ]);
  const existingPR = existingRes.stdout.trim();
  if (existingPR) {
    console.log(`PR already exists for branch ${branch}: ${existingPR}`);
    return { status: "skipped", issueNum, prUrl: existingPR };
  }

  const targetPath = path.join("data", "tools", `${slug}.json`);
  if (fs.existsSync(targetPath)) {
    const errMsg = `A tool with slug "${slug}" already exists at ${targetPath.replace(/\\/g, "/")}.`;
    postComment(
      issueNum,
      `Submission could not be processed:\n\n\`\`\`\n${errMsg}\n\`\`\`\n\nIf this tool is already listed on ToolVane, this issue can be closed.`,
      errMsg
    );
    return { status: "failed", issueNum, error: errMsg };
  }

  let createdTarget = null;
  try {
    fs.writeFileSync(targetPath, JSON.stringify(payload, null, 2) + "\n", "utf8");
    createdTarget = targetPath;

    const valRes = run("go", ["run", "./cmd/build", "--validate-only"]);
    if (valRes.status !== 0) {
      const errOut = (valRes.stdout + "\n" + valRes.stderr).trim() || "Schema validation failed.";
      console.error(errOut);
      postComment(
        issueNum,
        `Schema validation failed for your submission:\n\n\`\`\`\n${errOut}\n\`\`\`\n\nPlease update the details and resubmit or re-trigger the workflow.`,
        errOut
      );
      return { status: "failed", issueNum, error: errOut };
    }

    const badgeResult = await verifyBadge(slug, url, repoUrl);

    mustRun("git", ["checkout", "-B", branch]);

    mustRun("git", ["config", "user.name", "github-actions[bot]"]);
    mustRun("git", ["config", "user.email", "41898282+github-actions[bot]@users.noreply.github.com"]);

    mustRun("git", ["add", targetPath]);
    let verifyNote = "Pending (embed the ToolVane badge anytime to get verified automatically)";
    if (badgeResult.verified) {
      mustRun("git", ["add", path.join("data", "verified-badges.json")]);
      verifyNote = `Verified via ${badgeResult.source} ✓`;
    }

    mustRun("git", ["commit", "-m", `feat(tool): add ${slug} (from #${issueNum})`]);
    mustRun("git", ["push", "origin", `HEAD:refs/heads/${branch}`]);

    const cleanName = name.replace(/[\r\n]+/g, " ");
    const repoRelTarget = targetPath.replace(/\\/g, "/");
    const prBody = [
      `Automated tool submission generated from #${issueNum} (submitted by @${author}).`,
      "",
      `- File: \`${repoRelTarget}\``,
      "- Validated with `go run ./cmd/build --validate-only`",
      `- Instant Verification: ${verifyNote}`,
      "",
      `Closes #${issueNum}`,
    ].join("\n");

    const prRes = mustRun(
      "gh",
      ["pr", "create", "--base", "main", "--head", branch, "--title", `Add tool: ${cleanName}`, "--body-file", "-"],
      { input: prBody }
    );
    const prUrl = prRes.stdout.trim();
    console.log(`Created PR for #${issueNum}: ${prUrl}`);

    let statusLine;
    if (badgeResult.verified) {
      statusLine = `✅ **Instant Verification:** Detected your ToolVane badge via \`${badgeResult.source}\` and included the green Verified checkmark in this PR!`;
    } else if (verifyRequested) {
      statusLine = [
        "⏳ **Badge Check:** We didn't detect the badge on your site or README yet. Add this snippet anytime and our verification check will auto-verify your listing:",
        "",
        "```markdown",
        `[![Featured on ToolVane](https://vane.toolsaid.com/static/badge.svg)](https://vane.toolsaid.com/tool/${slug}/)`,
        "```",
      ].join("\n");
    } else {
      statusLine = "💡 Want a green Verified badge? Embed our badge anytime from https://vane.toolsaid.com/badges/.";
    }

    postComment(
      issueNum,
      `Thanks for your submission! A Pull Request has been created and validated automatically: ${prUrl}\n\n${statusLine}`
    );

    return { status: "created", issueNum, prUrl };
  } finally {
    restoreCleanMain(createdTarget);
  }
}

async function main() {
  if ((process.env.EVENT_MODE || "") === "format-guard") {
    runFormatGuard();
    return;
  }
  ensureLabelExists();
  const issues = resolveTargetIssues();
  if (issues.length === 0) {
    console.log("No matching tool submission issues found.");
    return;
  }

  const isBatch =
    (process.env.EVENT_NAME || "") === "workflow_dispatch" &&
    (!(process.env.INPUT_ISSUE || "").trim() || (process.env.INPUT_ISSUE || "").trim().toLowerCase() === "all");

  const results = [];
  for (const issue of issues) {
    try {
      results.push(await processIssue(issue));
    } catch (err) {
      console.error(`Error processing issue #${issue.number}:`, err.message);
      results.push({ status: "failed", issueNum: issue.number, error: err.message });
    }
  }

  console.log("\n=== Summary ===");
  for (const r of results) {
    console.log(`#${r.issueNum}: ${r.status}${r.prUrl ? ` (${r.prUrl})` : ""}${r.error ? ` - ${r.error}` : ""}`);
  }

  const failures = results.filter((r) => r.status === "failed");
  if (!isBatch && failures.length > 0) {
    process.exit(1);
  }
}

module.exports = { parseIssueBody, getMissingFormHeadings, checkPolicyCompliance, containsToolVaneBacklink };

if (require.main === module) {
  main().catch((err) => {
    console.error(err);
    process.exit(1);
  });
}
