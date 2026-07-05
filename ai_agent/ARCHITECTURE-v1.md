# AGENTS.md

# Project: Semantic Browser Agent Research

## Goal

Build a browser automation framework that allows an LLM to understand and control web applications by reasoning over a semantic representation of the page instead of screenshots or raw HTML.

The long-term objective is to apply this architecture to router administration interfaces, enabling AI-generated automation workflows that are robust across different router vendors and firmware versions.

---

# High-Level Architecture

```
                User Instruction
                       │
                       ▼
                Planning LLM Agent
                       │
                       ▼
             Semantic Page Representation
                       ▲
                       │
            Semantic Extraction Pipeline
                       ▲
                       │
          Browser Automation Runtime
                       ▲
                       │
                  Playwright / CDP
                       ▲
                       │
                   Web Application
```

The system continuously operates in an Observe → Reason → Act loop.

---

# Design Principles

## Never expose raw DOM directly to the LLM

The DOM contains excessive implementation details.

Instead, expose only meaningful information such as:

* interactive controls
* labels
* values
* hierarchy
* visibility
* state
* available actions

The LLM should reason about *what* exists on the page rather than *how* it is implemented.

---

## Semantic First

Every browser page should be converted into a semantic model before being sent to the LLM.

Example:

Instead of

```
div
 div
  div
   button
```

produce

```
Button
Name: Save

Textbox
Name: Username

Checkbox
Name: Remember Me
```

---

## Stable References

The LLM should never reference CSS selectors.

Every semantic node should receive an internal ID.

Example

```
ID: 17
Role: Button
Name: Save
```

The runtime maintains the mapping

```
17
↓

HTMLElement
```

---

# Agent Responsibilities

---

## 1. DOM Extraction Agent

### Goal

Collect the browser DOM.

### Responsibilities

* Traverse the DOM
* Ignore scripts
* Ignore styles
* Ignore hidden elements
* Ignore analytics
* Ignore tracking nodes
* Ignore invisible containers

Output:

A cleaned DOM tree.

---

## 2. Semantic Extraction Agent

### Goal

Convert cleaned DOM into a semantic representation.

Responsibilities include

* identify interactive elements
* determine accessibility role
* determine accessible name
* detect enabled/disabled state
* detect visibility
* detect editable state
* detect checked state
* detect selected values
* detect placeholder text
* determine parent-child relationships

Output

```
Button
Name: Save

Textbox
Name: SSID

Dropdown
Name: Security Mode
Value: WPA2
```

---

## 3. Accessibility Agent

Responsible for computing human-readable names.

Must follow accessibility rules including

* aria-label
* aria-labelledby
* associated labels
* alt text
* title attributes
* implicit naming rules

The goal is to produce the same logical names that screen readers expose.

---

## 4. Page Model Builder

Construct the semantic page model.

Responsibilities

* assign stable IDs
* preserve hierarchy
* group related controls
* remove redundant containers
* preserve page regions

Example

```
Wireless Settings

    SSID
    Security Mode
    Password

Save
Cancel
```

---

## 5. Prompt Builder

Convert the page model into an LLM-friendly prompt.

Responsibilities

* minimize tokens
* preserve structure
* preserve IDs
* preserve relationships
* include only relevant metadata

Avoid

* HTML
* CSS
* JavaScript
* framework-specific attributes

---

## 6. Planning Agent

Receives

* user instruction
* semantic page model

Produces

A high-level action plan.

Example

Input

```
Enable WPA3
Save changes
```

Output

```
Set element 12 to WPA3

Click element 19
```

The planner should never generate Playwright code.

---

## 7. Action Executor

Responsible for converting semantic actions into browser actions.

Supported actions

* click
* double click
* hover
* type
* clear
* select
* scroll
* focus
* press key
* drag
* upload file

Internally maps semantic IDs to DOM elements.

---

## 8. Verification Agent

After every action

* inspect DOM changes
* detect navigation
* detect dialogs
* detect validation errors
* detect loading indicators
* detect success messages

Determine whether the intended action succeeded.

---

## 9. Observation Agent

Runs after every interaction.

Responsibilities

* rebuild semantic tree
* compute page differences
* notify planner of changes

Supports the Observe → Reason → Act loop.

---

# Semantic Page Model

Each node should contain

```
id

role

name

value

state

enabled

visible

editable

parent

children

actions
```

Example

```
ID: 18

Role: Dropdown

Name: Security Mode

Value: WPA2

Actions

- select
```

---

# Action Format

The planner should emit structured actions only.

Example

```
Action

type: select

target: 18

value: WPA3
```

Another example

```
Action

type: click

target: 24
```

---

# Browser Runtime

Responsible for

* Playwright integration
* Chrome DevTools Protocol integration
* DOM observation
* action execution
* event dispatching
* navigation handling

The runtime should hide all browser-specific implementation details from the planner.

---

# Future Components

## Memory Agent

Tracks

* previous page states
* previously visited pages
* completed tasks
* discovered workflows

---

## Workflow Learning Agent

Learns reusable automation sequences.

Example

```
Login

↓

Wireless Settings

↓

Security

↓

Save
```

Can later replay these sequences with different parameters.

---

## Router Knowledge Agent

Maintains knowledge about router interfaces.

Examples

* TP-Link
* ASUS
* Netgear
* OpenWrt
* GL.iNet

Maps common concepts such as

* SSID
* WPA Mode
* Guest Network
* MAC Filtering

to vendor-specific UI layouts.

---

## Diff Agent

Computes semantic differences between two page states.

Useful for

* detecting successful actions
* understanding navigation
* validating UI updates

---

# Research Goals

Investigate

* DOM traversal algorithms
* Accessibility Tree generation
* Accessible Name computation
* Semantic extraction strategies
* Token-efficient page serialization
* LLM planning over semantic models
* Browser action abstraction
* Page differencing
* Workflow discovery
* Robustness against dynamic web applications

---

# Non-Goals

This project is **not** intended to

* generate brittle CSS selectors
* rely on screenshot-based automation
* expose raw HTML to the LLM
* tightly couple planning logic with Playwright

---

# Guiding Philosophy

The browser runtime should understand **how** to manipulate the page.

The semantic extraction layer should understand **what** exists on the page.

The LLM should understand **what the user wants to accomplish**.

Keeping these responsibilities separate produces a modular, extensible, and robust browser agent architecture capable of automating complex web interfaces with minimal dependence on page implementation details.

