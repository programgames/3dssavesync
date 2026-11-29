---
name: revue-novice
description: Novice review of one 3dssavesync app (3DS, PC, Android): a fresh agent reads only what a user sees and reports where a newcomer gets stuck; then each finding is checked in the code and ranked.
disable-model-invocation: true
---

# Novice review

Goal: improvement proposals for simplicity and understanding, seen by a **novice**: a person who has a 3DS (or a PC, or an Android phone) and games, has never heard of 3dssavesync, and knows nothing of its design. The maintainer knows too much to see the gaps; the novice sees only the **surface**.

**Surface** = what a user can see: on-screen texts, messages, buttons, screenshots, `README.md`, the user guides, `docs/faq.md`. Never in the surface: code, comments, `docs/adr/`, `docs/notes/`, `docs/GLOSSARY.md`, `docs/design.md`, `CONTRIBUTING.md`. A reviewer who reads those understands too fast and finds nothing.

## 1. Gather the surface

Copy it into one folder of the scratchpad. Done when the folder holds every on-screen text of the app and its user docs, and nothing from the excluded list.

| App | On-screen texts | User docs |
|---|---|---|
| 3DS | `python -I extract_3ds_texts.py 3ds/source <out>/textes-3ds.md` (this folder): French side of every `T(fr, en)`, grouped by function or `case` | `README.md`, `docs/guide-3ds.md`, `docs/faq.md`, `docs/images/homebrew-fr-*.png` (older screens: layout only) |
| Android | `android/app/src/main/res/values-fr/strings.xml` | `README.md`, `docs/guide-android.md`, `docs/faq.md` |
| PC | `python -I extract_pc_texts.py client <out>/textes-pc.md` (this folder): French side of every `tr(fr, en)` of `client/*.go` and `{{t fr en}}` of `client/assistant.html` | `README.md`, `docs/guide-pc.md`, `docs/guide-frontends.md`, `docs/guide-server.md`, `docs/faq.md`, `docs/images/settings-en.png` |

## 2. Write the scenarios

4 to 6 discovery scenarios, each a goal in the novice's words ("I want my Pokémon save on my 3DS and on my PC"), not a feature name. Cover: the first start, the first sync, one state that asks a choice (Conflict), one failure message, one term the app invents. Add the case that triggered the review, if any.

## 3. Dispatch the novice

One fresh agent (`general-purpose`), never a fork: it must not inherit this conversation. Give it the surface folder path, the scenarios and this brief, nothing else:

> You are a novice: you own the device and the games, you never used 3dssavesync, you read French. Read only the files of `<folder>`. Walk each scenario step by step. At each step, answer the four cognitive-walkthrough questions: do I know what to do here? do I see the button or the screen for it? do I understand that this button does what I want? do I understand the result shown? Then list every term you meet that the screen where it appears does not explain.
> Report each **blocker** as: scenario and step; the exact text shown (quote it); what you understood; what you needed; one concrete proposal (new wording, a removed step, a merged screen). Rank by how hard it stops a novice. Mark a guess as a guess. Do not read anything outside the folder.

Done when the report covers every step of every scenario.

## 4. Check each blocker in the code

Now read the code. For each blocker: is it real (the text and the flow are as quoted)? Already handled elsewhere? What does the proposal cost, and what does it risk (a text on 3 devices, a test, an ADR)? Drop the false ones and say why.

## 5. Report

A table in French: problem, screen, proposal, effort (S/M/L), effect (high/medium/low). Highest effect for the lowest effort first. Then suggest a test with 2 or 3 real people who never saw the app: one task each, watch without helping. The agent guesses the blockers; real people confirm them.
