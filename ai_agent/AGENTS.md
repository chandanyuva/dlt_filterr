# AGENTS.md

## Project

AI Router Automation Script Generator — Server-Side Agent

## Goal

Build a server-side AI agent integrated into a full-stack (Express + React) router automation platform. Given a router (from the database) and a plain-text operation prompt (e.g. "change wifi password to MyNewPass"), the agent:

1. Launches Playwright, navigates the router admin interface
2. Explores all pages (login, menus, tabs, dialogs, forms)
3. Builds a persistent DOM Map + Navigation Graph stored in SQLite
4. Generates a reusable Playwright script for the requested operation
5. Tests the script in a clean session with a generation + test loop
6. Returns the working script or a detailed explanation of why it cannot be done

## Long-Term Vision

The system evolves through two feedback loops:

**Inner loop (automated):** Generation → Test → Patch → Retest, until the script passes or max attempts are exhausted.

**Outer loop (human):** Users provide corrections on failed scripts. Feedback is stored and used to guide future generations for similar operations on similar firmware.

Over time, the accumulated DOM Maps and scripts form a knowledge base that makes generation faster and more accurate across different router vendors and firmware versions.

---

# High-Level Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    USER INTERFACE (React)                    │
│  Submit: { routerId, prompt: "change wifi password to X" }  │
└────────────────────────┬────────────────────────────────────┘
                         │
                         ▼
┌─────────────────────────────────────────────────────────────┐
│                     EXPRESS API LAYER                        │
│                                                              │
│  POST /api/explore        POST /api/scripts/generate         │
│  POST /api/scripts/:id/test   POST /api/scripts/:id/feedback │
└────────────────────────┬────────────────────────────────────┘
                         │
                         ▼
┌─────────────────────────────────────────────────────────────┐
│                    AGENT ORCHESTRATOR                        │
│                                                              │
│  Phase 1: Exploration                                        │
│  ┌───────────────────────────────────────────────────────┐   │
│  │  AI Planner ←→ Exploration Engine (BFS + AI hybrid)  │   │
│  │       │              │                                │   │
│  │       ▼              ▼                                │   │
│  │  DOM Extractor (Injected JS + Playwright API)         │   │
│  │       │                                                │   │
│  │       ▼                                                │   │
│  │  DOM Map + Navigation Graph ──→ SQLite                │   │
│  └───────────────────────────────────────────────────────┘   │
│                                                              │
│  Phase 2: Script Generation + Test Loop                      │
│  ┌───────────────────────────────────────────────────────┐   │
│  │  DOM Map + Prompt + Router Context                    │   │
│  │       │                                                │   │
│  │       ▼                                                │   │
│  │  AI Script Generator ──→ Structured Script (JSON)     │   │
│  │       │                  │                             │   │
│  │       │                  ▼                             │   │
│  │       │          Compile to Playwright Code            │   │
│  │       │                  │                             │   │
│  │       ▼                  ▼                             │   │
│  │  Validator (clean session) ◄── Patch on failure        │   │
│  │       │                  │                             │   │
│  │       ▼                  ▼                             │   │
│  │  Pass → Return Script    Fail → Return Explanation     │   │
│  └───────────────────────────────────────────────────────┘   │
└────────────────────────────────┬────────────────────────────┘
                                 │
                                 ▼
┌─────────────────────────────────────────────────────────────┐
│                       SQLITE                                │
│  routers | exploration_runs | dom_map_snapshots             │
│  navigation_edges | generated_scripts | test_results        │
└─────────────────────────────────────────────────────────────┘
```

---

# Design Principles

## 1. AI plans, tools execute, Playwright drives the browser

The AI never writes raw Playwright code during exploration. It emits high-level semantic actions. The runtime maps them to browser interactions. During script generation, the AI does write Playwright code — but only in a structured, traceable way.

```
AI ──→ Semantic Action ──→ Action Executor ──→ Playwright
```

## 2. Semantic first, raw DOM never

The LLM never sees raw HTML. Every page is converted to a dehydrated semantic model (FlatDomTree) before being passed to the LLM.

## 3. Operations are data

Adding a new operation requires zero backend code changes. The operation is defined by its prompt and success conditions. The AI figures out the rest from the DOM Map.

## 4. The DOM Map is the persistent artifact

The exploration phase produces a DOM Map that lives in SQLite. Future script generation for the same router (or same firmware) reuses it. No re-exploration needed.

## 5. Generation + test loop

Scripts are always tested in a clean Playwright session before being returned. The loop iterates: generate → test → patch on failure → retest. This closes the gap between what the AI thinks works and what actually works.

## 6. Robotic assistance, not artificial stupidity

If the agent cannot complete the operation, it returns a detailed, structured explanation of what was attempted and why it failed. This enables the human feedback loop and builds trust.

---

# Phase 1: Exploration

## Goal

Discover every reachable page in the router admin interface, classify each page's purpose, and build a persistent semantic model (DOM Map) plus a Navigation Graph.

## Flow

```
Start
  │
  ▼
Launch Playwright (headless, with network monitoring)
  │
  ▼
Navigate to router admin URL
  │
  ▼
Handle login (from router DB credentials)
  │
  ▼
Enter BFS + AI Hybrid Exploration Loop:
  │
  ├── BFS layer:
  │     Enumerate all interactive navigation elements
  │     (menus, sidebar links, tabs, accordions, breadcrumbs)
  │     Click each systematically
  │     Detect new pages → add to graph
  │     Track visited URLs → avoid loops
  │
  ├── AI layer:
  │     Detect page purpose (Login, Dashboard, Wireless...)
  │     Handle dialogs, modals, "Show more" toggles
  │     Fill forms when needed to proceed
  │     Recognize non-obvious navigation patterns
  │
  │
  └── For each page discovered:
        Capture URL, title, breadcrumb, screenshot
        Run DOM extraction → FlatDomTree
        Store in DOM Map
        Record navigation edge from previous page
  │
  ▼
Close browser
Save everything to SQLite
Return exploration result
```

## DOM Extractor (Hybrid Approach)

The DOM Extractor uses a hybrid of injected JavaScript and Playwright APIs.

### Injected JavaScript (for rich extraction)

A `buildDomTree()` function is injected via `page.evaluate()`. Adapted from the Page Agent approach, it:

**Step 1 — Fast rejection:**
Skip script, style, link, meta, noscript, template, SVG elements. Skip elements marked with `data-page-agent-ignore`. Skip nodes with `aria-hidden="true"`.

**Step 2 — Visibility check:**
Use `getBoundingClientRect()` for viewport position. Use `elementFromPoint()` to check if the element is topmost. Check computed `display`, `visibility`, `opacity`. Use `offsetWidth`/`offsetHeight` for zero-size detection.

**Step 3 — Interactivity detection (multi-layer):**
```
Layer 1: CSS cursor check — prompt, move, text, grab, etc.
Layer 2: Known interactive tags — a, button, input, select, textarea
Layer 3: ARIA roles — button, link, combobox, textbox, checkbox, etc.
Layer 4: Event listeners — onclick, addEventListener, etc.
Layer 5: Heuristic — class names (btn, clickable, dropdown-toggle)
Layer 6: Scrollable elements — overflow: auto/scroll
```

**Step 4 — Router-specific detection:**
Frame/frameset recursive traversal (common in older router UIs). Table-aware extraction (config tables with label-value pairs). Dynamic content detection (tab panels, accordions that lazy-load).

**Step 5 — Accessible name computation:**
Priority order: `aria-label` → `aria-labelledby` → associated `<label>` → `alt` text → `title` attribute → text content → placeholder.

**Step 6 — FlatDomTree output:**
```
{
  rootId: "0",
  map: {
    "0": { tagName: "body", children: ["1", "2"] },
    "1": { tagName: "div", children: ["3"], isInteractive: false },
    "3": { tagName: "button", attributes: { "aria-label": "Save" },
           isInteractive: true, highlightIndex: 0, ref: HTMLElement, ... }
  }
}
```

### Playwright APIs (for reliable infrastructure)

Frame management: `page.frames()` for frameset-based router UIs. Network monitoring: `page.waitForResponse()` to detect AJAX-loaded sections. Navigation handling: `page.waitForURL()`, `page.waitForLoadState()`. `page.locator()` for fallback element location when the injected JS is insufficient.

### Router-Specific DOM Extraction Rules

- Old router UIs often use `<frame>` or `<iframe>` for navigation + content splits — the extractor traverses all frames
- Configuration is often in `<table>` elements with `<th>` labels and `<td>` values — these are converted to labeled semantic elements
- Many routers lazy-load tab content via AJAX — the extractor clicks each tab and re-extracts
- Some pages require specific User-Agent strings to render correctly
- Session timeouts must be detected and re-login handled automatically

## Exploration Engine (Hybrid BFS + AI)

### BFS Layer

The systematic layer enumerates all navigation elements:
- `<nav>`, `<menu>`, sidebar `<ul>`/`<li>` structures
- `<a>` tags with href pointing to internal paths
- Tab interfaces (`[role="tab"]`, tab classes)
- Accordion/menu expanders (`aria-expanded`)
- Pagination elements
- Breadcrumb navigation

For each element, it clicks and waits. If the URL changes or new content appears, it records the edge and adds the new page to the exploration frontier. Loop detection prevents revisiting the same URL with the same breadcrumb.

### AI Layer

The AI handles scenarios BFS cannot:
- Login form detection and credential filling
- Identifying page purpose and grouping related pages
- Detecting "Advanced", "Show more", "Apply" toggles
- Recognizing error states (wrong password, access denied)
- Filling required fields to enable navigation
- Handling modal dialogs that block exploration

The AI prompt during exploration includes:
```
Current URL:
Page title:
Breadcrumb:
Interactive elements (dehydrated):
Navigation history (last 5 pages):

Task: What should we explore next? Choose ONE action.
- Click element [N]
- Fill element [N] with "value"
- Select element [N] option "value"
- Scroll down
- Done exploring this page
```

## Navigation Graph

Stored in SQLite as nodes (pages) and edges (actions):

```javascript
// Node
{
  pageId: "uuid",
  explorationId: "uuid",
  url: "http://192.168.1.1/wireless/security",
  title: "Wireless Security",
  breadcrumb: ["Home", "Wireless", "Security"],
  pageCategory: "wireless_security",    // classified by AI
  screenshotPath: "/screenshots/uuid.png",
  elementCount: 42,
  interactiveCount: 12
}

// Edge
{
  edgeId: "uuid",
  fromPageId: "uuid",
  toPageId: "uuid",
  triggerAction: {
    type: "click",
    semanticId: 7,
    elementName: "Security",
    elementRole: "tab"
  },
  navigationType: "same_tab"  // same_page, same_tab, new_tab, dialog
}
```

This graph allows the AI script generator to understand:
- What pages exist and which are related
- What navigation path leads to each page
- Which elements trigger navigation vs. which are just form controls

## DOM Map

For each page, the DOM Map stores a complete semantic model. This is the key artifact that decouples exploration from script generation.

```javascript
{
  pageId: "uuid",
  explorationId: "uuid",
  url: "http://192.168.1.1/wireless/security",
  title: "Wireless Security",
  category: "wireless_security",
  breadcrumb: ["Home", "Wireless", "Security"],
  parentHeading: "Wireless",

  // The full FlatDomTree (dehydrated)
  flatTree: {
    rootId: "0",
    map: { /* all nodes */ }
  },

  // Interactive elements extracted and indexed
  interactiveElements: [
    {
      semanticId: 12,
      role: "combobox",
      name: "Authentication",
      type: "select",
      value: "WPA2-PSK",
      enabled: true,
      visible: true,
      options: ["Open", "WPA", "WPA2-PSK", "WPA3"],
      parentSection: "Security Settings",

      // Multiple referencing strategies for script generation
      anchors: {
        selector: "select[name='auth_mode']",
        xpath: "//select[@name='auth_mode']",
        labelText: "Authentication",
        roleName: { role: "combobox", name: "Authentication" },
        // Position-based as last resort
        position: { frameIndex: 1, elementIndex: 5 }
      },

      // Context for AI reasoning
      contextHtml: "<select name='auth_mode'>...",
      neighborLabels: ["Encryption", "Password"],
      formParent: "form[name='wireless_security']"
    }
  ]
}
```

The `anchors` field is critical: it records multiple ways to locate the element in order of robustness. During script generation, the AI picks the best anchor for each element based on the router firmware patterns.

---

# Phase 2: Script Generation + Test Loop

## Goal

Given the operation prompt and the DOM Map, generate a Playwright script that reliably performs the operation, with an automated test loop that patches failures.

## Flow

```
AI receives:
  - Operation prompt (user's plain text request)
  - Router context (model, firmware)
  - DOM Map (all pages + elements)
  - Navigation Graph (page transitions)
  - Previous test failures (if retrying)

AI produces:
  1. Analysis: Which pages/elements are relevant to the prompt
  2. Structured Script: JSON array of steps with semantic targets
  3. Success Conditions: How to verify the operation worked

Validator executes in a clean Playwright session:
  - Fresh browser, fresh login
  - Executes each step
  - After completion, checks success conditions

On pass → compile to Playwright code, return script
On fail → capture failure context, feed to AI for patching
```

## Structured Script Format

Scripts are stored as structured JSON, not raw Playwright code. This enables patching, versioning, and AI reasoning:

```javascript
{
  scriptId: "uuid",
  version: 3,
  routerContext: {
    model: "TP-Link Archer AX73",
    firmware: "1.2.3"
  },
  prompt: "Change WiFi password to MyNewPass",
  pagesUsed: [
    "uuid-of-login-page",
    "uuid-of-wireless-page",
    "uuid-of-wireless-security-page"
  ],
  steps: [
    {
      id: 1,
      action: "navigate",
      url: "http://192.168.1.1/",
      waitFor: "networkidle"
    },
    {
      id: 2,
      action: "fill",
      target: {
        semanticId: 3,
        anchor: {
          type: "roleName",
          role: "textbox",
          name: "Username"
        }
      },
      value: "{{ROUTER_USERNAME}}"  // runtime variable
    },
    {
      id: 3,
      action: "fill",
      target: {
        semanticId: 4,
        anchor: {
          type: "selector",
          value: "input[name='password']"
        }
      },
      value: "{{ROUTER_PASSWORD}}"
    },
    {
      id: 4,
      action: "click",
      target: {
        semanticId: 5,
        anchor: {
          type: "roleName",
          role: "button",
          name: "Login"
        }
      }
    },
    {
      id: 5,
      action: "wait",
      condition: "navigation",
      timeout: 10000
    },
    {
      id: 6,
      action: "navigate",
      url: "http://192.168.1.1/wireless/security",
      waitFor: "networkidle"
    },
    {
      id: 7,
      action: "fill",
      target: {
        semanticId: 15,
        anchor: {
          type: "labelText",
          value: "WiFi Password"
        }
      },
      value: "MyNewPass"
    },
    {
      id: 8,
      action: "click",
      target: {
        semanticId: 22,
        anchor: {
          type: "selector",
          value: "button:has-text('Save')"
        }
      }
    }
  ],
  successConditions: [
    {
      type: "elementValue",
      target: { semanticId: 15 },
      expectedValue: "MyNewPass"
    },
    {
      type: "elementExists",
      target: {
        anchor: { type: "selector", value: ".success-message" }
      }
    }
  ]
}
```

## Compiler: Structured Script → Playwright Code

The structured script is compiled to actual Playwright code when returned to the user:

```javascript
const { chromium } = require('playwright');

async function run(credentials) {
  const browser = await chromium.launch({ headless: true });
  const page = await browser.newPage();

  // Step 1: Navigate
  await page.goto('http://192.168.1.1/', { waitUntil: 'networkidle' });

  // Step 2: Fill username
  await page.getByRole('textbox', { name: 'Username' }).fill(credentials.username);

  // Step 3: Fill password
  await page.locator('input[name="password"]').fill(credentials.password);

  // Step 4: Click Login
  await page.getByRole('button', { name: 'Login' }).click();

  // Step 5: Wait for navigation
  await page.waitForURL('**/dashboard', { timeout: 10000 });

  // Step 6: Navigate to wireless security
  await page.goto('http://192.168.1.1/wireless/security', { waitUntil: 'networkidle' });

  // Step 7: Fill WiFi Password
  await page.getByLabel('WiFi Password').fill('MyNewPass');

  // Step 8: Click Save
  await page.locator('button:has-text("Save")').click();

  await browser.close();
}

module.exports = { run };
```

## The Generation + Test Loop

```javascript
// Pseudocode of the loop
async function generateScript(router, prompt, domMap) {
  let script = null;
  let attempts = 0;
  const maxAttempts = 5;

  while (attempts < maxAttempts) {
    attempts++;

    // Generate or patch
    if (attempts === 1) {
      script = await aiGenerator.generate(router, prompt, domMap);
    } else {
      const patch = await aiPatcher.patch(script, domMap, lastFailure);
      script = applyPatch(script, patch);
    }

    // Test
    const testResult = await validator.run(router, script);

    if (testResult.passed) {
      return {
        script,
        compiledCode: compileToPlaywright(script),
        attempts,
        passed: true
      };
    }

    lastFailure = testResult.failure;

    // Check if operation is impossible
    if (attempts === maxAttempts && lastFailure.isFatal) {
      return {
        passed: false,
        explanation: await analyzer.impossible(router, prompt, domMap, testResults),
        attempts
      };
    }
  }
}
```

## Diff/Patch System (JSON Patch)

When the AI patches an existing script, it produces a JSON Patch (RFC 6902) rather than regenerating the entire script. This:

1. Reduces token usage per iteration
2. Makes changes auditable (what changed and why)
3. Enables version history (each patch is a new version)
4. Allows human feedback to be applied as explicit patches

```javascript
// Example patch after a failure
[
  // Fix 1: The nav to wireless security failed, need to click a sidebar link instead
  { "op": "replace", "path": "/steps/5",
    "value": {
      "id": 5,
      "action": "click",
      "target": { "semanticId": 14, "anchor": { "type": "roleName", "role": "link", "name": "Wireless" } }
    }
  },
  // Fix 2: Insert a wait after the click
  { "op": "add", "path": "/steps/6",
    "value": {
      "id": 6,
      "action": "wait",
      "condition": "selector",
      "target": { "selector": ".security-tab" },
      "timeout": 5000
    }
  },
  // Fix 3: The password field was not found, use a different anchor
  { "op": "replace", "path": "/steps/8/target/anchor",
    "value": { "type": "selector", "value": "#wpaKey" }
  }
]
```

The patch engine also records why each change was made:

```javascript
{
  patch: [/* ... */],
  reason: "Direct URL navigation to /wireless/security triggers a redirect. Must navigate via sidebar link.",
  failureContext: {
    error: "NavigationTimeout",
    urlAtFailure: "http://192.168.1.1/login",
    domSnapshotAtFailure: "..."
  }
}
```

## Failure Analysis & "Impossible Operation" Detection

After exhausting all retry attempts, the analyzer produces a structured explanation:

```javascript
{
  possible: false,
  summary: "Could not find WiFi password settings on this router.",
  details: {
    attempted: [
      "Searched Wireless pages (3 variants) — no password field found",
      "Searched Security pages (2 variants) — no password field found",
      "Searched all 14 explored pages — no input matching 'password' or 'passphrase' or 'key' or 'Pre-Shared Key'"
    ],
    routerModel: "Generic ISP-locked modem RT-841",
    firmware: "v3.0.1",
    exploredPages: 14,
    exploredElements: 230,
    reason: "This router model only allows WiFi configuration via ISP mobile app, not web interface.",
    suggestion: "Try the 'factory reset' or 'firmware upgrade' operations instead.",
    relevantPages: [
      { url: "/status", title: "Status", elements: ["WAN IP", "DNS", "Firmware Version"] },
      { url: "/management", title: "Management", elements: ["Reboot", "Factory Reset", "Firmware Upgrade"] }
    ]
  }
}
```

---

# Database Schema (SQLite Extensions)

Extends the existing router database with these tables:

```sql
-- Exploration runs
CREATE TABLE IF NOT EXISTS exploration_runs (
  id TEXT PRIMARY KEY,
  router_id TEXT NOT NULL REFERENCES routers(id),
  firmware_version TEXT,
  status TEXT DEFAULT 'pending',       -- pending, exploring, complete, failed
  summary TEXT,
  started_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  completed_at DATETIME
);

-- DOM Map snapshots (one per discovered page)
CREATE TABLE IF NOT EXISTS dom_map_snapshots (
  id TEXT PRIMARY KEY,
  exploration_id TEXT NOT NULL REFERENCES exploration_runs(id),
  page_index INTEGER NOT NULL,
  url TEXT NOT NULL,
  title TEXT,
  breadcrumb TEXT,                      -- JSON array
  category TEXT,                        -- classified by AI: login, dashboard, wireless, etc.
  screenshot_path TEXT,
  flat_tree TEXT NOT NULL,              -- JSON: full FlatDomTree
  interactive_elements TEXT NOT NULL,   -- JSON: interactive elements with anchors
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Navigation graph edges
CREATE TABLE IF NOT EXISTS navigation_edges (
  id TEXT PRIMARY KEY,
  exploration_id TEXT NOT NULL REFERENCES exploration_runs(id),
  from_page_id TEXT NOT NULL REFERENCES dom_map_snapshots(id),
  to_page_id TEXT REFERENCES dom_map_snapshots(id),
  trigger_action TEXT NOT NULL,         -- JSON: { type, semanticId, elementName }
  navigation_type TEXT,                 -- same_page, same_tab, new_tab, dialog, redirect
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Generated scripts
CREATE TABLE IF NOT EXISTS generated_scripts (
  id TEXT PRIMARY KEY,
  router_id TEXT NOT NULL REFERENCES routers(id),
  exploration_id TEXT REFERENCES exploration_runs(id),
  prompt TEXT NOT NULL,                  -- user's operation prompt
  version INTEGER DEFAULT 1,
  script TEXT NOT NULL,                  -- JSON: structured script steps
  compiled_code TEXT,                    -- rendered Playwright JavaScript
  status TEXT DEFAULT 'generating',      -- generating, testing, passed, failed
  attempts INTEGER DEFAULT 0,
  max_attempts INTEGER DEFAULT 5,
  last_error TEXT,
  failure_details TEXT,                  -- JSON: last failure context
  explanation TEXT,                      -- if impossible, detailed explanation
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME
);

-- Test results (one per attempt)
CREATE TABLE IF NOT EXISTS test_results (
  id TEXT PRIMARY KEY,
  script_id TEXT NOT NULL REFERENCES generated_scripts(id),
  attempt INTEGER NOT NULL,
  passed INTEGER NOT NULL DEFAULT 0,
  error TEXT,
  error_type TEXT,
  failure_screenshot_path TEXT,
  failure_dom_snapshot TEXT,            -- JSON: DOM at failure point
  failure_step_id INTEGER,              -- which step failed
  failure_element_sought TEXT,           -- what element was being targeted
  duration_ms INTEGER,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Human feedback
CREATE TABLE IF NOT EXISTS script_feedback (
  id TEXT PRIMARY KEY,
  script_id TEXT NOT NULL REFERENCES generated_scripts(id),
  feedback_text TEXT NOT NULL,
  patch_applied TEXT,                    -- JSON patch that was derived from feedback
  next_version INTEGER,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

---

# API Surface

```javascript
// Trigger exploration for a router
POST /api/explore
  Body: { routerId: string }
  Response: { explorationId: string, status: 'started' }

// Get exploration status
GET /api/explore/:explorationId
  Response: { status, pagesDiscovered: number, elementsFound: number, progress: number }

// Generate a script
POST /api/scripts/generate
  Body: { routerId: string, prompt: string, explorationId?: string }
  Response: { scriptId: string, status: 'generating' }

// Get script status/result
GET /api/scripts/:scriptId
  Response: {
    scriptId, prompt, status,
    version,
    script,               // structured JSON (if done)
    compiledCode,         // Playwright code (if done)
    attempts,
    explanation,          // if failed
    testResults           // last N results
  }

// Manually test a script
POST /api/scripts/:scriptId/test
  Response: { passed: boolean, result: object }

// Provide human feedback
POST /api/scripts/:scriptId/feedback
  Body: { feedback: string }
  Response: { patched: boolean, newVersion: number, patch: object }

// Get version history
GET /api/scripts/:scriptId/history
  Response: {
    versions: [{
      version, script, patch, reason, testResult,
      createdAt
    }]
  }
```

---

# Component Specifications

## Browser Controller

**File:** `src/services/browser/controller.js`

Responsibilities:
- Launch and manage Playwright browser instances
- Navigate to URLs with configurable wait strategies
- Expose a clean async API:
  ```javascript
  class BrowserController {
    async launch(headless = true) { /* ... */ }
    async navigate(url, options) { /* ... */ }
    async close() { /* ... */ }

    // DOM extraction
    async extractDOM() { /* returns FlatDomTree via injected JS */ }
    async getAccessibilityTree() { /* Playwright AX tree */ }
    async getPageInfo() { /* URL, title, breadcrumb */ }
    async screenshot(path) { /* ... */ }

    // Actions (resolution of semanticId → element happens here)
    async click(semanticId) { /* ... */ }
    async fill(semanticId, value) { /* ... */ }
    async selectOption(semanticId, value) { /* ... */ }

    // Frame management
    async getFrames() { /* ... */ }
    async switchToFrame(index) { /* ... */ }
  }
  ```

Router-specific considerations:
- Many router UIs require specific viewport sizes
- Some require specific User-Agent strings
- Session timeout detection (redirect to login page)
- Handle basic auth dialogs via `page.authenticate()`

## DOM Extractor

**File:** `src/services/browser/dom-extractor.js`

Responsibilities:
- Inject `buildDomTree()` JavaScript into the page
- Run extraction, return FlatDomTree
- Compute interactive elements with anchors
- Handle frames recursively

The injected JS is a TypeScript/JavaScript module adapted from the Page Agent's `buildDomTree()` algorithm. Key router-specific enhancements:
- Frame-aware traversal (enter each iframe/frame recursively)
- Table-aware extraction (convert `<th><td>` pairs to labeled elements)
- Tab/accordion detection (recognize tab panels that need clicking to reveal content)
- Session timeout detection (check for login page redirect)

## Exploration Engine

**File:** `src/services/explorer/engine.js`

Responsibilities:
- Hybrid BFS + AI exploration loop
- Detect page structure (menus, tabs, forms)
- Build navigation graph
- Classify page purposes via AI
- Handle login flow
- Track visited states to avoid loops
- Save results to SQLite

## Navigation Graph Builder

**File:** `src/services/explorer/graph.js`

Responsibilities:
- Track page nodes and navigation edges
- Detect navigation type (same page, same tab, new tab, dialog)
- Detect loops and redirect chains
- Provide query API: `getPathToPage(fromPage, targetCategory)`, `getAllPages()`, `getRelatedPages(category)`

## AI Client

**File:** `src/services/planner/ai-client.js`

Wrapper around OpenAI-compatible APIs:
```javascript
class AIClient {
  async generate(systemPrompt, userMessage, options) { /* ... */ }
  async generateStructured(schema, systemPrompt, userMessage) { /* ... */ }
}
```

## Prompt Templates

**File:** `src/services/planner/prompts/`

- `explore.js` — System prompt for exploration decisions. Context: current page DOM, navigation history. Output: one action.
- `generate.js` — System prompt for script generation. Context: DOM Map, navigation graph, operation prompt. Output: structured script JSON.
- `patch.js` — System prompt for script patching. Context: current script, failure details, DOM Map. Output: JSON patch.
- `impossible.js` — System prompt for failure analysis. Context: exploration results, script attempts, failure logs. Output: impossibility explanation.
- `classify.js` — System prompt for page classification. Context: page DOM, title, URL. Output: page category.

## Script Generator

**File:** `src/services/planner/script-generator.js`

Responsibilities:
- Call AI to produce structured script JSON
- Compile structured script to Playwright code
- Apply JSON patches
- Version management (each patch creates new version)

## Validator

**File:** `src/services/validator/runner.js`

```javascript
class ScriptValidator {
  async run(router, script) {
    // Launch fresh browser
    // Execute each step with timeout
    // On failure: capture screenshot, DOM snapshot, error
    // After completion: check success conditions
    // Return { passed, failure: { stepId, error, screenshot, dom }, duration }
  }
}
```

## Diff Engine

**File:** `src/services/validator/diff-engine.js`

```javascript
class DiffEngine {
  applyPatch(script, patch) { /* JSON Patch (RFC 6902) application */ }
  computeDiff(v1, v2) { /* Return JSON Patch between two script versions */ }
}
```

## Storage

**File:** `src/services/storage/`

- `exploration.js` — CRUD for exploration runs, DOM snapshots, navigation edges
- `scripts.js` — CRUD for scripts, versions, test results, feedback

---

# Data Structures Reference

## FlatDomTree (from injected JS)

```javascript
{
  rootId: string,                // ID of root node (always "body")
  map: Record<string, DomNode>,  // ID → node
  timestamp: number
}

type DomNode = TextNode | ElementNode | InteractiveElementNode;

interface TextNode {
  type: 'TEXT_NODE',
  text: string,
  isVisible: boolean
}

interface ElementNode {
  tagName: string,
  attributes?: Record<string, string>,
  children?: string[],            // child node IDs
  isVisible?: boolean,
  isTopElement?: boolean,
  isInteractive?: false,
  xpath?: string
}

interface InteractiveElementNode extends ElementNode {
  isInteractive: true,
  highlightIndex: number,         // 0-based index of interactive element
  role?: string,                  // computed ARIA role
  name?: string,                   // computed accessible name
  value?: string,                 // current value
  checked?: boolean,
  selected?: boolean,
  enabled?: boolean,
  options?: string[],             // for select elements
  rect?: { x, y, width, height }, // bounding rect
  extra?: { scrollable?: boolean }
}
```

## Interactive Element Anchor

```javascript
{
  semanticId: number,             // stable across re-extractions on same page
  role: string,
  name: string,
  value: string,
  enabled: boolean,
  visible: boolean,
  anchors: {
    selector?: string,            // CSS selector like "input[name='password']"
    xpath?: string,               // XPath like "//input[@name='password']"
    labelText?: string,           // Label text like "Password"
    roleName?: {                  // Playwright role locator
      role: string,               // "button", "textbox", "combobox", etc.
      name: string                // accessible name
    },
    testId?: string,              // data-testid attribute if present
    position?: {                  // last resort
      frameIndex: number,
      elementIndex: number
    }
  },
  parentSection: string,          // heading of containing section
  neighborElements: string[],     // names of nearby elements
  contextHtml: string             // truncated HTML context
}
```

## Navigation Graph

```javascript
{
  pages: Map<string, PageNode>,
  edges: NavigationEdge[],
  entryPageId: string             // page after login
}

interface PageNode {
  pageId: string,
  url: string,
  title: string,
  category: string,
  breadcrumb: string[],
  interactiveCount: number
}

interface NavigationEdge {
  edgeId: string,
  fromPageId: string,
  toPageId: string | null,        // null if action didn't cause navigation
  triggerAction: {
    type: 'click' | 'fill' | 'select' | 'navigate',
    semanticId: number,
    elementName: string,
    elementRole: string
  },
  navigationType: 'same_page' | 'same_tab' | 'new_tab' | 'dialog' | 'redirect'
}
```

## Operation Prompt

User provides only a free-text prompt. Examples:

- "Change WiFi password to MyNewPass"
- "Set authentication mode to WPA3"
- "Enable guest network with password GuestPass123"
- "Find the current WAN IP address"
- "Disable DHCP and set static IP 192.168.1.100"
- "Reboot the router"

---

# Prompt Strategy

## Exploration Prompt

```
You are exploring a router administration interface.

Current page:
  URL: {url}
  Title: {title}
  Breadcrumb: {breadcrumb}

Page contents (dehydrated):
{flatDomTree}

Previously visited pages:
{last5pages}

Goal: Discover every reachable page in this router admin interface.

Available actions:
- click [index]         — Click the interactive element with this index
- fill [index] "value"  — Type text into an input
- select [index] "opt"  — Select an option from a dropdown
- wait duration(ms)     — Wait for page to settle
- scroll [direction]    — Scroll down/up to reveal more content
- done                  — This page is fully explored, no more to discover

Rules:
1. First, handle login if this is a login page
2. Click menus, tabs, sidebar links to discover new pages
3. If a section has subtabs or accordions, expand them
4. If you see "Advanced", "Show more", or similar toggles, click them
5. If you detect the page has not changed after an action, try another action
6. Mark "done" when you've exhausted all navigation possibilities on this page

What is the next action?
```

## Script Generation Prompt

```
You are generating a Playwright automation script for a router administration task.

Router: {model} (firmware {firmware})
User request: {prompt}

Available pages (from exploration):
{domMap.pages.map(p => `- ${p.title} (${p.category}) - ${p.url}`)}

Relevant page details:
{relevantPageElements}  // injections of the DOM Map for pages the AI selected

Navigation paths:
{relevantPaths}  // from the navigation graph

Generate a structured script as JSON array of steps. Each step is:
{
  "id": number,
  "action": "navigate" | "click" | "fill" | "select" | "wait" | "scroll",
  "target"?: {
    "semanticId": number,
    "anchor": { "type": "roleName"|"selector"|"labelText"|"xpath", "value/role/name": ... }
  },
  "value"?: string,        // for fill/select
  "url"?: string,           // for navigate
  "condition"?: string,     // for wait
  "timeout"?: number
}

Also generate success conditions:
[
  {
    "type": "elementValue" | "elementExists" | "elementNotExists" | "urlContains",
    "target": { ... },
    "expectedValue": string
  }
]

Rules:
1. Always include login steps at the beginning
2. Use the most robust anchor type available (prefer roleName over selector)
3. Add appropriate waits and timeouts
4. Start the script from the router's admin URL (no prior browsing state assumed)
```

## Script Patch Prompt

```
A previously generated script failed during testing. Fix it.

Script (version {version}):
{scriptJSON}

Failure details:
  Step {failureStepId}: {action} on element semanticId {semanticId}
  Error: {error}
  URL at failure: {url}
  DOM snapshot at failure:
  {failureDOM}

Available anchors for the failing element from the DOM Map:
{availableAnchors}

Available pages in the DOM Map:
{availablePages}

Generate a JSON Patch (RFC 6902) that fixes the issue.

Possible fixes:
1. Change the anchor type for a failing element
2. Add a wait step before a failing action
3. Change navigation approach (URL vs. click-through)
4. Insert intermediate steps (dismissing dialogs, expanding sections)
5. Change the value being filled or selected

Explain why each change is needed.
```

---

# Development Roadmap

## Phase 1: DOM Extraction + Browser Controller

- Playwright integration with frame support
- Injected `buildDomTree()` JavaScript
- FlatDomTree data structure
- Interactive element detection (cursor, role, tags, events)
- Anchor computation (selector, xpath, roleName, labelText)
- Router login handling (form-based, basic auth)
- Session timeout detection + re-login

## Phase 2: Exploration Engine

- BFS exploration layer (enumerate + click nav elements)
- Loop detection and visited state tracking
- Navigation graph builder
- Frame-aware page discovery
- AI integration for exploration decisions
- Page classification (AI-driven category assignment)
- Screenshot capture and storage

## Phase 3: DOM Map Persistence

- SQLite storage for exploration runs, DOM snapshots, navigation edges
- DOM Map query API (`getPage`, `getElement`, `getPathToPage`)
- Re-exploration detection (same firmware → reuse)
- Incremental exploration (add new pages without re-exploring everything)

## Phase 4: Script Generation (Basic)

- AI integration for script generation
- Structured script JSON format
- Anchor selection logic
- Variable injection for credentials
- Script compiler → Playwright JavaScript output

## Phase 5: Test Loop

- Clean-session script execution
- Failure capture (screenshot, DOM snapshot, error context)
- Success condition evaluation
- JSON Patch engine
- AI-based script patching
- Attempt management and termination

## Phase 6: Failure Analysis

- "Impossible operation" detection
- Structured explanation generation
- Router capability inference from DOM Map
- Suggestion generation (alternative operations)

## Phase 7: Human Feedback Loop

- Feedback submission API
- Feedback → JSON Patch conversion
- Version history and audit trail
- Script improvement over time (learning from corrections)

## Phase 8: Knowledge Base

- Cross-firmware similarity matching
- Reuse successful scripts across similar router models
- Operation recommendation engine (given a router, what can be automated?)
- Trace reuse for faster future exploration

---

# Non-Goals

- This project does NOT expose raw HTML or CSS selectors to the LLM
- This project does NOT use screenshot-based automation or vision models
- This project does NOT couple planning logic directly to Playwright APIs
- This project is NOT a real-time browser control system — it generates scripts for later execution
- This project does NOT attempt to automate every possible router operation — it focuses on operations that can be achieved through the web admin interface
