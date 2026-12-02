# CapyQueens

[![Test & Deploy](https://github.com/rmerezha/capyqueens/actions/workflows/deploy.yml/badge.svg)](https://github.com/rmerezha/capyqueens/actions/workflows/deploy.yml)
[![Latest Tag](https://img.shields.io/github/v/tag/rmerezha/capyqueens?label=version&color=e8a856)](https://github.com/rmerezha/capyqueens/tags)
[![Play Online](https://img.shields.io/badge/play-GitHub%20Pages-69c5e8)](https://rmerezha.github.io/capyqueens/)

**CapyQueens** is an open-source pixel-art logic puzzle game written in Go using [Ebitengine](https://ebitengine.org/) and compiled to WebAssembly. Set in a cozy Japanese hot-spring sanctuary, the game challenges you to place royal capybaras across color-coded onsen zones under strict spatial constraints.

- **20 Handcrafted Levels** across 5 progressive tiers (`5×5` to `9×9`), each verified by a backtracking solver to guarantee a single unique solution.
- **Pure Deduction:** Every board is solvable through logic without guessing.
- **Cross-Platform Persistence:** Progress is saved automatically in browser `localStorage` on WebAssembly and in the user config directory on desktop.

📄 **[Game Design Document (PDF)](documents/design_document_v1.pdf)**

---

## Rules

1. Place **exactly 1 capybara** in each row.
2. Place **exactly 1 capybara** in each column.
3. Place **exactly 1 capybara** in each color zone.
4. Capybaras **cannot touch** each other—not even diagonally.

---

## How to Run

### Prerequisites

- **Go 1.22+**
- On Linux, Ebitengine requires X11 and OpenGL development libraries (`libgl1-mesa-dev xorg-dev` on Debian/Ubuntu or `mesa-libGL-devel libX11-devel libXcursor-devel libXrandr-devel libXinerama-devel libXi-devel` on Fedora).

### Desktop

```bash
git clone [https://github.com/rmerezha/capyqueens.git](https://github.com/rmerezha/capyqueens.git)
cd capyqueens
make run
