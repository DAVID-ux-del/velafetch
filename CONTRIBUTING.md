# Contributing to VelaFetch

Thanks for helping improve VelaFetch.

## Setup

Install Node.js 20+, pnpm 10+, and Go 1.25+, then run:

```shell
git clone https://github.com/DAVID-ux-del/velafetch.git
cd velafetch
pnpm install
pnpm deps:download
pnpm dev:electron
```

## Checks

Before opening a pull request, run:

```shell
pnpm check
pnpm build:electron
```

The monorepo contains the Electron and web launchers in `apps/`, the React interface in `apps/ui`, the Go service in `apps/core`, and reusable TypeScript packages in `packages/`.

Use Conventional Commits, keep pull requests focused, document user-visible changes, and target `main`. Never commit credentials, populated environment files, dependencies, downloaded binaries, or build output.
