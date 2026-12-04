# Agent skills

Install these skills before you start working on Downtimer with an AI coding
agent (Claude Code, Cursor, Codex, …). They are not committed to the
repository, so every fresh clone needs them installed once.

## shadcn/ui

The dashboard in `web/` is built with [shadcn/ui](https://ui.shadcn.com)
(Base UI primitives, the `base-nova` style, Tailwind v4, lucide icons). The
shadcn skill teaches the agent to add components with the shadcn CLI, compose
them the way shadcn intends, and use the project's theme tokens instead of raw
colours.

Install it from the repository root:

```sh
npx skills add shadcn-ui/ui --skill shadcn
```

When asked, pick the agents you use. The skill is installed in `.agents/skills/`
(with a link in `.claude/skills/` for Claude Code), and the `skills` CLI writes
`skills-lock.json`. All of these are gitignored.

To update it later, run the same command again.

## Using it

Use the skill for any change in `web/`: adding or changing components, styling,
forms, the chart and tables. The rules it brings matter most here:

- Add components with the shadcn CLI (`pnpm dlx shadcn@latest add <component>`,
  run in `web/`); don't write them by hand.
- Use the components and their variants before custom markup or classes.
- Use semantic colours (`bg-destructive`, `text-muted-foreground`, and the
  project's own `success` and `warning`) instead of raw Tailwind colours.
