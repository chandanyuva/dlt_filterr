# AGENTS.md

## Project

AI Router Automation Script Generator

## Goal

Build a standalone AI-powered system that can autonomously explore a router's web administration interface and generate reusable Playwright scripts for selected operations.

The system should work with previously unseen router firmware by reasoning about the UI rather than relying on hardcoded selectors.

Initial supported operations:

* Fetch authentication method
* Change authentication method

Future operations include:

* Wi-Fi password
* SSID
* Guest network
* DHCP
* WAN
* LAN
* Firewall
* Port forwarding
* IPv6
* Firmware upgrade
* Factory reset (with safeguards)

---

# Design Principles

## 1. AI should not directly control Playwright

The AI is a planner.

Browser interaction is performed through tools.

```
Goal
    │
    ▼
AI Planner
    │
Browser Tools
    │
Playwright
    │
Router
```

---

## 2. Browser tools remain generic

Never expose router-specific tools.

Good examples:

* navigate()
* click()
* fill()
* select()
* get_current_page()
* get_elements()
* screenshot()
* wait()
* go_back()

Avoid:

* set_wifi_password()
* change_authentication()
* enable_guest_wifi()

Router operations should be inferred from generic browser capabilities.

---

## 3. Operations are data

Operations should not require backend code changes.

Example:

```yaml
name: Change Authentication

goal: |
  Change the authentication mode to WPA2 Personal.

success:
  Authentication dropdown value == WPA2 Personal
```

Another example:

```yaml
name: Fetch WAN IP

goal: |
  Find and return the WAN IP address.

success:
  WAN IP extracted
```

Adding a new operation should only require a new operation definition.

---

# Overall Architecture

```
                Router
                   │
            Browser (Playwright)
                   │
        Browser Controller
                   │
           Exploration Engine
                   │
         Structured Page Model
                   │
              AI Planner
                   │
        Action Decision Loop
                   │
            Trace Recorder
                   │
         Playwright Generator
```

---

# Components

---

## Browser Controller

### Responsibilities

Owns Playwright.

Provides a stable API for browser interaction.

### Responsibilities

* Launch browser
* Navigate
* Click
* Fill
* Select
* Wait
* Capture screenshots
* Capture DOM
* Capture accessibility tree
* Capture network requests

This layer contains no router knowledge.

---

## Exploration Engine

### Goal

Autonomously discover every reachable page.

Responsibilities:

* BFS/DFS exploration
* Detect menus
* Detect tabs
* Detect dialogs
* Detect forms
* Build navigation graph
* Detect loops
* Track visited pages

Output:

```
Navigation Graph
```

---

## Navigation Graph

Every page becomes a node.

Each navigation action becomes an edge.

Example

```
Login

↓

Dashboard

↓

Wireless

↓

Security
```

Each node stores

* URL
* Screenshot
* Simplified DOM
* Interactive elements
* Breadcrumb
* Parent node

Each edge stores

* Action
* Element clicked
* Navigation result

---

## DOM Extractor

Never send raw HTML to the LLM.

Instead create a simplified model.

Each element contains:

* id
* type
* label
* text
* placeholder
* current value
* enabled
* visible
* parent heading

Example

```
Textbox

Label:
Password

Value:
********
```

This dramatically reduces token usage.

---

## Page Classifier

Goal:

Understand the purpose of each page.

Examples:

* Login
* Dashboard
* Wireless
* Security
* WAN
* LAN
* DHCP
* Firewall
* QoS
* Guest Network

This information is stored for future runs.

---

## AI Planner

Input

Current page

Goal

Navigation history

Previous actions

Output

Exactly one browser action.

Example:

```
Click element 12
```

or

```
Read value of element 5
```

The planner never generates Playwright directly.

---

## Action Executor

Receives a single action.

Executes using Playwright.

Returns

* Success
* Updated page
* Screenshot
* DOM
* Network activity

---

## Trace Recorder

Every successful action is stored.

Example

```
Step

Thought

Action

Target

Result

Screenshot

DOM Snapshot

Network Requests
```

The trace becomes training data for future improvements.

---

## Script Generator

Input

Successful trace

Output

Reusable Playwright script

Generated scripts should include

* retries
* waits
* assertions
* logging
* error handling

---

## Validator

Runs the generated script in a clean browser session.

Checks

* Expected navigation
* Expected values
* Success condition

If validation fails

Return control to the planner for another attempt.

---

# MCP Strategy

The project should use generic browser tools.

Recommended tool set

* navigate
* current_page
* visible_elements
* click
* fill
* select
* wait
* screenshot
* back
* evaluate_js

The AI reasons using these primitives.

Router-specific intelligence belongs in prompts and operation definitions, not in the tool interface.

---

# Prompt Strategy

The AI receives

Current page

Goal

History

Example

```
Goal

Find the current authentication method.

Current Page

Wireless Security

Elements

Dropdown
Authentication

Textbox
Password

Button
Save
```

The planner decides the next action.

---

# Network Architecture

The prototype assumes a dual-homed machine.

```
Internet
    │
Ethernet
    │
Laptop
    │
Wi-Fi
    │
Router Under Test
```

Ethernet provides Internet connectivity for AI API requests.

Wi-Fi connects directly to the router under test.

The AI never communicates directly with the router.

---

# Prototype Folder Structure

```
prototype/

browser/
    controller.ts
    extractor.ts

explorer/
    explorer.ts
    graph.ts

planner/
    planner.ts
    prompts/

generator/
    playwright.ts

validator/
    validator.ts

operations/
    fetch-auth.yaml
    change-auth.yaml

storage/
    runs/
    traces/
    screenshots/
    graphs/

main.ts
```

---

# Development Roadmap

## Phase 1

* Launch browser
* Navigate to router
* Extract page
* List interactive elements

---

## Phase 2

* Build navigation graph
* Record traces
* Store screenshots

---

## Phase 3

* AI planner
* Single-action execution loop

---

## Phase 4

* Operation definitions
* Authentication fetch
* Authentication change

---

## Phase 5

* Playwright script generation
* Validation
* Automatic retries

---

## Phase 6

* Knowledge base
* Reuse previous traces
* Firmware similarity matching

---

# Long-Term Vision

The system evolves from a browser automation prototype into a reusable router automation platform.

Rather than hardcoding workflows, it learns from successful exploration traces and operation definitions.

The browser tools remain stable over time, while new capabilities are introduced by adding operation definitions and improving the planner's reasoning.

This architecture enables support for new router firmware and new operations without requiring changes to the browser automation layer.

